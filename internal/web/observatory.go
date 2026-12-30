package web

import (
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

// ---- How the club's data is protected ----

// categoryView is one of the eight categories with its claims. A category
// with no claim is shown as not yet checked; nothing adds categories up.
type categoryView struct {
	ID      string                `json:"id"`
	Title   string                `json:"title"`
	Scope   string                `json:"scope"`
	State   string                `json:"state"` // "checked" or "not yet checked"
	Records []evidence.RecordView `json:"records"`
}

func securityCategories(st state) []categoryView {
	out := make([]categoryView, 0, len(categories))
	var recs []evidence.RecordView
	if st.Snap != nil {
		recs = evidence.RecordsFor(st.Snap, st.Now, func(r *evidence.Record) bool {
			return r.Schema == evidence.RecordSchema && (r.Topic == "security" || r.Topic == "drill")
		})
	}
	for _, c := range categories {
		v := categoryView{ID: c.ID, Title: c.Title, Scope: c.Scope, State: "not yet checked", Records: []evidence.RecordView{}}
		for _, r := range recs {
			cat := r.Category
			if r.Topic == "drill" {
				cat = "recovery"
			}
			if cat == c.ID {
				v.Records = append(v.Records, r)
			}
		}
		if len(v.Records) > 0 {
			v.State = "checked"
		}
		out = append(out, v)
	}
	// A claim without one of the eight categories is still listed, apart.
	known := map[string]bool{}
	for _, c := range categories {
		known[c.ID] = true
	}
	other := categoryView{ID: "uncategorised", Title: "Claims without a category", State: "checked",
		Scope: "These claims name none of the eight categories.", Records: []evidence.RecordView{}}
	for _, r := range recs {
		if r.Topic == "security" && !known[r.Category] {
			other.Records = append(other.Records, r)
		}
	}
	if len(other.Records) > 0 {
		out = append(out, other)
	}
	return out
}

func (s *Server) securityPage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.page(w, r, "security.html", "How the club's data is protected", pageData{state: st, Categories: securityCategories(st)})
}

// ---- Could the club survive losing its server? ----

func (s *Server) drillsPage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.page(w, r, "drills.html", "Could the club survive losing its server?", pageData{state: st, Records: recordsOf(st, "drill").Records})
}

// ---- Backbar at work ----

// timelineItem is one line of the timeline: a collector event or a record
// (a drill or a rejected build) placed by its date.
type timelineItem struct {
	At          string
	Event       *evidence.Event
	Record      *evidence.RecordView
	Failure     bool
	Unconfirmed bool
}

func timelineItems(st state, app string) []timelineItem {
	var out []timelineItem
	if st.Snap == nil {
		return out
	}
	if tl := st.Snap.Timeline; tl != nil {
		for i := range tl.Events {
			e := &tl.Events[i]
			if app != "" && (e.App == nil || *e.App != app) {
				continue
			}
			e = deploymentView(e)
			out = append(out, timelineItem{At: e.At, Event: e,
				Unconfirmed: e.Kind == "deploy" && e.Outcome == "succeeded" && st.Snap.Summary.Collector.UnconfirmedDeployments(),
				Failure:     e.Outcome == "failed" || e.Outcome == "rolled back" || e.Outcome == rollbackChecksFailed || e.Outcome == "held"})
		}
	}
	if app == "" {
		for _, v := range evidence.RecordsFor(st.Snap, st.Now, func(r *evidence.Record) bool {
			return r.Schema == evidence.RecordSchema && (r.Topic == "drill" || r.Topic == "rejected-build") && r.ObservedAt != nil
		}) {
			v := v
			out = append(out, timelineItem{At: *v.ObservedAt, Record: &v, Failure: !v.Good})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return laterThan(out[i].At, out[j].At) })
	return out
}

func laterThan(a, b string) bool {
	ta, ea := time.Parse(time.RFC3339, a)
	tb, eb := time.Parse(time.RFC3339, b)
	if ea != nil || eb != nil {
		return a > b
	}
	return ta.After(tb)
}

func (s *Server) timelinePage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.page(w, r, "timeline.html", "Backbar at work", pageData{state: st, Items: timelineItems(st, "")})
}

