package web

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The Observatory demonstration snapshot (internal/evidence/testdata/
// observatory) holds fixture records of every kind; every new page renders
// from it, and the costs page totals only the complete ledger.
func TestObservatoryPagesFromTheDemonstrationSnapshot(t *testing.T) {
	h := newServer(t, Site{}, opts{dir: filepath.Join("..", "evidence", "testdata", "observatory")})
	for _, p := range []string{"/", "/services/monitor/", "/services/website/", "/timeline/",
		"/costs/", "/load/", "/drills/", "/security/", "/outside/",
		"/records/fixture-drill-2026-12-03/", "/api/monitor/v1/costs", "/api/monitor/v1/records?topic=security"} {
		if w := get(h, p); w.Code != 200 {
			t.Errorf("%s answered %d", p, w.Code)
		}
	}
	costs := rvTextOf(rvMainOf(get(h, "/costs/").Body.String()))
	// November's ordinary ledger has a line not recorded, so it is not
	// totalled; the demonstration ledger has one recorded line in EUR.
	if !strings.Contains(costs, "Not totalled") || !strings.Contains(costs, "2.13 EUR") {
		t.Errorf("costs page: %q", costs)
	}
	sec := rvTextOf(rvMainOf(get(h, "/security/").Body.String()))
	for _, c := range categories {
		if !strings.Contains(sec, c.Title) {
			t.Errorf("the security page does not list %s", c.Title)
		}
	}
	if !strings.Contains(sec, "Passed, but out of date") || !strings.Contains(sec, "A different release") {
		t.Errorf("the stale and other-release claims are not marked: %q", sec)
	}
	drills := rvTextOf(rvMainOf(get(h, "/drills/").Body.String()))
	if !strings.Contains(drills, "failed at the restore stage") || !strings.Contains(drills, "Time to recover: Not measured") {
		t.Errorf("drills page: %q", drills)
	}
}

// The demonstration snapshot carries the collector's own timeline and
// traffic files, and a stopped main container reads "not running" with
// when it was last seen, never "refused".
func TestObservatoryFixtureTimelineTrafficAndStoppedApp(t *testing.T) {
	h := newServer(t, Site{}, opts{dir: filepath.Join("..", "evidence", "testdata", "observatory")})
	tl := rvTextOf(rvMainOf(get(h, "/timeline/").Body.String()))
	for _, want := range []string{"Backup", "Failed", "Rolled back to the previous release", "A person retried a host update that had failed."} {
		if !strings.Contains(tl, want) {
			t.Errorf("the timeline does not show %q", want)
		}
	}
	load := rvTextOf(rvMainOf(get(h, "/load/").Body.String()))
	if !strings.Contains(load, "All requests") || strings.Contains(load, "Live traffic is not measured yet") {
		t.Errorf("the load page: %q", load)
	}
	gw := rvTextOf(rvMainOf(get(h, "/services/gateway/").Body.String()))
	if !strings.Contains(gw, "main container is not running") || !strings.Contains(gw, "Last seen running") || strings.Contains(gw, "not in the expected format") {
		t.Errorf("the stopped gateway: %q", gw)
	}
}

// A stopped app whose container still records when it last started is never
// shown as running.
func TestStoppedAppWithStartTimeIsNotRunning(t *testing.T) {
	s := rvNewSnap(t)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	v := map[string]any{}
	json.Unmarshal(s.files["services.json"], &v)
	for _, a := range v["apps"].([]any) {
		m := a.(map[string]any)
		if m["name"] == "monitor" {
			m["status"] = "not running"
			m["started_at"] = "2026-12-05T02:15:00Z"
			m["last_seen"] = "2026-12-06T20:00:00Z"
		}
	}
	s.put("services.json", v)
	text := rvTextOf(rvMainOf(rvBody(t, s.server(), "/services/monitor/")))
	if strings.Contains(text, "Running since") || !strings.Contains(text, "Last seen running") {
		t.Errorf("a stopped app: %q", text)
	}
}

// An app that is not running has its State cell marked as failing with the
// edge strip, and a running app does not.
func TestStateCellOfAStoppedApp(t *testing.T) {
	h := newServer(t, Site{}, opts{dir: filepath.Join("..", "evidence", "testdata", "observatory")})
	cell := regexp.MustCompile(`<div class="(fact[^"]*)"><dt>[^<]*<svg[^>]*>.*?</svg>State</dt>`)
	for app, want := range map[string]bool{"gateway": true, "monitor": false} {
		m := cell.FindStringSubmatch(get(h, "/services/"+app+"/").Body.String())
		if m == nil {
			t.Fatalf("%s: no State cell", app)
		}
		if strings.Contains(m[1], "fact--edge") != want {
			t.Errorf("%s: State cell class %q", app, m[1])
		}
	}
}

// The fixture's availability record has the measures that the scaffold's
// availability-fetch role really writes (names, labels and units taken from
// its output), so the overview and the record page show them. The overview
// once looked for "availability_share", which no real record carries, and
// showed no figure.
func TestOverviewShowsTheAvailabilityFigureOfARealFetcherRecord(t *testing.T) {
	h := newServer(t, Site{}, opts{dir: filepath.Join("..", "evidence", "testdata", "observatory")})
	overview := rvMainOf(get(h, "/").Body.String())
	if !regexp.MustCompile(`<dt>Share of expected checks answered</dt>\s*<dd>100%</dd>`).MatchString(overview) {
		t.Errorf("the overview does not show the availability figure: %q", overview)
	}
	record := rvTextOf(rvMainOf(get(h, "/records/fixture-availability-2026-12/").Body.String()))
	for _, want := range []string{"The checks are run from one place only: GitHub's hosted runners.",
		"Checks with status 200 but without the expected text", "Gaps the checker recorded in its history"} {
		if !strings.Contains(record, want) {
			t.Errorf("the record page lacks %q: %q", want, record)
		}
	}
}

func TestOutsideReportsPublishedObservations(t *testing.T) {
	observatory := filepath.Join("..", "evidence", "testdata", "observatory")
	for _, tc := range []struct {
		name, dir, want string
		now             time.Time
		hasRecord       bool
	}{
		{"no records", fixtureDir, "Outside check results are not recorded here yet.", reviewerNow, false},
		{"current record", observatory, "Share of expected checks answered", reviewerNow, true},
		{"stale record", observatory, "This record is past its freshness limit.", fixtureGen.Add(10 * time.Minute), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newServer(t, Site{}, opts{dir: tc.dir, now: tc.now})
			outside := get(h, "/outside/")
			overview := get(h, "/")
			if outside.Code != 200 || overview.Code != 200 {
				t.Fatalf("outside and overview returned %d and %d", outside.Code, overview.Code)
			}
			body := rvTextOf(rvMainOf(outside.Body.String()))
			for _, want := range []string{"Monitor shows published availability observations.", tc.want} {
				if !strings.Contains(body, want) {
					t.Errorf("outside page is missing %q", want)
				}
			}
			for _, claim := range []string{"at a fixed interval", "cannot hide its own outages", "has not reported", "Earlier records"} {
				if strings.Contains(body, claim) {
					t.Errorf("outside page contains unsupported wording %q", claim)
				}
			}
			if strings.Contains(body, "Published records") != tc.hasRecord {
				t.Error("the records table heading should appear only when records are listed")
			}
			overviewBody := rvMainOf(overview.Body.String())
			if !strings.Contains(overviewBody, `href="/outside/">Outside check records`) {
				t.Error("overview does not link to the outside records")
			}
			if !tc.hasRecord && !strings.Contains(overviewBody, tc.want) {
				t.Error("overview does not describe missing outside results")
			}
		})
	}
}
