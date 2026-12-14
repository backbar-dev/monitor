package web

import (
	"fmt"
	"github.com/backbar-dev/monitor/internal/evidence"
)

// Keep the summary scoped to the catalogue. A running process alone
// cannot establish that the service is reachable from outside the host.
func serviceState(s *evidence.Snapshot) string {
	if !inventoryTotals(s).Valid {
		return "Container status unavailable"
	}
	total, partial := 0, 0
	for _, a := range s.Services.Apps {
		if a.ContainersTotal == 0 {
			continue
		}
		total++
		if a.ContainersRunning < a.ContainersTotal {
			partial++
		}
	}
	switch {
	case total == 0:
		return "No named services found"
	case partial == 1:
		return "1 service has stopped containers"
	case partial > 1:
		return fmt.Sprintf("%d services have stopped containers", partial)
	case total == 1:
		return "1 named service running"
	default:
		return fmt.Sprintf("%d named services running", total)
	}
}

type instrument struct {
	Label, Value, Detail, Link string
	Lines                      []string
}

func instruments(s *evidence.Snapshot) []instrument {
	series := map[string][]string{}
	for _, c := range charts(s.History, "1h") {
		series[c.Key] = c.Lines
	}
	m := s.Summary
	var out []instrument
	add := func(key, label, detail, link string, metric evidence.Metric) {
		v := "Unavailable"
		if metric.OK() {
			v = metricText(metric)
		}
		out = append(out, instrument{label, v, detail, link, series[key]})
	}
	memory := "Available to workloads"
	if m.MemoryTotalMiB.OK() {
		memory = "of " + metricText(m.MemoryTotalMiB)
	}
	add("memory_available_mib", "Memory available", memory, "/resources/", m.MemoryAvailableMiB)
	cpu := "All cores"
	if m.CPUCores.OK() {
		cpu = metricText(m.CPUCores) + " capacity"
	}
	add("cpu_busy_share", "CPU busy", cpu, "/resources/", m.CPUBusyShare)
	for _, d := range m.Disks {
		key := ""
		if len(m.Disks) == 1 {
			key = "disk_used_share"
		}
		detail := d.Label
		if d.TotalGiB.OK() && d.UsedGiB.OK() && *d.TotalGiB.Value >= *d.UsedGiB.Value {
			detail += fmt.Sprintf(" · %.1f GiB free", *d.TotalGiB.Value-*d.UsedGiB.Value)
		}
		add(key, "Disk in use", detail, "/resources/", d.UsedShare)
	}
	groups := "See inventory"
	if c := inventoryTotals(s); c.Valid {
		groups = fmt.Sprintf("%d named", c.Named)
		if c.Other > 0 {
			groups += fmt.Sprintf(" · %d other", c.Other)
		}
	}
	add("containers_running", "Containers running", groups, "/services/", m.ContainersRunning)
	return out
}

// Identify the largest measured group without ranking missing readings.
func memoryLeader(s *evidence.Snapshot) string {
	if !inventoryTotals(s).Valid {
		return ""
	}
	name := ""
	var best evidence.Metric
	consider := func(title string, m evidence.Metric) {
		if m.OK() && m.Unit == "MiB" && m.MeasuredAt == s.Services.MeasuredAt && *m.Value > 0 && (name == "" || *m.Value > *best.Value) {
			best = m
			name = title
		}
	}
	for _, a := range s.Services.Apps {
		if a.ContainersRunning > 0 {
			consider(a.Title, a.MemoryMiB)
		}
	}
	if s.Services.Other.ContainersRunning > 0 {
		consider("Other containers", s.Services.Other.MemoryMiB)
	}
	if name == "" {
		return ""
	}
	return name + " · " + metricText(best)
}

func checkSummary(suites []evidence.SuiteView) string {
	findings, missing := 0, 0
	for _, suite := range suites {
		if suite.LastSuccess == nil {
			missing++
			continue
		}
		n := suite.LastSuccess.Counts
		if n.Fail > 0 || n.Error > 0 {
			findings++
		}
	}
	return fmt.Sprintf("Checks with failures or errors in their last run · %d. No completed run · %d.", findings, missing)
}
