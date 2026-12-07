package web

// Live traffic (C18): traffic that was not measured is never zero, and an
// app that fell under the low-volume threshold is never shown as having no
// requests.

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

type rvTrafficOpts struct {
	status string // measured (default), not measured or unavailable
	// listMonitor puts a monitor row in the windows; by default monitor had
	// fewer requests than the threshold and is not listed.
	listMonitor bool
}

// The live figures: website 777 requests in the last 24 hours; monitor had
// fewer than ten, so it is folded into other, which is itself under the
// threshold and not published.
const rvWebsiteRequests = 777

func rvTrafficRow(name string, requests any) map[string]any {
	if requests == nil {
		np := func(unit string) map[string]any {
			return rvMetricJSON(nil, unit, "not published", "Fewer than 10 requests were made in this window.")
		}
		return map[string]any{"name": name, "requests": np("requests"), "rate_per_minute": np("requests per minute"),
			"error_share": np("share"), "client_error_share": np("share"), "p50_ms": np("ms"), "p95_ms": np("ms"), "p99_ms": np("ms")}
	}
	return map[string]any{"name": name,
		"requests":           rvMetricJSON(requests, "requests", "measured", ""),
		"rate_per_minute":    rvMetricJSON(0.54, "requests per minute", "measured", ""),
		"error_share":        rvMetricJSON(0.013, "share", "measured", ""),
		"client_error_share": rvMetricJSON(0.021, "share", "measured", ""),
		"p50_ms":             rvMetricJSON(20, "ms", "measured", ""),
		"p95_ms":             rvMetricJSON(200, "ms", "measured", ""),
		"p99_ms":             rvMetricJSON(750, "ms", "measured", ""),
	}
}

func rvTrafficFile(t *testing.T, o rvTrafficOpts) map[string]any {
	t.Helper()
	gen := fixtureGen.Format(time.RFC3339)
	f := map[string]any{"schema": "backbar.monitor.run/1", "kind": "live measurement", "generated_at": gen,
		"source": "proxy access log", "traffic": "organic", "low_volume_threshold": 10, "skipped_lines": 2}
	switch o.status {
	case "not measured":
		f["status"] = "not measured"
		f["reason"] = "No requests have been read yet"
		f["windows"] = []any{}
		return f
	case "unavailable":
		f["status"] = "unavailable"
		f["reason"] = "The proxy's access log could not be read."
		f["windows"] = []any{}
		return f
	}
	f["status"] = "measured"
	f["reason"] = ""
	to := fixtureGen.Truncate(5 * time.Minute)
	var wins []any
	for _, w := range []struct {
		name string
		span time.Duration
		step int
	}{{"1h", time.Hour, 300}, {"24h", 24 * time.Hour, 3600}, {"7d", 7 * 24 * time.Hour, 86400}} {
		apps := []any{rvTrafficRow("website", rvWebsiteRequests)}
		if o.listMonitor {
			apps = append(apps, rvTrafficRow("monitor", 12))
		}
		var series []any
		for at := to.Add(-w.span); at.Before(to); at = at.Add(time.Duration(w.step) * time.Second) {
			series = append(series, []any{at.Unix(), nil})
		}
		wins = append(wins, map[string]any{"name": w.name, "from": to.Add(-w.span).Format(time.RFC3339), "to": to.Format(time.RFC3339),
			"step_seconds": w.step, "apps": apps, "other": rvTrafficRow("other", nil),
			"total":  rvTrafficRow("total", rvWebsiteRequests+3),
			"series": map[string]any{"website": series, "other": series, "total": series}})
	}
	f["windows"] = wins
	return f
}

// Traffic that was not measured reads as not measured, never 0 requests,
// 0 ms or 0%.
func TestReviewerTrafficNotMeasured(t *testing.T) {
	for _, status := range []string{"not measured", "unavailable", "absent"} {
		t.Run(status, func(t *testing.T) {
			s := rvNewSnap(t)
			if status != "absent" {
				s.put("traffic.json", rvTrafficFile(t, rvTrafficOpts{status: status}))
			}
			h := s.server()
			text := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/load/")))
			if !rvContainsFold(text, "not measured", "not yet collected", "unavailable", "no requests have been read yet") {
				t.Error("the load page does not say live traffic is missing")
			}
			if m := rvZeroFigureRe.FindString(text); m != "" {
				t.Errorf("the load page shows %q for traffic that was not measured", m)
			}
			w := get(h, "/api/monitor/v1/traffic")
			if w.Code != 200 {
				t.Fatalf("the traffic API answered %d", w.Code)
			}
			ans := rvApiJSON(t, h, "/api/monitor/v1/traffic")
			rvCheckNullUnlessMeasured(t, "traffic API", ans["data"])
			for _, m := range rvObjects(ans["data"], func(m map[string]any) bool { _, ok := m["requests"]; return ok }) {
				if r, ok := m["requests"].(map[string]any); ok && r["value"] != nil {
					t.Errorf("traffic that was not measured has requests %v", r["value"])
				}
			}
		})
	}
}

// rvZeroFigureRe finds a zero shown as a traffic figure.
var rvZeroFigureRe = regexp.MustCompile(`(?:^|[^0-9.,])0(?:\.0+)?\s*(?:requests?|ms|%|per minute|requests per)`)

// An app absent from traffic.json had fewer requests than the threshold. It
// is never shown as having no requests: on the load page, on its own page or
// in the API.
func TestReviewerLowVolumeAppIsNotZero(t *testing.T) {
	s := rvNewSnap(t)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	s.put("traffic.json", rvTrafficFile(t, rvTrafficOpts{}))
	h := s.server()

	page := rvMainOf(rvBody(t, h, "/monitor/load/"))
	if !strings.Contains(rvTextOf(page), "777") {
		t.Fatal("the load page does not show the website's requests")
	}
	for _, row := range rvRowsOf(page) {
		rt := rvTextOf(row)
		if !strings.Contains(rt, "Monitor") && !strings.Contains(rt, "monitor") && !strings.Contains(rt, "Other") && !strings.Contains(rt, "other") {
			continue
		}
		if rvHasZero(rt) {
			t.Errorf("a low-volume row shows a zero: %q", rt)
		}
		if !rvContainsFold(rt, "not published", "fewer than") {
			t.Errorf("a low-volume row does not say why it has no figure: %q", rt)
		}
	}
	text := rvTextOf(page)
	if m := rvZeroFigureRe.FindString(text); m != "" {
		t.Errorf("the load page shows %q", m)
	}
	// The app's own page, if it shows traffic at all, never says zero.
	svc := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/services/monitor/")))
	if m := rvZeroFigureRe.FindString(svc); m != "" {
		t.Errorf("the monitor app page shows %q", m)
	}

	for _, path := range []string{"/api/monitor/v1/traffic", "/api/monitor/v1/services/monitor"} {
		ans := rvApiJSON(t, h, path)
		rvCheckNullUnlessMeasured(t, path, ans["data"])
		for _, m := range rvObjects(ans["data"], func(m map[string]any) bool { _, ok := m["requests"]; return ok }) {
			r, _ := m["requests"].(map[string]any)
			if v, ok := r["value"].(float64); ok && v == 0 {
				t.Errorf("%s: %v has zero requests", path, m["name"])
			}
		}
		// Series points under the threshold stay null, never 0.
		for _, m := range rvObjects(ans["data"], func(m map[string]any) bool { _, ok := m["series"]; return ok }) {
			for _, n := range rvNumbers(m["series"]) {
				if n == 0 {
					t.Errorf("%s: a series point is 0 where the collector published null", path)
				}
			}
		}
	}
}
