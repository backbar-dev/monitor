package web

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func TestUpdateListSearchScopeAndPaging(t *testing.T) {
	when := "2026-12-28T12:00:00Z"
	version := "2.4.1"
	digest := "sha256:trial"
	appName := "updates-test-app"
	snap := &evidence.Snapshot{Updates: &evidence.Updates{
		Host: evidence.UpdateHost{Status: evidence.Measured, Runs: []evidence.HostUpdateRun{{
			StartedAt: &when,
			Changes:   []evidence.HostPackageChange{{Package: "trial-agent", Action: "upgraded"}},
		}}},
		Apps: evidence.UpdateApps{Status: evidence.Measured, Changes: []evidence.AppUpdateChange{{
			At: when, Service: "updates-test-worker", App: &appName, Title: "Update test app", Evidence: "running containers",
			From: &evidence.AppUpdateImage{Digest: &digest}, To: &evidence.AppUpdateImage{Version: &version},
		}}},
	}, Services: evidence.Services{Apps: []evidence.App{{Name: appName}}}}
	all := makeUpdateList(snap, httptest.NewRequest("GET", "/updates/", nil))
	if !all.Searchable || all.Total != 2 || len(all.Items) != 2 || all.Items[0].Kind != "host" || all.Items[1].Kind != "app" {
		t.Fatalf("unexpected combined update list: %+v", all)
	}
	if all.Items[1].App.FromText != "Image digest "+digest || all.Items[1].App.ToText != version ||
		all.Items[1].App.EvidenceText != "Observed in running containers at the recorded time" {
		t.Fatalf("application evidence was not distinguished: %+v", all.Items[1].App)
	}
	if all.Items[1].App.AppPath != "/services/"+appName+"/" || all.Items[1].App.AppName != appName ||
		all.Items[1].App.Change.Service == all.Items[1].App.AppName {
		t.Fatalf("distinct compose service or current app link was lost: %+v", all.Items[1].App)
	}
	packages := makeUpdateList(snap, httptest.NewRequest("GET", "/updates/?q=trial-agent&scope=host", nil))
	if packages.Total != 1 || packages.Items[0].Host == nil || packages.Items[0].Host.Changes[0].SearchURL != "/packages/?q=trial-agent" {
		t.Fatalf("package query did not lead to its inventory: %+v", packages)
	}
	apps := makeUpdateList(snap, httptest.NewRequest("GET", "/updates/?q=UPDATES-TEST-APP&scope=apps", nil))
	if apps.Total != 1 || apps.Items[0].App == nil || apps.Items[0].App.AppPath != "/services/"+appName+"/" {
		t.Fatalf("app query did not resolve its service: %+v", apps)
	}
	missingApp := "updates-test-app-absent"
	snap.Updates.Apps.Changes = append(snap.Updates.Apps.Changes, evidence.AppUpdateChange{Service: "updates-test-worker", App: &missingApp})
	missing := makeUpdateList(snap, httptest.NewRequest("GET", "/updates/?q="+missingApp+"&scope=apps", nil))
	if missing.Total != 1 || missing.Items[0].App.AppPath != "" {
		t.Fatalf("link was made for an app absent from the current snapshot: %+v", missing.Items)
	}
}

func TestUpdateListBoundsQueryAndKeepsPageState(t *testing.T) {
	changes := make([]evidence.AppUpdateChange, updatePageSize+1)
	query := strings.Repeat("x", 100)
	for i := range changes {
		changes[i] = evidence.AppUpdateChange{Service: query, Title: "Gateway", Outcome: "succeeded"}
	}
	snap := &evidence.Snapshot{Updates: &evidence.Updates{
		Apps: evidence.UpdateApps{Status: evidence.Measured, Changes: changes},
	}}
	long := make([]rune, 101)
	for i := range long {
		long[i] = 'x'
	}
	view := makeUpdateList(snap, httptest.NewRequest("GET", "/updates/?q="+url.QueryEscape(string(long))+"&scope=apps&page=9000", nil))
	if len([]rune(view.Query)) != 100 || view.Total != updatePageSize+1 || view.Page != 2 ||
		view.First != updatePageSize+1 || view.Last != view.Total || view.PreviousURL != updatesURL(view.Query, "apps", 1) || view.NextURL != "" {
		t.Fatalf("unexpected bounded last page: %+v", view)
	}
}

