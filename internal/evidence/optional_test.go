package evidence

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type testOptionalFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

func addOptionalManifest(t *testing.T, dir string, files ...testOptionalFile) {
	t.Helper()
	path := filepath.Join(snapDir(dir), "manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]json.RawMessage
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(files)
	if err != nil {
		t.Fatal(err)
	}
	manifest["optional_files"] = raw
	data, err = json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func optionalTestFile(path string, data []byte) testOptionalFile {
	sum := sha256.Sum256(data)
	return testOptionalFile{Path: path, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data))}
}

func loadWithOptional(dir string) (*Snapshot, error) {
	return loadSnapshot(snapDir(dir), fixtureID, nil, true)
}

func TestOptionalFilesAreVerifiedIndependently(t *testing.T) {
	dir := copyFixture(t)
	system := []byte(`{"schema":"backbar.monitor.run/1","kind":"system facts","status":"measured","source":"unit-test"}`)
	badPackages := []byte(`{"schema":"backbar.monitor.run/2","kind":"package inventory"}`)
	if err := os.WriteFile(filepath.Join(snapDir(dir), "system.json"), system, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(snapDir(dir), "packages.json"), badPackages, 0o644); err != nil {
		t.Fatal(err)
	}
	addOptionalManifest(t, dir, optionalTestFile("system.json", system), optionalTestFile("packages.json", badPackages))

	snap, err := loadWithOptional(dir)
	if err != nil {
		t.Fatal(err)
	}
	if snap.System == nil || snap.System.Status != "measured" || snap.Packages != nil {
		t.Fatalf("valid and invalid optional sections were not isolated: system=%v packages=%v", snap.System, snap.Packages)
	}
}

