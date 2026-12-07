package web

// Rule 7: bounds. A path parameter that does not match its pattern is a 404
// before any lookup; an oversized record, a record whose id differs from its
// file name, or a manifest naming an unexpected path refuses the snapshot;
// a field Monitor does not know never reaches a reader.

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/backbar-dev/monitor/internal/evidence"
)

// The collector publishes no record file over 64 KiB, so Monitor accepts
// none.
const rvRecordLimit = 64 << 10

func TestReviewerOversizedRecordRefusesSnapshot(t *testing.T) {
	rec := rvEvRecord("cis-host-big")
	b, _ := json.Marshal(rec)
	rec["excerpt"] = strings.Repeat("a", rvRecordLimit-len(b)+64)
	if b, _ = json.MarshalIndent(rec, "", " "); len(b) <= rvRecordLimit {
		t.Fatalf("the oversized record is only %d bytes", len(b))
	}
	rvRefused(t, rvNewSnap(t).record(rec).server(), "a record over 64 KiB")

	// Just under the limit is rvAccepted (the control).
	ok := rvEvRecord("cis-host-fits")
	b, _ = json.MarshalIndent(ok, "", " ")
	ok["excerpt"] = strings.Repeat("a", rvRecordLimit-len(b)-200)
	rvAccepted(t, rvNewSnap(t).record(ok).server(), "a record just under 64 KiB")
}

// rvControlAccepted is the control for every refusal below: the same
// snapshot without the defect is rvAccepted and its record is served, so a
// refusal is down to the defect and not to records being rvRefused at all.
func rvControlAccepted(t *testing.T) {
	t.Helper()
	h := rvNewSnap(t).record(rvEvRecord("cis-host-alpha"),
		rvCostRecord("cost-2026-11-vps", "2026-11", "vps", "ordinary", "Server rental", 3.10, "USD")).server()
	rvAccepted(t, h, "the control snapshot")
	for _, path := range []string{"/api/monitor/v1/records/cis-host-alpha", "/monitor/records/cis-host-alpha/", "/api/monitor/v1/records/cost-2026-11-vps"} {
		if w := get(h, path); w.Code != http.StatusOK {
			t.Fatalf("control: %s answered %d", path, w.Code)
		}
	}
}

func TestReviewerRecordIDMustMatchFileName(t *testing.T) {
	rvControlAccepted(t)
	s := rvNewSnap(t).record(rvEvRecord("cis-host-alpha"))
	s.fileNames["cis-host-alpha"] = "cis-host-beta"
	rvRefused(t, s.server(), "a record whose id differs from its file name")

	// A cost record too.
	s = rvNewSnap(t).record(rvCostRecord("cost-2026-11-vps", "2026-11", "vps", "ordinary", "Server rental", 3.10, "USD"))
	s.fileNames["cost-2026-11-vps"] = "cost-2026-11-email"
	rvRefused(t, s.server(), "a cost record whose id differs from its file name")
}

func TestReviewerIndexNamesMissingRecord(t *testing.T) {
	rvControlAccepted(t)
	s := rvNewSnap(t).record(rvEvRecord("cis-host-alpha"))
	s.put("records/index.json", map[string]any{"schema": evidence.Schema, "kind": "evidence records",
		"generated_at": fixtureGen.Format("2006-01-02T15:04:05Z07:00"), "status": "collected", "refused": 0,
		"records": []any{
			map[string]any{"id": "cis-host-alpha", "schema": "backbar.evidence/1", "topic": "security", "category": "host-hardening", "path": "records/cis-host-alpha.json", "observed_at": "2026-12-06T21:30:00Z", "outcome": "pass"},
			map[string]any{"id": "cis-host-ghost", "schema": "backbar.evidence/1", "topic": "security", "category": "host-hardening", "path": "records/cis-host-ghost.json", "observed_at": "2026-12-06T21:30:00Z", "outcome": "pass"},
		}})
	rvRefused(t, s.server(), "an index naming a record that is not in the snapshot")
}

