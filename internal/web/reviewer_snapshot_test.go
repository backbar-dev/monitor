package web

// The reviewer's helpers for the evidence-record pages (C15 to C19). Each
// test builds its own snapshot folder in t.TempDir(): the fixture's files,
// with files added or replaced, a manifest that hashes and sizes every file,
// and the current link. The tests assert only on what a reader sees: page
// HTML and API JSON.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

const reviewerSnapID = "2026-12-06T21-45-43Z"

// reviewerNow is the default request time: twenty seconds rvAfter the
// fixture's snapshot, so the snapshot as a whole is fresh.
var reviewerNow = fixtureGen.Add(20 * time.Second)

// rvSnap is a snapshot folder under construction.
type rvSnap struct {
	t     *testing.T
	files map[string][]byte
	// records are written as records/<id>.json and listed in the index,
	// unless noIndex is rvSet or the test writes its own index.
	records []map[string]any
	noIndex bool
	// extra manifest entries, for paths the test lists without a file, or
	// lists with a deliberately wrong hash or size.
	extra []evidence.ManifestFile
	// fileNames maps a record's id to the file name it is written under, so
	// a test can write a record whose id differs from its name.
	fileNames map[string]string
}

// rvNewSnap starts from a copy of the fixture snapshot's files (without its
// manifest).
func rvNewSnap(t *testing.T) *rvSnap {
	t.Helper()
	s := &rvSnap{t: t, files: map[string][]byte{}, fileNames: map[string]string{}}
	src := filepath.Join(fixtureDir, "snapshots", reviewerSnapID)
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		rel = filepath.ToSlash(rel)
		if rel == "manifest.json" {
			return nil
		}
		data, err := os.ReadFile(p)
		s.files[rel] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// put sets a file: bytes as given, anything else encoded as JSON.
func (s *rvSnap) put(path string, v any) *rvSnap {
	s.t.Helper()
	if b, ok := v.([]byte); ok {
		s.files[path] = b
		return s
	}
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		s.t.Fatal(err)
	}
	s.files[path] = b
	return s
}

// record adds evidence or cost records.
func (s *rvSnap) record(rs ...map[string]any) *rvSnap {
	s.records = append(s.records, rs...)
	return s
}

// write lays the folder out and returns its path.
func (s *rvSnap) write() string {
	s.t.Helper()
	files := map[string][]byte{}
	for k, v := range s.files {
		files[k] = v
	}
	if len(s.records) > 0 {
		var entries []map[string]any
		for _, r := range s.records {
			id, _ := r["id"].(string)
			name := id
			if n, ok := s.fileNames[id]; ok {
				name = n
			}
			path := "records/" + name + ".json"
			b, err := json.MarshalIndent(r, "", " ")
			if err != nil {
				s.t.Fatal(err)
			}
			files[path] = b
			entries = append(entries, map[string]any{
				"id": id, "schema": r["schema"], "topic": r["topic"], "category": r["category"],
				"path": path, "observed_at": r["observed_at"], "outcome": r["outcome"],
			})
		}
		if _, own := files["records/index.json"]; !own && !s.noIndex {
			b, _ := json.MarshalIndent(map[string]any{
				"schema": evidence.Schema, "kind": "evidence records",
				"generated_at": fixtureGen.Format(time.RFC3339), "status": "collected",
				"records": entries, "refused": 0,
			}, "", " ")
			files["records/index.json"] = b
		}
	}
	dir := s.t.TempDir()
	snapDir := filepath.Join(dir, "snapshots", reviewerSnapID)
	var man []evidence.ManifestFile
	for rel, data := range files {
		p := filepath.Join(snapDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			s.t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			s.t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		man = append(man, evidence.ManifestFile{Path: rel, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data))})
	}
	man = append(man, s.extra...)
	sort.Slice(man, func(i, j int) bool { return man[i].Path < man[j].Path })
	mb, _ := json.MarshalIndent(evidence.Manifest{
		Schema: evidence.ManifestSchema, Kind: "manifest", RunSchema: evidence.Schema,
		GeneratedAt: fixtureGen.Format(time.RFC3339), Collector: "monitor-collector 0.2.0", Files: man,
	}, "", " ")
	if err := os.WriteFile(filepath.Join(snapDir, "manifest.json"), mb, 0o644); err != nil {
		s.t.Fatal(err)
	}
	if err := os.Symlink("snapshots/"+reviewerSnapID, filepath.Join(dir, "current")); err != nil {
		s.t.Fatal(err)
	}
	return dir
}

