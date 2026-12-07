package web

// Rule 3: failures never vanish. An old rvFailed drill or a rolled-back
// deploy stays listed beside any number of newer successes.

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// rvDrillRecord is a drill attempt on the given day.
func rvDrillRecord(id, day, subject string, pass bool) map[string]any {
	r := rvEvRecord(id, rvSet("topic", "drill"), rvDel("category"), rvScopeEnv("drill", "none"),
		rvSet("subject", subject), rvSet("observed_at", day+"T03:00:00Z"),
		rvSet("freshness", map[string]any{"historical": true}),
		rvSet("measures", []any{rvMeasure("rebuild_seconds", "Time to rebuild the server", "s", 1260, "measured", "")}))
	if !pass {
		rvFailed(2, "The restored database would not start.")(r)
	}
	return r
}

func TestReviewerOldFailedDrillStaysListed(t *testing.T) {
	s := rvNewSnap(t)
	// The failure is nearly a year old; twelve newer drills passed.
	s.record(rvDrillRecord("drill-2025-12-20", "2025-12-20", "Drill F, the restore that failed", false))
	for i := 0; i < 12; i++ {
		day := time.Date(2026, time.Month(i+1), 15, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		s.record(rvDrillRecord(rvFmtID("drill-pass", i), day, fmt.Sprintf("Drill P%02d", i), true))
	}
	h := s.server()

	text := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/drills/")))
	if !strings.Contains(text, "Drill F, the restore that failed") {
		t.Fatal("the drills page no longer lists the old failed drill")
	}
	// Newest first: the newest pass comes before the oldest pass, which
	// comes before the failure.
	newest, oldest, fail := strings.Index(text, "Drill P11"), strings.Index(text, "Drill P00"), strings.Index(text, "Drill F,")
	if newest < 0 || oldest < 0 || !(newest < oldest && oldest < fail) {
		t.Errorf("the drills are not newest first: P11 at %d, P00 at %d, the failure at %d", newest, oldest, fail)
	}
	row := rvAfter(text, "Drill F, the restore that failed", 300)
	if !rvContainsFold(row, "fail", "did not") {
		t.Errorf("the old drill is not shown as failed: %q", row)
	}

	// The timeline merges drill records by date and keeps the failure too.
	if !strings.Contains(rvTextOf(rvMainOf(rvBody(t, h, "/monitor/timeline/"))), "Drill F, the restore that failed") {
		t.Error("the timeline does not list the old failed drill")
	}

	ans := rvApiJSON(t, h, "/api/monitor/v1/records?topic=drill")
	if len(rvObjects(ans["data"], rvWithID("drill-2025-12-20"))) == 0 {
		t.Error("the drills API no longer lists the old failed drill")
	}
}

// rvTimelineFile is timeline.json with one rolled-back deploy and one rvFailed
// backup long ago, then sixty newer successes of several kinds.
func rvTimelineFile() map[string]any {
	ev := func(n int, at time.Time, kind, outcome, app string, reason any) map[string]any {
		var a any
		if app != "" {
			a = app
		}
		return map[string]any{"id": fmt.Sprintf("e-%016x", n), "at": at.Format(time.RFC3339), "first_at": nil, "count": 1,
			"kind": kind, "detail": nil, "outcome": outcome, "app": a, "release": "222222222222",
			"evidence": map[string]any{"kind": "deploy record", "ref": "aaaaaaaaaaaa"}, "reason": reason}
	}
	var events []any
	kinds := []string{"backup", "backup check", "security updates", "deploy", "vulnerability scan"}
	for i := 0; i < 60; i++ {
		at := fixtureGen.Add(-time.Duration(i+1) * 6 * time.Hour)
		k := kinds[i%len(kinds)]
		app := ""
		if k == "deploy" {
			app = "website"
		}
		events = append(events, ev(100+i, at, k, "succeeded", app, nil))
	}
	events = append(events,
		ev(1, time.Date(2026, 2, 10, 3, 0, 0, 0, time.UTC), "deploy", "rolled back", "website", "The new release did not answer, so the previous release was restored."),
		ev(2, time.Date(2026, 1, 5, 3, 0, 0, 0, time.UTC), "backup", "failed", "", "The backup did not finish."),
		ev(3, time.Date(2026, 1, 4, 3, 0, 0, 0, time.UTC), "host maintenance", "held", "", "The update waited for a person to act."),
	)
	return map[string]any{"schema": "backbar.monitor.run/1", "kind": "operational timeline", "generated_at": fixtureGen.Format(time.RFC3339),
		"sources": []any{
			map[string]any{"name": "deploys", "status": "collected"},
			map[string]any{"name": "scheduled jobs", "status": "collected"},
			map[string]any{"name": "interventions", "status": "not recorded", "reason": "No interventions ledger is configured."},
			map[string]any{"name": "app versions", "status": "collected"},
		},
		"events": events}
}

func TestReviewerOldFailuresStayOnTheTimeline(t *testing.T) {
	s := rvNewSnap(t)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	s.put("timeline.json", rvTimelineFile())
	h := s.server()

	text := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/timeline/")))
	if !rvContainsFold(text, "rolled back") {
		t.Error("the timeline does not show the rolled-back deploy")
	}
	if !rvHasWord(text, "held", "on hold", "waited for a person", "waiting for a person") {
		t.Error("the timeline does not show the held update")
	}
	if !rvHasWord(text, "failed", "did not finish") {
		t.Error("the timeline does not show the failed backup")
	}
	if !strings.Contains(text, "10 February 2026") || !strings.Contains(text, "5 January 2026") || !strings.Contains(text, "4 January 2026") {
		t.Error("the timeline does not show the dates of the old failures")
	}
	// A source that was not recorded is named.
	if !rvContainsFold(text, "interventions") || !rvContainsFold(text, "not recorded") {
		t.Error("the timeline does not say the interventions source is not recorded")
	}

	// The app's own page lists its rolled-back deploy in its update history.
	if !rvContainsFold(rvTextOf(rvMainOf(rvBody(t, h, "/monitor/services/website/"))), "rolled back") {
		t.Error("the website's page does not list its rolled-back deploy")
	}

	ans := rvApiJSON(t, h, "/api/monitor/v1/timeline")
	for _, id := range []string{"e-0000000000000001", "e-0000000000000002", "e-0000000000000003"} {
		if len(rvObjects(ans["data"], rvWithID(id))) == 0 {
			t.Errorf("the timeline API dropped %s", id)
		}
	}
}