func TestUpdateSearchShowsOnlyMatchingHostChanges(t *testing.T) {
	started := "2026-12-28T12:00:00Z"
	upgraded := 3
	run := evidence.HostUpdateRun{
		StartedAt: &started,
		Counts:    &evidence.UpdateCounts{Upgraded: &upgraded},
		Changes: []evidence.HostPackageChange{
			{Package: "unrelated-library", Action: "upgraded"},
			{Package: "trial-agent", Action: "upgraded"},
			{Package: "trial-agent-doc", Action: "installed"},
		},
	}
	snap := &evidence.Snapshot{Updates: &evidence.Updates{
		Host: evidence.UpdateHost{Status: evidence.Measured, Runs: []evidence.HostUpdateRun{run}},
	}}
	filtered := makeUpdateList(snap, httptest.NewRequest("GET", "/updates/?q=trial-agent&scope=host", nil))
	if filtered.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].Host == nil ||
		len(filtered.Items[0].Host.Changes) != 2 || !filtered.Items[0].Host.ChangesFiltered ||
		filtered.Items[0].Host.SearchQuery != "trial-agent" || filtered.Items[0].Host.Run.Counts.Upgraded != &upgraded {
		t.Fatalf("host search did not preserve run context and only matching changes: %+v", filtered)
	}
	wholeRun := makeUpdateList(snap, httptest.NewRequest("GET", "/updates/?scope=host", nil))
	if len(wholeRun.Items) != 1 || wholeRun.Items[0].Host == nil || len(wholeRun.Items[0].Host.Changes) != 3 || wholeRun.Items[0].Host.ChangesFiltered {
		t.Fatalf("ordinary navigation did not show the whole run: %+v", wholeRun)
	}
}

func TestUpdateListDoesNotInventMissingFeed(t *testing.T) {
	view := makeUpdateList(&evidence.Snapshot{}, httptest.NewRequest("GET", "/updates/", nil))
	if view.Searchable || view.Total != 0 || view.HostStatus != "" || view.AppsStatus != "" {
		t.Fatalf("missing update file looked measured: %+v", view)
	}
	view = makeUpdateList(&evidence.Snapshot{Updates: &evidence.Updates{
		Host: evidence.UpdateHost{Status: evidence.NotMeasured, Runs: []evidence.HostUpdateRun{{}}},
		Apps: evidence.UpdateApps{Status: evidence.Measured},
	}}, httptest.NewRequest("GET", "/updates/?scope=host", nil))
	if !view.Searchable || view.Total != 0 || view.HostStatus != evidence.NotMeasured || view.Scope != "all" {
		t.Fatalf("unmeasured host feed exposed runs: %+v", view)
	}
	view = makeUpdateList(&evidence.Snapshot{Updates: &evidence.Updates{
		Host: evidence.UpdateHost{Status: evidence.NotMeasured},
		Apps: evidence.UpdateApps{Status: evidence.Measured, Changes: []evidence.AppUpdateChange{{Service: "gateway"}}},
	}}, httptest.NewRequest("GET", "/updates/?scope=host", nil))
	if !view.Searchable || view.Scope != "all" || view.Total != 1 {
		t.Fatalf("unavailable scope was offered alongside measured app history: %+v", view)
	}
}

func TestScopedSearchDoesNotSwitchHistories(t *testing.T) {
	snap := &evidence.Snapshot{Updates: &evidence.Updates{
		Host: evidence.UpdateHost{Status: evidence.Measured, Runs: []evidence.HostUpdateRun{{
			Changes: []evidence.HostPackageChange{{Package: "python3-requests"}},
		}}},
		Apps: evidence.UpdateApps{Status: evidence.NotMeasured},
	}}
	view := makeUpdateList(snap, httptest.NewRequest("GET", "/updates/?q=requests&scope=apps", nil))
	if view.Scope != "apps" || view.Total != 0 {
		t.Fatal("app history returned a host package")
	}
}

func TestUpdatesHTMXRefreshesWhenFeedIsUnavailable(t *testing.T) {
	h := newServer(t, Site{})
	response := do(h, "GET", "/updates/?q=trial", map[string]string{"HX-Request": "true"})
	if response.Code != 204 || response.Header().Get("HX-Refresh") != "true" || response.Body.Len() != 0 {
		t.Fatalf("unavailable HTMX search did not request a full page refresh: status=%d headers=%v body=%q", response.Code, response.Header(), response.Body.String())
	}
}

func TestHostPackageTransitionExplainsOnlyExpectedMissingVersion(t *testing.T) {
	version := "1.2-test"
	installed := hostPackageTransition(evidence.HostPackageChange{Action: "installed", To: &version})
	removed := hostPackageTransition(evidence.HostPackageChange{Action: "removed", From: &version})
	if installed != "Installed as 1.2-test with no previous version" ||
		removed != "Removed from version 1.2-test with no resulting version" {
		t.Fatalf("expected installed and removed transitions, got %q and %q", installed, removed)
	}
	if hostPackageTransition(evidence.HostPackageChange{Action: "installed", From: &version, To: &version}) != "" ||
		hostPackageTransition(evidence.HostPackageChange{Action: "removed", From: &version, To: &version}) != "" {
		t.Fatal("inconsistent version fields were treated as an intentional absence")
	}
}