// server writes the folder and serves it, at reviewerNow unless a time is
// given.
func (s *rvSnap) server(now ...time.Time) http.Handler {
	s.t.Helper()
	at := reviewerNow
	if len(now) > 0 {
		at = now[0]
	}
	return newServer(s.t, Site{}, opts{dir: s.write(), now: at})
}

// ---- Record builders ----

// rvMetricJSON is a collector metric.
func rvMetricJSON(value any, unit, status, reason string) map[string]any {
	m := map[string]any{"value": value, "unit": unit, "status": status, "source": "reviewer fixture"}
	if status == "measured" {
		m["measured_at"] = fixtureGen.Format(time.RFC3339)
	}
	if reason != "" {
		m["reason"] = reason
	}
	return m
}

func rvHash64(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// rvEvRecord is an honest backbar.evidence/1 pass record, observed fifteen
// minutes before the snapshot, current for a day, for the deployed monitor
// release. Changes are applied in order.
func rvEvRecord(id string, changes ...func(map[string]any)) map[string]any {
	r := map[string]any{
		"schema":      "backbar.evidence/1",
		"id":          id,
		"subject":     "Subject of " + id,
		"source":      map[string]any{"kind": "tool", "name": "reviewer-fixture", "version": "1.0.0"},
		"observed_at": "2026-12-06T21:30:00Z",
		"scope":       map[string]any{"kind": "host", "name": "demonstration server", "environment": "production", "traffic": "none"},
		"release":     map[string]any{"component": "monitor", "version": "0.2.0", "commit": "0123456789abcdef0123456789abcdef01234567", "image_digest": "sha256:abcdefabcdef" + strings.Repeat("0", 52)},
		"outcome":     "pass",
		"method":      "Method for " + id + ".",
		"counts":      map[string]any{"pass": 3, "fail": 0, "error": 0, "not_checked": 0, "not_applicable": 0, "accepted_exception": 0},
		"freshness":   map[string]any{"limit_seconds": 86400},
		"evidence":    []any{map[string]any{"label": "Report for " + id, "url": "https://evidence.example.org/" + id, "sha256": rvHash64(id)}},
		"topic":       "security",
		"category":    "host-hardening",
	}
	for _, c := range changes {
		c(r)
	}
	return r
}

func rvSet(k string, v any) func(map[string]any) { return func(r map[string]any) { r[k] = v } }

func rvDel(k string) func(map[string]any) { return func(r map[string]any) { delete(r, k) } }

func rvScopeEnv(env, traffic string) func(map[string]any) {
	return func(r map[string]any) {
		r["scope"] = map[string]any{"kind": "host", "name": "the club's sign-in service", "environment": env, "traffic": traffic}
	}
}

func rvFailed(failCount int, reason string) func(map[string]any) {
	return func(r map[string]any) {
		r["outcome"] = "fail"
		r["reason"] = reason
		r["counts"] = map[string]any{"pass": 1, "fail": failCount, "error": 0, "not_checked": 0, "not_applicable": 0, "accepted_exception": 0}
	}
}

func rvMeasure(name, label, unit string, value any, status, reason string) map[string]any {
	m := map[string]any{"name": name, "label": label, "unit": unit, "value": value, "status": status}
	if reason != "" {
		m["reason"] = reason
	}
	return m
}

// rvCostRecord is a backbar.cost/1 line. amount nil makes it not recorded.
func rvCostRecord(id, period, line, ledger, subject string, amount any, currency string) map[string]any {
	r := map[string]any{
		"schema": "backbar.cost/1", "id": id, "period": period, "line": line, "ledger": ledger,
		"subject": subject, "method": "Read from the provider's invoice.",
		"source": map[string]any{"kind": "invoice", "name": "reviewer-fixture", "version": "1.0.0"},
	}
	if amount == nil {
		r["status"] = "not recorded"
		r["amount"] = nil
		r["currency"] = nil
		r["basis"] = "not recorded"
		r["reason"] = "The provider has not yet sent the invoice for this month."
		r["observed_at"] = nil
		return r
	}
	r["status"] = "recorded"
	r["amount"] = amount
	r["currency"] = currency
	r["basis"] = "invoice"
	r["observed_at"] = "2026-12-01T00:00:00Z"
	r["evidence"] = []any{map[string]any{"label": "Invoice", "withheld": "The invoice names the account holder."}}
	r["freshness"] = map[string]any{"historical": true}
	return r
}

// ---- Collector files ----

// rvServicesWithRelease is the fixture's services.json with the new fields:
// monitor's deployed revision is 0123456789ab and its memory limit is not
// rvSet; website's revision is 5555aaaa5555.
func rvServicesWithRelease(t *testing.T, s *rvSnap, monitorVersion map[string]any) {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal(s.files["services.json"], &v); err != nil {
		t.Fatal(err)
	}
	for _, a := range v["apps"].([]any) {
		app := a.(map[string]any)
		app["started_at"] = "2026-12-05T02:15:00Z"
		app["declaration"] = map[string]any{"status": "declared", "reason": "", "schema": 1, "data_class": "none",
			"outbound": []any{"api.example.org"}, "smtp": false, "roles": 2, "member_groups": 1, "public_paths": 3, "webhooks": 0}
		app["limits"] = map[string]any{
			"memory_mib": rvMetricJSON(256, "MiB", "measured", ""), "pids": rvMetricJSON(128, "processes", "measured", ""),
			"read_only_root": true, "no_new_privileges": true, "all_capabilities_dropped": true,
		}
		switch app["name"] {
		case "monitor":
			app["version"] = monitorVersion
			app["limits"].(map[string]any)["memory_mib"] = rvMetricJSON(nil, "MiB", "not set", "The container has no memory limit.")
		case "website":
			app["version"] = map[string]any{"status": "published", "revision": "5555aaaa5555", "image": "sha256:5555bbbb5555"}
		default:
			app["version"] = map[string]any{"status": "unknown", "revision": nil, "image": nil, "reason": "The image carries no revision label."}
		}
	}
	s.put("services.json", v)
}

var rvMonitorPublished = map[string]any{"status": "published", "revision": "0123456789ab", "image": "sha256:abcdefabcdef"}

// ---- Reading answers ----

func rvBody(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	w := get(h, path)
	if w.Code != http.StatusOK {
		t.Fatalf("%s answered %d", path, w.Code)
	}
	return w.Body.String()
}

// rvApiJSON fetches an API answer and decodes it.
func rvApiJSON(t *testing.T, h http.Handler, path string) map[string]any {
	t.Helper()
	w := get(h, path)
	if w.Code != http.StatusOK {
		t.Fatalf("%s answered %d", path, w.Code)
	}
	var v map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if v["data"] == nil {
		t.Fatalf("%s has no data (problem %v)", path, v["snapshot"])
	}
	return v
}

var (
	rvScriptRe = regexp.MustCompile(`(?is)<(script|style)\b.*?</(script|style)>`)
	rvTagRe    = regexp.MustCompile(`(?s)<[^>]*>`)
	rvSpaceRe  = regexp.MustCompile(`\s+`)
)

// rvTextOf is what a reader reads: tags removed, entities decoded.
func rvTextOf(page string) string {
	page = rvScriptRe.ReplaceAllString(page, " ")
	page = rvTagRe.ReplaceAllString(page, " ")
	return strings.TrimSpace(rvSpaceRe.ReplaceAllString(html.UnescapeString(page), " "))
}

// rvMainOf is the page's main element, without the masthead and footer.
func rvMainOf(page string) string {
	i := strings.Index(page, "<main")
	j := strings.LastIndex(page, "</main>")
	if i < 0 || j < i {
		return page
	}
	return page[i:j]
}

// rvAfter is up to n characters of reader text rvAfter the first occurrence of
// marker, or "" when the marker is not on the page.
func rvAfter(text, marker string, n int) string {
	i := strings.Index(text, marker)
	if i < 0 {
		return ""
	}
	rest := text[i+len(marker):]
	if len(rest) > n {
		rest = rest[:n]
	}
	return rest
}

// rvAfterUntil is like rvAfter, cut at the first of the stop markers, so the
// window never runs into the next row or rvMeasure.
func rvAfterUntil(text, marker string, n int, stops ...string) string {
	w := rvAfter(text, marker, n)
	for _, s := range stops {
		if i := strings.Index(w, s); i >= 0 {
			w = w[:i]
		}
	}
	return w
}

func rvContainsFold(s string, any ...string) bool {
	ls := strings.ToLower(s)
	for _, a := range any {
		if strings.Contains(ls, strings.ToLower(a)) {
			return true
		}
	}
	return false
}

// rvZeroRe finds a zero shown as a figure: "0", "0.00", "$0.00", "0%",
// "0 ms", "0 requests", but not the 0 inside 10, 2026-12-06, 21:05 or a hex
// release.
var rvZeroRe = regexp.MustCompile(`(?:^|[^0-9A-Za-z.,:/-])0(?:\.0+)?(?:$|[^0-9A-Za-z.,:/])`)

func rvHasZero(s string) bool { return rvZeroRe.MatchString(s) }

// rvRowsOf returns each table row's HTML.
var rvRowRe = regexp.MustCompile(`(?is)<tr\b.*?</tr>`)

func rvRowsOf(page string) []string { return rvRowRe.FindAllString(page, -1) }

// rvBlocksOf returns each table and each SVG chart on the page.
var rvBlockRe = regexp.MustCompile(`(?is)<table\b.*?</table>|<svg\b[^>]*role="img".*?</svg>|<figure\b.*?</figure>`)

func rvBlocksOf(page string) []string { return rvBlockRe.FindAllString(page, -1) }

// The success style: a class token ok or success, a token ending --ok or
// --success, or the check icon. The snapshot's own freshness line, which
// uses the check icon when the whole snapshot is fresh, is removed first.
var (
	rvClassRe     = regexp.MustCompile(`class="([^"]*)"`)
	rvCheckIcon   = "M5 13l4 4L19 7"
	rvFreshLineRe = regexp.MustCompile(`(?s)<p class="freshness freshness--fresh">.*?</p>`)
)

func rvSuccessStyled(fragment string) bool {
	fragment = rvFreshLineRe.ReplaceAllString(fragment, "")
	if strings.Contains(fragment, rvCheckIcon) {
		return true
	}
	for _, m := range rvClassRe.FindAllStringSubmatch(fragment, -1) {
		for _, tok := range strings.Fields(m[1]) {
			if tok == "ok" || tok == "success" || strings.HasSuffix(tok, "--success") || strings.HasSuffix(tok, "--ok") || strings.HasSuffix(tok, "-ok") {
				return true
			}
		}
	}
	return false
}

// ---- Walking JSON ----

// rvObjects returns every JSON object in v for which keep is true.
func rvObjects(v any, keep func(map[string]any) bool) []map[string]any {
	var out []map[string]any
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if keep(x) {
				out = append(out, x)
			}
			for _, c := range x {
				walk(c)
			}
		case []any:
			for _, c := range x {
				walk(c)
			}
		}
	}
	walk(v)
	return out
}

