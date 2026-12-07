package web

// Findings from the review of monitor#2. Each record below is one the
// collector's honesty rules do not refuse today, so Monitor must hold the
// rule itself. Refusing the snapshot is also acceptable in every case; what
// is not acceptable is showing the record as better than it is, or not at
// all.

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func rvServed(h http.Handler) bool {
	var ans map[string]any
	json.Unmarshal(get(h, "/api/monitor/v1/summary").Body.Bytes(), &ans)
	return ans["data"] != nil
}

// Rule 3: a security failure without a category, or with a category outside
// the eight, still appears on the security page.
func TestReviewerUncategorisedSecurityRecordStaysListed(t *testing.T) {
	h := rvNewSnap(t).record(
		rvEvRecord("sec-nocat", rvDel("category"), rvFailed(2, "Two rules failed."), rvSet("subject", "Uncategorised failure Z")),
		rvEvRecord("sec-badcat", rvSet("category", "network"), rvFailed(2, "Two rules failed."), rvSet("subject", "Unknown-category failure Y")),
	).server()
	if !rvServed(h) {
		return
	}
	text := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/security/")))
	for _, s := range []string{"Uncategorised failure Z", "Unknown-category failure Y"} {
		if !strings.Contains(text, s) {
			t.Errorf("the security page does not list %q", s)
		}
	}
}

// A record without a scope never breaks a page: every list still answers
// 200 and shows it with its scope as not recorded.
func TestReviewerRecordWithoutScopeDoesNotBreakPages(t *testing.T) {
	h := rvNewSnap(t).record(
		rvEvRecord("drill-noscope", rvSet("topic", "drill"), rvDel("category"), rvDel("scope"), rvSet("subject", "Drill without scope")),
		rvEvRecord("bench-noscope", rvSet("topic", "benchmark"), rvDel("category"), rvDel("scope"), rvSet("subject", "Bench without scope")),
		rvEvRecord("outside-noscope", rvSet("topic", "availability"), rvDel("category"), rvDel("scope"), rvSet("subject", "Outside without scope")),
	).server()
	if !rvServed(h) {
		return
	}
	for path, subject := range map[string]string{"/monitor/drills/": "Drill without scope", "/monitor/load/": "Bench without scope",
		"/monitor/outside/": "Outside without scope", "/monitor/": "", "/monitor/timeline/": "Drill without scope"} {
		w := get(h, path)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "</html>") {
			t.Errorf("%s answered %d with a record that has no scope", path, w.Code)
			continue
		}
		if subject != "" && !strings.Contains(w.Body.String(), subject) {
			t.Errorf("%s does not list %q", path, subject)
		}
	}
}

// Rule 2: a pass with no freshness at all, or observed in the future, is
// never a current pass.
func TestReviewerPassWithoutFreshnessIsNotGreen(t *testing.T) {
	for name, rec := range map[string]map[string]any{
		"no freshness":     rvEvRecord("sec-nofresh", rvDel("freshness"), rvSet("observed_at", "2024-01-01T00:00:00Z")),
		"empty freshness":  rvEvRecord("sec-emptyfresh", rvSet("freshness", map[string]any{}), rvSet("observed_at", "2024-01-01T00:00:00Z")),
		"zero limit":       rvEvRecord("sec-zerolimit", rvSet("freshness", map[string]any{"limit_seconds": 0})),
		"observed in 2027": rvEvRecord("sec-future", rvSet("observed_at", "2027-06-01T00:00:00Z"), rvSet("freshness", map[string]any{"limit_seconds": 60})),
	} {
		t.Run(name, func(t *testing.T) {
			s := rvNewSnap(t).record(rec)
			rvServicesWithRelease(t, s, rvMonitorPublished)
			h := s.server()
			if !rvServed(h) {
				return
			}
			id := rec["id"].(string)
			if w := get(h, "/monitor/records/"+id+"/"); w.Code == http.StatusOK && rvSuccessStyled(rvMainOf(w.Body.String())) {
				t.Error("the record page shows the success style")
			}
			if rvSuccessStyled(rvMainOf(rvBody(t, h, "/monitor/security/"))) {
				t.Error("the security page shows the success style")
			}
		})
	}
}

// Rule 4: only a line in the demonstration ledger is demonstration, only a
// line in the ordinary ledger is ordinary; anything else is never added to
// either. A line repeated in one month and ledger is never added twice.
func TestReviewerCostLedgerAndDuplicateLines(t *testing.T) {
	h := rvNewSnap(t).record(
		rvCostRecord("c-vps", "2026-09", "vps", "ordinary", "Server rental S", 3.50, "USD"),
		rvCostRecord("c-drill", "2026-09", "drill-infrastructure", "demo", "Drill machines S", 0.40, "USD"),
		rvCostRecord("c-vps-a", "2026-08", "vps", "ordinary", "Server rental A", 3.50, "USD"),
		rvCostRecord("c-vps-b", "2026-08", "vps", "ordinary", "Server rental B duplicate", 3.50, "USD"),
	).server()
	if !rvServed(h) {
		return
	}
	text := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/costs/")))
	if strings.Contains(text, "3.90") {
		t.Error("a line in an unknown ledger is added to the ordinary total")
	}
	if strings.Contains(text, "7.00") {
		t.Error("a line repeated in one month and ledger is added twice")
	}
	ans := rvApiJSON(t, h, "/api/monitor/v1/costs")
	if rvHasNumber(ans["data"], 3.90) || rvHasNumber(ans["data"], 7.00) {
		t.Error("the costs API totals an unknown ledger or a repeated line")
	}
}