func (s *Server) apiTimeline(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.writeAPI(w, r, st, liveETag(st, "timeline"), liveMaxAge, func(sn *evidence.Snapshot) any {
		if sn.Timeline == nil {
			return map[string]any{"status": "not collected", "events": []evidence.Event{}}
		}
		return sn.Timeline
	})
}

// ---- What this costs ----

// costLedger is one ledger in one month.
type costLedger struct {
	Ledger   string                `json:"ledger"`
	Lines    []evidence.RecordView `json:"lines"`
	Total    *float64              `json:"total"`
	Currency *string               `json:"currency"`
	// Status is "totalled", or "not totalled" with Missing lines not
	// recorded, or Currencies that differ.
	Status     string   `json:"status"`
	Missing    int      `json:"missing"`
	Currencies []string `json:"currencies,omitempty"`
	// Repeated names lines that appear more than once in the month.
	Repeated []string `json:"repeated,omitempty"`
	// Unfinished is true while the month has not ended: a figure to date is
	// never totalled as though it were the month's cost.
	Unfinished bool `json:"unfinished"`
}

// costMonth is one month's two ledgers, never added together.
type costMonth struct {
	Period   string      `json:"period"`
	Ordinary *costLedger `json:"ordinary"`
	Demo     *costLedger `json:"demonstration"`
}

func costMonths(st state) []costMonth {
	if st.Snap == nil {
		return []costMonth{}
	}
	lines := evidence.RecordsFor(st.Snap, st.Now, func(r *evidence.Record) bool { return r.Schema == evidence.CostSchema })
	byPeriod := map[string]*costMonth{}
	for _, l := range lines {
		if l.Superseded {
			continue
		}
		m := byPeriod[l.Period]
		if m == nil {
			m = &costMonth{Period: l.Period}
			byPeriod[l.Period] = m
		}
		led := &m.Ordinary
		if l.Ledger == "demonstration" {
			led = &m.Demo
		}
		if *led == nil {
			*led = &costLedger{Ledger: l.Ledger, Lines: []evidence.RecordView{}}
		}
		(*led).Lines = append((*led).Lines, l)
	}
	out := []costMonth{}
	for _, m := range byPeriod {
		for _, led := range []*costLedger{m.Ordinary, m.Demo} {
			if led != nil {
				totalLedger(led, m.Period, st.Now)
			}
		}
		out = append(out, *m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Period > out[j].Period })
	return out
}

// totalLedger totals a ledger only when every line is recorded and all
// share one currency.
func totalLedger(l *costLedger, period string, now time.Time) {
	if start, err := time.Parse("2006-01", period); err == nil && now.Before(start.AddDate(0, 1, 0)) {
		l.Unfinished = true
	}
	sort.SliceStable(l.Lines, func(i, j int) bool { return l.Lines[i].Line < l.Lines[j].Line })
	cents := 0.0
	cur := map[string]bool{}
	seen := map[string]bool{}
	for _, x := range l.Lines {
		if seen[x.Line] {
			l.Repeated = append(l.Repeated, x.Line)
		}
		seen[x.Line] = true
	}
	for _, x := range l.Lines {
		// A no-cost line in any but its two valid forms is shown as not
		// recorded, so it is never added to a total either.
		if x.Status != "recorded" || x.Amount == nil || x.Currency == nil ||
			(x.Basis == "no cost" && noCostKind(x) == "") {
			l.Missing++
			continue
		}
		cur[*x.Currency] = true
		cents += math.Round(*x.Amount * 100)
	}
	for c := range cur {
		l.Currencies = append(l.Currencies, c)
	}
	sort.Strings(l.Currencies)
	l.Status = "not totalled"
	if l.Missing == 0 && len(cur) == 1 && len(l.Repeated) == 0 && !l.Unfinished {
		t := cents / 100
		c := l.Currencies[0]
		l.Total, l.Currency, l.Status, l.Currencies = &t, &c, "totalled", nil
	}
}

func (s *Server) costsPage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.page(w, r, "costs.html", "What this costs", pageData{state: st, Months: costMonths(st)})
}

func (s *Server) apiCosts(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.writeAPI(w, r, st, liveETag(st, "costs"), liveMaxAge, func(*evidence.Snapshot) any {
		return map[string]any{"months": costMonths(st)}
	})
}