func TestReviewerManifestNamesUnexpectedPath(t *testing.T) {
	rvControlAccepted(t)
	valid, _ := json.Marshal(rvEvRecord("cis-host-extra"))
	for _, path := range []string{
		"records/sub/cis-host-extra.json",
		"records/cis-host-extra.txt",
		"records/CIS-HOST-EXTRA.json",
		"records/ab.json",
		"records/" + strings.Repeat("a", 121) + ".json",
		"records/.hidden.json",
		"notes.json",
		"records.json",
		"records/index.json.bak",
	} {
		t.Run(path, func(t *testing.T) {
			s := rvNewSnap(t).record(rvEvRecord("cis-host-alpha"))
			s.put(path, valid)
			rvRefused(t, s.server(), "a manifest naming "+path)
		})
	}
	// Paths that escape the snapshot folder, listed with the hash of a real
	// file so only the path can be the reason.
	for _, path := range []string{"records/../summary.json", "../summary.json", "/summary.json", "records/./cis-host-alpha.json", `records\cis-host-alpha.json`} {
		t.Run(path, func(t *testing.T) {
			s := rvNewSnap(t).record(rvEvRecord("cis-host-alpha"))
			data := s.files["summary.json"]
			s.extra = append(s.extra, evidence.ManifestFile{Path: path, SHA256: rvHash64(string(data)), Size: int64(len(data))})
			rvRefused(t, s.server(), "a manifest naming "+path)
		})
	}
}

// A field Monitor does not know never reaches a page or the API, whether
// Monitor refuses the record or drops the field.
func TestReviewerUnknownFieldsNeverShown(t *testing.T) {
	const mark = "LEAKMARK-7f3a"
	rec := rvEvRecord("cis-host-extra-fields", rvSet("internal_note", mark),
		rvSet("scope", map[string]any{"kind": "host", "name": "demonstration server", "environment": "production", "traffic": "none", "hostname": mark}),
		rvSet("evidence", []any{map[string]any{"label": "Report", "url": "https://evidence.example.org/x", "sha256": rvHash64("x"), "local_path": mark}}),
		rvSet("measures", []any{map[string]any{"name": "scan_seconds", "label": "Scan time", "unit": "s", "value": 12, "status": "measured", "raw": mark}}))
	cost := rvCostRecord("cost-2026-11-extra", "2026-11", "vps", "ordinary", "Server rental", 3.10, "USD")
	cost["account_number"] = mark
	s := rvNewSnap(t).record(rec, cost)
	s.put("timeline.json", func() map[string]any {
		tl := rvTimelineFile()
		tl["operator"] = mark
		tl["events"].([]any)[0].(map[string]any)["by"] = mark
		return tl
	}())
	s.put("traffic.json", func() map[string]any {
		tf := rvTrafficFile(t, rvTrafficOpts{})
		tf["remote_ip_sample"] = mark
		return tf
	}())
	h := s.server()
	rvControlAccepted(t)
	for _, path := range []string{"/monitor/costs/", "/monitor/timeline/", "/monitor/load/", "/monitor/security/"} {
		if w := get(h, path); w.Code != http.StatusOK {
			t.Errorf("%s answered %d", path, w.Code)
		}
	}
	for _, path := range []string{"/monitor/security/", "/monitor/records/cis-host-extra-fields/", "/monitor/costs/", "/monitor/timeline/", "/monitor/load/",
		"/api/monitor/v1/records?topic=security", "/api/monitor/v1/records/cis-host-extra-fields", "/api/monitor/v1/costs",
		"/api/monitor/v1/timeline", "/api/monitor/v1/traffic", "/api/monitor/v1/records/cost-2026-11-extra"} {
		if w := get(h, path); strings.Contains(w.Body.String(), mark) {
			t.Errorf("%s shows a field Monitor does not know", path)
		}
	}
}

