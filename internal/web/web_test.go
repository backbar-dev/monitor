package web

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/uppertoe/vps-app-kit/gateway"

	"github.com/backbar-dev/monitor/internal/config"
	"github.com/backbar-dev/monitor/internal/evidence"
	"github.com/backbar-dev/monitor/internal/store"
)

const origin = "https://monitor.example.invalid"

// siteOrigin is the one website allowed to read the API from a browser.
const siteOrigin = "https://backbar.example.invalid"

// The fixture snapshot, written by the collector from its own fixtures.
var (
	fixtureDir = filepath.Join("..", "evidence", "testdata", "evidence")
	fixtureGen = time.Date(2026, 12, 6, 21, 45, 43, 0, time.UTC)
)

type opts struct {
	dir   string
	now   time.Time
	clock func() time.Time
}

func newServer(t *testing.T, site Site, o ...opts) http.Handler {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if site.Title == "" {
		site = Site{Name: "monitor", Title: "Monitor", Organisation: "Backbar", ContactEmail: "help@example.invalid", DataClass: "none"}
	}
	o = append(o, opts{})
	dir, now := o[0].dir, o[0].now
	if dir == "" {
		dir = fixtureDir
	}
	if now.IsZero() {
		now = fixtureGen.Add(20 * time.Second)
	}
	src := &evidence.Source{Dir: dir, Now: func() time.Time { return now }}
	if o[0].clock != nil {
		src.Now = o[0].clock
	}
	srv, err := New(Deps{Config: config.Config{PublicURL: origin, SiteOrigin: siteOrigin}, Store: st,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Site: site, Evidence: src})
	if err != nil {
		t.Fatal(err)
	}
	return srv.Handler()
}