// ---- Can one small server cope? ----

func (s *Server) loadPage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	d := pageData{state: st, Records: recordsOf(st, "benchmark").Records}
	if st.Snap != nil && st.Snap.Traffic != nil {
		for i := range st.Snap.Traffic.Windows {
			if st.Snap.Traffic.Windows[i].Name == "24h" {
				d.TrafficWindow = &st.Snap.Traffic.Windows[i]
			}
		}
	}
	s.page(w, r, "load.html", "Can one small server cope?", d)
}

func (s *Server) apiTraffic(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.writeAPI(w, r, st, liveETag(st, "traffic"), liveMaxAge, func(sn *evidence.Snapshot) any {
		if sn.Traffic == nil {
			return map[string]any{"status": evidence.NotMeasured, "reason": "This collector does not read the proxy's log.", "windows": []any{}}
		}
		return sn.Traffic
	})
}

// ---- Checked from outside the server ----

func (s *Server) outsidePage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	s.page(w, r, "outside.html", "Checked from outside the server", pageData{state: st, Records: recordsOf(st, "availability").Records})
}

// eventTitle names a timeline event in a sentence's subject position.
func eventTitle(e evidence.Event) string {
	switch e.Kind {
	case "deploy":
		return "Deployment"
	case "backup":
		return "Backup"
	case "backup check":
		return "Backup check"
	case "restore drill":
		return "Restore drill"
	case "host maintenance":
		return "Host maintenance"
	case "security updates":
		return "Security updates"
	case "vulnerability scan":
		return "Vulnerability scan"
	case "CIS scan":
		return "CIS host scan"
	case "conformance check":
		return "Conformance check"
	case "app updated":
		return "App updated"
	case "intervention":
		return "A person acted on the server"
	}
	return "Event"
}

const rollbackChecksFailed = "rolled back, probes failed"

// The timeline flattens both rollback outcomes into "rolled back". Only
// the collector's specific reason distinguishes the failed recovery.
// Keep the published snapshot unchanged for the API and other readers.
func deploymentView(e *evidence.Event) *evidence.Event {
	if e.Kind != "deploy" || e.Reason == nil {
		return e
	}
	switch {
	case e.Outcome == "rolled back" && *e.Reason == "The previous release was restored, but a site did not answer its checks then either.":
		view := *e
		view.Outcome = rollbackChecksFailed
		return &view
	case e.Outcome == "failed" && *e.Reason == "The new release went live, but a step of the deploy failed.":
		// Collector 0.6.1 only observes a release directory switch.
		view := *e
		reason := "The server switched to the new release, but the deployment stopped before it was complete. Some or all apps may still run the version before it."
		view.Reason = &reason
		return &view
	}
	return e
}

func outcomeText(o string) string {
	switch o {
	case "succeeded":
		return "Succeeded"
	case "failed":
		return "Failed"
	case rollbackChecksFailed:
		return "Checks failed after rollback"
	case "rolled back":
		return "Rolled back to the previous release"
	case "held":
		return "Held for a person"
	case "recorded":
		return "Recorded"
	}
	return "Not recorded"
}

func outcomeBadge(o string) string {
	switch o {
	case "succeeded":
		return "badge--success"
	case "failed", rollbackChecksFailed:
		return "badge--danger"
	case "rolled back", "held":
		return "badge--warning"
	}
	return ""
}

// interventionText describes the fixed kinds in the interventions ledger.
func interventionText(d *string) string {
	if d == nil {
		return ""
	}
	switch *d {
	case "host-apply-notes-done":
		return "A person confirmed an upgrade step and let the host update go ahead."
	case "host-apply-retry":
		return "A person retried a host update that had failed."
	case "host-apply-hold":
		return "A person held back the automatic host updates."
	case "deploy-by-hand":
		return "A person deployed a release by hand."
	case "rollback-by-hand":
		return "A person rolled back a release by hand."
	case "site-play":
		return "A person ran the host configuration by hand."
	case "site-lock-force":
		return "A person released the host configuration lock by force."
	case "unclean-boot":
		return "The server was reset from outside after it stopped responding."
	}
	return ""
}

func sourceName(n string) string { return strings.ToUpper(n[:1]) + n[1:] }
