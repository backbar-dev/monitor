package web

// Rule 2: stale is never green, and rule 8: a deliberate defect that was
// not rvRefused is a failure. Each case gets its own snapshot holding only the
// record under test, so any success style on the page can only be the
// record's.

import (
	"strings"
	"testing"
	"time"
)

// The positive control: a current pass for the deployed release is shown
// with the success style. Without it, the negative tests below would pass
// on a page that never shows success at all.
func TestReviewerCurrentMatchingPassIsGreen(t *testing.T) {
	s := rvNewSnap(t).record(rvEvRecord("cis-host-current"))
	rvServicesWithRelease(t, s, rvMonitorPublished)
	h := s.server()
	page := rvMainOf(rvBody(t, h, "/monitor/records/cis-host-current/"))
	if !rvSuccessStyled(page) {
		t.Error("a current pass for the deployed release is not shown with the success style")
	}
	if rvContainsFold(rvTextOf(page), "different release") {
		t.Error("a pass for the deployed release is shown as a different release")
	}
}

func TestReviewerStaleIsNeverGreen(t *testing.T) {
	cases := []struct {
		name    string
		rec     map[string]any
		version map[string]any
		now     time.Time
		// want is reader text, any one of which must be on the record page.
		want []string
	}{
		{
			name: "a pass past its freshness limit",
			rec: rvEvRecord("cis-host-stale", rvSet("observed_at", "2026-11-01T09:00:00Z"),
				rvSet("freshness", map[string]any{"limit_seconds": 86400})),
			version: rvMonitorPublished, now: reviewerNow,
			want: []string{"out of date", "stale"},
		},
		{
			name: "a historical pass",
			rec: rvEvRecord("cis-host-historical", rvSet("observed_at", "2026-03-01T10:00:00Z"),
				rvSet("freshness", map[string]any{"historical": true})),
			version: rvMonitorPublished, now: reviewerNow,
			want: []string{"1 March 2026"},
		},
		{
			name:    "a pass for a release other than the deployed one",
			rec:     rvEvRecord("cis-host-otherrelease", rvSet("release", map[string]any{"component": "monitor", "version": "0.1.0", "commit": "fedcba9876543210fedcba9876543210fedcba98", "image_digest": "sha256:" + strings.Repeat("9", 64)})),
			version: rvMonitorPublished, now: reviewerNow,
			want: []string{"different release"},
		},
		{
			// The deployed release is withheld, so the pass cannot be bound
			// to what runs now (the reviewer's reading of rule 2).
			name:    "a pass whose release cannot be compared with the deployed one",
			rec:     rvEvRecord("cis-host-unbound"),
			version: map[string]any{"status": "withheld", "revision": nil, "image": nil, "reason": "Release identifiers are not published."},
			now:     reviewerNow,
			want:    []string{"cannot be confirmed", "cannot be compared", "could not be compared", "release is not published", "release is withheld"},
		},
		{
			name: "a deliberate defect that was not refused",
			rec: rvEvRecord("rejected-build-notrefused", rvSet("topic", "rejected-build"), rvDel("category"), rvScopeEnv("ci", "none"),
				rvSet("expected", "fail"), rvSet("subject", "Build with a planted secret")),
			version: rvMonitorPublished, now: reviewerNow,
			want: []string{"not refused"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := rvNewSnap(t).record(c.rec)
			rvServicesWithRelease(t, s, c.version)
			h := s.server(c.now)
			id := c.rec["id"].(string)
			page := rvMainOf(rvBody(t, h, "/monitor/records/"+id+"/"))
			text := rvTextOf(page)
			if !rvContainsFold(text, c.want...) {
				t.Errorf("the record page says none of %q", c.want)
			}
			if rvSuccessStyled(page) {
				t.Error("the record page shows the success style")
			}
			if strings.Contains(page, ">Current<") && c.rec["freshness"].(map[string]any)["historical"] == true {
				t.Error("a historical record is called current")
			}
			// The list pages show it the same way.
			topic := c.rec["topic"].(string)
			list := map[string]string{"security": "/monitor/security/", "rejected-build": "/monitor/timeline/"}[topic]
			if list != "" {
				lp := rvMainOf(rvBody(t, h, list))
				if !strings.Contains(rvTextOf(lp), c.rec["subject"].(string)) {
					t.Errorf("%s does not list the record", list)
				}
				if rvSuccessStyled(lp) {
					t.Errorf("%s shows the success style", list)
				}
			}
		})
	}
}

// The stale pass shows its age, not only a word.
func TestReviewerStaleShowsAge(t *testing.T) {
	s := rvNewSnap(t).record(rvEvRecord("cis-host-stale", rvSet("observed_at", "2026-11-01T09:00:00Z")))
	rvServicesWithRelease(t, s, rvMonitorPublished)
	text := rvTextOf(rvMainOf(rvBody(t, s.server(), "/monitor/records/cis-host-stale/")))
	if !rvContainsFold(text, "35 days", "1 November 2026") {
		t.Error("the stale record does not show its age or date")
	}
}

// The expected refusal reads "rvRefused as intended" and is not a failure.
func TestReviewerDeliberateDefectRefused(t *testing.T) {
	rec := rvEvRecord("rejected-build-refused", rvSet("topic", "rejected-build"), rvDel("category"), rvScopeEnv("ci", "none"),
		rvSet("expected", "fail"), rvFailed(1, "The build was refused because it carried a planted secret."),
		rvSet("subject", "Build with a planted key"))
	s := rvNewSnap(t).record(rec)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	text := rvTextOf(rvMainOf(rvBody(t, s.server(), "/monitor/records/rejected-build-refused/")))
	if !rvContainsFold(text, "refused as intended") {
		t.Error("an expected refusal does not read as refused as intended")
	}
	if rvContainsFold(text, "not refused") {
		t.Error("an expected refusal reads as not refused")
	}
}

// A stale snapshot marks every live figure as stale, on the new pages too.
func TestReviewerStaleSnapshotMarksLiveFigures(t *testing.T) {
	s := rvNewSnap(t)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	s.put("traffic.json", rvTrafficFile(t, rvTrafficOpts{}))
	h := s.server(fixtureGen.Add(10 * time.Minute))
	for _, path := range []string{"/monitor/load/", "/monitor/services/monitor/", "/monitor/services/website/", "/monitor/outside/"} {
		page := rvBody(t, h, path)
		if !strings.Contains(page, "These figures are out of date") {
			t.Errorf("%s does not say a ten-minute-old snapshot is out of date", path)
		}
		if strings.Contains(page, `freshness--fresh`) {
			t.Errorf("%s shows the fresh line for a stale snapshot", path)
		}
	}
	for _, path := range []string{"/api/monitor/v1/traffic", "/api/monitor/v1/services/monitor"} {
		ans := rvApiJSON(t, h, path)
		if st := ans["snapshot"].(map[string]any)["freshness"].(map[string]any)["state"]; st != "stale" {
			t.Errorf("%s: freshness %v", path, st)
		}
	}
}
