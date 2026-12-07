package web

import (
	"strings"
	"testing"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func costLine(line, basis, status string, amount *float64) evidence.RecordView {
	at := "2026-12-08T03:00:00Z"
	cur := "USD"
	return evidence.RecordView{Record: &evidence.Record{Line: line, Basis: basis, Status: status,
		Amount: amount, Currency: &cur, ObservedAt: &at, Reason: "The reason given."}}
}

func f64(v float64) *float64 { return &v }

// Only an invoice may be called one; every other recorded basis names its
// source and the date it was read.
func TestCostSourceNeverImpliesAnInvoice(t *testing.T) {
	for _, c := range []struct{ line, basis string }{
		{"vps", "list-price"}, {"domain", "list-price"}, {"ci", "list-price"},
		{"drill-infrastructure", "billing"}, {"backup-storage", "billing"}, {"email", "billing"}, {"vps", "billing"},
		{"vps", "usage"}, {"domain", "amortised"},
	} {
		got := costSource(costLine(c.line, c.basis, "recorded", f64(1)))
		if strings.Contains(got, "invoice") && !strings.Contains(got, "not an invoice") {
			t.Errorf("%s/%s implies an invoice: %q", c.line, c.basis, got)
		}
		if !strings.Contains(got, "8 December 2026") {
			t.Errorf("%s/%s has no read date: %q", c.line, c.basis, got)
		}
	}
	if got := costSource(costLine("vps", "invoice", "recorded", f64(1))); !strings.Contains(got, "invoice") {
		t.Errorf("an invoice line should say so: %q", got)
	}
	if got := costSource(costLine("vps", "something-new", "recorded", f64(1))); got != "Not recorded" {
		t.Errorf("an unknown basis must not be described: %q", got)
	}
	if got := costSource(costLine("vps", "not recorded", "not recorded", nil)); got != "The reason given." {
		t.Errorf("a gap shows its reason: %q", got)
	}
}

func TestCostValueWords(t *testing.T) {
	cases := map[string]evidence.RecordView{
		"No charge":    costLine("ci", "list-price", "recorded", f64(0)),
		"No cost":      costLine("backbar", "no cost", "recorded", f64(0)),
		"0.81 USD":     costLine("drill-infrastructure", "billing", "recorded", f64(0.81)),
		"Not recorded": costLine("vps", "not recorded", "not recorded", nil),
		"0.00 USD":     costLine("vps", "list-price", "recorded", f64(0)),
	}
	for want, r := range cases {
		if got := costValue(r); got != want {
			t.Errorf("costValue(%s/%s) = %q, want %q", r.Line, r.Basis, got, want)
		}
	}
}

// A month that has not ended is never totalled, even when every line is in.
func TestUnfinishedMonthHasNoTotal(t *testing.T) {
	mk := func() *costLedger {
		return &costLedger{Ledger: "demonstration", Lines: []evidence.RecordView{
			costLine("ci", "list-price", "recorded", f64(0)),
			costLine("drill-infrastructure", "billing", "recorded", f64(0.81)),
		}}
	}
	l := mk()
	totalLedger(l, "2026-12", time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC))
	if l.Status == "totalled" || !l.Unfinished {
		t.Fatalf("December totalled before it ended: %+v", l)
	}
	l = mk()
	totalLedger(l, "2026-12", time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	if l.Status != "totalled" || *l.Total != 0.81 {
		t.Fatalf("December not totalled once ended: %+v", l)
	}
}
