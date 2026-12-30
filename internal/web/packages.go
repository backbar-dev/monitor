package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/backbar-dev/monitor/internal/evidence"
)

const packagePageSize = 25

type packageList struct {
	Query, Update      string
	First, Last, Total int
	UnknownOrigin      int
	Previous, Next     string
	Rows               []packageRow
}

type packageRow struct {
	evidence.Package
	Waiting bool
	State   string
	Changes string
}

func (s *Server) packagesPage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	d := pageData{state: st}
	if st.Snap != nil && st.Snap.Packages != nil && st.Snap.Packages.Status == evidence.Measured {
		d.PackageList = listPackages(st.Snap.Packages, r.URL.Query())
	}
	if resultRequest(w, r, "package-results") {
		if d.PackageList == nil {
			refreshResults(w)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		s.renderPartial(w, r, http.StatusOK, "package-results", d)
		return
	}
	s.page(w, r, "packages.html", "Packages", d)
}

func listPackages(inventory *evidence.Packages, query url.Values) *packageList {
	chars := []rune(strings.TrimSpace(query.Get("q")))
	view := &packageList{Query: string(chars[:min(len(chars), 120)])}
	switch filter := query.Get("update"); filter {
	case "waiting", "security", "phased", "not-checked":
		view.Update = filter
	}
	needle := strings.ToLower(view.Query)
	measured := inventory.UpdatesStatus == evidence.Measured
	var matches []int
	for i, p := range inventory.Packages {
		if strings.TrimSpace(stringValue(p.Origin)) == "" {
			view.UnknownOrigin++
		}
		if matchesPackage(p, measured, needle, view.Update) {
			matches = append(matches, i)
		}
	}
	view.Total = len(matches)
	if view.Total == 0 {
		return view
	}

	requested, _ := strconv.Atoi(query.Get("page"))
	pages := (view.Total-1)/packagePageSize + 1
	page := min(max(requested, 1), pages)
	start := (page - 1) * packagePageSize
	view.First, view.Last = start+1, min(start+packagePageSize, view.Total)
	for _, i := range matches[start:view.Last] {
		p := inventory.Packages[i]
		row := packageRow{Package: p, State: "Not checked"}
		if measured {
			switch p.UpdateState {
			case "waiting":
				row.Waiting, row.State = true, "Waiting"
			case "current":
				row.State = "Current"
			}
		}
		if p.Name != "" {
			row.Changes = updatesURL(p.Name, "host", 1)
		}
		view.Rows = append(view.Rows, row)
	}

	params := url.Values{}
	if view.Query != "" {
		params.Set("q", view.Query)
	}
	if view.Update != "" {
		params.Set("update", view.Update)
	}
	if page > 1 {
		params.Set("page", strconv.Itoa(page-1))
		view.Previous = "/packages/?" + params.Encode()
	}
	if page < pages {
		params.Set("page", strconv.Itoa(page+1))
		view.Next = "/packages/?" + params.Encode()
	}
	return view
}

func matchesPackage(p evidence.Package, measured bool, needle, filter string) bool {
	if needle != "" && !strings.Contains(strings.ToLower(p.Name), needle) &&
		!strings.Contains(strings.ToLower(p.Version), needle) {
		return false
	}
	switch filter {
	case "waiting":
		return measured && p.UpdateState == "waiting"
	case "security":
		return measured && p.UpdateState == "waiting" && p.Update != nil && p.Update.Security != nil && *p.Update.Security
	case "phased":
		return measured && p.UpdateState == "waiting" && p.Update != nil && p.Update.Phased != nil && *p.Update.Phased
	case "not-checked":
		return !measured || (p.UpdateState != "current" && p.UpdateState != "waiting")
	}
	return true
}
