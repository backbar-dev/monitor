package web

import (
	"strings"
	"testing"
)

func TestAppsLiveSummary(t *testing.T) {
	h := newServer(t, Site{})
	for _, path := range []string{"/services/", "/services/?live=1"} {
		w := get(h, path)
		body := w.Body.String()
		table, summary, ok := strings.Cut(body, "data-apps-summary")
		if w.Code != 200 || !ok || !strings.Contains(table, "Other containers") || !strings.Contains(table, "</table>") {
			t.Fatalf("%s: missing inventory before live panel", path)
		}
		if strings.Count(body, `x-data="monitorChart"`) != 1 || !strings.Contains(summary, `aria-labelledby="apps-live-title" hidden`) {
			t.Fatalf("%s: expected one initially hidden live component", path)
		}
		for _, part := range []string{"collector snapshot", "data-process-window", "data-sse-cost", `role="status"`, "<time>"} {
			if !strings.Contains(summary, part) {
				t.Errorf("%s: missing %s", path, part)
			}
		}
	}
}
