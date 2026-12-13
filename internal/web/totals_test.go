package web

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func TestInventoryBasis(t *testing.T) {
	for _, tc := range []struct{ mode, want string }{
		{"legacy", "counted every running service group"}, {"old", "did not confirm"}, {"mapped", "Running applications in the catalogue · 1."}, {"zero", "Running applications in the catalogue · 0."},
		{"mismatch", "could not be reconciled"}, {"duplicate", "could not be reconciled"}, {"stale-row", "could not be reconciled"}, {"wrong-unit", "could not be reconciled"}, {"missing-count", "could not be reconciled"}, {"fraction", "could not be reconciled"}, {"missing-other", "could not be reconciled"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			f := rvNewSnap(t)
			var m evidence.Summary
			var v evidence.Services
			if json.Unmarshal(f.files["summary.json"], &m) != nil || json.Unmarshal(f.files["services.json"], &v) != nil {
				t.Fatal("fixture")
			}
			role := true
			m.ApplicationRolesUsed = &role
			switch tc.mode {
			case "old":
				m.ApplicationRolesUsed = nil
			case "legacy":
				role = false
			case "mapped":
				*m.AppsRunning.Value = 1
			case "zero":
				*m.AppsRunning.Value = 0
			case "mismatch":
				v.Other.ContainersRunning++
			case "duplicate":
				v.Apps[1].Name = v.Apps[0].Name
			case "stale-row":
				v.MeasuredAt = "2000-01-01T00:00:00Z"
			case "wrong-unit":
				m.ContainersRunning.Unit = "apps"
			case "missing-count":
				m.AppsRunning.Value = nil
			case "fraction":
				*m.AppsRunning.Value = 0.5
			case "missing-other":
				*m.ContainersRunning.Value = 3
			}
			f.put("services.json", v)
			if tc.mode == "missing-other" {
				var raw map[string]any
				if err := json.Unmarshal(f.files["services.json"], &raw); err != nil {
					t.Fatal(err)
				}
				delete(raw, "other")
				f.put("services.json", raw)
			}
			f.put("summary.json", m)
			body := get(f.server(), "/services/").Body.String()
			if !strings.Contains(body, tc.want) {
				t.Fatalf("missing %q", tc.want)
			}
			if tc.want == "could not be reconciled" && strings.Contains(body, "match the Overview total") {
				t.Fatal("claimed match")
			}
		})
	}
}
