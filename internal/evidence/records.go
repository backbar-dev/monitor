package evidence

import (
	"encoding/json"
	"regexp"
	"sort"
	"time"
)

// The record formats the collector copies from the operator's records
// folder, defined in the examples repository's evidence/ folder.
const (
	RecordSchema = "backbar.evidence/1"
	CostSchema   = "backbar.cost/1"
	KindRecords  = "evidence records"
)

// RecordIDRe bounds a record's ID, in paths and in files.
var RecordIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,119}$`)

// RecordSource names a record's origin.
type RecordSource struct {
	Kind    string  `json:"kind"`
	Name    string  `json:"name"`
	Version *string `json:"version,omitempty"`
}

// RecordScope is what a record covers.
type RecordScope struct {
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Environment string `json:"environment"`
	Traffic     string `json:"traffic,omitempty"`
}

// RecordRelease is what a record was observed against; a null is unknown.
type RecordRelease struct {
	Component   string  `json:"component"`
	Version     *string `json:"version"`
	Commit      *string `json:"commit"`
	ImageDigest *string `json:"image_digest,omitempty"`
}

// RecordFreshness is a limit, or historical.
type RecordFreshness struct {
	LimitSeconds *int  `json:"limit_seconds,omitempty"`
	Historical   *bool `json:"historical,omitempty"`
}

// Link is one piece of evidence: a URL or a reason it is withheld.
type Link struct {
	Label    string `json:"label"`
	URL      string `json:"url,omitempty"`
	Withheld string `json:"withheld,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
}

// Measure is one named figure, or a stated gap.
type Measure struct {
	Name   string   `json:"name"`
	Label  string   `json:"label"`
	Unit   string   `json:"unit"`
	Value  *float64 `json:"value"`
	Status string   `json:"status"`
	Reason string   `json:"reason,omitempty"`
}

// OK reports whether the measure holds a measured value.
func (m Measure) OK() bool { return m.Status == Measured && m.Value != nil }

// Correction is one change to a recorded value.
type Correction struct {
	At      string          `json:"at"`
	Field   string          `json:"field"`
	Was     json.RawMessage `json:"was"`
	Now     json.RawMessage `json:"now"`
	Because string          `json:"because"`
}

// Record is a backbar.evidence/1 or a backbar.cost/1 record. The fields of
// the other format are empty.
type Record struct {
	Schema      string          `json:"schema"`
	ID          string          `json:"id"`
	Subject     string          `json:"subject"`
	Source      RecordSource    `json:"source"`
	ObservedAt  *string         `json:"observed_at"`
	Scope       *RecordScope    `json:"scope,omitempty"`
	Release     *RecordRelease  `json:"release,omitempty"`
	Outcome     string          `json:"outcome,omitempty"`
	Reason      string          `json:"reason,omitempty"`
	Expected    string          `json:"expected,omitempty"`
	Method      string          `json:"method"`
	Counts      *Counts         `json:"counts,omitempty"`
	Freshness   RecordFreshness `json:"freshness"`
	Evidence    []Link          `json:"evidence"`
	Excerpt     string          `json:"excerpt,omitempty"`
	Supersedes  string          `json:"supersedes,omitempty"`
	Corrections []Correction    `json:"corrections,omitempty"`
	Topic       string          `json:"topic,omitempty"`
	Category    string          `json:"category,omitempty"`
	Measures    []Measure       `json:"measures,omitempty"`
	Period      string          `json:"period,omitempty"`
	Line        string          `json:"line,omitempty"`
	Ledger      string          `json:"ledger,omitempty"`
	Status      string          `json:"status,omitempty"`
	Amount      *float64        `json:"amount"`
	Currency    *string         `json:"currency"`
	Basis       string          `json:"basis,omitempty"`
}

// RecordRef is a record as the index lists it.
type RecordRef struct {
	ID         string  `json:"id"`
	Schema     string  `json:"schema"`
	Topic      string  `json:"topic,omitempty"`
	Category   string  `json:"category,omitempty"`
	Path       string  `json:"path"`
	ObservedAt *string `json:"observed_at"`
	Outcome    string  `json:"outcome"`
}

// Records is records/index.json.
type Records struct {
	Schema      string      `json:"schema"`
	Kind        string      `json:"kind"`
	GeneratedAt string      `json:"generated_at"`
	Status      string      `json:"status"`
	Reason      string      `json:"reason,omitempty"`
	Records     []RecordRef `json:"records"`
	Refused     int         `json:"refused"`
}

// Record states, as the examples repository's validate.py display() gives
// them. Only a current pass and a defect refused as intended are good.
const (
	StatePass              = "pass"
	StateFail              = "fail"
	StateStale             = "stale"
	StateUnknown           = "unknown"
	StateNotChecked        = "not checked"
	StateRefusedAsIntended = "refused as intended"
	StateNotRefused        = "not refused"
)

