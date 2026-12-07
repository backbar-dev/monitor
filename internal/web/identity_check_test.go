package web

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// The identity check cell (CRM-007-F1): only enforce reads as checked; warn
// and off are failing cells; an app that has not reported its mode is
// "not reported", never a pass, and never a badge.
func TestIdentityCheckCell(t *testing.T) {
	cell := regexp.MustCompile(`(?s)<div class="fact[^"]*"><dt>.{0,600}?Signed identity check</dt>.*?</div>`)
	for _, c := range []struct {
		mode      any
		want      string
		class     string
		forbidden []string
	}{
		{nil, "Not reported", "fact fact--missing", []string{"Enforced"}},
		{map[string]any{"mode": "warn"}, "Warns only", "fact fact--edge", []string{"Enforced"}},
		{map[string]any{"mode": "off"}, "Off", "fact fact--edge", []string{"Enforced"}},
		{map[string]any{"mode": "enforce"}, "Enforced", "fact\"", nil},
		{map[string]any{"mode": "sometimes"}, "Not reported", "fact fact--missing", []string{"Enforced"}},
	} {
		s := rvNewSnap(t)
		rvServicesWithRelease(t, s, rvMonitorPublished)
		if c.mode != nil {
			v := rvJSONOf(t, s.files["services.json"])
			for _, a := range v["apps"].([]any) {
				if a.(map[string]any)["name"] == "monitor" {
					a.(map[string]any)["identity_check"] = c.mode
				}
			}
			s.put("services.json", v)
		}
		page := rvBody(t, s.server(), "/monitor/services/monitor/")
		m := cell.FindString(page)
		if m == "" || !strings.Contains(m, c.want) || !strings.Contains(m, `class="`+strings.TrimSuffix(c.class, `"`)) {
			t.Errorf("mode %v: cell = %q", c.mode, m)
		}
		if strings.Contains(m, "badge") || rvSuccessStyled(m) {
			t.Errorf("mode %v: the cell is a badge or success-styled", c.mode)
		}
		for _, f := range c.forbidden {
			if strings.Contains(m, f) {
				t.Errorf("mode %v: the cell says %q", c.mode, f)
			}
		}
	}
}

func rvJSONOf(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}
