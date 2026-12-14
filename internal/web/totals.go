package web

import (
	"math"
	"strings"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

type inventoryCount struct {
	Valid, Legacy, Mapped               bool
	Running, Named, Other, Groups, Apps int
}

// Reconcile one snapshot only. Neither a catalogue label nor the number
// of sites behind a service determines its role in the producer's count.
func inventoryTotals(s *evidence.Snapshot) (out inventoryCount) {
	if s == nil || s.IncompleteServiceCounts || s.Services.Status != evidence.Measured {
		return out
	}
	v, m := s.Services, s.Summary
	same := func(stamp string) bool {
		t, err := time.Parse(time.RFC3339, stamp)
		return err == nil && t.Equal(s.GeneratedAt)
	}
	if !same(m.GeneratedAt) || !same(v.GeneratedAt) || !same(v.MeasuredAt) {
		return out
	}
	count := func(x evidence.Metric, unit string) (int, bool) {
		if !x.OK() || x.Unit != unit || !same(x.MeasuredAt) {
			return 0, false
		}
		n := *x.Value
		if n < 0 || math.Trunc(n) != n || n > math.MaxInt32 {
			return 0, false
		}
		return int(n), true
	}
	total, ok := count(m.ContainersRunning, "containers")
	if !ok || v.Other.ContainersRunning < 0 || v.Other.ContainersRunning > total {
		return out
	}
	if n := v.Other.ContainersTotal; n != nil && (*n < v.Other.ContainersRunning || *n > math.MaxInt32) {
		return out
	}
	out.Other = v.Other.ContainersRunning
	seen := map[string]bool{}
	for _, a := range v.Apps {
		n := a.ContainersRunning
		if strings.TrimSpace(a.Name) == "" || seen[a.Name] || n < 0 || n > a.ContainersTotal || n > total-out.Named {
			return inventoryCount{}
		}
		seen[a.Name] = true
		expected := "not found"
		if n > 0 {
			expected = "running"
			out.Groups++
		} else if a.ContainersTotal > 0 {
			expected = "not running"
		}
		if a.Status != expected {
			return inventoryCount{}
		}
		out.Named += n
	}
	if total-out.Named != out.Other {
		return inventoryCount{}
	}
	out.Running, out.Valid = total, true
	if m.ApplicationRolesUsed != nil {
		apps, ok := count(m.AppsRunning, "apps")
		if !ok || apps > out.Groups || (!*m.ApplicationRolesUsed && apps != out.Groups) {
			return inventoryCount{}
		}
		out.Mapped = *m.ApplicationRolesUsed
		out.Legacy = !out.Mapped
		out.Apps = apps
	}
	return out
}
