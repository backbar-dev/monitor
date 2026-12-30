package web

import (
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/backbar-dev/monitor/internal/evidence"
)

const updatePageSize = 20

type updateList struct {
	Query             string
	Scope             string
	Items             []updateItem
	Total             int
	Page              int
	Pages             int
	First             int
	Last              int
	PreviousURL       string
	NextURL           string
	HostStatus        string
	AppsStatus        string
	AppChangesLeftOut int
	Searchable        bool
}

type updateItem struct {
	Kind string
	At   string
	Host *hostUpdateView
	App  *appUpdateView
}

type updateCandidate struct {
	Kind string
	At   string
	Host *evidence.HostUpdateRun
	App  *evidence.AppUpdateChange
}

type hostUpdateView struct {
	Run             evidence.HostUpdateRun
	SourceText      string
	OutcomeText     string
	RestartText     string
	Changes         []hostPackageChangeView
	SearchQuery     string
	ChangesFiltered bool
}

type hostPackageChangeView struct {
	Change     evidence.HostPackageChange
	ActionText string
	SearchURL  string
	Transition string
}

type appUpdateView struct {
	Change       evidence.AppUpdateChange
	AppName      string
	AppPath      string
	EvidenceText string
	OutcomeText  string
	FromText     string
	ToText       string
}

