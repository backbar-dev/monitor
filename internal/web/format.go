package web

import (
	"crypto/sha256"
	"fmt"
	"html/template"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

// funcs are the template helpers that turn evidence into text. None of them
// invents a figure: a metric without a measured value reads as its status.
func funcs() template.FuncMap {
	f := template.FuncMap{
		"servicePath": servicePath,
		"known":       known, "publicLink": publicLink, "contactOK": func(email string) bool { return email != "" && !strings.HasSuffix(strings.ToLower(email), ".invalid") },
		"inventory": inventory, "serviceAnchor": serviceAnchor, "attention": attention,
		"memoryLeader": memoryLeader, "checkSummary": checkSummary, "serviceState": serviceState, "instruments": instruments, "otherTrend": otherTrend, "changes": changes, "changeTime": changeTime,
		"firstOverdue": firstOverdue,
		"metric":       metricText,
		"share":        shareText,
		"when":         whenText,

		"inventoryTotals": inventoryTotals,
		"containerShare":  containerShare,
		"optional":        func(s *string) string { return strings.TrimSpace(stringValue(s)) },
		"positiveCount":   func(n *int) bool { return n != nil && *n > 0 },

		"whenp": func(s *string) string {
			if s == nil {
				return ""
			}
			return whenText(*s)
		},
		"ago":       agoText,
		"agoSince":  agoSince,
		"result":    resultLabel,
		"resultsOf": func() []string { return resultOrder },
		"count":     countOf,
		"short": func(s string, n int) string {
			if len(s) > n {
				return s[:n]
			}
			return s
		},
		"deref": func(s *string) string {
			if s == nil {
				return ""
			}
			return *s
		},
		"derefInt": func(n *int) string {
			if n == nil {
				return ""
			}
			return strconv.Itoa(*n)
		},
		"gapText":    gapText,
		"hasPrefix":  strings.HasPrefix,
		"targetText": targetText,
		"fact": func(label, icon string, m evidence.Metric, of string) map[string]any {
			return map[string]any{"Label": label, "Icon": icon, "M": m, "Of": of}
		},
		"deref2":   func(b *bool) bool { return b != nil && *b },
		"countsOf": func(c evidence.Counts) map[string]any { return map[string]any{"C": c} },
		"pctOf": func(n, d int) string {
			if d == 0 {
				return ""
			}
			return fmt.Sprintf("%.0f%%", float64(n)/float64(d)*100)
		},
	}
	for k, v := range recordFuncs() {
		f[k] = v
	}
	return f
}

// resultOrder is the order the six categories are always shown in.
var resultOrder = []string{"pass", "fail", "error", "not_checked", "not_applicable", "accepted_exception"}

func resultLabel(r string) string {
	switch r {
	case "pass":
		return "Pass"
	case "fail":
		return "Fail"
	case "error":
		return "Error"
	case "not_checked":
		return "Not checked"
	case "not_applicable":
		return "Not applicable"
	case "accepted_exception":
		return "Accepted exception"
	}
	return r
}

func countOf(c evidence.Counts, r string) int {
	switch r {
	case "pass":
		return c.Pass
	case "fail":
		return c.Fail
	case "error":
		return c.Error
	case "not_checked":
		return c.NotChecked
	case "not_applicable":
		return c.NotApplicable
	case "accepted_exception":
		return c.AcceptedException
	}
	return 0
}

// metricText shows a measured value with its unit, or says why there is none.
func metricText(m evidence.Metric) string {
	if !m.OK() {
		return gapText(m)
	}
	v := *m.Value
	switch m.Unit {
	case "MiB":
		if v >= 1024 {
			return fmt.Sprintf("%.1f GiB", v/1024)
		}
		return fmt.Sprintf("%.0f MiB", v)
	case "GiB":
		return fmt.Sprintf("%.1f GiB", v)
	case "share", "share of all cores":
		return shareText(v)
	case "cores":
		if v == 1 {
			return "1 core"
		}
		return fmt.Sprintf("%.0f cores", v)
	case "containers", "apps", "restarts", "kills", "processes":
		return fmt.Sprintf("%.0f", v)
	case "ms":
		return fmt.Sprintf("%.0f ms", v)
	case "load", "load per core":
		return fmt.Sprintf("%.2f", v)
	case "hours, rounded down":
		return fmt.Sprintf("%.0f h", v)
	}
	return strconv.FormatFloat(round(v, 2), 'f', -1, 64)
}

// gapText says why a metric has no value.
func gapText(m evidence.Metric) string {
	switch m.Status {
	case evidence.NotMeasured:
		return "Not yet measured"
	case evidence.NotPublished:
		return "Not published"
	case evidence.Unavailable:
		return "Unavailable"
	case evidence.NotSet:
		return "No limit set"
	}
	return "Unavailable"
}

func shareText(v float64) string {
	p := v * 100
	if p > 0 && p < 1 {
		return "under 1%"
	}
	return fmt.Sprintf("%.0f%%", p)
}

func round(v float64, places int) float64 {
	f := math.Pow(10, float64(places))
	return math.Round(v*f) / f
}

// whenText shows an RFC 3339 time as a date and time in UTC.
func whenText(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return ""
	}
	return t.UTC().Format("2 January 2006, 15:04 UTC")
}

// agoText shows an age in seconds as a short duration.
func agoText(sec *int64) string {
	if sec == nil {
		return ""
	}
	s := *sec
	switch {
	case s < 60:
		return "less than a minute ago"
	case s < 2*60:
		return "1 minute ago"
	case s < 3600:
		return fmt.Sprintf("%d minutes ago", s/60)
	case s < 2*3600:
		return "1 hour ago"
	case s < 48*3600:
		return fmt.Sprintf("%d hours ago", s/3600)
	}
	return fmt.Sprintf("%d days ago", s/86400)
}

