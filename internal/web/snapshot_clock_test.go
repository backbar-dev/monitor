package web

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestFutureSnapshotWithheld(t *testing.T) {
	valid := newServer(t, Site{}, opts{now: fixtureGen})
	for _, offset := range []time.Duration{time.Nanosecond, time.Second, time.Hour} {
		t.Run(offset.String(), func(t *testing.T) {
			h := newServer(t, Site{}, opts{now: fixtureGen.Add(-offset)})
			for _, part := range []string{"summary", "records"} {
				route := "/api/monitor/v1/" + part
				tag := get(valid, route).Header().Get("ETag")
				if tag == "" {
					t.Fatal("missing tag at genuine age zero")
				}
				for _, etag := range []string{"", tag} {
					w := do(h, "GET", route, map[string]string{"If-None-Match": etag})
					var body apiAnswer
					if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &body) != nil ||
						body.Snapshot.Freshness.State != "unavailable" || body.Snapshot.Freshness.AgeSeconds != nil ||
						body.Snapshot.ID != nil || body.Data != nil || body.Snapshot.Problem == "" ||
						w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("ETag") != "" {
						t.Errorf("%s conditional=%t future snapshot not withheld, HTTP %d", part, etag != "", w.Code)
					}
				}
			}
			page := get(h, "/")
			if page.Code != 200 || !strings.Contains(page.Body.String(), "ahead of") || strings.Contains(page.Body.String(), "data-fresh-for-ms=") {
				t.Error("missing clock notice or timer active")
			}
		})
	}
}
