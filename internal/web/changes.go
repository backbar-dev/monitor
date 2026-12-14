package web

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

type serviceChange struct{ Title, Anchor, Reading string }
type comparison struct {
	Reason, From, To string
	Rows             []serviceChange
	Partial          bool
}

func validGroup(a evidence.App) bool {
	r, n := a.ContainersRunning, a.ContainersTotal
	if r < 0 || r > n {
		return false
	}
	switch a.Status {
	case "running":
		return r > 0
	case "not running":
		return r == 0 && n > 0
	case "not found":
		return n == 0
	}
	return false
}

func restartReading(m evidence.Metric, stamp string) bool {
	return m.OK() && m.Unit == "restarts" && m.MeasuredAt == stamp && m.Source == "container metadata" && *m.Value >= 0 && math.Trunc(*m.Value) == *m.Value
}

// Compare the group readings, never attribute a change in a cumulative
// counter to individual events. Containers can leave or join a group.
func changes(p pageData) comparison {
	s := p.Snap
	if p.Freshness.State == evidence.Stale {
		return comparison{Reason: "The snapshot is stale. Current changes are unknown."}
	}
	if s == nil || p.Problem != "" || p.Freshness.State != evidence.Fresh || s.GeneratedAt.After(p.Now) || s.Services.Status != evidence.Measured {
		return comparison{Reason: "Current service readings are unavailable."}
	}
	old := s.PriorServices
	if old == nil || old.Status != evidence.Measured || old.Source == "" || old.Source != s.Services.Source {
		return comparison{Reason: "No comparable earlier service reading is available."}
	}
	before := map[string]*evidence.App{}
	for i := range old.Apps {
		a := &old.Apps[i]
		if _, seen := before[a.Name]; seen {
			before[a.Name] = nil
		} else {
			before[a.Name] = a
		}
	}
	result := comparison{From: old.MeasuredAt, To: s.Services.MeasuredAt}
	compared := 0
	for _, a := range s.Services.Apps {
		b := before[a.Name]
		anchor := serviceAnchor(s, a.Name)
		if b == nil || b.Title != a.Title || strings.TrimSpace(a.Title) == "" || anchor == "" || !validGroup(a) || !validGroup(*b) {
			result.Partial = true
			continue
		}
		compared++
		var details []string
		if b.ContainersRunning != a.ContainersRunning || b.ContainersTotal != a.ContainersTotal {
			details = append(details, fmt.Sprintf("Containers running changed from %d of %d to %d of %d.", b.ContainersRunning, b.ContainersTotal, a.ContainersRunning, a.ContainersTotal))
		}
		if restartReading(b.Restarts, old.MeasuredAt) && restartReading(a.Restarts, s.Services.MeasuredAt) {
			if *b.Restarts.Value != *a.Restarts.Value {
				details = append(details, fmt.Sprintf("The restart counter changed from %.0f to %.0f.", *b.Restarts.Value, *a.Restarts.Value))
			}
		} else if b.ContainersTotal > 0 || a.ContainersTotal > 0 {
			result.Partial = true
		}
		if len(details) > 0 {
			result.Rows = append(result.Rows, serviceChange{a.Title, anchor, strings.Join(details, " ")})
		}
	}
	if compared == 0 {
		return comparison{Reason: "No service has two comparable readings."}
	}
	return result
}

func changeTime(stamp string) string {
	t, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		return "Unknown"
	}
	return t.UTC().Format("2 Jan 2006 15:04:05 UTC")
}

// An aggregate can change membership. Compare totals without inferring
// identities, individual restarts, or why the memory footprint changed.
func otherTrend(p pageData) string {
	s := p.Snap
	if s == nil || p.Problem != "" || p.Freshness.State != evidence.Fresh || s.GeneratedAt.After(p.Now) || !inventoryTotals(s).Valid {
		return ""
	}
	old := s.PriorServices
	if old == nil || old.Status != evidence.Measured || old.Source == "" || old.Source != s.Services.Source || old.Other.ContainersRunning < 0 {
		return ""
	}
	before, now := old.Other, s.Services.Other
	var parts []string
	if n := now.ContainersRunning - before.ContainersRunning; n != 0 {
		parts = append(parts, fmt.Sprintf("%+d running", n))
	}
	if before.Restarts != nil && now.Restarts != nil && restartReading(*before.Restarts, old.MeasuredAt) && restartReading(*now.Restarts, s.Services.MeasuredAt) && *now.Restarts.Value != *before.Restarts.Value {
		parts = append(parts, fmt.Sprintf("Restart counter %.0f → %.0f", *before.Restarts.Value, *now.Restarts.Value))
	}
	a, b := before.MemoryMiB, now.MemoryMiB
	if a.OK() && b.OK() && a.Unit == "MiB" && b.Unit == a.Unit && a.MeasuredAt == old.MeasuredAt && b.MeasuredAt == s.Services.MeasuredAt && *a.Value >= 0 && *b.Value >= 0 && math.Abs(*b.Value-*a.Value) >= 0.05 {
		parts = append(parts, fmt.Sprintf("%+.1f MiB", *b.Value-*a.Value))
	}
	return strings.Join(parts, " · ")
}
