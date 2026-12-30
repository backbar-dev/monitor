package web

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestOtherVisibility(t *testing.T) {
	for _, mode := range []string{"named", "legacy-running-only", "legacy-incomplete", "stopped", "transition"} {
		t.Run(mode, func(t *testing.T) {
			f := rvNewSnap(t)
			s := rvJSONOf(t, f.files["services.json"])
			apps := s["apps"].([]any)[:3]
			a := apps[2].(map[string]any)
			a["name"] = "interlock-internal"
			a["title"] = "Interlock internal"
			a["purpose"] = "Runs the internal Interlock sign-in service."
			a["status"] = "running"
			a["containers_running"] = 1
			a["memory_mib"] = rvMetricJSON(20, "MiB", "measured", "")
			s["apps"] = apps
			other := map[string]any{"containers_running": 0, "containers_total": 0, "memory_mib": rvMetricJSON(nil, "MiB", "not measured", "No other container is running.")}
			if mode == "legacy-running-only" {
				delete(other, "containers_total")
			}
			if mode == "legacy-incomplete" {
				delete(other, "containers_running")
				delete(other, "containers_total")
			}
			if mode == "stopped" {
				other["containers_total"] = 2
				other["restarts"] = rvMetricJSON(3, "restarts", "measured", "")
			}
			s["other"] = other
			f.put("services.json", s)
			dir := f.write()
			if mode == "transition" {
				before, _ := changeFixture(t)
				id := fixtureGen.Add(-30 * time.Second).Format("2006-01-02T15-04-05Z")
				if err := os.Rename(filepath.Join(before, "snapshots", id), filepath.Join(dir, "snapshots", id)); err != nil {
					t.Fatal(err)
				}
			}
			h := newServer(t, Site{}, opts{dir: dir, now: fixtureGen.Add(20 * time.Second)})
			read := func(path string) string {
				r := get(h, path)
				if r.Code != 200 {
					t.Fatal(path, r.Code)
				}
				return r.Body.String()
			}
			home := read("/")
			list := read("/services/")
			must := func(b, w string) {
				if !strings.Contains(b, w) {
					t.Fatalf("missing %q", w)
				}
			}
			must(home, `href="/services/">View services`)
			must(home, "Containers running</span><strong>4</strong>")
			must(list, "Runs the internal Interlock sign-in service.")
			for _, name := range []string{"website", "monitor", "interlock-internal"} {
				path := "/services/" + name + "/"
				must(list, "href=\""+path+"\"")
				detail := read(path)
				must(detail, "href=\"/services/\"")
				if name == "interlock-internal" {
					must(detail, "<h1>Interlock internal</h1>")
					must(detail, "1 of 1 containers")
					must(detail, "Runs the internal Interlock sign-in service.")
				}
			}
			for _, link := range regexp.MustCompile(`href="/services/#([^"]+)"`).FindAllStringSubmatch(home, -1) {
				if strings.Count(list, `id="`+link[1]+`"`) != 1 {
					t.Fatal("unresolved target", link[1])
				}
			}
			target := strings.Contains(home, `href="/services/#other-containers"`)
			row := strings.Contains(list, `id="other-containers"`)
			t.Log("four running; three detail routes HTTP 200; Other link, row", target, row)
			if row != (mode != "named" && mode != "legacy-running-only") || target != (mode == "transition") {
				t.Fatal("wrong row or link")
			}
			if mode == "legacy-incomplete" {
				must(home, "Container status unavailable")
				must(list, "could not be reconciled")
				must(list, "Containers running</dt><dd>Unavailable</dd>")
				if strings.Contains(home, "4 named") {
					t.Fatal("claimed complete")
				}
				return
			}
			must(home, "4 named")
			must(list, "4 containers</strong> · 4 in named services.")
			if mode == "stopped" {
				must(list, "Containers running</dt><dd>0 of 2</dd>")
				must(list, "Restarts</dt><dd>3</dd>")
			}
			if mode == "transition" {
				must(list, "-1 running")
				must(home, "-1 running")
			}
		})
	}
}
