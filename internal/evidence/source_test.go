package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fixtureID = "2026-12-06T21-45-43Z"

// copyFixture copies the fixture output folder, so a test can change it.
func copyFixture(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	src := filepath.Join("testdata", "evidence", "snapshots", fixtureID)
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		out := filepath.Join(dst, "snapshots", fixtureID, rel)
		if info.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(out, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("snapshots/"+fixtureID, filepath.Join(dst, "current")); err != nil {
		t.Fatal(err)
	}
	return dst
}

func snapDir(dir string) string { return filepath.Join(dir, "snapshots", fixtureID) }

// rewrite changes a file and, when fixManifest is true, updates its manifest
// entry so the change passes the hash check.
func rewrite(t *testing.T, dir, rel string, change func([]byte) []byte, fixManifest bool) {
	t.Helper()
	p := filepath.Join(snapDir(dir), rel)
	data, _ := os.ReadFile(p)
	data = change(data)
	os.WriteFile(p, data, 0o644)
	if !fixManifest {
		return
	}
	mp := filepath.Join(snapDir(dir), "manifest.json")
	var m Manifest
	mdata, _ := os.ReadFile(mp)
	json.Unmarshal(mdata, &m)
	for i := range m.Files {
		if m.Files[i].Path == rel {
			sum := sha256.Sum256(data)
			m.Files[i].SHA256 = hex.EncodeToString(sum[:])
			m.Files[i].Size = int64(len(data))
		}
	}
	mdata, _ = json.Marshal(m)
	os.WriteFile(mp, mdata, 0o644)
}

func TestLoadFixture(t *testing.T) {
	s, err := Load(snapDir(copyFixture(t)), fixtureID)
	if err != nil {
		t.Fatal(err)
	}
	if s.Summary.Kind != KindLive || len(s.Index.Suites) != 6 || len(s.Runs) != 3 {
		t.Errorf("summary %q, %d suites, %d runs", s.Summary.Kind, len(s.Index.Suites), len(s.Runs))
	}
	if !s.Summary.MemoryAvailableMiB.OK() || s.Summary.RequestRate.OK() {
		t.Error("measured and unmeasured metrics were not told apart")
	}
}

func TestLoadRefusals(t *testing.T) {
	cases := map[string]func(t *testing.T, dir string){
		"a file changed after the manifest": func(t *testing.T, dir string) {
			rewrite(t, dir, "summary.json", func(b []byte) []byte { return append(b, ' ') }, false)
		},
		"a file missing": func(t *testing.T, dir string) {
			os.Remove(filepath.Join(snapDir(dir), "history.json"))
		},
		"a file that is a link": func(t *testing.T, dir string) {
			p := filepath.Join(snapDir(dir), "services.json")
			os.Remove(p)
			os.Symlink("/etc/hosts", p)
		},
		"a path outside the snapshot": func(t *testing.T, dir string) {
			rewrite(t, dir, "manifest.json", func(b []byte) []byte {
				return []byte(strings.Replace(string(b), `"history.json"`, `"../history.json"`, 1))
			}, false)
		},
		"the wrong schema": func(t *testing.T, dir string) {
			rewrite(t, dir, "summary.json", func(b []byte) []byte {
				return []byte(strings.Replace(string(b), "backbar.monitor.run/1", "backbar.monitor.run/2", 1))
			}, true)
		},
		"the wrong kind": func(t *testing.T, dir string) {
			rewrite(t, dir, "deployments.json", func(b []byte) []byte {
				return []byte(strings.Replace(string(b), `"deployment record"`, `"live measurement"`, 1))
			}, true)
		},
		"an oversized file": func(t *testing.T, dir string) {
			rewrite(t, dir, "summary.json", func(b []byte) []byte {
				return append(b[:len(b)-2], []byte(`,"pad":"`+strings.Repeat("x", MaxFileBytes)+`"}`)...)
			}, true)
		},
		"a run under another run's name": func(t *testing.T, dir string) {
			var idx Index
			data, _ := os.ReadFile(filepath.Join(snapDir(dir), "assurance", "index.json"))
			json.Unmarshal(data, &idx)
			id := idx.Suites[0].Runs[0].RunID
			rewrite(t, dir, "assurance/cis-host/"+id+".json", func(b []byte) []byte {
				return []byte(strings.Replace(string(b), `"suite": "cis-host"`, `"suite": "gateway"`, 1))
			}, true)
		},
		"not JSON": func(t *testing.T, dir string) {
			rewrite(t, dir, "history.json", func(b []byte) []byte { return []byte("{not json") }, true)
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			dir := copyFixture(t)
			change(t, dir)
			if _, err := Load(snapDir(dir), fixtureID); err == nil {
				t.Error("accepted")
			}
		})
	}
}

