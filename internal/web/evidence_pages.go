package web

import (
	"net/http"
	"regexp"

	"github.com/backbar-dev/monitor/internal/evidence"
)

// appNameRe bounds the app name in a path, as the collector's
// configuration does.
var appNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

// recordTopics are the topics the records API can be filtered to.
var recordTopics = map[string]bool{"security": true, "drill": true, "benchmark": true, "availability": true,
	"rejected-build": true, "build": true, "other": true, "cost": true}

// appData is one app's page and API answer.
type appData struct {
	App     evidence.App          `json:"app"`
	Backup  *evidence.Backup      `json:"backup"`
	Records []evidence.RecordView `json:"records"`
}

func findApp(sn *evidence.Snapshot, name string) (appData, bool) {
	for _, a := range sn.Services.Apps {
		if a.Name != name {
			continue
		}
		d := appData{App: a}
		for i := range sn.Summary.Backups {
			if sn.Summary.Backups[i].Service == name {
				b := sn.Summary.Backups[i]
				d.Backup = &b
			}
		}
		return d, true
	}
	return appData{}, false
}

func (s *Server) appPage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !appNameRe.MatchString(name) {
		s.notFound(w, r)
		return
	}
	st := s.state()
	if st.Snap == nil {
		s.page(w, r, "app.html", "App", pageData{state: st})
		return
	}
	d, ok := findApp(st.Snap, name)
	if !ok {
		s.notFound(w, r)
		return
	}
	d.Records = evidence.RecordsFor(st.Snap, st.Now, func(rec *evidence.Record) bool {
		return rec.Scope != nil && rec.Scope.Kind == "app" && rec.Scope.Name == name
	})
	s.page(w, r, "app.html", d.App.Title, pageData{state: st, App: &d, Items: timelineItems(st, name)})
}

func (s *Server) apiApp(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !appNameRe.MatchString(name) {
		s.apiRefuse(w, r, http.StatusNotFound, "no such app")
		return
	}
	st := s.state()
	if st.Snap == nil {
		s.writeAPI(w, r, st, "", 0, nil)
		return
	}
	d, ok := findApp(st.Snap, name)
	if !ok {
		s.apiRefuse(w, r, http.StatusNotFound, "no such app")
		return
	}
	d.Records = evidence.RecordsFor(st.Snap, st.Now, func(rec *evidence.Record) bool {
		return rec.Scope != nil && rec.Scope.Kind == "app" && rec.Scope.Name == name
	})
	s.writeAPI(w, r, st, liveETag(st, "app-"+name), liveMaxAge, func(*evidence.Snapshot) any { return d })
}

// recordsData is the records API's answer.
type recordsData struct {
	Status  string                `json:"status"`
	Refused int                   `json:"refused"`
	Records []evidence.RecordView `json:"records"`
	// Categories lists all eight security categories, checked or not,
	// when the topic is security.
	Categories []categoryView `json:"categories,omitempty"`
}

func topicOf(r *evidence.Record) string {
	if r.Schema == evidence.CostSchema {
		return "cost"
	}
	if r.Topic == "" {
		return "other"
	}
	return r.Topic
}

func recordsOf(st state, topic string) recordsData {
	d := recordsData{Status: "not recorded", Records: []evidence.RecordView{}}
	if st.Snap == nil || st.Snap.Records == nil {
		return d
	}
	d.Status, d.Refused = st.Snap.Records.Status, st.Snap.Records.Refused
	d.Records = evidence.RecordsFor(st.Snap, st.Now, func(r *evidence.Record) bool {
		return topic == "" || topicOf(r) == topic
	})
	return d
}

func (s *Server) apiRecords(w http.ResponseWriter, r *http.Request) {
	topic := r.URL.Query().Get("topic")
	if len(r.URL.Query()["topic"]) > 1 || (topic != "" && !recordTopics[topic]) {
		s.apiRefuse(w, r, http.StatusBadRequest, "topic must be one of security, drill, benchmark, availability, rejected-build, build, other or cost")
		return
	}
	st := s.state()
	s.writeAPI(w, r, st, liveETag(st, "records-"+topic), liveMaxAge, func(*evidence.Snapshot) any {
		d := recordsOf(st, topic)
		if topic == "security" {
			d.Categories = securityCategories(st)
		}
		return d
	})
}

func (s *Server) lookupRecord(st state, id string) (evidence.RecordView, bool) {
	if st.Snap == nil {
		return evidence.RecordView{}, false
	}
	for _, v := range evidence.RecordsFor(st.Snap, st.Now, func(r *evidence.Record) bool { return r.ID == id }) {
		return v, true
	}
	return evidence.RecordView{}, false
}

func (s *Server) apiRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !evidence.RecordIDRe.MatchString(id) {
		s.apiRefuse(w, r, http.StatusNotFound, "no such record")
		return
	}
	st := s.state()
	if st.Snap == nil {
		s.writeAPI(w, r, st, "", 0, nil)
		return
	}
	v, ok := s.lookupRecord(st, id)
	if !ok {
		s.apiRefuse(w, r, http.StatusNotFound, "no such record")
		return
	}
	s.writeAPI(w, r, st, liveETag(st, "record-"+id), liveMaxAge, func(*evidence.Snapshot) any { return v })
}

func (s *Server) recordPage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !evidence.RecordIDRe.MatchString(id) {
		s.notFound(w, r)
		return
	}
	st := s.state()
	if st.Snap == nil {
		s.page(w, r, "record.html", "Evidence record", pageData{state: st})
		return
	}
	v, ok := s.lookupRecord(st, id)
	if !ok {
		s.notFound(w, r)
		return
	}
	s.page(w, r, "record.html", "Evidence record", pageData{state: st, Record: &v})
}