func rvWithID(id string) func(map[string]any) bool {
	return func(m map[string]any) bool { return m["id"] == id }
}

// rvNumbers returns every number anywhere in v.
func rvNumbers(v any) []float64 {
	var out []float64
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case float64:
			out = append(out, x)
		case map[string]any:
			for _, c := range x {
				walk(c)
			}
		case []any:
			for _, c := range x {
				walk(c)
			}
		}
	}
	walk(v)
	return out
}

func rvHasNumber(v any, want float64) bool {
	for _, n := range rvNumbers(v) {
		if n > want-0.0001 && n < want+0.0001 {
			return true
		}
	}
	return false
}

// rvStrs returns every string anywhere in v, keys included.
func rvStrs(v any) []string {
	var out []string
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case string:
			out = append(out, x)
		case map[string]any:
			for k, c := range x {
				out = append(out, k)
				walk(c)
			}
		case []any:
			for _, c := range x {
				walk(c)
			}
		}
	}
	walk(v)
	return out
}

// rvCheckNullUnlessMeasured asserts the metric rule over a whole answer: any
// object with both a value and a status has a non-null value only when the
// status is measured, and a measured one always has a number.
func rvCheckNullUnlessMeasured(t *testing.T, where string, v any) {
	t.Helper()
	for _, m := range rvObjects(v, func(m map[string]any) bool {
		_, hasV := m["value"]
		_, hasS := m["status"]
		return hasV && hasS
	}) {
		status, _ := m["status"].(string)
		if status == "measured" {
			if _, ok := m["value"].(float64); !ok {
				t.Errorf("%s: a measured value without a number: %v", where, m)
			}
		} else if m["value"] != nil {
			t.Errorf("%s: status %q with value %v", where, status, m["value"])
		}
	}
}

