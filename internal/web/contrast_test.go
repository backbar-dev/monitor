package web

import (
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestThemeContrast checks both themes against WCAG 2.2 AA: 4.5:1 for every
// pair of text and background the pages use, and 3:1 for the marks that
// carry meaning without text (link underlines, the focus ring, chart lines
// and the freshness tick). The light values come from brand/brand.css's
// :root block, and the dark values from the dark theme in app.css, laid
// over the light ones.
func TestThemeContrast(t *testing.T) {
	brandCSS, err := os.ReadFile("../../brand/brand.css")
	if err != nil {
		t.Fatal(err)
	}
	appCSS, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	light := vars(block(string(brandCSS), ":root {"))
	dark := map[string]string{}
	for k, v := range light {
		dark[k] = v
	}
	for k, v := range vars(block(string(appCSS), "@media not all and (prefers-color-scheme: light)")) {
		dark[k] = v
	}
	if len(light) < 30 || len(dark) < 30 || dark["ground"] == light["ground"] {
		t.Fatalf("could not read both themes: %d light, %d dark", len(light), len(dark))
	}

	text := [][2]string{
		{"ink", "ground"}, {"ink", "surface"}, {"ink", "primary-tint"},
		{"muted", "ground"}, {"muted", "surface"}, {"muted", "primary-tint"},
		{"on-primary", "primary"}, {"on-highlight", "highlight"}, {"on-band", "band"},
		{"on-accent-3", "accent-3"}, {"on-danger", "danger"},
		{"success-ink", "success-tint"}, {"warning-ink", "warning-tint"}, {"danger-ink", "danger-tint"},
	}
	marks := [][2]string{
		{"highlight", "ground"}, {"highlight", "surface"}, // link underlines, the current tab, light chart lines
		{"success", "ground"}, // the freshness tick
	}
	// Dark only: the masthead sits on the band, and chart lines are cyan.
	for _, p := range [][2]string{{"ink", "band"}} {
		if r := ratio(t, dark, p[0], p[1]); r < 4.5 {
			t.Errorf("dark theme: text %s on %s is %.2f:1, below 4.5:1", p[0], p[1], r)
		}
	}
	if r := ratio(t, dark, "accent-3", "surface"); r < 3 {
		t.Errorf("dark theme: chart line on surface is %.2f:1, below 3:1", r)
	}
	for name, theme := range map[string]map[string]string{"light": light, "dark": dark} {
		for _, p := range text {
			if r := ratio(t, theme, p[0], p[1]); r < 4.5 {
				t.Errorf("%s theme: text %s on %s is %.2f:1, below 4.5:1", name, p[0], p[1], r)
			}
		}
		for _, p := range marks {
			if r := ratio(t, theme, p[0], p[1]); r < 3 {
				t.Errorf("%s theme: mark %s on %s is %.2f:1, below 3:1", name, p[0], p[1], r)
			}
		}
	}
}

// block returns the text from the first line containing start to its
// closing brace.
func block(css, start string) string {
	i := strings.Index(css, start)
	if i < 0 {
		return ""
	}
	depth, j := 0, i
	for ; j < len(css); j++ {
		switch css[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[i:j]
			}
		}
	}
	return css[i:]
}

var varRe = regexp.MustCompile(`--brand-([a-z0-9-]+):\s*(#[0-9a-fA-F]{6})\s*;`)

func vars(s string) map[string]string {
	out := map[string]string{}
	for _, m := range varRe.FindAllStringSubmatch(s, -1) {
		out[m[1]] = strings.ToLower(m[2])
	}
	return out
}

func ratio(t *testing.T, theme map[string]string, fg, bg string) float64 {
	t.Helper()
	a, b := lum(t, theme[fg]), lum(t, theme[bg])
	if a < b {
		a, b = b, a
	}
	return (a + 0.05) / (b + 0.05)
}

func lum(t *testing.T, hex string) float64 {
	t.Helper()
	if len(hex) != 7 {
		t.Fatalf("no colour %q", hex)
	}
	var c [3]float64
	for i := range c {
		v, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		x := float64(v) / 255
		if x <= 0.04045 {
			c[i] = x / 12.92
		} else {
			c[i] = math.Pow((x+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}
