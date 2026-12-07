package web

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

// recordFuncs are the template helpers for evidence records. Like the
// metric helpers, none of them invents a figure.
func recordFuncs() map[string]any {
	return map[string]any{
		"stateLabel":   stateLabel,
		"stateBadge":   stateBadge,
		"measure":      measureText,
		"link":         safeLink,
		"envLabel":     envLabel,
		"trafficLabel": trafficLabel,
		"yesNo":        yesNo,
		"countText": func(n *int) string {
			if n == nil {
				return "Not recorded"
			}
			return strconv.Itoa(*n)
		},
		"dataClass": func(c string) string {
			switch c {
			case "none":
				return "No personal information"
			case "personal":
				return "Personal information"
			case "health":
				return "Health information"
			}
			return "Not recorded"
		},
		"categoryTitle": categoryTitle,
		"list":          func(v ...string) []string { return v },
		"join":          strings.Join,
		"monthText": func(p string) string {
			t, err := time.Parse("2006-01", p)
			if err != nil {
				return p
			}
			return t.Format("January 2006")
		},
		"costSource":       costSource,
		"anyInvoice":       anyInvoice,
		"costValue":        costValue,
		"eventTitle":       eventTitle,
		"outcomeText":      outcomeText,
		"outcomeBadge":     outcomeBadge,
		"interventionText": interventionText,
		"sourceName":       sourceName,
		"money": func(v *float64) string {
			if v == nil {
				return "Not recorded"
			}
			return strconv.FormatFloat(*v, 'f', 2, 64)
		},
		"measureOf": func(ms []evidence.Measure, name string) *evidence.Measure {
			for i := range ms {
				if ms[i].Name == name {
					return &ms[i]
				}
			}
			return nil
		},
		"derefCounts": func(c *evidence.Counts) evidence.Counts {
			if c == nil {
				return evidence.Counts{}
			}
			return *c
		},
	}
}

// stateLabel names a record's judged state.
func stateLabel(s string) string {
	switch s {
	case evidence.StatePass:
		return "Passed"
	case evidence.StateFail:
		return "Failed"
	case evidence.StateStale:
		return "Passed, but out of date"
	case evidence.StateUnknown:
		return "Result unknown"
	case evidence.StateNotChecked:
		return "Not yet checked"
	case evidence.StateRefusedAsIntended:
		return "Refused as intended"
	case evidence.StateNotRefused:
		return "Not refused"
	}
	return "Not recorded"
}

// stateBadge is the badge class: success only for a good record, which is
// a current pass or a defect refused as intended, never a stale or
// different-release pass.
func stateBadge(v evidence.RecordView) string {
	switch {
	case v.Good:
		return "badge--success"
	case v.State == evidence.StateFail || v.State == evidence.StateNotRefused:
		return "badge--danger"
	case v.State == evidence.StateStale || v.OtherRelease || v.ReleaseUnconfirmed:
		return "badge--warning"
	}
	return ""
}

// measureText shows a measure's value with its unit, or that it was not
// measured.
func measureText(m evidence.Measure) string {
	if !m.OK() {
		return "Not measured"
	}
	v := strconv.FormatFloat(round(*m.Value, 3), 'f', -1, 64)
	switch m.Unit {
	case "":
		return v
	case "share":
		return shareText(*m.Value)
	case "%":
		return v + "%"
	}
	return v + " " + m.Unit
}

// safeLink returns an evidence link's address only when it is an https URL
// with a host; anything else is shown as text, never as a link.
func safeLink(l evidence.Link) string {
	if !strings.HasPrefix(l.URL, "https://") {
		return ""
	}
	u, err := url.Parse(l.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return ""
	}
	return u.String()
}

func envLabel(e string) string {
	switch e {
	case "production":
		return "The live server"
	case "demo":
		return "The demonstration"
	case "drill":
		return "A disposable drill server"
	case "ci":
		return "Continuous integration"
	case "local":
		return "A local development machine"
	}
	return "Not recorded"
}

func trafficLabel(t string) string {
	switch t {
	case "organic":
		return "Real use"
	case "synthetic":
		return "Synthetic, made by the test"
	case "none":
		return "No traffic"
	}
	return "Not recorded"
}

func yesNo(b *bool) string {
	switch {
	case b == nil:
		return "Not recorded"
	case *b:
		return "Yes"
	}
	return "No"
}

// The owner's eight categories of security evidence, in order.
var categories = []struct{ ID, Title, Scope string }{
	{"host-hardening", "Host hardening", "The CIS baseline and its documented exceptions."},
	{"container-isolation", "Container isolation", "Containment test results."},
	{"authentication", "Authentication", "The sign-in service's stateful and exhaustive policy tests."},
	{"app-authorisation", "Application authorisation", "Record ownership and role regression tests."},
	{"supply-chain", "Supply chain", "Image digests, signatures and dependency scans."},
	{"cryptographic-readiness", "Cryptographic readiness", "The algorithm inventory and active negotiation checks."},
	{"secrets", "Secrets management", "Encryption, scanning and rotation tests."},
	{"recovery", "Recovery", "Backup verification and destructive rebuilds."},
}

