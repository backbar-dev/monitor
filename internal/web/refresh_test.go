package web

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func TestOverviewPollUsesCollectorInterval(t *testing.T) {
	for _, tc := range []struct{ interval, want int }{{10, 10}, {45, 45}, {3600, 3600}, {0, 30}, {3601, 30}} {
		snap := rvNewSnap(t)
		var summary evidence.Summary
		if err := json.Unmarshal(snap.files["summary.json"], &summary); err != nil {
			t.Fatal(err)
		}
		summary.SampleInterval = tc.interval
		h := newServer(t, Site{}, opts{dir: snap.put("summary.json", summary).write()})
		page := do(h, "GET", "/", map[string]string{"HX-Request": "true"})
		body := page.Body.String()
		if page.Code != 200 || strings.Count(body, `data-poll hx-get="/"`) != 1 || !strings.Contains(body, fmt.Sprintf(`hx-trigger="every %ds, visible-again"`, tc.want)) ||
			strings.Count(body, "data-snapshot-part=") != 2 || !strings.Contains(body, `id="changes"`) {
			t.Fatalf("unexpected response for %d seconds", tc.interval)
		}
		if !strings.Contains(get(h, "/services/").Body.String(), fmt.Sprintf(`hx-get="/services/" hx-swap="none" hx-sync="this:drop"
     hx-request='{"timeout":9000}' hx-trigger="every %ds, visible-again"`, tc.want)) {
			t.Fatal("inventory refresh missed the collector interval")
		}
	}
}