// agoSince shows how long ago an RFC 3339 time was, from now.
func agoSince(s string, now time.Time) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return ""
	}
	sec := int64(now.Sub(t).Seconds())
	if sec < 0 {
		sec = 0
	}
	return agoText(&sec)
}

func targetText(t string) string {
	switch t {
	case "live demo host":
		return "The live demonstration server"
	case "live host":
		return "The live server"
	case "fresh test VM":
		return "A fresh test machine built with the scaffold"
	case "CI build":
		return "A CI build"
	case "deployed synthetic smoke test":
		return "A synthetic check against the deployed release"
	case "":
		return "Not recorded"
	}
	return t
}

// chart is one series drawn as an SVG line, with its figures as text.
type chart struct {
	Key, Label, Unit string
	Lines            []string // polyline point lists; a gap starts a new line
	Latest, Min, Max string
	Points, Missing  int
	From, To         string
	StepText         string
	Aggregation      string
}

// chartSeries are the series shown, in order, with their labels.
var chartSeries = []struct{ key, label string }{
	{"memory_available_mib", "Memory available"},
	{"cpu_busy_share", "CPU busy, share of all cores"},
	{"load_1m_per_core", "Load per core"},
	{"swap_used_mib", "Swap in use"},
	{"disk_used_share", "Disk in use"},
	{"containers_running", "Containers running"},
}

const chartW, chartH = 600.0, 120.0

func charts(h evidence.History, window string) []chart {
	var win *evidence.Window
	for i := range h.Windows {
		if h.Windows[i].Name == window {
			win = &h.Windows[i]
		}
	}
	if win == nil {
		return nil
	}
	var out []chart
	for _, cs := range chartSeries {
		ser, ok := win.Series[cs.key]
		if !ok {
			continue
		}
		c := chart{Key: cs.key, Label: cs.label, Unit: ser.Unit, Aggregation: win.Aggregation,
			StepText: stepText(win.StepSeconds)}
		var t0, t1, lo, hi float64
		first := true
		var last *float64
		for _, p := range ser.Points {
			if p[0] == nil {
				continue
			}
			if c.Points == 0 {
				t0 = *p[0]
			}
			t1 = *p[0]
			c.Points++
			if p[1] == nil {
				c.Missing++
				continue
			}
			v := *p[1]
			if first {
				lo, hi, first = v, v, false
			}
			lo, hi = math.Min(lo, v), math.Max(hi, v)
			last = p[1]
		}
		if c.Points > 0 {
			c.From = time.Unix(int64(t0), 0).UTC().Format("2 Jan 15:04")
			c.To = time.Unix(int64(t1), 0).UTC().Format("2 Jan 15:04 UTC")
		}
		if last != nil {
			m := evidence.Metric{Value: last, Unit: ser.Unit, Status: evidence.Measured}
			c.Latest = metricText(m)
			c.Min = metricText(evidence.Metric{Value: &lo, Unit: ser.Unit, Status: evidence.Measured})
			c.Max = metricText(evidence.Metric{Value: &hi, Unit: ser.Unit, Status: evidence.Measured})
			c.Lines = lines(ser.Points, t0, t1, lo, hi, ser.Unit)
		}
		out = append(out, c)
	}
	return out
}

// lines scales the points into the chart's box. Shares are drawn on a fixed
// scale from 0 to 1 so that a small change never looks large; other series
// are drawn from 0 to their highest value.
func lines(pts [][2]*float64, t0, t1, lo, hi float64, unit string) []string {
	top := hi
	if strings.HasPrefix(unit, "share") {
		top = 1
	}
	if top <= 0 {
		top = 1
	}
	span := t1 - t0
	var out []string
	var b strings.Builder
	n := 0
	flush := func() {
		if n == 1 {
			// A single point is drawn as a short flat line so it shows.
			b.WriteString(" " + b.String())
		}
		if n > 0 {
			out = append(out, strings.TrimSpace(b.String()))
		}
		b.Reset()
		n = 0
	}
	for _, p := range pts {
		if p[0] == nil || p[1] == nil {
			flush()
			continue
		}
		x := chartW
		if span > 0 {
			x = (*p[0] - t0) / span * chartW
		}
		y := chartH - (*p[1]/top)*chartH
		if y < 0 {
			y = 0
		}
		fmt.Fprintf(&b, "%.1f,%.1f ", x, y)
		n++
	}
	flush()
	return out
}

func stepText(sec int) string {
	switch {
	case sec < 60:
		return fmt.Sprintf("every %d seconds", sec)
	case sec < 3600:
		return fmt.Sprintf("every %d minutes", sec/60)
	}
	return fmt.Sprintf("every %d hours", sec/3600)
}

type backupWarning struct {
	evidence.Backup
	Anchor string
}

// A saved fragment must never select the next occupant of a row position.
// Only link a unique named service in the snapshot that supplied the warning.
func firstOverdue(s *evidence.Snapshot) *backupWarning {
	if s == nil || s.Summary.BackupsStatus != "measured" {
		return nil
	}
	for _, b := range s.Summary.Backups {
		if !b.AgeHours.OK() || b.Fresh == nil || *b.Fresh {
			continue
		}
		w := &backupWarning{Backup: b}
		if strings.TrimSpace(b.Service) == "" {
			return w
		}
		count := 0
		for _, row := range s.Summary.Backups {
			if row.Service == b.Service {
				count++
			}
		}
		if count == 1 {
			w.Anchor = fmt.Sprintf("backup-%x", sha256.Sum256([]byte(s.ID+"\x00"+b.Service)))
		}
		return w
	}
	return nil
}
