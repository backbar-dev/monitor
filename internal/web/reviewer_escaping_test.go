package web

// Rule 6: every string from a record is text, and an evidence link is a link
// only when it is https://, with rel="noopener noreferrer".

import (
	"regexp"
	"strings"
	"testing"
)

const (
	rvHostileSubject = `<script>alert("subject")</script>`
	rvHostileMethod  = `x" onmouseover="alert(1)" data-x="`
	rvHostileLabel   = `<img src=x onerror=alert(2)>`
	rvHostileReason  = `</td></tr></table><script>alert(3)</script>`
	rvGoodURL        = "https://good.example.org/report?run=7&x=1"
)

// rvHostileLinks are evidence links that must never become anchors, with
// the text a reader should still see.
var rvHostileLinks = []string{
	"javascript:alert(4)",
	" JaVaScRiPt:alert(5)",
	"data:text/html,<script>alert(6)</script>",
	"evidence/run-7.json",
	"//evil.example.org/x",
	"http://plain.example.org/x",
	"vbscript:msgbox(7)",
	"https:/broken.example.org",
}

func rvHostileEvidence() []any {
	ev := []any{map[string]any{"label": rvHostileLabel, "url": rvGoodURL, "sha256": rvHash64("good")}}
	for i, u := range rvHostileLinks {
		ev = append(ev, map[string]any{"label": "Link number " + string(rune('A'+i)), "url": u, "sha256": rvHash64(u)})
	}
	return ev
}

func rvHostileSnap(t *testing.T) *rvSnap {
	s := rvNewSnap(t)
	rvServicesWithRelease(t, s, rvMonitorPublished)
	s.record(
		rvEvRecord("hostile-security", rvSet("subject", rvHostileSubject), rvSet("method", rvHostileMethod),
			rvSet("evidence", rvHostileEvidence()), rvSet("outcome", "unknown"), rvDel("counts"), rvSet("reason", rvHostileReason)),
		rvEvRecord("hostile-drill", rvSet("topic", "drill"), rvDel("category"), rvScopeEnv("drill", "none"),
			rvSet("subject", rvHostileSubject), rvSet("method", rvHostileMethod), rvSet("evidence", rvHostileEvidence()),
			rvSet("measures", []any{rvMeasure("restore_seconds", rvHostileLabel, "s", nil, "not measured", rvHostileReason)})),
		rvEvRecord("hostile-outside", rvSet("topic", "availability"), rvDel("category"),
			rvSet("subject", rvHostileSubject), rvSet("method", rvHostileMethod), rvSet("evidence", rvHostileEvidence())),
		rvEvRecord("hostile-bench", rvSet("topic", "benchmark"), rvDel("category"), rvScopeEnv("drill", "synthetic"),
			rvSet("subject", rvHostileSubject), rvSet("method", rvHostileMethod), rvSet("evidence", rvHostileEvidence())),
		func() map[string]any {
			c := rvCostRecord("hostile-cost", "2026-11", "vps", "ordinary", rvHostileSubject, 3.10, "USD")
			c["method"] = rvHostileMethod
			c["evidence"] = rvHostileEvidence()
			return c
		}(),
	)
	return s
}

var rvHrefRe = regexp.MustCompile(`(?i)\b(?:href|src|action|formaction|xlink:href)\s*=\s*"([^"]*)"`)
var rvHandlerAttrRe = regexp.MustCompile(`(?i)<[a-z][^>]*\son(?:error|mouseover|load|click)\s*=\s*["']?alert`)
var rvAnchorRe = regexp.MustCompile(`(?is)<a\b[^>]*>`)

func TestReviewerUntrustedStringsAreText(t *testing.T) {
	h := rvHostileSnap(t).server()
	pages := []string{"/monitor/security/", "/monitor/drills/", "/monitor/outside/", "/monitor/load/", "/monitor/costs/", "/monitor/timeline/",
		"/monitor/records/hostile-security/", "/monitor/records/hostile-drill/", "/monitor/records/hostile-outside/",
		"/monitor/records/hostile-bench/", "/monitor/records/hostile-cost/"}
	for _, path := range pages {
		page := rvBody(t, h, path)
		for _, raw := range []string{"<script>alert", "<img src=x", `" onmouseover="`, "</table><script>"} {
			if strings.Contains(page, raw) {
				t.Errorf("%s holds %q unescaped", path, raw)
			}
		}
		// An event handler inside a real tag. Escaped text such as
		// "&lt;img src=x onerror=alert(2)&gt;" is not a tag and is fine.
		if m := rvHandlerAttrRe.FindString(page); m != "" {
			t.Errorf("%s holds an event-handler attribute from a record: %q", path, m)
		}
		// html/template replaces an unsafe URL it was asked to put in an
		// attribute with #ZgotmplZ: that means the page tried to make it a
		// link, which rule 6 forbids.
		if strings.Contains(page, "ZgotmplZ") {
			t.Errorf("%s tried to put an unsafe URL in an attribute", path)
		}
		for _, m := range rvHrefRe.FindAllStringSubmatch(page, -1) {
			u := strings.TrimSpace(strings.ToLower(m[1]))
			for _, bad := range []string{"javascript:", "data:", "vbscript:", "evidence/run-7.json", "//evil.example.org", "http://plain.example.org", "https:/broken"} {
				if strings.HasPrefix(u, bad) || strings.Contains(u, bad) {
					t.Errorf("%s makes %q a link", path, m[1])
				}
			}
		}
		// The https link, wherever it is a link, carries rel.
		for _, a := range rvAnchorRe.FindAllString(page, -1) {
			if strings.Contains(a, "good.example.org") && !strings.Contains(a, `rel="noopener noreferrer"`) {
				t.Errorf("%s: the evidence link has no rel=\"noopener noreferrer\": %s", path, a)
			}
		}
	}

	// On the record page the subject is shown as text, the https link is a
	// link, and the other links are shown as text a reader can see.
	page := rvBody(t, h, "/monitor/records/hostile-security/")
	text := rvTextOf(rvMainOf(page))
	if !strings.Contains(text, rvHostileSubject) {
		t.Error("the record page does not show the subject as text")
	}
	if !strings.Contains(page, `href="https://good.example.org/report?run=7&amp;x=1"`) {
		t.Error("the record page does not link the https evidence")
	}
	for _, u := range []string{"javascript:alert(4)", "evidence/run-7.json", "http://plain.example.org/x"} {
		if !strings.Contains(text, u) {
			t.Errorf("the record page does not show %q as text", u)
		}
	}

	// The API is JSON, never sniffed as HTML, and escapes markup.
	for _, path := range []string{"/api/monitor/v1/records/hostile-security", "/api/monitor/v1/records?topic=security", "/api/monitor/v1/costs", "/api/monitor/v1/records?topic=drill"} {
		w := get(h, path)
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: %d %q %q", path, w.Code, w.Header().Get("Content-Type"), w.Header().Get("X-Content-Type-Options"))
		}
		if strings.Contains(w.Body.String(), "<script>") {
			t.Errorf("%s holds markup unescaped", path)
		}
	}
}
