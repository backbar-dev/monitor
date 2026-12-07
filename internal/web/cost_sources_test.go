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
	src := map[string]evidence.RecordSource{
		"list-price": {Kind: "price-list", Name: "the provider's price page"},
		"billing":    {Kind: "provider-billing", Name: "the provider's billing"},
	}[basis]
	if line == "ci" {
		src.Name = "GitHub's published Actions billing"
	}
	if line == "drill-infrastructure" {
		src = evidence.RecordSource{Kind: "ledger", Name: "the drill box spend ledger"}
	}
	if line == "backup-storage" || line == "email" {
		src.Name = "AWS Cost Explorer"
	}
	return evidence.RecordView{Record: &evidence.Record{Line: line, Basis: basis, Status: status, Source: src,
		Amount: amount, Currency: &cur, ObservedAt: &at, Reason: "The reason given."}}
}

// A provider-specific sentence appears only when the record supports it.
func TestCostSourceFollowsTheRecord(t *testing.T) {
	paid := costLine("ci", "list-price", "recorded", f64(5))
	if got := costSource(paid); strings.Contains(got, "does not charge") {
		t.Errorf("a CI line costing 5.00 says it is free: %q", got)
	}
	if got := costValue(paid); got != "5.00 USD" {
		t.Errorf("costValue = %q", got)
	}
	if got := costSource(costLine("ci", "list-price", "recorded", f64(0))); !strings.Contains(got, "does not charge") {
		t.Errorf("free CI from GitHub's pricing: %q", got)
	}
	other := costLine("email", "billing", "recorded", f64(1))
	other.Source.Name = "Another provider's billing"
	if got := costSource(other); strings.Contains(got, "AWS") || strings.Contains(got, "bucket") {
		t.Errorf("a non-AWS bill claims AWS: %q", got)
	}
	if got := costSource(costLine("email", "billing", "recorded", f64(1))); !strings.Contains(got, "AWS") {
		t.Errorf("an AWS bill: %q", got)
	}
	led := costLine("vps", "billing", "recorded", f64(1))
	led.Source = evidence.RecordSource{Kind: "ledger", Name: "x"}
	if got := costSource(led); strings.Contains(got, "drill") {
		t.Errorf("a ledger for another line names drill servers: %q", got)
	}
}

// The page's note that no figure is an invoice is shown only while true.
func TestInvoiceNoteOnlyWithoutInvoices(t *testing.T) {
	mk := func(basis string) []costMonth {
		return []costMonth{{Period: "2026-11", Ordinary: &costLedger{Lines: []evidence.RecordView{
			costLine("vps", basis, "recorded", f64(1))}}}}
	}
	if anyInvoice(mk("list-price")) || !anyInvoice(mk("invoice")) {
		t.Fatal("anyInvoice is wrong")
	}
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
		"No cost":      withSource(costLine("backbar", "no cost", "recorded", f64(0)), "licence"),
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

func TestMonitoringOnOwnedHardware(t *testing.T) {
	r := costLine("monitoring", "no cost", "recorded", f64(0))
	r.Source = evidence.RecordSource{Kind: "none", Name: "hardware already owned"}
	if got := costValue(r); got != "No charge" {
		t.Errorf("costValue = %q", got)
	}
	if got := costSource(r); !strings.Contains(got, "already owns") {
		t.Errorf("costSource = %q", got)
	}
	other := costLine("vps", "no cost", "recorded", f64(0))
	if got := costSource(other); got != "Not recorded" {
		t.Errorf("no cost on another line is described: %q", got)
	}
}

func withSource(r evidence.RecordView, kind string) evidence.RecordView {
	r.Source = evidence.RecordSource{Kind: kind, Name: "a source"}
	return r
}

// A no-cost line in any but its two valid forms is not recorded, and is
// never added to a total.
func TestNoCostOnlyInItsValidForms(t *testing.T) {
	bad := []evidence.RecordView{
		withSource(costLine("vps", "no cost", "recorded", f64(0)), "none"),
		withSource(costLine("monitoring", "no cost", "recorded", f64(5)), "none"),
		withSource(costLine("monitoring", "no cost", "recorded", f64(0)), "licence"),
		withSource(costLine("backbar", "no cost", "recorded", f64(3)), "licence"),
	}
	for _, r := range bad {
		if got := costValue(r); got != "Not recorded" {
			t.Errorf("%s at %v from %s reads %q", r.Line, *r.Amount, r.Source.Kind, got)
		}
		if got := costSource(r); got != "Not recorded" {
			t.Errorf("%s source reads %q", r.Line, got)
		}
		l := &costLedger{Ledger: "ordinary", Lines: []evidence.RecordView{r}}
		totalLedger(l, "2026-11", time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
		if l.Status == "totalled" {
			t.Errorf("%s at %v was totalled: %v", r.Line, *r.Amount, *l.Total)
		}
	}
}