func TestUnknownFieldsAreDropped(t *testing.T) {
	dir := copyFixture(t)
	rewrite(t, dir, "summary.json", func(b []byte) []byte {
		return []byte(strings.Replace(string(b), `"kind": "live measurement",`, `"kind": "live measurement", "raw_scanner_output": "secret detail",`, 1))
	}, true)
	s, err := Load(snapDir(dir), fixtureID)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(s.Summary)
	if strings.Contains(string(out), "secret detail") {
		t.Error("a field outside Monitor's model was passed on")
	}
}

func TestSourceKeepsLastVerified(t *testing.T) {
	dir := copyFixture(t)
	now := time.Date(2026, 12, 6, 21, 46, 0, 0, time.UTC)
	src := &Source{Dir: dir, CheckEvery: time.Second, Now: func() time.Time { now = now.Add(time.Second); return now }}
	s, problem, err := src.Current()
	if err != nil || problem != "" || s.ID != fixtureID {
		t.Fatalf("%v %q %v", s, problem, err)
	}
	// A newer snapshot that fails its manifest is refused; the first stays.
	newer := "2026-12-06T21-46-13Z"
	os.MkdirAll(filepath.Join(dir, "snapshots", newer), 0o755)
	os.WriteFile(filepath.Join(dir, "snapshots", newer, "manifest.json"), []byte(`{"schema":"x"}`), 0o644)
	os.Remove(filepath.Join(dir, "current"))
	os.Symlink("snapshots/"+newer, filepath.Join(dir, "current"))
	s, problem, err = src.Current()
	if err != nil || s.ID != fixtureID || !strings.Contains(problem, "previous snapshot is still shown") {
		t.Errorf("after a bad snapshot: %v %q %v", s.ID, problem, err)
	}
	// A link that leaves the snapshots folder is refused too.
	os.Remove(filepath.Join(dir, "current"))
	os.Symlink("../../etc", filepath.Join(dir, "current"))
	if s, _, _ := src.Current(); s.ID != fixtureID {
		t.Error("followed a link outside the snapshots folder")
	}
}

func TestSourceWithNothing(t *testing.T) {
	src := &Source{Dir: t.TempDir()}
	if _, problem, err := src.Current(); err != ErrNoSnapshot || problem == "" {
		t.Errorf("%q %v", problem, err)
	}
}

func TestFreshness(t *testing.T) {
	s, err := Load(snapDir(copyFixture(t)), fixtureID)
	if err != nil {
		t.Fatal(err)
	}
	gen := s.GeneratedAt
	if f := SnapshotFreshness(s, gen.Add(-time.Nanosecond)); f.State != None || f.AgeSeconds != nil {
		t.Errorf("before generation: %+v", f)
	}
	if f := SnapshotFreshness(s, gen); f.State != Fresh || f.AgeSeconds == nil || *f.AgeSeconds != 0 {
		t.Errorf("at generation: %+v", f)
	}
	if f := SnapshotFreshness(s, gen.Add(89*time.Second)); f.State != Fresh || *f.AgeSeconds != 89 || f.StaleAfterSeconds != 90 {
		t.Errorf("at 89 s: %+v", f)
	}
	if f := SnapshotFreshness(s, gen.Add(91*time.Second)); f.State != Stale {
		t.Errorf("at 91 s: %+v", f)
	}
	if f := SnapshotFreshness(nil, gen); f.State != None || f.AgeSeconds != nil {
		t.Errorf("no snapshot: %+v", f)
	}
	views := Suites(s, gen)
	byName := map[string]SuiteView{}
	for _, v := range views {
		byName[v.Suite] = v
	}
	if byName["gateway"].State != SuiteNotChecked || byName["cis-host"].State != SuiteCurrent {
		t.Errorf("gateway %q, cis-host %q", byName["gateway"].State, byName["cis-host"].State)
	}
	later := Suites(s, gen.Add(30*24*time.Hour))
	for _, v := range later {
		if v.Suite == "cis-host" && v.State != SuiteStale {
			t.Errorf("a month-old scan reads %q", v.State)
		}
	}
}
