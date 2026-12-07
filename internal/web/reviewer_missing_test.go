package web

// Rule 1: missing is never zero. A value that was not measured, recorded or
// counted is shown as such, with its reason, and stays null in the API.

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// A cost line that is not recorded reads "not recorded", never $0.00, 0 or
// a blank, and its amount stays null.
func TestReviewerCostNotRecordedIsNotZero(t *testing.T) {
	s := rvNewSnap(t).record(
		rvCostRecord("cost-2026-11-vps", "2026-11", "vps", "ordinary", "Virtual server rental V", 3.10, "USD"),
		rvCostRecord("cost-2026-11-backup", "2026-11", "backup-storage", "ordinary", "Backup storage N", nil, ""),
	)
	h := s.server()
	page := rvMainOf(rvBody(t, h, "/monitor/costs/"))
	text := rvTextOf(page)
	row := rvAfterUntil(text, "Backup storage N", 120, "Virtual server rental V")
	if row == "" {
		t.Fatal("the costs page does not list the line that is not recorded")
	}
	if !rvContainsFold(row, "not recorded") {
		t.Errorf("the line that is not recorded does not say so: %q", row)
	}
	if rvHasZero(row) || strings.Contains(row, "$") {
		t.Errorf("the line that is not recorded shows a figure: %q", row)
	}
	for _, bad := range []string{"$0.00", "US$0", "USD 0", "0.00 USD", "AUD 0"} {
		if strings.Contains(text, bad) {
			t.Errorf("the costs page shows %q", bad)
		}
	}

	ans := rvApiJSON(t, h, "/api/monitor/v1/costs")
	lines := rvObjects(ans["data"], rvWithID("cost-2026-11-backup"))
	if len(lines) == 0 {
		t.Fatal("the costs API does not list the line that is not recorded")
	}
	for _, l := range lines {
		amount, has := l["amount"]
		if !has || amount != nil {
			t.Errorf("the line that is not recorded has amount %v (present %v)", amount, has)
		}
		if l["status"] != "not recorded" {
			t.Errorf("the line that is not recorded has status %v", l["status"])
		}
	}
	rvCheckNullUnlessMeasured(t, "costs API", ans["data"])
}

// A rvMeasure with no value reads "not measured" with its reason, never 0,
// 0 ms or blank, while a measured zero still reads 0.
func TestReviewerNullMeasureIsNotZero(t *testing.T) {
	rec := rvEvRecord("drill-2026-12-01", rvSet("topic", "drill"), rvDel("category"), rvScopeEnv("drill", "none"),
		rvFailed(1, "The drill stopped before the restore step."),
		rvSet("subject", "Rebuild drill on a fresh machine"),
		rvSet("observed_at", "2026-12-01T03:00:00Z"),
		rvSet("freshness", map[string]any{"historical": true}),
		rvSet("measures", []any{
			rvMeasure("restore_seconds", "Time to restore the data", "s", nil, "not measured", "The drill stopped before the restore step"),
			rvMeasure("data_lost_minutes", "Data lost in the drill", "min", 0, "measured", ""),
			rvMeasure("rebuild_seconds", "Time to rebuild the server", "s", 1260, "measured", ""),
		}))
	h := rvNewSnap(t).record(rec).server()

	for _, path := range []string{"/monitor/drills/", "/monitor/records/drill-2026-12-01/"} {
		text := rvTextOf(rvMainOf(rvBody(t, h, path)))
		restore := rvAfterUntil(text, "Time to restore the data", 160, "Data lost in the drill", "Time to rebuild the server")
		if restore == "" {
			t.Errorf("%s does not show the measure that was not taken", path)
			continue
		}
		if !rvContainsFold(restore, "not measured") {
			t.Errorf("%s: the measure that was not taken does not say so: %q", path, restore)
		}
		if rvHasZero(restore) {
			t.Errorf("%s: the measure that was not taken shows a zero: %q", path, restore)
		}
		// A real zero is still a zero: the page does not hide figures by value.
		lost := rvAfterUntil(text, "Data lost in the drill", 40, "Time to restore the data", "Time to rebuild the server")
		if !rvHasZero(lost) {
			t.Errorf("%s: the measured zero is not shown as 0: %q", path, lost)
		}
	}

	ans := rvApiJSON(t, h, "/api/monitor/v1/records/drill-2026-12-01")
	ms := rvObjects(ans["data"], func(m map[string]any) bool { return m["name"] == "restore_seconds" })
	if len(ms) != 1 {
		t.Fatalf("the record API lists the restore measure %d times", len(ms))
	}
	if v, has := ms[0]["value"]; !has || v != nil || ms[0]["status"] == "measured" || ms[0]["reason"] == nil {
		t.Errorf("the restore measure in the API: %v", ms[0])
	}
	rvCheckNullUnlessMeasured(t, "record API", ans["data"])
}

