package web

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func TestDetailRoutesAcrossSnapshots(t *testing.T) {
	dir, advance := changeFixture(t)
	now := fixtureGen.Add(-10 * time.Second)
	h := newServer(t, Site{}, opts{dir: dir, clock: func() time.Time { return now }})
	const missing = "This server does not publish these details."
	for _, page := range []string{"/system/", "/packages/", "/updates/", "/vulnerabilities/"} {
		response := get(h, page)
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), missing) {
			t.Errorf("%s returned %d without the missing-details message", page, response.Code)
		}
	}

	read := func(part, id string) json.RawMessage {
		t.Helper()
		response := get(h, "/api/monitor/v1/"+part)
		var answer struct {
			Schema   string          `json:"schema"`
			Snapshot apiSnapshot     `json:"snapshot"`
			Data     json.RawMessage `json:"data"`
		}
		err := json.Unmarshal(response.Body.Bytes(), &answer)
		if response.Code != http.StatusOK || err != nil || answer.Schema != APISchema ||
			answer.Snapshot.ID == nil || *answer.Snapshot.ID != id || len(answer.Data) == 0 {
			t.Fatalf("%s returned %d with an unexpected envelope: %s", part, response.Code, response.Body)
		}
		return answer.Data
	}

	parts := []string{"system", "jobs", "packages", "updates", "vulnerabilities"}
	beforeID := fixtureGen.Add(-30 * time.Second).Format("2006-01-02T15-04-05Z")
	for _, part := range parts {
		if data := read(part, beforeID); string(data) != "null" {
			t.Errorf("%s data = %s, want null", part, data)
		}
	}

	writeDetailReadings(t, filepath.Join(dir, "snapshots", reviewerSnapID))
	advance()
	now = fixtureGen.Add(20 * time.Second)

	for _, part := range parts {
		if data := read(part, reviewerSnapID); string(data) == "null" {
			t.Errorf("%s did not load the newly published reading", part)
		}
	}
	// An unreadable source must stay unknown through the public API.
	for part, want := range map[string][]string{
		"updates":         {`"state":null`},
		"jobs":            {`"failed_units":null`},
		"vulnerabilities": {`"services":null`, `"apps":null`},
	} {
		data := read(part, reviewerSnapID)
		for _, field := range want {
			if !strings.Contains(string(data), field) {
				t.Errorf("%s did not preserve %s", part, field)
			}
		}
	}
	system := get(h, "/system/")
	for _, field := range []string{"<dt>Distribution</dt><dd>Trial OS</dd>", "<dt>Restart needed</dt><dd>No</dd>"} {
		if system.Code != http.StatusOK || !strings.Contains(system.Body.String(), field) {
			t.Errorf("/system/ returned %d without %s", system.Code, field)
		}
	}
	history := get(h, "/updates/").Body.String()
	for _, reason := range []string{"Some transactions were omitted.", "No images have been recorded.", "Restart status not recorded"} {
		if !strings.Contains(history, reason) {
			t.Errorf("missing update history explanation %q", reason)
		}
	}
	packages := get(h, "/packages/")
	if packages.Code != http.StatusOK || !strings.Contains(packages.Body.String(), "<dt>Installed</dt><dd>0</dd>") {
		t.Errorf("/packages/ returned %d without the measured zero", packages.Code)
	}
}

func writeDetailReadings(t *testing.T, dir string) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	header := func(kind string) evidence.DetailHeader {
		return evidence.DetailHeader{
			Schema: evidence.Schema, Kind: kind, Status: evidence.Measured,
			GeneratedAt: fixtureGen.Format(time.RFC3339), Source: "Test reading",
		}
	}
	name, no, zero := "Trial OS", false, 0
	documents := map[string]any{
		"system.json": evidence.System{
			DetailHeader: header(evidence.KindSystem),
			OS:           &evidence.OperatingSystem{Name: &name},
			Restart:      &evidence.SystemRestart{Needed: &no},
		},
		"packages.json": evidence.Packages{
			DetailHeader: header(evidence.KindPackages),
			Counts:       evidence.PackageCounts{Installed: &zero},
		},
		"jobs.json": evidence.Jobs{DetailHeader: header(evidence.KindJobs)},
		"updates.json": evidence.Updates{
			DetailHeader: header(evidence.KindUpdates),
			Host: evidence.UpdateHost{
				Status: evidence.Measured, Reason: "Some transactions were omitted.",
				Runs: []evidence.HostUpdateRun{{ID: "run-1"}},
			},
			Apps: evidence.UpdateApps{Status: "not measured", Reason: "No images have been recorded."},
		},
		"vulnerabilities.json": evidence.Vulnerabilities{
			DetailHeader: header(evidence.KindVulnerabilities),
			Images:       []evidence.VulnerabilityImage{{Image: "example"}},
		},
	}

	var optional []evidence.ManifestFile
	for path, document := range documents {
		raw, err := json.Marshal(document)
		check(err)
		check(os.WriteFile(filepath.Join(dir, path), raw, 0o644))
		optional = append(optional, evidence.ManifestFile{
			Path: path, SHA256: fmt.Sprintf("%x", sha256.Sum256(raw)), Size: int64(len(raw)),
		})
	}
	manifestPath := filepath.Join(dir, "manifest.json")
	raw, err := os.ReadFile(manifestPath)
	check(err)
	var manifest evidence.Manifest
	check(json.Unmarshal(raw, &manifest))
	manifest.OptionalFiles, err = json.Marshal(optional)
	check(err)
	raw, err = json.Marshal(manifest)
	check(err)
	check(os.WriteFile(manifestPath, raw, 0o644))
}

func TestRunScore(t *testing.T) {
	// Lynis can report an index of 72 even when only two checks passed.
	for _, tc := range []struct {
		suite      string
		score      *evidence.Score
		want, omit string
	}{
		{"lynis", &evidence.Score{Numerator: 72, Denominator: 100}, "72 out of 100", "rules that were evaluated passed"},
		{"cis-host", &evidence.Score{Numerator: 2, Denominator: 3}, "2 of 3 rules that were evaluated passed", "hardening index"},
		{"lynis", nil, "Every result", "hardening index"},
	} {
		run := evidence.Run{
			Schema: evidence.Schema, Kind: evidence.KindAssuranceRun,
			Suite: tc.suite, RunID: tc.suite + "-2026-12-06T10-31-05Z-012345",
			Outcome: "completed", Counts: evidence.Counts{Pass: 2, Fail: 1}, Score: tc.score,
		}
		path := "assurance/" + run.Suite + "/" + run.RunID
		snap := rvNewSnap(t).put(path+".json", run)
		body := rvTextOf(rvMainOf(rvBody(t, snap.server(), "/"+path+"/")))
		if !strings.Contains(body, tc.want) || strings.Contains(body, tc.omit) {
			t.Errorf("%s: want %q without %q, got %q", path, tc.want, tc.omit, body)
		}
	}
}
