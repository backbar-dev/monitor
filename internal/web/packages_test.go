package web

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func TestPackageSearchAndPaging(t *testing.T) {
	inventory := &evidence.Packages{UpdatesStatus: evidence.Measured}
	for i := range packagePageSize + 2 {
		inventory.Packages = append(inventory.Packages, evidence.Package{
			Name: fmt.Sprintf("trial-%02d", i), Version: "1.2-test", UpdateState: "waiting",
		})
	}
	query := url.Values{"q": {"  1.2-TEST  "}, "update": {"waiting"}}
	first := listPackages(inventory, query)
	if first.Query != "1.2-TEST" || first.Total != packagePageSize+2 ||
		first.First != 1 || first.Last != packagePageSize || len(first.Rows) != packagePageSize ||
		first.Previous != "" || first.Next != "/packages/?page=2&q=1.2-TEST&update=waiting" {
		t.Fatalf("unexpected first page: %+v", first)
	}
	if first.Rows[0].Changes != "/updates/?q=trial-00&scope=host" || first.Rows[0].Name != "trial-00" {
		t.Fatalf("unexpected update history link: %+v", first.Rows[0])
	}
	query.Set("page", "9000")
	last := listPackages(inventory, query)
	if last.First != packagePageSize+1 || last.Last != first.Total || len(last.Rows) != 2 ||
		last.Previous != "/packages/?page=1&q=1.2-TEST&update=waiting" || last.Next != "" {
		t.Fatalf("unexpected final page: %+v", last)
	}
	query.Set("q", "TRIAL-00")
	got := listPackages(inventory, query)
	if got.UnknownOrigin != len(inventory.Packages) {
		t.Error("search narrowed the origin count for the whole inventory")
	}
	if got.Total != 1 || got.Rows[0].Name != "trial-00" {
		t.Fatalf("name query did not narrow results: %+v", got)
	}
	query.Set("q", strings.Repeat("x", 121))
	if got := listPackages(inventory, query); got.Total != 0 || len(got.Query) != 120 {
		t.Fatalf("long query was not bounded: %+v", got)
	}
}

func TestPackageUpdateFilters(t *testing.T) {
	yes, no := true, false
	inventory := &evidence.Packages{UpdatesStatus: evidence.Measured, Packages: []evidence.Package{
		{Name: "example-current", UpdateState: "current"},
		{Name: "example-security", UpdateState: "waiting", Update: &evidence.PackageUpdate{Security: &yes, Phased: &no}},
		{Name: "example-phased", UpdateState: "waiting", Update: &evidence.PackageUpdate{Phased: &yes}},
		{Name: "example-unchecked", UpdateState: "not checked"},
	}}
	for _, tc := range []struct {
		filter string
		want   string
		total  int
	}{
		{"waiting", "example-security", 2},
		{"security", "example-security", 1},
		{"phased", "example-phased", 1},
		{"not-checked", "example-unchecked", 1},
		{"unrecognised", "example-current", 4},
	} {
		t.Run(tc.filter, func(t *testing.T) {
			view := listPackages(inventory, url.Values{"update": {tc.filter}})
			if view.Total != tc.total || view.Rows[0].Name != tc.want {
				t.Fatalf("unexpected filtered results: %+v", view)
			}
		})
	}

	inventory.UpdatesStatus = evidence.NotMeasured
	waiting := listPackages(inventory, url.Values{"update": {"waiting"}})
	unchecked := listPackages(inventory, url.Values{"update": {"not-checked"}})
	if waiting.Total != 0 || unchecked.Total != 4 || unchecked.Rows[0].State != "Not checked" {
		t.Fatalf("unmeasured update check looked current or waiting: %+v, %+v", waiting, unchecked)
	}
}