// rvRefused asserts that the snapshot was not served: the API has no data and
// the overview says the evidence could not be verified.
func rvRefused(t *testing.T, h http.Handler, why string) {
	t.Helper()
	var ans map[string]any
	json.Unmarshal(get(h, "/api/monitor/v1/summary").Body.Bytes(), &ans)
	if ans["data"] != nil {
		t.Errorf("%s: the snapshot was served", why)
	}
	if p := get(h, "/monitor/").Body.String(); !strings.Contains(p, "could not be verified") {
		t.Errorf("%s: the overview does not say the evidence could not be verified", why)
	}
}

// rvAccepted asserts the snapshot was served.
func rvAccepted(t *testing.T, h http.Handler, why string) {
	t.Helper()
	var ans map[string]any
	json.Unmarshal(get(h, "/api/monitor/v1/summary").Body.Bytes(), &ans)
	if ans["data"] == nil {
		t.Fatalf("%s: the snapshot was refused: %v", why, ans["snapshot"])
	}
}

func rvFmtID(prefix string, i int) string { return fmt.Sprintf("%s-%03d", prefix, i) }

// The guards themselves: each detector finds what it should and nothing
// else, so a passing test means the page is right, not that the detector is
// blind.
func TestReviewerHelpersSelfCheck(t *testing.T) {
	for s, want := range map[string]bool{
		"0": true, "$0.00": true, "0%": true, "0 ms": true, "Requests 0 per minute": true, "0.0": true,
		"10": false, "2026-12-06": false, "21:05 UTC": false, "0123456789ab": false, "0.54": false, "3.10": false,
		"Not measured": false, "100%": false, "e-0000000000000001": false,
	} {
		if rvHasZero(s) != want {
			t.Errorf("hasZero(%q) = %v", s, !want)
		}
	}
	for s, want := range map[string]bool{
		`<span class="badge badge--success">Pass</span>`: true, `<td class="ok">`: true, `<svg><path d="M5 13l4 4L19 7"/></svg>`: true,
		`<p class="freshness freshness--fresh"><svg><path d="M5 13l4 4L19 7"/></svg>x</p>`: false,
		`<div class="count count--pass">`:                                                  false, `<span class="badge badge--warning">`: false, `<span class="token">`: false,
	} {
		if rvSuccessStyled(s) != want {
			t.Errorf("successStyled(%q) = %v", s, !want)
		}
	}
	if got := rvTextOf(`<p>a &lt;b&gt;<script>x()</script> <em>c</em></p>`); got != "a <b> c" {
		t.Errorf("textOf = %q", got)
	}
	if got := rvAfterUntil("Restore Not measured Lost 0", "Restore", 100, "Lost"); strings.TrimSpace(got) != "Not measured" {
		t.Errorf("afterUntil = %q", got)
	}
	if !rvHasNumber(map[string]any{"a": []any{1.0, map[string]any{"b": 4.75}}}, 4.75) || rvHasNumber(map[string]any{"a": "4.75"}, 4.75) {
		t.Error("hasNumber")
	}
}
