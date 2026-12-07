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
		"basisText": func(b string) string {
			switch b {
			case "invoice":
				return "The month's invoice"
			case "usage":
				return "Metered billing for the month"
			case "amortised":
				return "A yearly charge, divided by twelve"
			case "no cost":
				return "Free, open-source software"
			}
			return "Not recorded"
		},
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