// RecordView is a record with its state judged now.
type RecordView struct {
	*Record
	State      string `json:"state"`
	Good       bool   `json:"good"`
	Stale      bool   `json:"stale"`
	Historical bool   `json:"historical"`
	AgeSeconds *int64 `json:"age_seconds"`
	// Superseded is true when a newer record in the snapshot supersedes it.
	Superseded bool `json:"superseded"`
	// OtherRelease is true when the record names a commit and the app it
	// was made against now runs a different one. ReleaseUnconfirmed is true
	// when that app's running release is not published, so the two cannot
	// be compared. Neither is ever shown as a current pass.
	OtherRelease       bool `json:"other_release"`
	ReleaseUnconfirmed bool `json:"release_unconfirmed"`
}

// Judge decides how a record is shown, now. It never makes a record look
// better than it is: a pass past its limit is stale, a failure stays a
// failure however old, and a missing result is never a pass.
func Judge(r *Record, now time.Time) RecordView {
	v := RecordView{Record: r}
	if r.Schema == CostSchema {
		v.State = r.Status
		return v
	}
	v.Historical = r.Freshness.Historical != nil && *r.Freshness.Historical
	// A record is current only with a positive freshness limit, a time no
	// more than five minutes ahead, and an age within the limit. Anything
	// else is treated as out of date, never as a current pass.
	if r.ObservedAt != nil {
		if t, err := time.Parse(time.RFC3339, *r.ObservedAt); err == nil {
			age := int64(now.Sub(t).Seconds())
			v.AgeSeconds = &age
			if t.After(now.Add(5 * time.Minute)) {
				v.Stale = true
			}
			if !v.Historical && (r.Freshness.LimitSeconds == nil || *r.Freshness.LimitSeconds <= 0 || age > int64(*r.Freshness.LimitSeconds)) {
				v.Stale = true
			}
		} else {
			v.Stale = true
		}
	} else if !v.Historical {
		v.Stale = true
	}
	switch {
	case r.Expected != "" && (r.Outcome == "pass" || r.Outcome == "fail"):
		if r.Outcome == r.Expected {
			v.State, v.Good = StateRefusedAsIntended, !v.Stale
		} else {
			v.State = StateNotRefused
		}
	case r.Outcome == "pass" && v.Stale:
		v.State = StateStale
	case r.Outcome == "pass":
		// A historical pass describes its moment, never the present.
		v.State, v.Good = StatePass, !v.Historical
	case r.Outcome == "fail":
		v.State = StateFail
	case r.Outcome == "unknown":
		v.State = StateUnknown
	default:
		v.State = StateNotChecked
	}
	return v
}

// RecordsFor judges every record in the snapshot that matches keep, newest
// first, and marks the ones another record supersedes. A nil keep keeps
// every record.
func RecordsFor(s *Snapshot, now time.Time, keep func(*Record) bool) []RecordView {
	if s == nil {
		return nil
	}
	superseded := map[string]bool{}
	for _, r := range s.Recs {
		if r.Supersedes != "" {
			superseded[r.Supersedes] = true
		}
	}
	// The release each app runs now; "" when it is not published.
	revisions := map[string]string{}
	for _, a := range s.Services.Apps {
		revisions[a.Name] = ""
		if a.Version.Status == "published" && a.Version.Revision != nil {
			revisions[a.Name] = *a.Version.Revision
		}
	}
	out := []RecordView{}
	for _, r := range s.Recs {
		if keep != nil && !keep(r) {
			continue
		}
		v := Judge(r, now)
		v.Superseded = superseded[r.ID]
		// A record made against an app's release is bound to it: a pass
		// for another release, or for a release that cannot be compared,
		// is never shown as current.
		if r.Release != nil && r.Schema == RecordSchema {
			if rev, ok := revisions[r.Release.Component]; ok {
				switch {
				case rev == "" || r.Release.Commit == nil:
					v.ReleaseUnconfirmed = true
				case !sameCommit(rev, *r.Release.Commit):
					v.OtherRelease = true
				}
				if v.OtherRelease || v.ReleaseUnconfirmed {
					v.Good = false
				}
			}
		}
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return timeOf(out[i].ObservedAt).After(timeOf(out[j].ObservedAt))
	})
	return out
}

// sameCommit compares two abbreviations of a commit by their common prefix.
func sameCommit(a, b string) bool {
	n := min(len(a), len(b))
	return n >= 7 && a[:n] == b[:n]
}

func timeOf(s *string) time.Time {
	if s == nil {
		return time.Time{}
	}
	t, _ := time.Parse(time.RFC3339, *s)
	return t
}