// Path parameters that do not match their pattern are 404, with or without
// evidence, so nothing is looked up for them.
func TestReviewerPathParametersBounded(t *testing.T) {
	long := strings.Repeat("a", 121)
	bad := []string{
		"/api/monitor/v1/records/" + long,
		"/api/monitor/v1/records/ab",
		"/api/monitor/v1/records/UPPER-case",
		"/api/monitor/v1/records/-leading-dash",
		"/api/monitor/v1/records/..%2f..%2fmanifest",
		"/api/monitor/v1/records/..%2fsummary",
		"/api/monitor/v1/records/a%00bcd",
		"/api/monitor/v1/records/abc%2fdef",
		"/api/monitor/v1/records/abc.json%00",
		"/monitor/records/" + long + "/",
		"/monitor/records/ab/",
		"/monitor/records/..%2fsummary/",
		"/monitor/records/UPPER-case/",
		"/api/monitor/v1/services/" + strings.Repeat("a", 300),
		"/api/monitor/v1/services/..%2f..%2fetc%2fpasswd",
		"/api/monitor/v1/services/web%2fsite",
		"/monitor/services/" + strings.Repeat("a", 300) + "/",
		"/monitor/services/..%2fsummary/",
	}
	rvControlAccepted(t)
	withEvidence := rvNewSnap(t).record(rvEvRecord("cis-host-alpha")).server()
	for _, path := range []string{"/api/monitor/v1/records/cis-host-alpha", "/monitor/records/cis-host-alpha/", "/monitor/services/monitor/", "/api/monitor/v1/services/monitor"} {
		if w := get(withEvidence, path); w.Code != http.StatusOK {
			t.Errorf("control: %s answered %d", path, w.Code)
		}
	}
	none := newServer(t, Site{}, opts{dir: t.TempDir()})
	for name, h := range map[string]http.Handler{"with evidence": withEvidence, "without evidence": none} {
		for _, path := range bad {
			if w := get(h, path); w.Code != http.StatusNotFound {
				t.Errorf("%s: %s answered %d", name, path, w.Code)
			}
		}
		// Raw traversal is cleaned by the router into a redirect or a 404,
		// never served.
		for _, path := range []string{"/api/monitor/v1/records/../../manifest", "/monitor/records/../../current/manifest.json"} {
			if w := get(h, path); w.Code == http.StatusOK {
				t.Errorf("%s: %s was served", name, path)
			}
		}
	}
	// Ids that match the pattern but name nothing, or name the index file,
	// are not found.
	for _, path := range []string{"/api/monitor/v1/records/index", "/monitor/records/index/", "/api/monitor/v1/records/cis-host-nothing",
		"/monitor/records/cis-host-nothing/", "/api/monitor/v1/services/nosuchapp", "/monitor/services/nosuchapp/"} {
		if w := get(withEvidence, path); w.Code != http.StatusNotFound {
			t.Errorf("%s answered %d", path, w.Code)
		}
	}
	// A bounded query: an unknown topic is rvRefused, not answered with
	// everything.
	for _, path := range []string{"/api/monitor/v1/records?topic=bogus", "/api/monitor/v1/records?topic=" + long, "/api/monitor/v1/records?topic=security&topic=drill"} {
		if w := get(withEvidence, path); w.Code != http.StatusBadRequest && w.Code != http.StatusNotFound {
			t.Errorf("%s answered %d", path, w.Code)
		}
	}
}

// The index repeats each record's outcome and time. When the index says
// pass but the record says fail, Monitor either refuses the snapshot or
// shows the record's own outcome: never a pass.
func TestReviewerIndexCannotUpgradeOutcome(t *testing.T) {
	rvControlAccepted(t)
	rec := rvEvRecord("cis-host-alpha", rvFailed(3, "Three rules failed."), rvSet("subject", "Host benchmark scan Q"))
	s := rvNewSnap(t).record(rec)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	s.put("records/index.json", map[string]any{"schema": evidence.Schema, "kind": "evidence records",
		"generated_at": fixtureGen.Format("2006-01-02T15:04:05Z07:00"), "status": "collected", "refused": 0,
		"records": []any{map[string]any{"id": "cis-host-alpha", "schema": "backbar.evidence/1", "topic": "security", "category": "host-hardening",
			"path": "records/cis-host-alpha.json", "observed_at": "2026-12-06T21:30:00Z", "outcome": "pass"}}})
	h := s.server()
	var ans map[string]any
	json.Unmarshal(get(h, "/api/monitor/v1/summary").Body.Bytes(), &ans)
	if ans["data"] == nil {
		return // refused: acceptable
	}
	for _, path := range []string{"/monitor/security/", "/monitor/records/cis-host-alpha/"} {
		page := rvMainOf(rvBody(t, h, path))
		if rvSuccessStyled(page) {
			t.Errorf("%s shows a failed record with the success style because the index said pass", path)
		}
		if !rvHasWord(rvTextOf(page), "fail", "failed") {
			t.Errorf("%s does not show the record's failure", path)
		}
	}
	for _, r := range rvObjects(rvApiJSON(t, h, "/api/monitor/v1/records?topic=security")["data"], rvWithID("cis-host-alpha")) {
		if r["outcome"] == "pass" {
			t.Error("the security API reports the index's pass, not the record's fail")
		}
	}
}