func (s *Server) updatesPage(w http.ResponseWriter, r *http.Request) {
	st := s.state()
	d := pageData{state: st, UpdateList: makeUpdateList(st.Snap, r)}
	if resultRequest(w, r, "updates-results") {
		if d.UpdateList == nil || !d.UpdateList.Searchable {
			refreshResults(w)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		s.renderPartial(w, r, http.StatusOK, "updates-results", d)
		return
	}
	s.page(w, r, "updates.html", "Update history", d)
}

func makeUpdateList(snap *evidence.Snapshot, r *http.Request) *updateList {
	q := boundedUpdateQuery(r.URL.Query().Get("q"))
	scope := r.URL.Query().Get("scope")
	if scope != "host" && scope != "apps" {
		scope = "all"
	}
	page := 1
	if n, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && n > 1 {
		page = n
	}
	list := &updateList{Query: q, Scope: scope, Page: page, Items: []updateItem{}}
	if snap == nil || snap.Updates == nil {
		return list
	}
	u := snap.Updates
	list.HostStatus = u.Host.Status
	list.AppsStatus = u.Apps.Status
	list.Searchable = u.Host.Status == evidence.Measured || u.Apps.Status == evidence.Measured
	// If a feed disappears, never answer a link to one history with
	// results from the other just because the names happen to match.
	if q == "" && ((scope == "host" && u.Host.Status != evidence.Measured) ||
		(scope == "apps" && u.Apps.Status != evidence.Measured)) {
		scope = "all"
		list.Scope = scope
	}
	items := make([]updateCandidate, 0, len(u.Host.Runs)+len(u.Apps.Changes))
	needle := strings.ToLower(q)
	if scope != "apps" && u.Host.Status == evidence.Measured {
		for i := range u.Host.Runs {
			run := &u.Host.Runs[i]
			if needle != "" && !hostRunMatches(*run, needle) {
				continue
			}
			items = append(items, updateCandidate{Kind: "host", At: runAt(*run), Host: run})
		}
	}
	if scope != "host" && u.Apps.Status == evidence.Measured {
		if n := u.Apps.ChangesLeftOut; n != nil && *n > 0 {
			list.AppChangesLeftOut = *n
		}
		for i := range u.Apps.Changes {
			change := &u.Apps.Changes[i]
			if !appChangeMatches(*change, needle) {
				continue
			}
			items = append(items, updateCandidate{Kind: "app", At: change.At, App: change})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, aok := updateTime(items[i].At)
		b, bok := updateTime(items[j].At)
		if aok != bok {
			return aok
		}
		return a.After(b)
	})
	list.Total = len(items)
	list.Pages = (list.Total + updatePageSize - 1) / updatePageSize
	if list.Pages == 0 {
		list.Pages = 1
	}
	if list.Page > list.Pages {
		list.Page = list.Pages
	}
	start := (list.Page - 1) * updatePageSize
	end := start + updatePageSize
	if end > list.Total {
		end = list.Total
	}
	if start < end {
		for _, candidate := range items[start:end] {
			item := updateItem{Kind: candidate.Kind, At: candidate.At}
			if candidate.Host != nil {
				item.Host = hostUpdate(*candidate.Host, q)
			} else if candidate.App != nil {
				item.App = appUpdate(*candidate.App, snap)
			}
			list.Items = append(list.Items, item)
		}
		list.First = start + 1
		list.Last = end
	}
	if list.Page > 1 {
		list.PreviousURL = updatesURL(q, scope, list.Page-1)
	}
	if list.Page < list.Pages {
		list.NextURL = updatesURL(q, scope, list.Page+1)
	}
	return list
}

func boundedUpdateQuery(q string) string {
	q = strings.TrimSpace(q)
	if utf8.RuneCountInString(q) <= 100 {
		return q
	}
	runes := []rune(q)
	return string(runes[:100])
}

func updatesURL(q, scope string, page int) string {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	if scope != "all" {
		v.Set("scope", scope)
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if encoded := v.Encode(); encoded != "" {
		return "/updates/?" + encoded
	}
	return "/updates/"
}

func hostRunMatches(run evidence.HostUpdateRun, needle string) bool {
	if needle == "" {
		return true
	}
	for _, change := range run.Changes {
		if strings.Contains(strings.ToLower(change.Package), needle) {
			return true
		}
	}
	return false
}

func appChangeMatches(change evidence.AppUpdateChange, needle string) bool {
	if needle == "" {
		return true
	}
	for _, value := range []string{change.Service, stringValue(change.App), change.Title, change.Image} {
		if strings.Contains(strings.ToLower(value), needle) {
			return true
		}
	}
	return false
}

func hostUpdate(run evidence.HostUpdateRun, query string) *hostUpdateView {
	needle := strings.ToLower(query)
	v := &hostUpdateView{
		Run: run, SourceText: updateSource(run.By), OutcomeText: hostOutcome(run.Outcome),
		RestartText: restartText(stringValue(run.Restart.State)), Changes: make([]hostPackageChangeView, 0, len(run.Changes)),
		SearchQuery: query, ChangesFiltered: query != "",
	}
	for _, change := range run.Changes {
		if needle != "" && !strings.Contains(strings.ToLower(change.Package), needle) {
			continue
		}
		searchURL := ""
		if change.Package != "" {
			searchURL = "/packages/?q=" + url.QueryEscape(change.Package)
		}
		v.Changes = append(v.Changes, hostPackageChangeView{
			Change: change, ActionText: packageAction(change.Action), SearchURL: searchURL,
			Transition: hostPackageTransition(change),
		})
	}
	return v
}

func hostPackageTransition(change evidence.HostPackageChange) string {
	if change.Action == "installed" && change.From == nil {
		return "Installed as " + packageVersion(change.To) + " with no previous version"
	}
	if change.Action == "removed" && change.To == nil {
		return "Removed from version " + packageVersion(change.From) + " with no resulting version"
	}
	return ""
}

func packageVersion(version *string) string {
	if version == nil || strings.TrimSpace(*version) == "" {
		return "Not recorded"
	}
	return *version
}

func appUpdate(change evidence.AppUpdateChange, snap *evidence.Snapshot) *appUpdateView {
	v := &appUpdateView{
		Change: change, EvidenceText: appEvidence(change.Evidence), OutcomeText: appOutcome(change.Outcome),
		FromText: appImageText(change.From, "New app with no earlier image"),
		ToText:   appImageText(change.To, "No resulting image was recorded"),
	}
	if change.App != nil {
		v.AppName = *change.App
		v.AppPath = servicePath(snap, *change.App)
	}
	return v
}

func updateSource(by string) string {
	switch by {
	case "unattended-upgrades":
		return "Automatic unattended upgrades"
	case "machine":
		return "Machine release"
	case "person":
		return "Person"
	case "unknown":
		return "Unknown source"
	default:
		return "Source not recorded"
	}
}

func hostOutcome(outcome string) string {
	switch outcome {
	case "succeeded":
		return "Succeeded"
	case "failed":
		return "Failed"
	case "interrupted":
		return "Interrupted; no end was recorded"
	default:
		return "Outcome not recorded"
	}
}

func restartText(state string) string {
	switch state {
	case "not needed":
		return "Not needed"
	case "waiting":
		return "Waiting for restart"
	case "restarted":
		return "Restart recorded"
	default:
		return "Restart status not recorded"
	}
}

func packageAction(action string) string {
	switch action {
	case "upgraded":
		return "Upgraded"
	case "installed":
		return "Installed"
	case "removed":
		return "Removed"
	case "downgraded":
		return "Downgraded"
	case "reinstalled":
		return "Reinstalled"
	default:
		return "Action not recorded"
	}
}

func appEvidence(evidenceKind string) string {
	switch evidenceKind {
	case "release history":
		return "Recorded in the release history"
	case "running containers":
		return "Observed in running containers at the recorded time"
	default:
		return "Evidence source not recorded"
	}
}

func appOutcome(outcome string) string {
	switch outcome {
	case "succeeded":
		return "Succeeded"
	case "rolled back":
		return "Rolled back"
	case "failed":
		return "Failed"
	case "not recorded":
		return "Outcome not recorded"
	default:
		return "Outcome not recorded"
	}
}

func appImageText(image *evidence.AppUpdateImage, missing string) string {
	if image == nil {
		return missing
	}
	if image.Version != nil && strings.TrimSpace(*image.Version) != "" {
		return *image.Version
	}
	if image.Digest != nil && strings.TrimSpace(*image.Digest) != "" {
		return "Image digest " + *image.Digest
	}
	return "Version and image digest not recorded"
}

func stringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func runAt(run evidence.HostUpdateRun) string {
	if run.FinishedAt != nil && *run.FinishedAt != "" {
		return *run.FinishedAt
	}
	return stringValue(run.StartedAt)
}

func updateTime(s string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, s)
	return t, err == nil
}