func do(h http.Handler, method, path string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func get(h http.Handler, path string) *httptest.ResponseRecorder { return do(h, "GET", path, nil) }

// firstRun is the fixture's CIS run.
func firstRun(t *testing.T) (string, string) {
	t.Helper()
	var ans struct {
		Data struct {
			Suites []evidence.SuiteView `json:"suites"`
		} `json:"data"`
	}
	json.Unmarshal(get(newServer(t, Site{}), "/api/monitor/v1/assurance").Body.Bytes(), &ans)
	for _, s := range ans.Data.Suites {
		if s.Suite == "cis-host" && s.LastSuccess != nil {
			return s.Suite, s.LastSuccess.RunID
		}
	}
	t.Fatal("the fixture has no CIS run")
	return "", ""
}

func TestPagesRender(t *testing.T) {
	h := newServer(t, Site{})
	suite, run := firstRun(t)
	for _, c := range []struct{ path, contains string }{
		{"/", "Memory available"},
		{"/", "Not yet measured"},
		{"/", "never adds them into a single score"},
		{"/resources/", "Memory available"},
		{"/resources/?window=1h", "Each point is one sample"},
		{"/services/", "Other containers"},
		{"/services/", "Not on this server"},
		{"/deployments/", "Rolled back to the previous release"},
		{"/assurance/", "Not yet checked"},
		{"/assurance/" + suite + "/" + run + "/", "Accepted exception"},
		{"/assurance/" + suite + "/" + run + "/?result=fail", "Fail"},
		{"/method/", "How the figures are measured"},
		{"/privacy", "holds no information about the people who read it"},
	} {
		w := get(h, c.path)
		if w.Code != 200 || !strings.Contains(w.Body.String(), c.contains) {
			t.Errorf("%s: %d, missing %q", c.path, w.Code, c.contains)
		}
	}
	if w := get(h, "/"); w.Code != http.StatusOK || w.Header().Get("Location") != "" {
		t.Errorf("/ answered %d to %q", w.Code, w.Header().Get("Location"))
	}
}

// The overview is an exact root route, not a catch-all for removed or unknown pages.
func TestRemovedPagePrefix(t *testing.T) {
	h := newServer(t, Site{})
	for _, path := range []string{"/monitor", "/monitor/", "/monitor/resources/", "/monitor/services/monitor/", "/not-a-page/"} {
		w := get(h, path)
		if w.Code != http.StatusNotFound || w.Header().Get("Location") != "" {
			t.Errorf("%s answered %d with Location %q", path, w.Code, w.Header().Get("Location"))
		}
	}
}

// The API and the pages read the same model: the figures in the summary
// API appear on the overview for the same snapshot.
func TestAPIAndPagesAgree(t *testing.T) {
	h := newServer(t, Site{})
	var ans struct {
		Snapshot struct {
			ID *string `json:"id"`
		} `json:"snapshot"`
		Data evidence.Summary `json:"data"`
	}
	json.Unmarshal(get(h, "/api/monitor/v1/summary").Body.Bytes(), &ans)
	page := get(h, "/").Body.String()
	want := metricText(ans.Data.MemoryAvailableMiB)
	if ans.Snapshot.ID == nil || *ans.Snapshot.ID != "2026-12-06T21-45-43Z" || !strings.Contains(page, want) {
		t.Errorf("snapshot %v; the overview lacks %q", ans.Snapshot.ID, want)
	}
}

func TestAPIContract(t *testing.T) {
	h := newServer(t, Site{})
	suite, run := firstRun(t)
	for _, path := range []string{"/api/monitor/v1/summary", "/api/monitor/v1/history", "/api/monitor/v1/history?window=1h",
		"/api/monitor/v1/services", "/api/monitor/v1/deployments", "/api/monitor/v1/assurance",
		"/api/monitor/v1/assurance/" + suite + "/" + run} {
		w := get(h, path)
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") || w.Header().Get("ETag") == "" {
			t.Errorf("%s: %d %q etag %q", path, w.Code, w.Header().Get("Content-Type"), w.Header().Get("ETag"))
			continue
		}
		var ans map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &ans); err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		snap, _ := ans["snapshot"].(map[string]any)
		fresh, _ := snap["freshness"].(map[string]any)
		if ans["schema"] != APISchema || ans["served_at"] == nil || fresh["state"] != "fresh" || ans["data"] == nil {
			t.Errorf("%s: envelope %v", path, ans)
		}
		data, _ := ans["data"].(map[string]any)
		if data["schema"] != evidence.Schema || data["kind"] == nil {
			t.Errorf("%s: data has schema %v and kind %v", path, data["schema"], data["kind"])
		}
		// A conditional request for the same snapshot is answered 304.
		if w2 := do(h, "GET", path, map[string]string{"If-None-Match": w.Header().Get("ETag")}); w2.Code != http.StatusNotModified || w2.Body.Len() != 0 {
			t.Errorf("%s: conditional request answered %d", path, w2.Code)
		}
	}
	// The run never changes, so it may be cached longer than live figures.
	if cc := get(h, "/api/monitor/v1/assurance/"+suite+"/"+run).Header().Get("Cache-Control"); cc != "public, max-age=3600" {
		t.Errorf("run cache %q", cc)
	}
	if cc := get(h, "/api/monitor/v1/summary").Header().Get("Cache-Control"); cc != "public, max-age=15" {
		t.Errorf("summary cache %q", cc)
	}
	var hist struct {
		Data evidence.History `json:"data"`
	}
	json.Unmarshal(get(h, "/api/monitor/v1/history?window=7d").Body.Bytes(), &hist)
	if len(hist.Data.Windows) != 1 || hist.Data.Windows[0].Name != "7d" {
		t.Errorf("history window: %+v", hist.Data.Windows)
	}
}