// A record with no counts (an unknown outcome) reads "not counted" and
// never shows six zero counts; the API has no counts object of zeros.
func TestReviewerRecordWithoutCounts(t *testing.T) {
	rec := rvEvRecord("cis-host-unknown", rvDel("counts"), rvSet("outcome", "unknown"),
		rvSet("reason", "The scanner stopped before it finished."), rvSet("subject", "Host benchmark scan U"))
	h := rvNewSnap(t).record(rec).server()

	for _, path := range []string{"/monitor/security/", "/monitor/records/cis-host-unknown/"} {
		text := rvTextOf(rvMainOf(rvBody(t, h, path)))
		row := rvAfter(text, "Host benchmark scan U", 400)
		if row == "" {
			t.Errorf("%s does not list the record", path)
			continue
		}
		if !rvContainsFold(row, "not counted") {
			t.Errorf("%s: a record without counts does not say so: %q", path, row)
		}
		for _, label := range []string{"Pass", "Fail", "Error", "Not checked", "Not applicable", "Accepted exception"} {
			if strings.Contains(row, label+" 0") {
				t.Errorf("%s: a record without counts shows %q", path, label+" 0")
			}
		}
	}
	ans := rvApiJSON(t, h, "/api/monitor/v1/records/cis-host-unknown")
	for _, r := range rvObjects(ans["data"], rvWithID("cis-host-unknown")) {
		if c, has := r["counts"]; has && c != nil {
			t.Errorf("a record without counts has counts %v in the API", c)
		}
	}
}

// A memory limit that is not rvSet is shown as not rvSet, never as a limit of
// 0 MiB, a share of it, or NaN; the API keeps the value null.
func TestReviewerMemoryLimitNotSet(t *testing.T) {
	s := rvNewSnap(t)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	h := s.server()

	text := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/services/monitor/")))
	if !strings.Contains(text, "40 MiB") {
		t.Error("the app page does not show the memory in use")
	}
	if !rvContainsFold(text, "not set", "no limit", "no memory limit") {
		t.Error("the app page does not say the memory limit is not set")
	}
	for _, bad := range []string{"NaN", "Inf", " of 0 ", "100%"} {
		if strings.Contains(text, bad) {
			t.Errorf("the app page shows %q for a limit that is not set", bad)
		}
	}
	if m := rvZeroUnitRe.FindString(text); m != "" {
		t.Errorf("the app page shows %q for a limit that is not set", m)
	}
	ans := rvApiJSON(t, h, "/api/monitor/v1/services/monitor")
	lim := rvObjects(ans["data"], func(m map[string]any) bool { _, ok := m["memory_mib"]; _, ok2 := m["pids"]; return ok && ok2 })
	if len(lim) == 0 {
		t.Fatal("the app API has no limits")
	}
	mem, _ := lim[0]["memory_mib"].(map[string]any)
	if v, has := mem["value"]; !has || v != nil || mem["status"] == "measured" {
		t.Errorf("the memory limit in the API: %v", mem)
	}
	rvCheckNullUnlessMeasured(t, "services API", ans["data"])
}

// An older collector wrote none of the new files. The snapshot is still
// rvAccepted, and every new page says the evidence is not recorded or not
// yet collected, never empty or zero.
func TestReviewerOlderCollectorSaysNotCollected(t *testing.T) {
	h := rvNewSnap(t).server()
	rvAccepted(t, h, "a snapshot without the new files")
	for _, path := range []string{"/monitor/timeline/", "/monitor/costs/", "/monitor/load/", "/monitor/drills/", "/monitor/security/", "/monitor/outside/"} {
		text := rvTextOf(rvMainOf(rvBody(t, h, path)))
		if !rvContainsFold(text, "not recorded", "not yet collected", "not measured", "not yet checked") {
			t.Errorf("%s does not say its evidence is missing", path)
		}
		for _, bad := range []string{"$0.00", "0 requests", "0 ms", "0%"} {
			if strings.Contains(text, bad) {
				t.Errorf("%s shows %q without evidence", path, bad)
			}
		}
	}
	for _, path := range []string{"/api/monitor/v1/timeline", "/api/monitor/v1/costs", "/api/monitor/v1/traffic",
		"/api/monitor/v1/records?topic=security", "/api/monitor/v1/records?topic=drill"} {
		w := get(h, path)
		if w.Code != 200 {
			t.Errorf("%s answered %d", path, w.Code)
			continue
		}
		var v map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &v)
		rvCheckNullUnlessMeasured(t, path, v["data"])
		if rvHasNumber(v["data"], 0) && path == "/api/monitor/v1/traffic" {
			t.Errorf("%s holds a zero without any traffic evidence", path)
		}
	}
}

// rvZeroUnitRe finds a zero with a memory or share unit: "0 MiB", "0%".
var rvZeroUnitRe = regexp.MustCompile(`(?:^|[^0-9.])0(?:\.0+)?\s*(?:MiB|GiB|%)`)
