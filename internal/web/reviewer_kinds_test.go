package web

// Rule 4: kinds stay apart. Synthetic benchmark figures never reach the
// live traffic section, a shared table, a shared chart or a total; drill,
// ci and local evidence is labelled as such.

import (
	"regexp"
	"strings"
	"testing"
)

// rvHasWord reports whether any of the words is in s as a whole word, in any
// case.
func rvHasWord(s string, words ...string) bool {
	for _, w := range words {
		if regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(w) + `\b`).MatchString(s) {
			return true
		}
	}
	return false
}

const rvBenchmarkRPS = 4321

func rvBenchmarkRecord() map[string]any {
	return rvEvRecord("bench-500-users", rvSet("topic", "benchmark"), rvDel("category"), rvScopeEnv("drill", "synthetic"),
		rvSet("subject", "Load test with 500 simulated members"),
		rvSet("counts", map[string]any{"pass": 1, "fail": 0, "error": 0, "not_checked": 0, "not_applicable": 0, "accepted_exception": 0}),
		rvSet("measures", []any{
			rvMeasure("requests", "Requests served", "requests", rvBenchmarkRPS, "measured", ""),
			rvMeasure("p95_ms", "95th percentile response", "ms", 187, "measured", ""),
		}))
}

func TestReviewerBenchmarkAndLiveStayApart(t *testing.T) {
	s := rvNewSnap(t).record(rvBenchmarkRecord())
	rvServicesWithRelease(t, s, rvMonitorPublished)
	s.put("traffic.json", rvTrafficFile(t, rvTrafficOpts{}))
	h := s.server()

	page := rvMainOf(rvBody(t, h, "/monitor/load/"))
	text := rvTextOf(page)
	if !strings.Contains(text, "4321") && !strings.Contains(text, "4,321") {
		t.Fatal("the load page does not show the benchmark")
	}
	if !strings.Contains(text, "777") {
		t.Fatal("the load page does not show live traffic")
	}
	if !rvContainsFold(text, "synthetic", "simulated") {
		t.Error("the benchmark is not labelled as synthetic")
	}
	// Never one table or one chart.
	for _, b := range rvBlocksOf(page) {
		bt := rvTextOf(b)
		if (strings.Contains(bt, "4321") || strings.Contains(bt, "4,321")) && strings.Contains(bt, "777") {
			t.Errorf("the benchmark and live traffic share one table or chart: %q", bt)
		}
	}
	// Never one total: 4321 + 777 and 4321 + 780 are on no page and in no
	// answer.
	for _, sum := range []string{"5098", "5,098", "5101", "5,101"} {
		if strings.Contains(text, sum) {
			t.Errorf("the load page shows the sum %s", sum)
		}
	}
	ans := rvApiJSON(t, h, "/api/monitor/v1/traffic")
	if rvHasNumber(ans["data"], 5098) || rvHasNumber(ans["data"], 5101) {
		t.Error("the traffic API adds the benchmark to live traffic")
	}
	// The organic part of the answer holds none of the benchmark's figures.
	organic := rvObjects(ans["data"], func(m map[string]any) bool { return m["traffic"] == "organic" })
	if len(organic) == 0 {
		t.Fatal("the traffic API has no part labelled organic")
	}
	for _, o := range organic {
		if rvHasNumber(o, rvBenchmarkRPS) || rvHasNumber(o, 187) {
			t.Error("the organic part of the traffic API holds a benchmark figure")
		}
	}
	// The benchmark keeps its labels in the API.
	for _, b := range rvObjects(ans["data"], rvWithID("bench-500-users")) {
		sc, _ := b["scope"].(map[string]any)
		if sc["traffic"] != "synthetic" || sc["environment"] != "drill" {
			t.Errorf("the benchmark lost its labels: %v", sc)
		}
	}
	// And never in the summary's live request figures.
	sum := rvApiJSON(t, h, "/api/monitor/v1/summary")
	if rvHasNumber(sum["data"], rvBenchmarkRPS) {
		t.Error("the summary holds a benchmark figure")
	}
	if strings.Contains(rvTextOf(rvMainOf(rvBody(t, h, "/monitor/"))), "4321") {
		t.Error("the overview shows a benchmark figure")
	}
}

// Evidence from a drill machine, CI or a developer's machine is labelled
// with where it came from, on the record and in the security list.
func TestReviewerEnvironmentsAreLabelled(t *testing.T) {
	recs := []struct {
		env   string
		words []string
	}{
		{"ci", []string{"CI", "continuous integration"}},
		{"local", []string{"local", "developer"}},
		{"drill", []string{"drill"}},
		{"demo", []string{"demonstration", "demo"}},
	}
	s := rvNewSnap(t)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	for i, r := range recs {
		s.record(rvEvRecord(rvFmtID("auth-check", i), rvScopeEnv(r.env, "synthetic"), rvSet("category", "authentication"),
			rvSet("subject", "Sign-in check number "+string(rune('A'+i)))))
	}
	h := s.server()
	for i, r := range recs {
		text := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/records/"+rvFmtID("auth-check", i)+"/")))
		if !rvHasWord(text, r.words...) {
			t.Errorf("the %s record is not labelled with any of %q", r.env, r.words)
		}
		if !rvContainsFold(text, "synthetic", "simulated") {
			t.Errorf("the %s record's synthetic traffic is not labelled", r.env)
		}
	}
	list := rvTextOf(rvMainOf(rvBody(t, h, "/monitor/security/")))
	for i, r := range recs {
		row := rvAfter(list, "Sign-in check number "+string(rune('A'+i)), 300)
		for j := range recs {
			if j != i {
				row, _, _ = strings.Cut(row, "Sign-in check number "+string(rune('A'+j)))
			}
		}
		if !rvHasWord(row, r.words...) {
			t.Errorf("the security list does not label the %s record: %q", r.env, row)
		}
	}
	ans := rvApiJSON(t, h, "/api/monitor/v1/records?topic=security")
	for i, r := range recs {
		got := rvObjects(ans["data"], rvWithID(rvFmtID("auth-check", i)))
		if len(got) == 0 {
			t.Errorf("the security API does not list the %s record", r.env)
			continue
		}
		for _, g := range got {
			if sc, ok := g["scope"].(map[string]any); ok && sc["environment"] != r.env {
				t.Errorf("the %s record has environment %v in the API", r.env, sc["environment"])
			}
		}
	}
}
