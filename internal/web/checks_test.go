package web

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/backbar-dev/monitor/internal/evidence"
)

// The same check can run against multiple containers. The failure at the
// end of this file sorts first. Links must identify the right occurrence
// and return to its filtered page, including across the page boundary.
func TestCheckNavigation(t *testing.T) {
	run := &evidence.Run{Suite: "container-policy", RunID: "container-policy-2026-12-29T01-02-03Z-abcdef"}
	const section = "Disk & network"
	for i := 0; i < 27; i++ {
		run.Results = append(run.Results, evidence.Result{ID: "repeat", Title: fmt.Sprintf("Mount %d", i), Section: section, Result: "pass"})
	}
	run.Results[0].Section = "Other"
	run.Results[1].Title = "Unrelated"
	run.Results[26].Result = "fail"
	run.Results = append(run.Results, evidence.Result{ID: "repeat", Title: "Mount 27", Section: section, Result: "pass"})
	q := url.Values{"q": {"mount"}, "section": {section}}
	first := listChecks(run, q)
	if len(first.Sections) != 2 || first.Sections[1].Name != section || first.Sections[1].Count != 27 || first.CheckTotal != 26 || len(first.Rows) != 25 || first.Rows[0].Index != 27 || first.Rows[24].Index != 26 {
		t.Fatalf("unexpected section, order or count: %+v", first)
	}
	follow := func(link string) checkList {
		t.Helper()
		u, err := url.Parse(link)
		if err != nil || u.Path != "/assurance/"+run.Suite+"/"+run.RunID+"/" || u.Query().Get("q") != "mount" || u.Query().Get("section") != section {
			t.Fatalf("lost filter in %q", link)
		}
		return listChecks(run, u.Query())
	}
	if row := follow(first.Rows[0].Link).Rule; row == nil || row.Previous != "" || row.Position != 1 {
		t.Fatal("wrong first rule")
	}
	row := follow(first.Rows[24].Link).Rule
	if row == nil || row.Position != 25 || row.Check != &run.Results[25] || !strings.HasSuffix(row.Back, "#rule-26") || strings.Contains(row.Back, "page=2") {
		t.Fatal("wrong page one return")
	}
	last := follow(row.Next).Rule
	if last == nil || last.Next != "" || last.Position != 26 || last.Check != &run.Results[27] || !strings.HasSuffix(last.Back, "#rule-28") {
		t.Fatal("wrong last rule")
	}
	if back := follow(last.Back); len(back.Rows) != 1 || back.Rows[0].Index != 28 || back.CheckPrevious == "" {
		t.Fatal("return did not restore page two")
	}
	if prev := follow(last.Previous).Rule; prev == nil || prev.Check != row.Check {
		t.Fatal("wrong previous rule")
	}
	q.Set("rule", "1")
	if out := listChecks(run, q); !out.MissingRule || out.Rule != nil {
		t.Fatal("linked to a result outside the filter")
	}
}

func TestAuditWalk(t *testing.T) {
	suite, id := firstRun(t)
	path := "/assurance/" + suite + "/" + id + "/"
	snap := rvNewSnap(t)
	key := "assurance/" + suite + "/" + id + ".json"
	run := rvJSONOf(t, snap.files[key])
	run["results"] = []evidence.Result{
		{ID: "logs", Title: "Store event logs", Section: "Files & logs", Result: "accepted_exception", Underlying: "fail", Detail: "External store", Exception: &evidence.Exception{Reason: "Events go to another service."}},
		{ID: "disk", Title: "Check disk usage", Section: "Files & logs", Result: "fail"},
	}
	run["counts"] = evidence.Counts{Fail: 1, AcceptedException: 1}
	h := snap.put(key, run).server()
	u := path + "?result=accepted_exception&section=Files+%26+logs&q=events"
	page := rvBody(t, h, u)
	if !strings.Contains(page, `value="Files &amp; logs" selected`) || !strings.Contains(page, `id="check-section"`) {
		t.Fatal("missing selected section")
	}
	part := do(h, "GET", u, map[string]string{"HX-Request": "true", "HX-Target": "check-results"})
	if part.Code != 200 || strings.Contains(part.Body.String(), "<form") || strings.Contains(part.Body.String(), "Check disk usage") {
		t.Fatal("filtered fragment included unrelated results or controls")
	}
	link := regexp.MustCompile(`id="rule-1" href="([^"]+)"`).FindStringSubmatch(part.Body.String())
	if len(link) != 2 {
		t.Fatal("missing link to exception")
	}
	detail := html.UnescapeString(rvMainOf(rvBody(t, h, html.UnescapeString(link[1]))))
	for _, want := range []string{"Rule 1 of 1", "Store event logs", "Underlying result", "External store", "Events go to another service.", "Back to results", "result=accepted_exception", "section=Files+%26+logs", "q=events", "#rule-1"} {
		if !strings.Contains(detail, want) {
			t.Errorf("missing %q on rule", want)
		}
	}
	if strings.Contains(detail, "Next rule") || strings.Contains(detail, "Check disk usage") {
		t.Fatal("left the exception filter")
	}
}
