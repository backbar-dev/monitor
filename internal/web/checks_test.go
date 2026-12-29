package web

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"path/filepath"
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
	first := listChecks(run, nil, q)
	if len(first.Sections) != 2 || first.Sections[1].Name != section || first.Sections[1].Count != 27 || first.CheckTotal != 26 || len(first.Rows) != 25 || first.Rows[0].Index != 27 || first.Rows[24].Index != 26 {
		t.Fatalf("unexpected section, order or count: %+v", first)
	}
	follow := func(link string) checkList {
		t.Helper()
		u, err := url.Parse(link)
		if err != nil || u.Path != "/assurance/"+run.Suite+"/"+run.RunID+"/" || u.Query().Get("q") != "mount" || u.Query().Get("section") != section {
			t.Fatalf("lost filter in %q", link)
		}
		return listChecks(run, nil, u.Query())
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
	if out := listChecks(run, nil, q); !out.MissingRule || out.Rule != nil {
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

func auditWithCatalogue(t *testing.T, run evidence.Run, cat any) http.Handler {
	t.Helper()
	ref := "catalogue/" + run.Suite + ".json"
	snap := rvNewSnap(t)
	index := rvJSONOf(t, snap.files["assurance/index.json"])
	for _, v := range index["suites"].([]any) {
		item := v.(map[string]any)
		if item["suite"] == run.Suite {
			item["catalogue"] = ref
			item["next_due"] = "2026-12-13T10:31:05Z"
		}
	}
	snap.put("assurance/index.json", index)
	dir := snap.put("assurance/"+run.Suite+"/"+run.RunID+".json", run).write()
	writeOptionalDocuments(t, filepath.Join(dir, "snapshots", reviewerSnapID), map[string]any{ref: cat})
	return newServer(t, Site{}, opts{dir: dir})
}

func TestEarlierCISExceptionOutsideCurrentProfile(t *testing.T) {
	const suite = "cis-host"
	const id = suite + "-2026-12-06T10-31-05Z-012345"
	const path = "/assurance/" + suite + "/" + id + "/"
	run := evidence.Run{Schema: evidence.Schema, Kind: evidence.KindAssuranceRun, Suite: suite, RunID: id, Outcome: "completed",
		Counts:  evidence.Counts{AcceptedException: 1},
		Results: []evidence.Result{{ID: "media", Title: "Media access", Result: "accepted_exception", Exception: &evidence.Exception{Reason: "Earlier exception."}}}}
	cat := evidence.Catalogue{Schema: evidence.Schema, Kind: "check catalogue", Suite: suite, Version: "2",
		Source:  evidence.CatalogueSource{Name: "Fixture", Notice: "Fixture notice"},
		LeftOut: []evidence.OmittedRule{{ID: "media", Reason: "No removable media."}, {ID: "serial", Reason: "No serial ports."}}}
	h := auditWithCatalogue(t, run, cat)
	omissions := rvMainOf(rvBody(t, h, path+"?view=omitted"))
	if strings.Count(omissions, `href="`+path+`?rule=1"`) != 1 || strings.Contains(omissions, "Earlier exception.") || strings.Contains(omissions, "They have no result") {
		t.Error("the current reference should link to the dated entry without treating it as a current result")
	}
	detail := rvTextOf(rvMainOf(rvBody(t, h, path+"?rule=1&result=accepted_exception")))
	for _, want := range []string{"Older CIS reports", "Rule 1 of 1", "Media access", "Earlier exception.", "Outside the current profile", "No removable media."} {
		if !strings.Contains(detail, want) {
			t.Errorf("earlier entry missing %q", want)
		}
	}
}

func TestAuditCatalogue(t *testing.T) {
	const suite = "container-policy"
	const id = suite + "-2026-12-06T10-31-05Z-012345"
	const path = "/assurance/" + suite + "/" + id + "/"
	run := evidence.Run{Schema: evidence.Schema, Kind: evidence.KindAssuranceRun, Suite: suite, RunID: id, Outcome: "completed", TestedOn: "this server",
		Missing: []evidence.MissingField{{Field: "started", Reason: "Start was not captured."}},
		Counts:  evidence.Counts{Pass: 1, Fail: 1},
		Results: []evidence.Result{
			{ID: "root", Service: "api", Result: "pass", Detail: "read-only"},
			{ID: "root", Service: "worker", Result: "fail", Detail: "writeable"},
		}}
	cat := map[string]any{
		"schema": evidence.Schema, "kind": "check catalogue", "suite": suite, "version": "2",
		"source":   map[string]any{"name": "Fixture", "licence": "Example licence", "notice": "Fixture notice <only>", "url": "https://example.org/reference"},
		"sections": map[string]any{"5": "Containers", "5.1": "Storage"},
		"checks":   map[string]any{"root": map[string]any{"section": "5.1", "title": "Root file system", "requires": "Use a read-only root.", "why": "Avoid unexpected writes.", "met_by": "switched off", "met_by_text": "The profile leaves this off.", "fix": "Check the image settings.", "other": "unpublished"}},
		"left_out": []any{map[string]any{"id": "hardware", "title": "Test switch", "section": "6", "reason": "There is no switch."}},
	}
	h := auditWithCatalogue(t, run, cat)
	body := rvBody(t, h, path+"?section=5&result=fail")
	for _, want := range []string{"5 · Containers (2)", "5.1 · Storage (2)", "Root file system", "worker", "Rules outside the current profile (1)", "Fixture notice &lt;only&gt;", "?download=json"} {
		if !strings.Contains(body, want) {
			t.Errorf("list missing %q", want)
		}
	}
	if !strings.Contains(rvBody(t, h, "/assurance/"), "Next check due") {
		t.Error("missing due time")
	}
	detail := rvTextOf(rvMainOf(rvBody(t, h, path+"?rule=2&q=unexpected")))
	for _, want := range []string{"Rule 1 of 2", "Root file system", "Service worker", "Finding writeable", "Use a read-only root.", "Avoid unexpected writes.", "How the current profile handles this rule", "This setting is switched off on this server.", "The profile leaves this off.", "Check the image settings.", "Fixture notice <only>", "Start was not captured.", "Tested on this server."} {
		if !strings.Contains(detail, want) {
			t.Errorf("detail missing %q", want)
		}
	}
	omitted := rvMainOf(rvBody(t, h, path+"?view=omitted&result=fail&q=switch"))
	if !strings.Contains(omitted, "There is no switch.") || strings.Contains(omitted, "Root file system") || strings.Contains(omitted, `id="check-result"`) {
		t.Error("mixed omissions with measured results")
	}
	answer := get(h, path+"?download=json&result=fail&section=5")
	var download struct {
		Run       evidence.Run        `json:"run"`
		Reference *evidence.Catalogue `json:"catalogue"`
	}
	if err := json.Unmarshal(answer.Body.Bytes(), &download); err != nil {
		t.Fatal(err)
	}
	if answer.Code != 200 || !strings.HasPrefix(answer.Header().Get("Content-Disposition"), "attachment;") || answer.Header().Get("ETag") != "" || strings.Contains(answer.Body.String(), "unpublished") || strings.Contains(answer.Body.String(), `"expected":`) || len(download.Run.Results) != 2 || download.Run.Results[0].Service != "api" || download.Run.Results[1].Service != "worker" || download.Reference == nil || len(download.Reference.LeftOut) != 1 || download.Reference.Source.Notice != "Fixture notice <only>" {
		t.Error("download must contain the unfiltered results, omissions and notice, using only supported fields")
	}
}

func TestAppContainerChecks(t *testing.T) {
	const suite = "container-policy"
	const id = "container-policy-2026-12-06T10-40-00Z-abcdef"
	const path = "/assurance/" + suite + "/" + id + "/"
	snap := rvNewSnap(t)
	services := rvJSONOf(t, snap.files["services.json"])
	for _, item := range services["apps"].([]any) {
		a := item.(map[string]any)
		if a["name"] == "monitor" {
			a["containers"] = []evidence.ServiceContainer{{Service: "api", Main: true}, {Service: "api"}, {Service: "other"}}
		}
	}
	snap.put("services.json", services)
	index := rvJSONOf(t, snap.files["assurance/index.json"])
	counts := evidence.Counts{Pass: 1, Fail: 1}
	for _, item := range index["suites"].([]any) {
		s := item.(map[string]any)
		if s["suite"] == suite {
			ref := evidence.RunRef{RunID: id, Outcome: "completed", Counts: counts}
			s["last_success"] = ref
			s["runs"] = []evidence.RunRef{ref}
		}
	}
	snap.put("assurance/index.json", index)
	run := evidence.Run{Schema: evidence.Schema, Kind: evidence.KindAssuranceRun, Suite: suite, RunID: id, Outcome: "completed", Counts: counts,
		Results: []evidence.Result{
			{ID: "disk", Title: "Mount", Service: "api-worker", Result: "fail", Detail: "Writable"},
			{ID: "disk", Title: "Mount", Service: "api", Result: "pass", Detail: "Read only"},
		}}
	h := snap.put(strings.Trim(path, "/")+".json", run).server()
	app := rvBody(t, h, "/services/monitor/")
	target := path + "?service=api"
	if strings.Count(app, `href="`+target+`"`) != 1 || strings.Contains(app, path+"?service=other") || strings.Contains(app, path+"?service=api-worker") {
		t.Fatal("link only to a published check of this app's actual service, once")
	}
	all := rvBody(t, h, target)
	if !strings.Contains(all, `value="api" selected`) || strings.Contains(all, "Writable") || !strings.Contains(all, `change from:#check-service`) {
		t.Fatal("missing selected service")
	}
	part := do(h, "GET", target+"&result=pass", map[string]string{"HX-Request": "true", "HX-Target": "check-results"})
	htmlBody := part.Body.String()
	if !strings.Contains(htmlBody, "Read only") || strings.Contains(htmlBody, "Writable") || strings.Contains(htmlBody, "<form") {
		t.Fatal("the service filter included a worker or replaced the controls")
	}
	match := regexp.MustCompile(`id="rule-2" href="([^"]+)"`).FindStringSubmatch(htmlBody)
	if len(match) != 2 {
		t.Fatal("missing rule link")
	}
	detail := rvBody(t, h, html.UnescapeString(match[1]))
	if !strings.Contains(detail, `?result=pass&amp;service=api#rule-2`) || !strings.Contains(detail, "Service <strong>api</strong>") {
		t.Fatal("lost service or result on return")
	}
	missing := rvBody(t, h, path+"?service=unknown")
	if !strings.Contains(missing, "This service is missing") || strings.Contains(missing, "id=\"rule-") {
		t.Fatal("an absent service broadened the results")
	}
}

func TestGatewayRunLocation(t *testing.T) {
	const id = "gateway-2026-12-06T10-31-05Z-012345"
	run := evidence.Run{Schema: evidence.Schema, Kind: evidence.KindAssuranceRun, Suite: "gateway", RunID: id, Outcome: "completed", TestedOn: "GitHub", URL: "https://example.org/run", Results: []evidence.Result{{ID: "g1", Result: "pass", URL: "https://example.org/step"}}}
	path := "assurance/gateway/" + id
	h := rvNewSnap(t).put(path+".json", run).server()
	for _, q := range []string{"", "?rule=1"} {
		body := rvBody(t, h, "/"+path+"/"+q)
		if !strings.Contains(body, "Tested on GitHub, not on this server.") || !strings.Contains(body, run.URL) || (q != "" && !strings.Contains(body, run.Results[0].URL)) {
			t.Error("missing test location or source link")
		}
	}
}

func TestChangesOpenTheRightServiceAndRun(t *testing.T) {
	const suite = "container-policy"
	const old = "container-policy-2026-12-05T10-40-00Z-123456"
	const latest = "container-policy-2026-12-06T10-40-00Z-abcdef"
	snap := rvNewSnap(t)
	write := func(id string, results ...evidence.Result) evidence.RunRef {
		path := "assurance/" + suite + "/" + id + ".json"
		snap.put(path, evidence.Run{Schema: evidence.Schema, Kind: evidence.KindAssuranceRun, Suite: suite, RunID: id, Outcome: "completed", Results: results})
		return evidence.RunRef{RunID: id, Outcome: "completed", Path: path}
	}
	row := func(name, result string) evidence.Result {
		return evidence.Result{ID: "disk", Title: "Mount", Service: name, Result: result}
	}
	prev := write(old, row("register", "fail"), row("retired", "pass"), row("bookings", "pass"))
	cur := write(latest, row("bookings", "pass"), row("register", "pass"), row("requests", "fail"))
	index := rvJSONOf(t, snap.files["assurance/index.json"])
	for _, item := range index["suites"].([]any) {
		s := item.(map[string]any)
		if s["suite"] != suite {
			continue
		}
		s["runs"] = []evidence.RunRef{cur, prev}
		s["last_success"] = cur
		s["change"] = map[string]any{
			"since_run_id": old,
			"changed":      []any{map[string]any{"id": "disk", "service": "register", "title": "Mount", "was": "fail", "now": "pass"}},
			"added":        []any{map[string]any{"id": "disk", "service": "requests", "title": "Mount", "now": "fail"}, map[string]any{"id": "disk", "title": "Unattributed finding", "now": "fail"}},
			"removed":      []any{map[string]any{"id": "disk", "service": "retired", "title": "Mount", "was": "pass"}},
		}
	}
	h := snap.put("assurance/index.json", index).server()
	body := rvBody(t, h, "/assurance/")
	if strings.Contains(body, "Unattributed finding") || !strings.Contains(body, "Some changes have no service name") {
		t.Error("unscoped container change looks like a confirmed finding")
	}
	for _, tc := range []struct{ run, service, index string }{{latest, "register", "2"}, {latest, "requests", "3"}, {old, "retired", "2"}} {
		link := "/assurance/" + suite + "/" + tc.run + "/?rule=" + tc.index + "&service=" + tc.service
		if !strings.Contains(body, `href="`+html.EscapeString(link)+`">Mount · `+tc.service+`</a>`) {
			t.Errorf("expected link to %s", link)
		}
		detail := rvTextOf(rvMainOf(rvBody(t, h, link)))
		if !strings.Contains(detail, "Service "+tc.service) || !strings.Contains(detail, "Rule 1 of 1") {
			t.Errorf("wrong service for %s", link)
		}
	}
}
