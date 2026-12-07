package web

// What this costs: a month's total only when every line in that ledger and
// month is recorded in one currency; the two ledgers in separate tables and
// never added together.

import (
	"strings"
	"testing"
)

func rvCostSnap(t *testing.T) *rvSnap {
	return rvNewSnap(t).record(
		// November: one line not recorded. Recorded lines sum to 4.40.
		rvCostRecord("cost-2026-11-vps", "2026-11", "vps", "ordinary", "Server rental November", 3.10, "USD"),
		rvCostRecord("cost-2026-11-email", "2026-11", "email", "ordinary", "Email sending November", 1.30, "USD"),
		rvCostRecord("cost-2026-11-backup", "2026-11", "backup-storage", "ordinary", "Backup storage November", nil, ""),
		// October: two currencies. 3.20 + 12.00 would be 15.20.
		rvCostRecord("cost-2026-10-vps", "2026-10", "vps", "ordinary", "Server rental October", 3.20, "USD"),
		rvCostRecord("cost-2026-10-domain", "2026-10", "domain", "ordinary", "Domain renewal October", 12.00, "AUD"),
		// September: complete, one currency, total 4.75; the demonstration
		// ledger's 0.40 must not join it (5.15).
		rvCostRecord("cost-2026-09-vps", "2026-09", "vps", "ordinary", "Server rental September", 3.50, "USD"),
		rvCostRecord("cost-2026-09-email", "2026-09", "email", "ordinary", "Email sending September", 1.25, "USD"),
		rvCostRecord("cost-2026-09-drill", "2026-09", "drill-infrastructure", "demonstration", "Drill machines September", 0.40, "USD"),
	)
}

func TestReviewerCostTotals(t *testing.T) {
	h := rvCostSnap(t).server()
	page := rvMainOf(rvBody(t, h, "/monitor/costs/"))
	text := rvTextOf(page)

	// The complete month is totalled (the positive control).
	if !strings.Contains(text, "4.75") {
		t.Error("the complete month in one currency is not totalled")
	}
	// No total for the month with a missing line, nor for the month with two
	// currencies, nor across ledgers.
	for _, bad := range []string{"4.40", "4.4 ", "15.20", "15.2 ", "5.15"} {
		if strings.Contains(text+" ", bad) {
			t.Errorf("the costs page shows a total it cannot know: %q", strings.TrimSpace(bad))
		}
	}
	if n := strings.Count(strings.ToLower(text), "not totalled"); n < 2 {
		t.Errorf("the costs page says not totalled %d times; two months cannot be totalled", n)
	}
	if !rvContainsFold(text, "1 line", "one line", "1 of 3", "one of three") {
		t.Error("November does not say how many lines are missing")
	}
	if !rvContainsFold(text, "currenc") {
		t.Error("October does not say its lines are in different currencies")
	}

	// The two ledgers never share a table.
	for _, tb := range rvBlocksOf(page) {
		tt := rvTextOf(tb)
		if strings.Contains(tt, "Drill machines September") && strings.Contains(tt, "Server rental") {
			t.Error("the demonstration ledger shares a table with the ordinary ledger")
		}
	}

	ans := rvApiJSON(t, h, "/api/monitor/v1/costs")
	for _, n := range []float64{4.40, 15.20, 5.15} {
		if rvHasNumber(ans["data"], n) {
			t.Errorf("the costs API holds %v, a total it cannot know", n)
		}
	}
	if !rvHasNumber(ans["data"], 4.75) {
		t.Error("the costs API does not total the complete month")
	}
	// Every total that is not known stays null.
	rvCheckNullUnlessMeasured(t, "costs API", ans["data"])
	for _, m := range rvObjects(ans["data"], func(m map[string]any) bool { _, ok := m["total"]; return ok }) {
		if tot, ok := m["total"].(float64); ok && tot == 0 {
			t.Errorf("a month has a total of 0: %v", m)
		}
	}
}

// A month whose only line is not recorded is not a month that cost
// nothing.
func TestReviewerCostMonthWithNothingRecorded(t *testing.T) {
	h := rvNewSnap(t).record(
		rvCostRecord("cost-2026-08-vps", "2026-08", "vps", "ordinary", "Server rental August", nil, ""),
	).server()
	text := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/costs/")))
	if !rvContainsFold(text, "not totalled") || !rvContainsFold(text, "not recorded") {
		t.Error("a month with nothing recorded does not say so")
	}
	for _, bad := range []string{"$0", "0.00", "USD 0"} {
		if rvContainsFold(text, bad) {
			t.Errorf("a month with nothing recorded reads %q", bad)
		}
	}
	ans := rvApiJSON(t, h, "/api/monitor/v1/costs")
	rvCheckNullUnlessMeasured(t, "costs API", ans["data"])
	for _, m := range rvObjects(ans["data"], func(m map[string]any) bool { _, ok := m["total"]; return ok }) {
		if m["total"] != nil {
			t.Errorf("a month with nothing recorded has a total: %v", m)
		}
	}
	for _, m := range rvObjects(ans["data"], rvWithID("cost-2026-08-vps")) {
		if v, has := m["amount"]; !has || v != nil {
			t.Errorf("the line that is not recorded has amount %v", v)
		}
	}
}