// The public exposure rules, from the brief: no request can reach anything
// but the published projection, start anything, or change what another
// visitor sees.
func TestPublicExposure(t *testing.T) {
	h := newServer(t, Site{})
	suite, run := firstRun(t)

	// Nothing accepts a write.
	for _, path := range []string{"/api/monitor/v1/summary", "/api/monitor/v1/assurance", "/", "/assurance/"} {
		for _, m := range []string{"POST", "PUT", "DELETE", "PATCH"} {
			if w := do(h, m, path, map[string]string{"Origin": origin}); w.Code < 400 {
				t.Errorf("%s %s answered %d", m, path, w.Code)
			}
		}
	}
	// Bounded parameters: a bad window is refused, and run IDs and suites
	// must have their exact shape.
	if w := get(h, "/api/monitor/v1/history?window=30d"); w.Code != http.StatusBadRequest {
		t.Errorf("an unbounded window answered %d", w.Code)
	}
	for _, path := range []string{
		"/api/monitor/v1/assurance/../../etc/passwd",
		"/api/monitor/v1/assurance/cis-host/..%2f..%2fmanifest",
		"/api/monitor/v1/assurance/cis-host/" + strings.Repeat("a", 300),
		"/api/monitor/v1/assurance/gateway/" + run,
		"/api/monitor/v1/assurance/CIS/" + run,
		"/assurance/" + suite + "/not-a-run/",
		"/raw/", "/evidence/current/manifest.json", "/api/monitor/v1/raw", "/api/monitor/v2/summary",
	} {
		if w := get(h, path); w.Code != http.StatusNotFound && w.Code != http.StatusMethodNotAllowed && w.Code != http.StatusMovedPermanently && w.Code != http.StatusTemporaryRedirect {
			t.Errorf("%s answered %d", path, w.Code)
		}
	}
	// Identity headers change nothing: the answer is the same for anyone,
	// so a shared cache cannot hand one visitor's view to another.
	plain := get(h, "/api/monitor/v1/summary")
	forged := do(h, "GET", "/api/monitor/v1/summary", map[string]string{
		gateway.HeaderEmail: "someone@example.invalid", gateway.HeaderRoles: "admin,operator", "Cookie": "session=abc"})
	if forged.Code != 200 || forged.Body.String() != plain.Body.String() || forged.Header().Get("ETag") != plain.Header().Get("ETag") {
		t.Errorf("identity headers changed the answer")
	}
	if strings.Contains(plain.Header().Get("Cache-Control"), "private") || plain.Header().Get("Set-Cookie") != "" {
		t.Errorf("a public answer is private or sets a cookie: %q %q", plain.Header().Get("Cache-Control"), plain.Header().Get("Set-Cookie"))
	}
	// Nothing host-identifying in any answer or page.
	leak := regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\b|/var/lib|/etc/systemd|/opt/deploy|vm-fixture|example\.invalid`)
	for _, path := range []string{"/api/monitor/v1/summary", "/api/monitor/v1/services", "/api/monitor/v1/deployments",
		"/api/monitor/v1/assurance", "/api/monitor/v1/assurance/" + suite + "/" + run, "/", "/services/", "/deployments/"} {
		body := get(h, path).Body.String()
		body = strings.ReplaceAll(body, "help@example.invalid", "")
		body = strings.ReplaceAll(body, origin, "")
		if m := leak.FindString(body); m != "" {
			t.Errorf("%s contains %q", path, m)
		}
	}
}

func TestStaleAndUnavailable(t *testing.T) {
	stale := newServer(t, Site{}, opts{now: fixtureGen.Add(10 * time.Minute)})
	if body := get(stale, "/").Body.String(); !strings.Contains(body, "These figures are out of date") {
		t.Error("a ten-minute-old snapshot is not shown as out of date")
	}
	var ans struct {
		Snapshot struct {
			Freshness evidence.Freshness `json:"freshness"`
		} `json:"snapshot"`
	}
	json.Unmarshal(get(stale, "/api/monitor/v1/summary").Body.Bytes(), &ans)
	if ans.Snapshot.Freshness.State != "stale" || *ans.Snapshot.Freshness.AgeSeconds != 600 {
		t.Errorf("stale API: %+v", ans.Snapshot.Freshness)
	}

	// With no snapshot at all, every page still answers, says so, and shows
	// no figure; the API answers with data null and is not cached.
	none := newServer(t, Site{}, opts{dir: t.TempDir()})
	for _, path := range []string{"/", "/resources/", "/services/", "/assurance/", "/deployments/"} {
		w := get(none, path)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "Monitor has no evidence to show at the moment") {
			t.Errorf("%s without evidence: %d", path, w.Code)
		}
		if strings.Contains(w.Body.String(), " MiB") {
			t.Errorf("%s shows a figure without evidence", path)
		}
	}
	w := get(none, "/api/monitor/v1/summary")
	var empty map[string]any
	json.Unmarshal(w.Body.Bytes(), &empty)
	if w.Code != 200 || empty["data"] != nil || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("API without evidence: %d %v %q", w.Code, empty["data"], w.Header().Get("Cache-Control"))
	}
	fresh := empty["snapshot"].(map[string]any)["freshness"].(map[string]any)
	if fresh["state"] != "unavailable" || fresh["age_seconds"] != nil {
		t.Errorf("freshness without evidence: %v", fresh)
	}
}

func TestHealthBanner(t *testing.T) {
	banner := "It is not yet approved to hold the sensitive information it is built for"
	if strings.Contains(get(newServer(t, Site{}), "/").Body.String(), banner) {
		t.Fatal("banner shown on an app that is not a health app")
	}
}

// Every URL a page refers to must be served, with the immutable cache.
func TestAssetURLsResolve(t *testing.T) {
	h := newServer(t, Site{})
	page := get(h, "/").Body.String()
	urls := regexp.MustCompile(`(?:href|src)="(/(?:static|brand)/[^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(urls) < 6 {
		t.Fatalf("found only %d asset URLs", len(urls))
	}
	for _, m := range urls {
		u := strings.ReplaceAll(m[1], "&amp;", "&")
		w := get(h, u)
		body, _ := io.ReadAll(w.Body)
		if w.Code != 200 || len(body) == 0 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Errorf("%s: %d, %d bytes, %q", u, w.Code, len(body), w.Header().Get("Cache-Control"))
		}
	}
}

