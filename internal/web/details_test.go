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

	writeDetailReadings(t, filepath.Join(dir, "snapshots", reviewerSnapID), evidence.UpdateApps{
		Status: "not measured", Reason: "No images have been recorded.",
	})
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
		"vulnerabilities": {`"services":null`, `"apps":null`, `"digest":null`, `"title":null`, `"version":null`},
	} {
		data := read(part, reviewerSnapID)
		for _, field := range want {
			if !strings.Contains(string(data), field) {
				t.Errorf("%s did not preserve %s", part, field)
			}
		}
	}
	scan := get(h, "/vulnerabilities/").Body.String()
	for _, text := range []string{"This scan has no result for this image.", "new-service", "CVE-2026-1234", "2.9.10.7, 2.8.11.5"} {
		if !strings.Contains(scan, text) {
			t.Errorf("missing scan information %q", text)
		}
	}
	if strings.Contains(scan, "<dt>First seen</dt>") {
		t.Error("a missing finding date must not become the scan date or a placeholder")
	}
	system := get(h, "/system/")
	for _, field := range []string{"<dt>Distribution</dt><dd>Trial OS</dd>", "<dt>Restart needed</dt><dd>No</dd>", "<dt>Applied commit</dt><dd><code>aaaaaaaaaaaa</code>"} {
		if system.Code != http.StatusOK || !strings.Contains(system.Body.String(), field) {
			t.Errorf("/system/ returned %d without %s", system.Code, field)
		}
	}
	for _, field := range []string{"Machine release", "Last finished", "Last successful run", "Next run"} {
		if strings.Contains(system.Body.String(), "<dt>"+field+"</dt>") {
			t.Errorf("system showed missing %s", field)
		}
	}
	history := get(h, "/updates/").Body.String()
	for _, reason := range []string{"Some transactions were omitted.", "No images have been recorded.", "Restart status not recorded"} {
		if !strings.Contains(history, reason) {
			t.Errorf("missing update history explanation %q", reason)
		}
	}
	packages := get(h, "/packages/")
	if packages.Code != http.StatusOK || !strings.Contains(packages.Body.String(), "<dt>Installed</dt><dd>0</dd>") ||
		!strings.Contains(packages.Body.String(), "<dt>Other</dt><dd>0</dd>") {
		t.Errorf("/packages/ returned %d without the measured zero", packages.Code)
	}
}

func writeDetailReadings(t *testing.T, dir string, apps evidence.UpdateApps) {
	t.Helper()
	header := func(kind string) evidence.DetailHeader {
		return evidence.DetailHeader{
			Schema: evidence.Schema, Kind: kind, Status: evidence.Measured,
			GeneratedAt: fixtureGen.Format(time.RFC3339), Source: "Test reading",
		}
	}
	name, no, zero := "Trial OS", false, 0
	skip := "The job was skipped because the host was busy."
	applied, deployed := strings.Repeat("a", 40), strings.Repeat("b", 40)
	yes, versions := true, "2.9.10.7, 2.8.11.5"
	documents := map[string]any{
		"system.json": evidence.System{
			DetailHeader: header(evidence.KindSystem),
			OS:           &evidence.OperatingSystem{Name: &name},
			Machine:      &evidence.SystemMachine{AppliedCommit: &applied, DeployedCommit: &deployed},
			Restart:      &evidence.SystemRestart{Needed: &no},
		},
		"packages.json": evidence.Packages{
			DetailHeader: header(evidence.KindPackages),
			Counts:       evidence.PackageCounts{Installed: &zero, ByOrigin: evidence.PackageOriginCount{Other: &zero}},
		},
		"jobs.json": evidence.Jobs{
			DetailHeader: header(evidence.KindJobs),
			Jobs: []evidence.ScheduledJob{
				{Unit: "vps-host-apply.service", LastResult: "succeeded"},
				{Unit: "vps-backup.service", LastResult: "succeeded"},
				{Unit: "example.service", LastResult: "skipped", Reason: &skip},
			},
		},
		"updates.json": evidence.Updates{
			DetailHeader: header(evidence.KindUpdates),
			Host: evidence.UpdateHost{
				Status: evidence.Measured, Reason: "Some transactions were omitted.",
				Runs: []evidence.HostUpdateRun{{ID: "run-1"}},
			},
			Apps: apps,
		},
		"vulnerabilities.json": evidence.Vulnerabilities{
			DetailHeader: header(evidence.KindVulnerabilities),
			Tool:         &evidence.Tool{Name: "Trivy"},
			Images: []evidence.VulnerabilityImage{
				{Image: "example", Scanned: &no, Services: []string{"new-service"}},
				{Image: "other", Scanned: &yes, Findings: []evidence.VulnerabilityFinding{
					{ID: "CVE-2026-1234", Fixed: &versions},
				}},
			},
		},
	}

	writeOptionalDocuments(t, dir, documents)
}