func categoryTitle(id string) string {
	for _, c := range categories {
		if c.ID == id {
			return c.Title
		}
	}
	return fmt.Sprintf("Not recorded (%s)", id)
}

// readOn formats a record's read time as a date, such as "8 December 2026".
func readOn(at *string) string {
	if at == nil {
		return "an unrecorded date"
	}
	t, err := time.Parse(time.RFC3339, *at)
	if err != nil {
		return "an unrecorded date"
	}
	return t.UTC().Format("2 January 2006")
}

// costValue gives a recorded line's amount, or the words for a line that is
// free. A missing amount is never shown as zero.
func costValue(r evidence.RecordView) string {
	if r.Status != "recorded" || r.Amount == nil {
		return "Not recorded"
	}
	if r.Basis == "no cost" {
		switch noCostKind(r) {
		case "monitoring":
			return "No charge"
		case "backbar":
			return "No cost"
		}
		return "Not recorded"
	}
	if *r.Amount == 0 && r.Line == "ci" && r.Basis == "list-price" {
		return "No charge"
	}
	cur := ""
	if r.Currency != nil {
		cur = " " + *r.Currency
	}
	return strconv.FormatFloat(*r.Amount, 'f', 2, 64) + cur
}

// costSource says where a recorded line's figure came from. The wording was
// approved by the owner on 2026-12-08 (STRINGS.md). Only the basis "invoice" says
// that a figure is an invoice.
func costSource(r evidence.RecordView) string {
	if r.Status != "recorded" {
		return r.Reason
	}
	on := readOn(r.ObservedAt)
	switch r.Basis {
	case "invoice":
		return "The month's invoice."
	case "usage":
		return "Metered billing for the month, read on " + on + "."
	case "amortised":
		return "A yearly charge, divided by twelve, read on " + on + "."
	case "no cost":
		switch noCostKind(r) {
		case "monitoring":
			return "The availability checker runs on hardware that Backbar's maintainer already owns, so it adds no cost."
		case "backbar":
			return "Backbar is free, open-source software."
		}
		return "Not recorded"
	case "billing":
		// A provider-specific sentence only when the record's own source
		// says so; otherwise the general one.
		switch {
		case r.Line == "drill-infrastructure" && r.Source.Kind == "ledger":
			return "This figure comes from the drill servers' spend ledger, read on " + on + "."
		case (r.Line == "backup-storage" || r.Line == "email") && r.Source.Kind == "provider-billing" &&
			strings.HasPrefix(r.Source.Name, "AWS"):
			return "This figure comes from the AWS bill, read on " + on + ", and covers only the demonstration's own bucket and tagged resources."
		case r.Source.Kind == "ledger":
			return "This figure comes from a spend ledger, read on " + on + ", and is not an invoice."
		}
		return "This figure comes from the provider's billing data, read on " + on + ", and is not an invoice."
	case "list-price":
		switch {
		case r.Line == "ci" && r.Amount != nil && *r.Amount == 0 && strings.HasPrefix(r.Source.Name, "GitHub"):
			return "GitHub does not charge for Actions on public repositories, according to its published pricing, read on " + on + "."
		case r.Line == "domain":
			return "This figure is one twelfth of the registrar's published yearly price, read on " + on + ", and is not an invoice."
		}
		return "This figure is the provider's published list price, read on " + on + ", and is not an invoice."
	}
	return "Not recorded"
}

// anyInvoice is true when any recorded line on the page is an invoice, so
// the note that the figures are not invoices is shown only while it is true.
func anyInvoice(ms []costMonth) bool {
	for _, m := range ms {
		for _, l := range []*costLedger{m.Ordinary, m.Demo} {
			if l == nil {
				continue
			}
			for _, x := range l.Lines {
				if x.Status == "recorded" && x.Basis == "invoice" {
					return true
				}
			}
		}
	}
	return false
}

// noCostKind names the one valid form of a no-cost line, or "" for any
// other: Backbar under its licence, or monitoring on hardware already owned
// (source none), each at exactly zero.
func noCostKind(r evidence.RecordView) string {
	if r.Status != "recorded" || r.Basis != "no cost" || r.Amount == nil || *r.Amount != 0 {
		return ""
	}
	switch {
	case r.Line == "backbar" && r.Source.Kind == "licence":
		return "backbar"
	case r.Line == "monitoring" && r.Source.Kind == "none":
		return "monitoring"
	}
	return ""
}
