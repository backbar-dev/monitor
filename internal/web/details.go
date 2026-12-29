package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func (s *Server) systemPage(w http.ResponseWriter, r *http.Request) {
	s.page(w, r, "system.html", "System and scheduled work", pageData{state: s.state()})
}

func (s *Server) vulnerabilitiesPage(w http.ResponseWriter, r *http.Request) {
	s.page(w, r, "vulnerabilities.html", "Vulnerability scan", pageData{state: s.state()})
}

// A verified snapshot may lack a particular reading. In that case data is
// null and the envelope still identifies the snapshot that was checked.
func (s *Server) detailAPI(part string, reading func(*evidence.Snapshot) any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		st := s.state()
		s.writeAPI(w, r, st, liveETag(st, part), liveMaxAge, reading)
	}
}

func known(v any) string {
	switch x := v.(type) {
	case *string:
		if x != nil {
			return known(*x)
		}
	case string:
		if strings.TrimSpace(x) != "" {
			return x
		}
	case *int:
		if x != nil {
			return strconv.Itoa(*x)
		}
	case int:
		return strconv.Itoa(x)
	case *bool:
		if x != nil {
			return known(*x)
		}
	case bool:
		if x {
			return "Yes"
		}
		return "No"
	}
	return "Not recorded"
}

// Return plain strings so that html/template still escapes every link.
func publicLink(v any) string {
	text := known(v)
	u, err := url.Parse(text)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return ""
	}
	return text
}

func matchesCheck(res evidence.Result, needle string) bool {
	if needle == "" {
		return true
	}
	searchable := []string{res.ID, res.Title, res.Section, res.Severity, res.Detail}
	if ex := res.Exception; ex != nil {
		searchable = append(searchable, ex.Title, ex.Section, ex.Reason)
	}
	for _, label := range searchable {
		if strings.Contains(strings.ToLower(label), needle) {
			return true
		}
	}
	return false
}

func (d *pageData) paginateChecks(requested string) {
	const size = 25
	d.CheckTotal = len(d.Rows)
	if d.CheckTotal == 0 {
		return
	}
	wanted, _ := strconv.Atoi(requested)
	pages := (d.CheckTotal-1)/size + 1
	page := min(max(wanted, 1), pages)
	d.CheckStart = (page-1)*size + 1
	d.CheckEnd = min(page*size, d.CheckTotal)
	d.Rows = d.Rows[d.CheckStart-1 : d.CheckEnd]
	link := func(page int) string {
		q := url.Values{}
		if d.Query != "" {
			q.Set("q", d.Query)
		}
		if d.Filter != "" {
			q.Set("result", d.Filter)
		}
		q.Set("page", strconv.Itoa(page))
		return "/assurance/" + d.Run.Suite + "/" + d.Run.RunID + "/?" + q.Encode()
	}
	if page > 1 {
		d.CheckPrevious = link(page - 1)
	}
	if page < pages {
		d.CheckNext = link(page + 1)
	}
}

// A Compose service and the app that contains it need not have the same name.
// Only link to an app that appears in this snapshot.
func servicePath(sn *evidence.Snapshot, name string) string {
	if sn == nil || !appNameRe.MatchString(name) {
		return ""
	}
	if _, ok := findApp(sn, name); !ok {
		return ""
	}
	return "/services/" + name + "/"
}