func TestOptionalMalformedEntriesAndUnknownNamesAreIgnored(t *testing.T) {
	dir := copyFixture(t)
	outside := filepath.Join(dir, "system.json")
	if err := os.WriteFile(outside, []byte(`{"schema":"backbar.monitor.run/1","kind":"system facts","status":"measured"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(snapDir(dir), "manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]json.RawMessage
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	validSystem := []byte(`{"schema":"backbar.monitor.run/1","kind":"system facts","status":"measured"}`)
	if err := os.WriteFile(filepath.Join(snapDir(dir), "system.json"), validSystem, 0o644); err != nil {
		t.Fatal(err)
	}
	validEntry, err := json.Marshal(optionalTestFile("system.json", validSystem))
	if err != nil {
		t.Fatal(err)
	}
	manifest["optional_files"] = json.RawMessage(`[{"path":null,"sha256":"` + strings.Repeat("a", 64) + `","size":80},` + string(validEntry) + `,{"path":"../system.json","sha256":"` + strings.Repeat("a", 64) + `","size":80},7,{"path":"missing.json"}]`)
	data, err = json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	snap, err := loadWithOptional(dir)
	if err != nil {
		t.Fatal(err)
	}
	if snap.System == nil {
		t.Fatal("a malformed entry suppressed a valid optional file")
	}
}

func TestOptionalListLimitsLeaveRequiredSnapshotAvailable(t *testing.T) {
	t.Run("combined file count", func(t *testing.T) {
		dir := copyFixture(t)
		system := []byte(`{"schema":"backbar.monitor.run/1","kind":"system facts","status":"measured"}`)
		if err := os.WriteFile(filepath.Join(snapDir(dir), "system.json"), system, 0o644); err != nil {
			t.Fatal(err)
		}
		files := []testOptionalFile{optionalTestFile("system.json", system)}
		data, err := os.ReadFile(filepath.Join(snapDir(dir), "manifest.json"))
		if err != nil {
			t.Fatal(err)
		}
		var base Manifest
		if err := json.Unmarshal(data, &base); err != nil {
			t.Fatal(err)
		}
		optionalCount := MaxFiles - len(base.Files) + 1
		for i := 1; i < optionalCount; i++ {
			files = append(files, testOptionalFile{Path: fmt.Sprintf("future-%d.json", i), SHA256: strings.Repeat("a", 64), Size: 1})
		}
		addOptionalManifest(t, dir, files...)
		if snap, err := loadWithOptional(dir); err != nil || snap.System != nil {
			t.Fatalf("required snapshot was refused or optional data appeared: %v", err)
		}
	})

	t.Run("combined bytes", func(t *testing.T) {
		dir := copyFixture(t)
		system := []byte(`{"schema":"backbar.monitor.run/1","kind":"system facts","status":"measured"}`)
		if err := os.WriteFile(filepath.Join(snapDir(dir), "system.json"), system, 0o644); err != nil {
			t.Fatal(err)
		}
		files := []testOptionalFile{optionalTestFile("system.json", system)}
		data, err := os.ReadFile(filepath.Join(snapDir(dir), "manifest.json"))
		if err != nil {
			t.Fatal(err)
		}
		var base Manifest
		if err := json.Unmarshal(data, &base); err != nil {
			t.Fatal(err)
		}
		var required int64
		for _, file := range base.Files {
			required += file.Size
		}
		remaining := MaxSnapshotBytes - required - int64(len(system)) + 1
		for i := 0; remaining > 0; i++ {
			size := remaining
			if size > MaxFileBytes {
				size = MaxFileBytes
			}
			files = append(files, testOptionalFile{Path: fmt.Sprintf("future-%d.json", i), SHA256: strings.Repeat("a", 64), Size: size})
			remaining -= size
		}
		addOptionalManifest(t, dir, files...)
		if snap, err := loadWithOptional(dir); err != nil || snap.System != nil {
			t.Fatalf("required snapshot was refused or oversized optional data appeared: %v", err)
		}
	})
}

func TestSourceLogsOptionalFailure(t *testing.T) {
	dir := copyFixture(t)
	file := []byte(`{"schema":"backbar.monitor.run/1","kind":"system facts","status":"measured"}`)
	if err := os.WriteFile(filepath.Join(snapDir(dir), "system.json"), file, 0o644); err != nil {
		t.Fatal(err)
	}
	entry := optionalTestFile("system.json", file)
	entry.SHA256 = strings.Repeat("b", 64)
	addOptionalManifest(t, dir, entry)
	var output bytes.Buffer
	src := &Source{Dir: dir, Log: slog.New(slog.NewTextHandler(&output, nil))}
	snap, _, err := src.Current()
	if err != nil || snap == nil || snap.System != nil {
		t.Fatalf("required snapshot unavailable or failed section exposed: %v", err)
	}
	if !strings.Contains(output.String(), "optional evidence file ignored") || !strings.Contains(output.String(), "manifest mismatch") {
		t.Fatalf("optional failure was not logged: %q", output.String())
	}
}

func TestCatalogueNeedsVerifiedMatchAndNotice(t *testing.T) {
	const name = "catalogue/cis-host.json"
	for _, mode := range []string{"valid", "wrong suite", "no notice", "different link", "directory link", "digest"} {
		t.Run(mode, func(t *testing.T) {
			dir := copyFixture(t)
			rewrite(t, dir, "assurance/index.json", func(b []byte) []byte {
				var index Index
				if err := json.Unmarshal(b, &index); err != nil {
					t.Fatal(err)
				}
				for i, item := range index.Suites {
					if item.Suite == "cis-host" {
						index.Suites[i].Catalogue = name
						if mode == "different link" {
							index.Suites[i].Catalogue = "catalogue/ssh.json"
						}
					}
				}
				b, err := json.Marshal(index)
				if err != nil {
					t.Fatal(err)
				}
				return b
			}, true)
			base := filepath.Join(snapDir(dir), "catalogue")
			if mode == "directory link" {
				target := t.TempDir()
				if err := os.Symlink(target, base); err != nil {
					t.Fatal(err)
				}
				base = target
			}
			if err := os.MkdirAll(base, 0o755); err != nil {
				t.Fatal(err)
			}
			c := Catalogue{Schema: Schema, Kind: "check catalogue", Suite: "cis-host", Source: CatalogueSource{Notice: "Fixture"}}
			if mode == "wrong suite" {
				c.Suite = "ssh"
			}
			if mode == "no notice" {
				c.Source.Notice = ""
			}
			raw, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(base, "cis-host.json"), raw, 0o644); err != nil {
				t.Fatal(err)
			}
			entry := optionalTestFile(name, raw)
			if mode == "digest" {
				entry.SHA256 = strings.Repeat("0", 64)
			}
			addOptionalManifest(t, dir, entry)
			snap, err := loadWithOptional(dir)
			if err != nil || len(snap.Runs) == 0 {
				t.Fatalf("lost verified results: %v", err)
			}
			if (snap.Catalogues["cis-host"] != nil) != (mode == "valid") {
				t.Error("incorrect catalogue availability")
			}
		})
	}
}
