package web

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

// APISchema versions every API answer. A change that a reader of version 1
// could misread takes /api/monitor/v2 and a new schema.
const APISchema = "backbar.monitor.api/1"

func (s *Server) privacy(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "privacy.html", "Privacy", nil)
}

// state is one request's view of the evidence: the snapshot (nil when none
// has been verified), its freshness, and any problem to report.
type state struct {
	Snap      *evidence.Snapshot
	Freshness evidence.Freshness
	Problem   string
	Now       time.Time
}

func (s *Server) state() state {
	now := s.now().UTC()
	snap, problem, err := s.evidence.Current()
	if err != nil {
		return state{Freshness: evidence.Freshness{State: evidence.None}, Problem: problem, Now: now}
	}
	return state{Snap: snap, Freshness: evidence.SnapshotFreshness(snap, now), Problem: problem, Now: now}
}

// ---- The API ----

type apiSnapshot struct {
	ID        *string            `json:"id"`
	Freshness evidence.Freshness `json:"freshness"`
	Problem   string             `json:"problem,omitempty"`
}

type apiAnswer struct {
	Schema   string      `json:"schema"`
	ServedAt string      `json:"served_at"`
	Snapshot apiSnapshot `json:"snapshot"`
	Data     any         `json:"data"`
}

// apiError is the answer to a request the API refuses.
type apiError struct {
	Schema string `json:"schema"`
	Error  string `json:"error"`
}

// The cache lifetimes: live figures change with each collection, every 30
// seconds; a run never changes once published.
const (
	liveMaxAge = 15 * time.Second
	runMaxAge  = time.Hour
)

// writeAPI answers with the envelope. When no snapshot has been verified,
// the answer says the evidence is unavailable, with data null, and is never
// cached.
func (s *Server) writeAPI(w http.ResponseWriter, r *http.Request, st state, etag string, maxAge time.Duration, data func(*evidence.Snapshot) any) {
	s.cors(w, r)
	ans := apiAnswer{Schema: APISchema, ServedAt: st.Now.Format(time.RFC3339),
		Snapshot: apiSnapshot{Freshness: st.Freshness, Problem: st.Problem}}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	if st.Snap == nil {
		h.Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, ans)
		return
	}
	id := st.Snap.ID
	ans.Snapshot.ID = &id
	ans.Data = data(st.Snap)
	h.Set("ETag", etag)
	h.Set("Cache-Control", "public, max-age="+strconv.Itoa(int(maxAge.Seconds())))
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, http.StatusOK, ans)
}

// cors lets the configured website, and no other, read the API from a
// browser: the exact origin is echoed, never a wildcard, credentials are
// never allowed, and Vary keeps a shared cache from handing one origin's
// answer to another. Only the API's GET and HEAD handlers call it.
func (s *Server) cors(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Add("Vary", "Origin")
	if o := r.Header.Get("Origin"); s.cfg.SiteOrigin != "" && o == s.cfg.SiteOrigin && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		h.Set("Access-Control-Allow-Origin", o)
		h.Set("Access-Control-Expose-Headers", "ETag")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) apiRefuse(w http.ResponseWriter, r *http.Request, status int, msg string) {
	s.cors(w, r)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	writeJSON(w, status, apiError{Schema: APISchema, Error: msg})
}

// liveETag names a snapshot and one view of it.
func liveETag(st state, part string) string {
	if st.Snap == nil {
		return ""
	}
	return `"` + st.Snap.ID + "." + part + `"`
}

func (s *Server) apiSummary(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.writeAPI(w, r, st, liveETag(st, "summary"), liveMaxAge, func(sn *evidence.Snapshot) any { return sn.Summary })
}

// windows the history accepts.
var windows = map[string]bool{"1h": true, "24h": true, "7d": true}

func (s *Server) apiHistory(w http.ResponseWriter, r *http.Request) {
	win := r.URL.Query().Get("window")
	if win == "" {
		win = "24h"
	}
	if !windows[win] {
		s.apiRefuse(w, r, http.StatusBadRequest, "window must be 1h, 24h or 7d")
		return
	}
	st := s.state()
	s.writeAPI(w, r, st, liveETag(st, "history-"+win), liveMaxAge, func(sn *evidence.Snapshot) any {
		h := sn.History
		h.Windows = []evidence.Window{}
		for _, wd := range sn.History.Windows {
			if wd.Name == win {
				h.Windows = append(h.Windows, wd)
			}
		}
		return h
	})
}

func (s *Server) apiServices(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.writeAPI(w, r, st, liveETag(st, "services"), liveMaxAge, func(sn *evidence.Snapshot) any { return sn.Services })
}

func (s *Server) apiDeployments(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.writeAPI(w, r, st, liveETag(st, "deployments"), liveMaxAge, func(sn *evidence.Snapshot) any { return sn.Deployments })
}

type apiAssuranceData struct {
	Schema      string               `json:"schema"`
	Kind        string               `json:"kind"`
	GeneratedAt string               `json:"generated_at"`
	Suites      []evidence.SuiteView `json:"suites"`
}

func (s *Server) apiAssurance(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.writeAPI(w, r, st, liveETag(st, "assurance"), liveMaxAge, func(sn *evidence.Snapshot) any {
		return apiAssuranceData{Schema: sn.Index.Schema, Kind: sn.Index.Kind, GeneratedAt: sn.Index.GeneratedAt,
			Suites: evidence.Suites(sn, st.Now)}
	})
}

