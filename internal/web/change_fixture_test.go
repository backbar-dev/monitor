package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

// changeFixture is the synthetic Monitor gateway-change fixture. The first
// snapshot shows a running gateway with four restarts. advance publishes the
// stock fixture, thirty seconds later, with the gateway stopped at five.
func changeFixture(t *testing.T) (dir string, advance func()) {
	t.Helper()
	return comparisonInput(t, "")
}

func comparisonInput(t *testing.T, omit string) (dir string, advance func()) {
	t.Helper()
	const interval = 30 * time.Second
	before := fixtureGen.Add(-interval)
	beforeID := before.Format("2006-01-02T15-04-05Z")
	earlier := rvNewSnap(t)
	// Keep the collection and measurement times relative to the collector run.
	var timestamps []string
	for _, lag := range []time.Duration{0, 2 * time.Second, 4 * time.Second} {
		timestamps = append(timestamps, fixtureGen.Add(-lag).Format(time.RFC3339), before.Add(-lag).Format(time.RFC3339))
	}
	shift := strings.NewReplacer(timestamps...)
	for path, data := range earlier.files {
		earlier.files[path] = []byte(shift.Replace(string(data)))
	}

	services := rvJSONOf(t, earlier.files["services.json"])
	found := false
	for _, item := range services["apps"].([]any) {
		app := item.(map[string]any)
		if app["name"] != "gateway" {
			continue
		}
		if found || app["status"] != "not running" || app["containers_running"] != float64(0) ||
			app["containers_total"] != float64(1) || app["restarts"].(map[string]any)["value"] != float64(5) {
			t.Fatal("stock gateway fixture changed")
		}
		found = true
		app["status"] = "running"
		app["containers_running"] = 1
		app["restarts"].(map[string]any)["value"] = 4
		app["started_at"] = before.Add(-time.Hour).Format(time.RFC3339)
		memoryMiB := 18.0
		app["memory_mib"] = evidence.Metric{Value: &memoryMiB, Unit: "MiB", Status: "measured", MeasuredAt: before.Format(time.RFC3339), Source: "fixture cgroup"}
	}
	if !found {
		t.Fatal("missing stock gateway")
	}
	earlier.put("services.json", services)
	summary := rvJSONOf(t, earlier.files["summary.json"])
	for _, key := range []string{"apps_running", "containers_running"} {
		metric := summary[key].(map[string]any)
		metric["value"] = metric["value"].(float64) + 1
	}
	earlier.put("summary.json", summary)

	var history evidence.History
	if err := json.Unmarshal(earlier.files["history.json"], &history); err != nil {
		t.Fatal(err)
	}
	for _, window := range history.Windows {
		if window.Aggregation != "sample" {
			continue
		}
		for name, series := range window.Series {
			for _, point := range series.Points {
				*point[0] -= interval.Seconds()
				if name == "containers_running" && point[1] != nil {
					*point[1] += 1
				}
			}
		}
	}
	earlier.put("history.json", history)

	current := rvNewSnap(t)
	for which, fixture := range map[string]*rvSnap{"previous": earlier, "current": current} {
		if omit != which {
			continue
		}
		data := rvJSONOf(t, fixture.files["services.json"])
		delete(data["other"].(map[string]any), "containers_running")
		fixture.put("services.json", data)
	}
	dir = current.write()
	snapshots := filepath.Join(dir, "snapshots")
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	earlyPath := filepath.Join(snapshots, beforeID)
	check(os.Rename(filepath.Join(earlier.write(), "snapshots", reviewerSnapID), earlyPath))
	// rvSnap.write hashes the modified files but uses the stock manifest time.
	manifest := filepath.Join(earlyPath, "manifest.json")
	raw, err := os.ReadFile(manifest)
	check(err)
	check(os.WriteFile(manifest, []byte(shift.Replace(string(raw))), 0o644))
	for _, id := range []string{beforeID, reviewerSnapID} {
		_, err := evidence.Load(filepath.Join(snapshots, id), id)
		check(err)
	}
	publish := func(id string) {
		next := filepath.Join(dir, "next")
		check(os.Symlink(filepath.Join("snapshots", id), next))
		check(os.Rename(next, filepath.Join(dir, "current")))
	}
	publish(beforeID)
	return dir, func() { publish(reviewerSnapID) }
}

func TestInventoryBothInputs(t *testing.T) {
	for _, missing := range []string{"previous", "current"} {
		t.Run(missing, func(t *testing.T) {
			dir, advance := comparisonInput(t, missing)
			advance()
			src := evidence.Source{Dir: dir}
			s, msg, err := src.Current()
			if err != nil || msg != "" || s.ID != reviewerSnapID || s.PriorServices != nil || s.IncompleteServiceCounts != (missing == "current") {
				t.Fatal("incomplete comparison was used or current snapshot lost")
			}
		})
	}
}