func writeOptionalDocuments(t *testing.T, dir string, documents map[string]any) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var optional []evidence.ManifestFile
	for path, document := range documents {
		raw, err := json.Marshal(document)
		check(err)
		check(os.MkdirAll(filepath.Dir(filepath.Join(dir, path)), 0o755))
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

func TestOmittedAppChanges(t *testing.T) {
	dir := rvNewSnap(t).write()
	left := 2
	writeDetailReadings(t, filepath.Join(dir, "snapshots", reviewerSnapID), evidence.UpdateApps{
		Status: evidence.Measured, ChangesLeftOut: &left,
	})
	h := newServer(t, Site{}, opts{dir: dir, now: reviewerNow})
	if !strings.Contains(get(h, "/api/monitor/v1/updates").Body.String(), `"changes_left_out":2`) {
		t.Error("the API lost the number of omitted app changes")
	}
	const note = "This snapshot leaves out 2 application changes."
	for _, path := range []string{"/updates/", "/services/monitor/"} {
		if !strings.Contains(get(h, path).Body.String(), note) {
			t.Errorf("omissions are missing from %s", path)
		}
	}
	for _, scope := range []string{"apps", "host"} {
		res := do(h, "GET", "/updates/?scope="+scope, map[string]string{"HX-Request": "true", "HX-Target": "updates-results"})
		if res.Code != http.StatusOK || strings.Contains(res.Body.String(), note) != (scope == "apps") {
			t.Errorf("incorrect omission notice for %s results: %s", scope, res.Body)
		}
	}
}

func TestRefusedSuiteExplainsOnce(t *testing.T) {
	const why = "The run could not be stored."
	index := evidence.Index{
		Schema: evidence.Schema, Kind: evidence.KindAssuranceIndex, GeneratedAt: fixtureGen.Format(time.RFC3339),
		Suites: []evidence.SuiteEntry{{
			Suite: "lynis", Title: "Lynis", Reason: why,
			LastAttempt: &evidence.Attempt{At: fixtureGen.Format(time.RFC3339), Outcome: "input refused", Reason: why},
		}},
	}
	h := rvNewSnap(t).put("assurance/index.json", index).server()
	if count := strings.Count(get(h, "/assurance/").Body.String(), why); count != 1 {
		t.Errorf("got the refusal reason %d times, want once", count)
	}
}

func TestServiceMemoryWithoutAReading(t *testing.T) {
	const why = "No running container's memory could be read."
	limit, zero := 384.0, 0.0
	for _, tc := range []struct {
		usage evidence.Metric
		want  string
	}{
		{evidence.Metric{Status: evidence.Unavailable, Reason: why}, "Unavailable " + why},
		{evidence.Metric{Status: evidence.Measured, Unit: "MiB", Value: &zero}, "0 MiB of 384 MiB"},
	} {
		snap := rvNewSnap(t)
		services := rvJSONOf(t, snap.files["services.json"])
		app := services["apps"].([]any)[0].(map[string]any)
		app["memory_mib"] = tc.usage
		app["limits"] = evidence.Limits{MemoryMiB: evidence.Metric{Status: evidence.Measured, Unit: "MiB", Value: &limit}}
		h := snap.put("services.json", services).server()
		body := rvTextOf(rvMainOf(rvBody(t, h, "/services/"+app["name"].(string)+"/")))
		usage := strings.TrimSpace(rvAfterUntil(body, "Memory in use", 180, "Restarts"))
		if usage != tc.want || !strings.Contains(body, "Memory limit 384 MiB") {
			t.Errorf("usage %q, want %q and a separate memory limit of 384 MiB", usage, tc.want)
		}
	}
}

func TestServiceDeclarationDescribesRequests(t *testing.T) {
	for _, tc := range []struct {
		status string
		hosts  []string
		want   string
	}{
		{evidence.DeclDeclared, []string{"api.example.org"}, "The app requests access to these outside services. api.example.org"},
		{evidence.DeclDeclared, []string{}, "Outside services None listed"},
		{evidence.DeclDeclared, nil, "Outside services Not recorded"},
		{evidence.DeclNotDeclared, nil, ""},
	} {
		snap := rvNewSnap(t)
		services := rvJSONOf(t, snap.files["services.json"])
		app := services["apps"].([]any)[0].(map[string]any)
		app["declaration"] = evidence.Declaration{Status: tc.status, Outbound: tc.hosts}
		h := snap.put("services.json", services).server()
		body := rvTextOf(rvMainOf(rvBody(t, h, "/services/"+app["name"].(string)+"/")))
		if tc.status == evidence.DeclNotDeclared {
			if strings.Contains(body, "What the app declares") {
				t.Error("empty declaration panel")
			}
			continue
		}
		detail := rvAfterUntil(body, "What the app declares", 800, "Limits")
		if !strings.Contains(detail, tc.want) || strings.Contains(detail, "cannot call one") || strings.Contains(detail, "refuses any other") {
			t.Errorf("declaration %q, want %q without inferring access", detail, tc.want)
		}
	}
}

func TestServiceInventoryReadings(t *testing.T) {
	snap := rvNewSnap(t)
	summary := rvJSONOf(t, snap.files["summary.json"])
	summary["backups"] = []any{}
	snap.put("summary.json", summary)
	services := rvJSONOf(t, snap.files["services.json"])
	app := services["apps"].([]any)[0].(map[string]any)
	app["purpose"] = "Tracks equipment loans."
	app["health"] = nil
	app["health_reason"] = "The container has no health check."
	app["health_at"] = "2026-12-06T21:45:00Z"
	app["identity_check"] = nil
	app["identity_reason"] = "This service has no sign-in setting."
	app["backup"] = map[string]any{"applies": false, "note": "Demonstration data expires every twelve hours."}
	app["containers"] = []any{
		map[string]any{"service": "app", "main": true, "running": true},
		map[string]any{"service": "worker", "running": true, "health": nil, "health_reason": "No fresh reading for this worker."},
	}
	app["image"] = map[string]any{"digest": "sha256:" + strings.Repeat("c", 64)}
	app["version"] = map[string]any{"status": "unknown"}
	h := snap.put("services.json", services).server()
	path := "/services/" + app["name"].(string) + "/"
	for _, p := range []string{"/services/", path} {
		body := rvTextOf(rvMainOf(rvBody(t, h, p)))
		for _, want := range []string{"Tracks equipment loans.", "Digest sha256:cccccccccccc", "Unavailable The container has no health check.", "Checked 6 December 2026, 21:45 UTC", "Unavailable No fresh reading for this worker.", "Unavailable This service has no sign-in setting."} {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q", p, want)
			}
		}
		if p == path && (!strings.Contains(body, "Backups Not applicable Demonstration data expires every twelve hours.") || strings.Contains(body, "Evidence about this app")) {
			t.Error("missing backup explanation or empty app evidence panel")
		}
	}
	if strings.Contains(rvTextOf(rvMainOf(rvBody(t, h, "/deployments/"))), "Interruption") {
		t.Error("unsupported interruption column")
	}
}