// The page never fails because the collector is broken: a snapshot whose
// files do not match the manifest is not shown, and the pages say so.
func TestBrokenSnapshotDoesNotBreakPages(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "snapshots", "2026-12-06T21-45-43Z"), 0o755)
	os.WriteFile(filepath.Join(dir, "snapshots", "2026-12-06T21-45-43Z", "manifest.json"), []byte("{}"), 0o644)
	os.Symlink("snapshots/2026-12-06T21-45-43Z", filepath.Join(dir, "current"))
	h := newServer(t, Site{}, opts{dir: dir})
	w := get(h, "/")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "could not be verified") {
		t.Errorf("%d", w.Code)
	}
}

// Only the configured website gets a CORS header, by exact origin, never a
// wildcard and never with credentials, and only on the API's GET and HEAD.
func TestCORSOnlyForTheSite(t *testing.T) {
	h := newServer(t, Site{})
	suite, run := firstRun(t)
	for _, path := range []string{"/api/monitor/v1/summary", "/api/monitor/v1/history?window=1h", "/api/monitor/v1/assurance",
		"/api/monitor/v1/assurance/" + suite + "/" + run, "/api/monitor/v1/history?window=30d"} {
		for _, m := range []string{"GET", "HEAD"} {
			w := do(h, m, path, map[string]string{"Origin": siteOrigin})
			if w.Header().Get("Access-Control-Allow-Origin") != siteOrigin || w.Header().Get("Access-Control-Allow-Credentials") != "" {
				t.Errorf("%s %s from the site: ACAO %q, credentials %q", m, path, w.Header().Get("Access-Control-Allow-Origin"), w.Header().Get("Access-Control-Allow-Credentials"))
			}
			if !strings.Contains(strings.Join(w.Header().Values("Vary"), ","), "Origin") {
				t.Errorf("%s %s: no Vary: Origin", m, path)
			}
		}
		for _, other := range []string{"https://evil.example.invalid", "https://backbar.example.invalid.evil.invalid", "http://backbar.example.invalid", "null", ""} {
			if w := do(h, "GET", path, map[string]string{"Origin": other}); w.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Errorf("%s from %q got ACAO %q", path, other, w.Header().Get("Access-Control-Allow-Origin"))
			}
		}
	}
	// Not on pages, not on a preflight, and not on a write.
	for _, c := range []struct{ method, path string }{{"GET", "/"}, {"OPTIONS", "/api/monitor/v1/summary"}, {"POST", "/api/monitor/v1/summary"}} {
		if w := do(h, c.method, c.path, map[string]string{"Origin": siteOrigin, "Access-Control-Request-Method": "GET"}); w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s %s got ACAO", c.method, c.path)
		}
	}
}

