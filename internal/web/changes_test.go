package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func TestServiceReadings(t *testing.T) {
	dir, advance := changeFixture(t)
	now := fixtureGen.Add(-10 * time.Second)
	h := newServer(t, Site{}, opts{dir: dir, clock: func() time.Time { return now }})
	section := func() string {
		t.Helper()
		w := get(h, "/")
		_, s, ok := strings.Cut(w.Body.String(), `id="changes"`)
		if !ok || w.Code != 200 {
			t.Fatal("comparison unavailable")
		}
		s, _, _ = strings.Cut(s, "</section>")
		return s
	}
	if !strings.Contains(section(), "No comparable earlier") {
		t.Fatal("first reading was compared")
	}
	advance()
	now = fixtureGen.Add(20 * time.Second)
	body := section()
	for _, want := range []string{"21:45:13 UTC", "21:45:43 UTC", "1 of 1 to 0 of 1", "4 to 5", "Sign-in gateway", `href="#apps" data-service="service-`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Count(body, "href=") != 1 || strings.Contains(body, "Other containers") {
		t.Fatal(body)
	}
	now = fixtureGen.Add(91 * time.Second)
	if s := section(); !strings.Contains(s, "stale") || strings.Contains(s, "href=") {
		t.Fatal(s)
	}
}

func TestServiceComparisonScope(t *testing.T) {
	dir, advance := changeFixture(t)
	advance()
	src := evidence.Source{Dir: dir}
	snap, _, err := src.Current()
	if err != nil || snap.PriorServices == nil {
		t.Fatal("no verified pair")
	}
	page := pageData{state: state{Snap: snap, Now: fixtureGen, Freshness: evidence.SnapshotFreshness(snap, fixtureGen)}}
	prior := snap.PriorServices
	var gateway *evidence.App
	for i := range prior.Apps {
		if prior.Apps[i].Name == "gateway" {
			gateway = &prior.Apps[i]
		}
	}
	if gateway == nil {
		t.Fatal("gateway missing")
	}
	old := *gateway
	gateway.Restarts.Status = "unavailable"
	if c := changes(page); !c.Partial || len(c.Rows) != 1 || strings.Contains(c.Rows[0].Reading, "restart") {
		t.Fatal(c)
	}
	*gateway = old
	gateway.Title = "Old private label"
	if c := changes(page); !c.Partial || len(c.Rows) != 0 {
		t.Fatal(c)
	}
	*gateway = old
	prior.Apps = append(prior.Apps, old)
	if c := changes(page); !c.Partial || len(c.Rows) != 0 {
		t.Fatal(c)
	}
	same := snap.Services
	same.Other.ContainersRunning += 7
	same.Apps = append([]evidence.App{}, same.Apps...)
	same.Apps[0].StartedAt = nil
	snap.PriorServices = &same
	if c := changes(page); len(c.Rows) != 0 || c.Reason != "" {
		t.Fatal(c)
	}
	page.Problem = "new snapshot refused"
	if c := changes(page); c.Reason == "" {
		t.Fatal(c)
	}
}

func TestUnverifiedNeighbour(t *testing.T) {
	for _, mode := range []string{"corrupt", "intervening", "symlink", "over-limit"} {
		t.Run(mode, func(t *testing.T) {
			dir, advance := changeFixture(t)
			before, err := os.Readlink(filepath.Join(dir, "current"))
			if err != nil {
				t.Fatal(err)
			}
			advance()
			near := filepath.Join(dir, "snapshots", "2026-12-06T21-45-32Z")
			switch mode {
			case "corrupt":
				err = os.WriteFile(filepath.Join(dir, before, "services.json"), []byte("{}"), 0600)
			case "intervening":
				err = os.Mkdir(near, 0700)
			case "symlink":
				err = os.Symlink(filepath.Join(dir, before), near)
			case "over-limit":
				for i := 0; i < 65; i++ {
					if err = os.Mkdir(filepath.Join(dir, "snapshots", time.Unix(int64(i), 0).UTC().Format("150405")), 0700); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			src := evidence.Source{Dir: dir}
			s, msg, err := src.Current()
			if err != nil || msg != "" || s.PriorServices != nil || s.ID != reviewerSnapID {
				t.Fatal("bad neighbour affected current or supplied comparison")
			}
		})
	}
}

func TestOtherTrend(t *testing.T) {
	dir, advance := changeFixture(t)
	advance()
	src := evidence.Source{Dir: dir}
	snap, _, err := src.Current()
	if err != nil || snap.PriorServices == nil {
		t.Fatal(err)
	}
	page := pageData{state: state{Snap: snap, Now: fixtureGen, Freshness: evidence.SnapshotFreshness(snap, fixtureGen)}}
	snap.PriorServices.Other.ContainersRunning += 2
	if got := otherTrend(page); got != "-2 running" {
		t.Fatalf("unexpected comparison %q", got)
	}
	page.Freshness.State = evidence.Stale
	if otherTrend(page) != "" {
		t.Fatal("stale reading compared")
	}
}
