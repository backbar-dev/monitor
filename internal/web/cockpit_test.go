package web

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func TestDashboardHome(t *testing.T) {
	h := newServer(t, Site{})
	page := get(h, "/")
	for _, path := range []string{"/cockpit/", "/cockpit/data"} {
		if old := get(h, path); old.Code != 404 || old.Header().Get("Location") != "" {
			t.Errorf("retired path %s returned %d", path, old.Code)
		}
	}
	if strings.Contains(page.Body.String(), `href="/cockpit/`) || strings.Contains(page.Body.String(), "Standard Monitor") || !strings.Contains(page.Body.String(), "cockpit.js") {
		t.Fatal("expected the live dashboard directly at the root")
	}
	for _, path := range []string{"/services/", "/timeline/", "/assurance/"} {
		if !strings.Contains(page.Body.String(), `href="`+path+`"`) || get(h, path).Code != 200 {
			t.Errorf("missing dashboard fallback for %s", path)
		}
	}
	if page.Code != 200 || !strings.Contains(page.Body.String(), "backbar-logo-on-band") || !strings.Contains(page.Body.String(), "engineering") {
		t.Fatalf("missing Label assets: %d", page.Code)
	}
	var answer struct {
		Data *struct {
			Summary       evidence.Summary
			Configuration *evidence.Run
			Assurance     apiAssuranceData
		}
	}
	if err := json.Unmarshal(get(h, "/api/monitor/v1/dashboard").Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Data == nil || answer.Data.Configuration == nil || answer.Data.Configuration.Suite != "conformance" || answer.Data.Summary.GeneratedAt != answer.Data.Assurance.GeneratedAt {
		t.Fatal("expected a matched host sample and configuration report")
	}
	missing := get(newServer(t, Site{}, opts{dir: t.TempDir()}), "/api/monitor/v1/dashboard")
	if err := json.Unmarshal(missing.Body.Bytes(), &answer); err != nil || answer.Data != nil {
		t.Fatal("unavailable snapshot must have null data")
	}
}

func TestAccessDayKeepsMeasuredZeroAndOmitsUnknowns(t *testing.T) {
	end := "2026-12-14T00:00:00Z"
	zero, bans, invalid := 0.0, 31.0, -1.0
	r := &evidence.Record{Schema: evidence.RecordSchema, Source: evidence.RecordSource{Kind: "host"}, Outcome: "pass", ObservedAt: &end,
		Measures: []evidence.Measure{
			{Name: "ssh_bans", Value: &bans, Status: "measured", Unit: "events"},
			{Name: "firewall_blocks", Value: &zero, Status: "measured", Unit: "events"},
			{Name: "app_denials", Status: "not measured", Unit: "events"},
			{Name: "ssh_failures", Value: &invalid, Status: "measured", Unit: "events"},
			{Name: "other", Value: &zero, Status: "measured", Unit: "events"},
		}}
	sn := &evidence.Snapshot{GeneratedAt: time.Date(2026, 12, 14, 1, 0, 0, 0, time.UTC), Recs: map[string]*evidence.Record{"access-daily": r}}
	day := accessDay(sn)
	counts := day["counts"].(map[string]int64)
	if v, ok := counts["firewall_blocks"]; !ok || v != 0 || counts["ssh_bans"] != 31 || len(counts) != 2 || day["day"] != "2026-12-13" {
		t.Fatalf("unexpected report %v", day)
	}
	sn.GeneratedAt = sn.GeneratedAt.Add(-2 * time.Hour)
	if accessDay(sn) != nil {
		t.Fatal("future report was shown")
	}
}