func TestMissingServiceScope(t *testing.T) {
	for _, applies := range []any{nil, true, false} {
		snap := rvNewSnap(t)
		summary := rvJSONOf(t, snap.files["summary.json"])
		summary["backups"] = []any{}
		snap.put("summary.json", summary)
		services := rvJSONOf(t, snap.files["services.json"])
		app := services["apps"].([]any)[0].(map[string]any)
		app["identity_check"] = nil
		app["identity_reason"] = nil
		app["backup"] = map[string]any{"applies": nil}
		app["identity"] = map[string]any{"applies": applies}
		want := "Signed identity check Unavailable"
		if applies == false {
			app["identity"].(map[string]any)["note"] = "No signed identity for this service."
			want = "Signed identity check Not applicable No signed identity for this service."
		}
		h := snap.put("services.json", services).server()
		path := "/services/" + app["name"].(string) + "/"
		for _, p := range []string{path, "/services/"} {
			body := rvTextOf(rvMainOf(rvBody(t, h, p)))
			if !strings.Contains(body, want) || p == path && !strings.Contains(body, "Last backup Not recorded") {
				t.Errorf("%s scope %v: want %q and unknown backup", p, applies, want)
			}
		}
	}
}

func TestDeploymentOutcomes(t *testing.T) {
	for _, version := range []string{"0.4.1", "v0.4.1", "0.6.1"} {
		snap := rvNewSnap(t)
		summary := rvJSONOf(t, snap.files["summary.json"])
		summary["collector"] = map[string]any{"version": version}
		snap.put("summary.json", summary)
		d := rvJSONOf(t, snap.files["deployments.json"])
		d["status"] = "measured"
		d["deployments"] = []any{
			map[string]any{"outcome": "the deploy did not finish", "at": "2026-12-06T20:01:00Z"},
			map[string]any{"outcome": "rolled back, probes failed", "at": "2026-12-06T19:30:00Z"},
			map[string]any{"outcome": "live, probes passed", "at": "2026-12-06T20:00:00Z", "sites_answered": 3},
			map[string]any{"outcome": "rolled back", "at": "2026-12-06T19:00:00Z"},
		}
		snap.put("deployments.json", d)
		events := rvTimelineFile()
		entry := events["events"].([]any)[3].(map[string]any)
		entry["outcome"] = "failed"
		entry["reason"] = "The new release went live, but a step of the deploy failed."
		rollback := events["events"].([]any)[8].(map[string]any)
		rollback["outcome"] = "rolled back"
		rollback["reason"] = "The previous release was restored, but a site did not answer its checks then either."
		ordinary := events["events"].([]any)[13].(map[string]any)
		ordinary["outcome"] = "rolled back"
		ordinary["reason"] = "The new release did not pass its checks, so the previous release was restored."
		h := snap.put("timeline.json", events).server()
		body := rvMainOf(rvBody(t, h, "/deployments/"))
		legacy := version != "0.6.1"
		if !strings.Contains(body, `class="badge badge--danger">Deployment failed</span>`) ||
			!strings.Contains(body, `class="badge badge--danger">Checks failed after rollback</span>`) ||
			!strings.Contains(body, "Some or all apps may still run the version before it.") || !strings.Contains(body, "Rolled back to the previous release") || strings.Contains(body, "No outcome recorded") || strings.Contains(body, "The release is unconfirmed.") != legacy || strings.Contains(body, "Live, and every site answered") == legacy {
			t.Errorf("deployment report for %s lost the failure, rollback or release status", version)
		}
		page := rvMainOf(rvBody(t, h, "/timeline/"))
		if strings.Count(page, `class="badge badge--danger">Checks failed after rollback</span>`) != 1 || !strings.Contains(page, `class="badge badge--warning">Rolled back to the previous release</span>`) {
			t.Errorf("timeline for %s must distinguish a failed recovery from an ordinary rollback", version)
		}
		timeline := rvTextOf(page)
		if strings.Contains(timeline, "The new release went live") || !strings.Contains(timeline, "Some or all apps may still run the version before it.") {
			t.Errorf("timeline for %s overstates the result of a directory switch", version)
		}
		if strings.Contains(timeline, "Release unconfirmed") != legacy || !strings.Contains(timeline, "Succeeded") {
			t.Errorf("timeline for %s should qualify only affected deployments", version)
		}
	}
}