func (s *Server) apiRun(w http.ResponseWriter, r *http.Request) {
	suite, id := r.PathValue("suite"), r.PathValue("run")
	if !evidence.SuiteRe.MatchString(suite) || !evidence.RunIDRe.MatchString(id) {
		s.apiRefuse(w, r, http.StatusNotFound, "no such run")
		return
	}
	st := s.state()
	if st.Snap == nil {
		s.writeAPI(w, r, st, "", 0, nil)
		return
	}
	run, hash, ok := st.Snap.Run(suite, id)
	if !ok {
		s.apiRefuse(w, r, http.StatusNotFound, "no such run")
		return
	}
	// A run never changes once published, so its ETag is its file's hash
	// and stays the same from one snapshot to the next.
	s.writeAPI(w, r, st, `"`+hash+`"`, runMaxAge, func(*evidence.Snapshot) any { return run })
}

// ---- The pages ----

type pageData struct {
	PackageList                      *packageList
	UpdateList                       *updateList
	Query                            string
	CheckStart, CheckEnd, CheckTotal int
	CheckPrevious, CheckNext         string
	state
	Suites []evidence.SuiteView
	Window string
	Run    *evidence.Run
	Filter string
	Rows   []evidence.Result
	Charts []chart
	App    *appData
	Record *evidence.RecordView
	// The evidence pages.
	Records       []evidence.RecordView
	Categories    []categoryView
	Items         []timelineItem
	Months        []costMonth
	TrafficWindow *evidence.TrafficWindow
}

func (s *Server) page(w http.ResponseWriter, r *http.Request, tmpl, title string, d pageData) {
	w.Header().Set("Cache-Control", "no-cache")
	s.render(w, r, http.StatusOK, tmpl, title, d)
}

func (s *Server) overviewPage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.page(w, r, "overview.html", "Overview", pageData{state: st, Suites: evidence.Suites(st.Snap, st.Now),
		Records: recordsOf(st, "availability").Records})
}

func (s *Server) resourcesPage(w http.ResponseWriter, r *http.Request) {
	win := r.URL.Query().Get("window")
	if !windows[win] {
		win = "24h"
	}
	st := s.state()
	d := pageData{state: st, Window: win}
	if st.Snap != nil {
		d.Charts = charts(st.Snap.History, win)
	}
	s.page(w, r, "resources.html", "Resources", d)
}

func (s *Server) servicesPage(w http.ResponseWriter, r *http.Request) {
	s.page(w, r, "services.html", "Apps", pageData{state: s.state()})
}

func (s *Server) deploymentsPage(w http.ResponseWriter, r *http.Request) {
	s.page(w, r, "deployments.html", "Deployments", pageData{state: s.state()})
}

func (s *Server) assurancePage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.page(w, r, "assurance.html", "Assurance", pageData{state: st, Suites: evidence.Suites(st.Snap, st.Now)})
}

func (s *Server) methodPage(w http.ResponseWriter, r *http.Request) {
	s.page(w, r, "method.html", "How the figures are measured", pageData{state: s.state()})
}

// resultFilters are the categories a run page can be filtered to.
var resultFilters = map[string]bool{"pass": true, "fail": true, "error": true, "not_checked": true, "not_applicable": true, "accepted_exception": true}

func (s *Server) runPage(w http.ResponseWriter, r *http.Request) {
	suite, id := r.PathValue("suite"), r.PathValue("run")
	if !evidence.SuiteRe.MatchString(suite) || !evidence.RunIDRe.MatchString(id) {
		s.notFound(w, r)
		return
	}
	partial := resultRequest(w, r, "check-results")
	st := s.state()
	if st.Snap == nil {
		if partial {
			refreshResults(w)
			return
		}
		s.page(w, r, "run.html", "Assurance run", pageData{state: st})
		return
	}
	run, _, ok := st.Snap.Run(suite, id)
	if !ok {
		if partial {
			refreshResults(w)
			return
		}
		s.notFound(w, r)
		return
	}
	q := r.URL.Query()
	chars := []rune(strings.TrimSpace(q.Get("q")))
	query := string(chars[:min(len(chars), 120)])
	needle := strings.ToLower(query)
	filter := q.Get("result")
	if !resultFilters[filter] {
		filter = ""
	}
	rows := make([]evidence.Result, 0, len(run.Results))
	for _, res := range run.Results {
		if (filter == "" || res.Result == filter) && matchesCheck(res, needle) {
			rows = append(rows, res)
		}
	}
	// Failures and errors first, then exceptions, then the rest.
	order := map[string]int{"fail": 0, "error": 1, "accepted_exception": 2, "not_checked": 3, "pass": 4, "not_applicable": 5}
	sort.SliceStable(rows, func(i, j int) bool { return order[rows[i].Result] < order[rows[j].Result] })
	d := pageData{state: st, Run: run, Filter: filter, Query: query, Rows: rows}
	d.paginateChecks(q.Get("page"))
	if partial {
		w.Header().Set("Cache-Control", "no-cache")
		s.renderPartial(w, r, http.StatusOK, "check-results", d)
		return
	}
	s.page(w, r, "run.html", suiteTitle(st.Snap, suite), d)
}

func suiteTitle(sn *evidence.Snapshot, suite string) string {
	for _, e := range sn.Index.Suites {
		if e.Suite == suite {
			return e.Title
		}
	}
	return strings.ReplaceAll(suite, "-", " ")
}