// By the owner's decision (2026-12-07) the demonstration publishes backup
// age and release identifiers, and the pages show them as published.
func TestBackupsAndReleasesShown(t *testing.T) {
	h := newServer(t, Site{})
	page := get(h, "/").Body.String()
	for _, want := range []string{"Backups", "monitor", "Yes, within 26 h", "No, the limit is 26 h"} {
		if !strings.Contains(page, want) {
			t.Errorf("the overview lacks %q", want)
		}
	}
	if dep := get(h, "/deployments/").Body.String(); !strings.Contains(dep, "333333333333") {
		t.Error("the deployments page does not show the published release")
	}
}

func TestOverviewOverdueBackup(t *testing.T) {
	for _, tc := range []struct {
		name    string
		seconds int
		want    bool
	}{
		{"current", 20, true}, {"stale", 91, true}, {"healthy", 20, false}, {"unknown", 20, false}, {"missing age", 20, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snap := rvNewSnap(t)
			var s evidence.Summary
			if err := json.Unmarshal(snap.files["summary.json"], &s); err != nil {
				t.Fatal(err)
			}
			switch tc.name {
			case "healthy":
				s.Backups = s.Backups[:1]
			case "unknown":
				s.Backups[1].Fresh = nil
			case "missing age":
				s.Backups[1].AgeHours = evidence.Metric{Status: evidence.Unavailable, Unit: "hours", Reason: "No successful backup is recorded."}
			}
			w := get(newServer(t, Site{}, opts{dir: snap.put("summary.json", s).write(), now: fixtureGen.Add(time.Duration(tc.seconds) * time.Second)}), "/")
			page := w.Body.String()
			head, _, ok := strings.Cut(page, "Latest measurements")
			if w.Code != 200 || !ok || !strings.Contains(page, "50 h ago") && tc.want {
				t.Fatal("missing overview measurements")
			}
			if strings.Contains(head, "out of date") != (tc.name == "stale") {
				t.Fatal("snapshot freshness changed")
			}
			if strings.Contains(head, `href="#backups"`) != tc.want {
				t.Fatal("unexpected backup link state")
			}
			if tc.want && (!strings.Contains(head, "website backup overdue") || !strings.Contains(head, "50 h") || !strings.Contains(head, "26 h") || !strings.Contains(page, `id="backups" tabindex="-1"`)) {
				t.Fatal("missing backup evidence or destination")
			}
		})
	}
}

func TestBackupDestination(t *testing.T) {
	page := func(change string) string {
		snap := rvNewSnap(t)
		var s evidence.Summary
		if err := json.Unmarshal(snap.files["summary.json"], &s); err != nil {
			t.Fatal(err)
		}
		healthy, late := s.Backups[0], s.Backups[1]
		switch change {
		case "reordered":
			s.Backups = []evidence.Backup{late, healthy}
		case "replaced":
			s.Backups[1].Service = "other"
		case "removed":
			s.Backups = s.Backups[:1]
		case "duplicate":
			s.Backups[0].Service = late.Service
		case "unnamed":
			s.Backups[1].Service = ""
		}
		w := get(newServer(t, Site{}, opts{dir: snap.put("summary.json", s).write(), now: fixtureGen.Add(20 * time.Second)}), "/")
		if w.Code != 200 || !strings.Contains(w.Body.String(), "Latest measurements") {
			t.Fatal(change)
		}
		return w.Body.String()
	}
	link := regexp.MustCompile(`href="#(backup-[a-f0-9]+)"`)
	for _, change := range []string{"original", "reordered", "replaced"} {
		body := page(change)
		a := link.FindAllStringSubmatch(body, -1)
		if len(a) != 1 {
			t.Fatalf("%s: want one direct link", change)
		}
		id := `id="` + a[0][1] + `"`
		service := "website"
		if change == "replaced" {
			service = "other"
		}
		if strings.Count(body, id) != 1 || !strings.Contains(body, id+" tabindex=\"-1\">\n      <th scope=\"row\">"+service+"</th>") {
			t.Fatal("wrong row", change)
		}
		if change == "original" && strings.Contains(page("replaced"), id) {
			t.Fatal("replacement inherited destination")
		}
	}
	for _, change := range []string{"duplicate", "unnamed", "removed"} {
		body := page(change)
		if link.MatchString(body) || strings.Contains(body, `id="backup-`) {
			t.Fatal("ambiguous target", change)
		}
		if change != "removed" && !strings.Contains(body, `href="#backups"`) {
			t.Fatal("missing section fallback")
		}
	}
}
