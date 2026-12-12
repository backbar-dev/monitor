package evidence

import "time"

// Freshness states for a snapshot.
const (
	Fresh = "fresh"
	Stale = "stale"
	// None means there is no evidence to judge.
	None = "unavailable"
)

// Freshness says how old the evidence is and whether it is still current.
type Freshness struct {
	State             string `json:"state"`
	GeneratedAt       string `json:"generated_at,omitempty"`
	AgeSeconds        *int64 `json:"age_seconds"`
	StaleAfterSeconds int    `json:"stale_after_seconds"`
}

// StaleAfter is how long a snapshot stays current: three sample intervals,
// and never less than a minute.
func StaleAfter(s *Snapshot) time.Duration {
	d := 3 * time.Duration(s.Summary.SampleInterval) * time.Second
	if d < time.Minute {
		d = time.Minute
	}
	return d
}

// SnapshotFreshness judges the snapshot as a whole, from the time the
// collector wrote it.
func SnapshotFreshness(s *Snapshot, now time.Time) Freshness {
	if s == nil || now.Before(s.GeneratedAt) {
		return Freshness{State: None}
	}
	after := StaleAfter(s)
	age := int64(now.Sub(s.GeneratedAt).Seconds())
	f := Freshness{State: Fresh, GeneratedAt: s.GeneratedAt.UTC().Format(time.RFC3339), AgeSeconds: &age, StaleAfterSeconds: int(after.Seconds())}
	if now.Sub(s.GeneratedAt) > after {
		f.State = Stale
	}
	return f
}

// Suite states, judged when a page is served.
const (
	SuiteCurrent    = "current"
	SuiteStale      = "stale"
	SuiteNotChecked = "not yet checked"
)

// SuiteView is a suite with its freshness judged now.
type SuiteView struct {
	SuiteEntry
	State      string `json:"state"`
	AgeSeconds *int64 `json:"age_seconds"`
	// AttemptRefused is true when the collector's last attempt refused the
	// suite's newest results, whatever the last success was.
	AttemptRefused bool `json:"attempt_refused"`
	// Mismatch is true when the last successful run is not bound to what is
	// deployed now.
	Mismatch bool `json:"deployed_mismatch"`
}

// Suites judges every suite in the index.
func Suites(s *Snapshot, now time.Time) []SuiteView {
	if s == nil {
		return nil
	}
	out := make([]SuiteView, 0, len(s.Index.Suites))
	for _, e := range s.Index.Suites {
		v := SuiteView{SuiteEntry: e, State: SuiteNotChecked}
		if e.Runs == nil {
			v.Runs = []RunRef{}
		}
		if e.LastAttempt != nil && e.LastAttempt.Outcome == "input refused" {
			v.AttemptRefused = true
		}
		if e.LastSuccess != nil && e.LastSuccess.Completed != nil {
			if t, err := time.Parse(time.RFC3339, *e.LastSuccess.Completed); err == nil {
				age := int64(now.Sub(t).Seconds())
				v.AgeSeconds = &age
				v.State = SuiteCurrent
				if e.ExpectedEvery > 0 && now.Sub(t) > time.Duration(e.ExpectedEvery)*time.Second {
					v.State = SuiteStale
				}
			}
			if r, _, ok := s.Run(e.Suite, e.LastSuccess.RunID); ok && r.DeployedMatch != nil && !*r.DeployedMatch {
				v.Mismatch = true
			}
		}
		out = append(out, v)
	}
	return out
}