// A maintenance job can exit successfully without applying the deployed commit.
func TestMaintenanceJobAndSettings(t *testing.T) {
	snap := rvNewSnap(t)
	timeline := rvTimelineFile()
	event := timeline["events"].([]any)[0].(map[string]any)
	event["kind"] = "host maintenance"
	skipped := timeline["events"].([]any)[5].(map[string]any)
	skipped["outcome"], skipped["reason"] = "recorded", "The job was skipped because the host was busy."
	skipped["evidence"] = map[string]any{"kind": "job record"}
	snap.put("timeline.json", timeline)
	old := rvMainOf(rvBody(t, snap.server(), "/timeline/"))
	if !strings.Contains(old, "Job completed") || strings.Contains(old, "/system/#machine") {
		t.Error("the older feed should show a completed job without linking to missing settings")
	}

	dir := snap.write()
	writeDetailReadings(t, filepath.Join(dir, "snapshots", reviewerSnapID), evidence.UpdateApps{Status: "not measured", Reason: "No images have been recorded."})
	h := newServer(t, Site{}, opts{dir: dir, now: reviewerNow})
	history := rvMainOf(rvBody(t, h, "/timeline/"))
	if !strings.Contains(history, `href="/system/#machine"`) || !strings.Contains(history, "Held for a person") {
		t.Error("the timeline lost the link to current settings or the earlier hold")
	}
	system := rvMainOf(rvBody(t, h, "/system/"))
	if !strings.Contains(system, `class="badge">Skipped</span>`) || !strings.Contains(system, "The job was skipped") ||
		!strings.Contains(history, ">Recorded</span>") || !strings.Contains(history, "The job was skipped") {
		t.Error("show the reason for a skipped job on both pages, with the original timeline outcome")
	}
	for _, body := range []string{history, system} {
		if strings.Count(body, "Job completed") != 1 || !strings.Contains(body, "Settings may be unchanged.") || !strings.Contains(body, ">Succeeded<") {
			t.Error("only the successful host maintenance job needs a qualification")
		}
	}
	if !strings.Contains(system, `id="machine"`) || !strings.Contains(system, "The last applied commit differs from the deployed commit.") || !strings.Contains(system, ` open><summary>Compare applied and deployed commits`) || strings.Contains(system, "next maintenance window") {
		t.Error("show the two commits without promising a future update")
	}
}
