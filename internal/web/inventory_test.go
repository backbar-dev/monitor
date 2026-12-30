package web

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

func TestInventoryJourney(t *testing.T) {
	for _, age := range []int{20, 600} {
		h := newServer(t, Site{}, opts{now: fixtureGen.Add(time.Duration(age) * time.Second)})
		home := get(h, "/").Body.String()
		m := regexp.MustCompile(`href="/services/#(service-[0-9a-f]{64})"`).FindStringSubmatch(home)
		if len(m) != 2 || !strings.Contains(home, "Latest recorded container") || strings.Contains(home, "out of date") != (age == 600) {
			t.Fatalf("overview age %d", age)
		}
		apps := get(h, "/services/").Body.String()
		_, tail, ok := strings.Cut(apps, `id="`+m[1]+`"`)
		row, _, _ := strings.Cut(tail, "</tr>")
		if !ok || !strings.Contains(row, `href="/services/gateway/"`) || !strings.Contains(row, "Not running") || !strings.Contains(apps, "Other containers") {
			t.Fatal("inventory mismatch")
		}
		detail := get(h, "/services/gateway/")
		if detail.Code != 200 || !strings.Contains(detail.Body.String(), "Not running") {
			t.Fatal("detail missing")
		}
	}
}
func TestInventoryLinkScope(t *testing.T) {
	s := &evidence.Snapshot{ID: "one"}
	s.Services.Apps = []evidence.App{{Name: "gateway"}}
	before := serviceAnchor(s, "gateway")
	s.ID = "two"
	if before == "" || before == serviceAnchor(s, "gateway") {
		t.Fatal("not snapshot specific")
	}
	s.Services.Apps = append(s.Services.Apps, s.Services.Apps[0])
	if serviceAnchor(s, "gateway") != "" || serviceAnchor(s, "other") != "" {
		t.Fatal("ambiguous target")
	}
}
