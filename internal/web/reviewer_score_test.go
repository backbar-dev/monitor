package web

// Rule 5: no single score. The security page always lists all eight
// rvCategories, an empty one as not yet checked, and never adds anything up
// across them.

import (
	"regexp"
	"strings"
	"testing"
)

// rvCategories are the eight security rvCategories, each with words a reader
// would recognise it by.
var rvCategories = []struct {
	slug  string
	words []string
}{
	{"host-hardening", []string{"host-hardening", "host hardening", "hardening of the server", "server hardening"}},
	{"container-isolation", []string{"container-isolation", "container isolation", "isolation"}},
	{"authentication", []string{"authentication", "sign-in", "signing in"}},
	{"app-authorisation", []string{"app-authorisation", "authorisation", "who can see what"}},
	{"supply-chain", []string{"supply-chain", "supply chain"}},
	{"cryptographic-readiness", []string{"cryptographic", "cryptography", "encryption"}},
	{"secrets", []string{"secrets"}},
	{"recovery", []string{"recovery"}},
}

func TestReviewerAllEightCategoriesAlways(t *testing.T) {
	for _, withRecords := range []bool{false, true} {
		name := map[bool]string{false: "no records", true: "three categories checked"}[withRecords]
		t.Run(name, func(t *testing.T) {
			s := rvNewSnap(t)
			rvServicesWithRelease(t, s, rvMonitorPublished)
			checked := 0
			if withRecords {
				s.record(rvScoreRecords()...)
				checked = 3
			}
			h := s.server()
			page := rvMainOf(rvBody(t, h, "/security/"))
			text := rvTextOf(page)
			for _, c := range rvCategories {
				if !rvContainsFold(text, c.words...) {
					t.Errorf("the security page does not list %s", c.slug)
				}
			}
			if strings.Count(page, "<summary>Not yet checked</summary>") != 1 || strings.Count(page, `<div id="cat-`) != len(rvCategories)-checked {
				t.Errorf("expected one disclosure for %d unchecked categories", len(rvCategories)-checked)
			}
			ans := rvApiJSON(t, h, "/api/monitor/v1/records?topic=security")
			// If the API lists rvCategories, it lists all eight.
			if cats := rvObjects(ans["data"], func(m map[string]any) bool { _, ok := m["categories"]; return ok }); len(cats) > 0 {
				all := strings.Join(rvStrs(cats[0]["categories"]), " ")
				for _, c := range rvCategories {
					if !strings.Contains(all, c.slug) {
						t.Errorf("the security API's categories lack %s", c.slug)
					}
				}
			}
		})
	}
}

// rvScoreRecords are passes in three rvCategories with pass counts 17, 29 and
// 23, so any sum (46, 40, 52, 69) is recognisable.
func rvScoreRecords() []map[string]any {
	c := func(n int) map[string]any {
		return map[string]any{"pass": n, "fail": 0, "error": 0, "not_checked": 0, "not_applicable": 0, "accepted_exception": 0}
	}
	return []map[string]any{
		rvEvRecord("cat-host", rvSet("category", "host-hardening"), rvSet("counts", c(17))),
		rvEvRecord("cat-isolation", rvSet("category", "container-isolation"), rvSet("counts", c(29))),
		rvEvRecord("cat-signin", rvSet("category", "authentication"), rvSet("counts", c(23))),
	}
}

var (
	rvPercentRe = regexp.MustCompile(`\d+(?:\.\d+)?\s*%`)
	rvOutOfRe   = regexp.MustCompile(`(?i)\b\d+\s*(?:/|of|out of)\s*8\b|\bgrade\s+[A-F]\b|\b[A-F][+-]?\s+grade\b`)
	rvSumRe     = regexp.MustCompile(`(?:^|[^0-9.,:/-])(?:46|40|52|69)(?:$|[^0-9.,:/])`)
)

func TestReviewerNoSingleScore(t *testing.T) {
	s := rvNewSnap(t).record(rvScoreRecords()...)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	h := s.server()
	for _, path := range []string{"/security/", "/"} {
		text := rvTextOf(rvMainOf(rvBody(t, h, path)))
		if path == "/security/" {
			if m := rvPercentRe.FindString(text); m != "" {
				t.Errorf("%s shows a percentage %q", path, m)
			}
		}
		if m := rvOutOfRe.FindString(text); m != "" {
			t.Errorf("%s shows a score %q", path, m)
		}
		if m := rvSumRe.FindString(text); m != "" && path == "/security/" {
			t.Errorf("%s shows a sum of counts across categories %q", path, m)
		}
	}
	ans := rvApiJSON(t, h, "/api/monitor/v1/records?topic=security")
	for _, n := range []float64{46, 40, 52, 69} {
		if rvHasNumber(ans["data"], n) {
			t.Errorf("the security API holds %v, a sum across categories", n)
		}
	}
	for _, k := range rvStrs(ans["data"]) {
		if lk := strings.ToLower(k); strings.Contains(lk, "score") || strings.Contains(lk, "grade") || lk == "total" || strings.HasPrefix(lk, "overall") {
			t.Errorf("the security API has a field or value %q", k)
		}
	}
}
