package brand

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	brands "github.com/uppertoe/vps-site-brands"
	"gopkg.in/yaml.v3"
)

// Output is what make generate writes: brand.css, the files it copies from
// the pack (its heading font and that font's licence, under fonts/pack/),
// and the notes on any colour it changed.
type Output struct {
	CSS   []byte
	Files map[string][]byte
	Notes []string
}

// GenerateCSS turns brand.yaml into brand.css. It returns the stylesheet
// and the notes on any colour it changed; make generate prints the notes,
// and the stylesheet repeats them in its opening comment.
func GenerateCSS(brandYAML []byte) ([]byte, []string, error) {
	o, err := Generate(brandYAML)
	return o.CSS, o.Notes, err
}

// Generate turns brand.yaml into brand.css and the pack files it needs,
// reading the pack from the copy built into the app.
func Generate(brandYAML []byte) (Output, error) {
	return GenerateFrom(brandYAML, PackFS())
}

// GenerateFrom is Generate with the pack read from packFS: make generate
// passes brand/pack/ on disk, and the tests pass each of the kit's packs.
func GenerateFrom(brandYAML []byte, packFS fs.FS) (Output, error) {
	var i Info
	if err := yaml.Unmarshal(brandYAML, &i); err != nil {
		return Output{}, err
	}
	if err := i.Pack.Check(); err != nil {
		return Output{}, err
	}
	var (
		palette                              []string
		lead                                 = i.Lead
		pack                                 brands.Info
		font                                 headingFont
		lightGround, darkGround, darkSurface string
		err                                  error
	)
	if i.Pack.Name != "" {
		pack, err = readPackInfo(packFS)
		if err != nil {
			return Output{}, err
		}
		if pack.Name != i.Pack.Name {
			return Output{}, fmt.Errorf("brand.yaml names the pack %s, but brand/pack/ holds %s. Run make pack", i.Pack.Name, pack.Name)
		}
		palette, pack, err = packPalette(packFS)
		if err != nil {
			return Output{}, err
		}
		lead = 1
		if font, err = packHeadingFont(packFS, pack.HeadingFont); err != nil {
			return Output{}, err
		}
		if m, err := packCSS(packFS, false); err == nil && regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(m["brand-ground"]) {
			lightGround = strings.ToLower(m["brand-ground"])
		}
		hexRe := regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
		if m, err := packCSS(packFS, true); err == nil && hexRe.MatchString(m["brand-ground"]) && hexRe.MatchString(m["brand-surface"]) {
			darkGround, darkSurface = strings.ToLower(m["brand-ground"]), strings.ToLower(m["brand-surface"])
		}
	} else {
		palette, err = ParsePalette(string(i.Palette))
		if err != nil {
			return Output{}, err
		}
		if lead == 0 {
			lead = 1
		}
	}
	var signals [2]map[string]string // light, dark: the pack's signal tokens, if it has them
	if i.Pack.Name != "" {
		for k, dark := range []bool{false, true} {
			if m, err := packCSS(packFS, dark); err == nil && regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(m["brand-signal-highlight"]) {
				signals[k] = m
			}
		}
	}
	th, err := DeriveOn(palette, lead, lightGround, darkGround, darkSurface, signals[0] != nil)
	if err != nil {
		return Output{}, err
	}
	// A pack's signal tokens colour thin marks only: chart lines, the focus
	// ring, the current tab and small state shapes. The app's own derivation
	// keeps the large fills, and the focus ring takes the highlight's signal.
	for k, m := range signals {
		if m == nil {
			continue
		}
		set := &th.Light
		if k == 1 {
			set = &th.Dark
		}
		for _, n := range []string{"highlight", "accent-1", "accent-2", "accent-3"} {
			if v := strings.ToLower(m["brand-signal-"+n]); regexp.MustCompile(`^#[0-9a-f]{6}$`).MatchString(v) {
				*set = append(*set, Token{"signal-" + n, v})
			}
		}
		*set = append(*set, Token{"focus", strings.ToLower(m["brand-signal-highlight"])})
	}
	if darkGround != "" {
		// The pack's own dark main colour, so the current tab and the main
		// button wear the identity rather than a lightened copy of the
		// light one.
		if m, err := packCSS(packFS, true); err == nil && regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(m["brand-accent"]) && regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(m["brand-accent-ink"]) {
			kept := th.Notes[:0:0]
			for _, n := range th.Notes {
				if !strings.Contains(n, "the main colour, is lightened") {
					kept = append(kept, n)
				}
			}
			th.Notes = kept
			for k, t := range th.Dark {
				switch t.Name {
				case "primary":
					th.Dark[k].Value = strings.ToLower(m["brand-accent"])
				case "on-primary":
					th.Dark[k].Value = strings.ToLower(m["brand-accent-ink"])
				}
			}
		}
	}
	dark := i.DarkMode == nil || *i.DarkMode
	out := Output{Files: map[string][]byte{}, Notes: th.Notes}
	if i.Pack.Name != "" {
		// The app's mark and icon are the pack's, so that the two cannot
		// drift: mark.svg when the pack has one, and its icon.svg.
		if b, err := fs.ReadFile(packFS, "mark.svg"); err == nil {
			out.Files["logo.svg"] = b
		}
		if b, err := fs.ReadFile(packFS, "icon.svg"); err == nil {
			out.Files["icon.svg"] = b
		}
	}

	var b bytes.Buffer
	b.WriteString("/* Generated from brand.yaml by make generate. Change brand.yaml, not this\n   file: CI fails when the two disagree.\n\n")
	if i.Pack.Name != "" {
		fmt.Fprintf(&b, "   Pack: %s (%s),\n   from %s %s. The pack sets the palette,\n   the heading font and the header band; brand.yaml's palette and lead are\n   not used.\n", pack.Name, pack.Organisation, i.Pack.Module, i.Pack.Version)
	}
	fmt.Fprintf(&b, "   Palette: %s. Lead colour: %d.\n", strings.Join(palette, " "), lead)
	if len(th.Notes) == 0 {
		b.WriteString("   No colour needed changing to keep text readable.\n")
	} else {
		b.WriteString("   Changes made to keep text readable:\n")
		for _, n := range th.Notes {
			fmt.Fprintf(&b, "   - %s\n", n)
		}
	}
	b.WriteString("*/\n\n")

	heading := `"Unbounded", "Atkinson Hyperlegible Next", system-ui, sans-serif`
	if i.Pack.Name == "" {
		b.WriteString(`@font-face {
  font-family: "Unbounded";
  src: url("/brand/fonts/unbounded.woff2?v=__ASSET_V__") format("woff2");
  font-weight: 200 900;
  font-display: swap;
}
`)
	} else if font.File != "" {
		out.Files[path.Join(packFontDir, font.File)] = font.Data
		out.Files[path.Join(packFontDir, font.LicenceName)] = font.Licence
		fmt.Fprintf(&b, `@font-face {
  font-family: %q;
  src: url("/brand/%s/%s?v=__ASSET_V__") format("woff2");
  font-weight: %s;
  font-display: swap;
}
`, pack.HeadingFont, packFontDir, font.File, font.Weight)
		heading = fmt.Sprintf(`%q, "Atkinson Hyperlegible Next", system-ui, sans-serif`, pack.HeadingFont)
	} else {
		heading = `"Atkinson Hyperlegible Next", system-ui, sans-serif`
	}
	b.WriteString(`@font-face {
  font-family: "Atkinson Hyperlegible Next";
  src: url("/brand/fonts/atkinson-hyperlegible-next.woff2?v=__ASSET_V__") format("woff2");
  font-weight: 200 800;
  font-display: swap;
}

`)
	scheme := "light"
	if dark {
		scheme = "light dark"
	}
	fmt.Fprintf(&b, ":root {\n  color-scheme: %s;\n", scheme)
	b.WriteString("  --brand-font-body: \"Atkinson Hyperlegible Next\", system-ui, -apple-system, \"Segoe UI\", sans-serif;\n")
	fmt.Fprintf(&b, "  --brand-font-heading: %s;\n", heading)
	for _, t := range th.Light {
		fmt.Fprintf(&b, "  --brand-%s: %s;\n", t.Name, t.Value)
	}
	band, err := bandTokens(i.Pack.Name, packFS, th, false)
	if err != nil {
		return Output{}, err
	}
	for _, t := range band {
		fmt.Fprintf(&b, "  --brand-%s: %s;\n", t.Name, t.Value)
	}
	b.WriteString("}\n")
	if dark {
		b.WriteString("\n@media (prefers-color-scheme: dark) {\n  :root {\n")
		for _, t := range th.Dark {
			fmt.Fprintf(&b, "    --brand-%s: %s;\n", t.Name, t.Value)
		}
		band, err := bandTokens(i.Pack.Name, packFS, th, true)
		if err != nil {
			return Output{}, err
		}
		for _, t := range band {
			fmt.Fprintf(&b, "    --brand-%s: %s;\n", t.Name, t.Value)
		}
		b.WriteString("  }\n}\n")
	}
	out.CSS = b.Bytes()
	return out, nil
}

// bandTokens are the header band's colour, its text colour, its one motif
// and the line beneath it. A pack brings its own; an app without a pack uses
// its main colour and no motif.
func bandTokens(pack string, packFS fs.FS, th Theme, dark bool) ([]Token, error) {
	if pack == "" {
		toks := th.Light
		if dark {
			toks = th.Dark
		}
		get := func(n string) string {
			for _, t := range toks {
				if t.Name == n {
					return t.Value
				}
			}
			return ""
		}
		return []Token{
			{"band", get("primary")}, {"on-band", get("on-primary")},
			{"motif", "none"}, {"line", get("primary")},
		}, nil
	}
	light, err := packCSS(packFS, false)
	if err != nil {
		return nil, err
	}
	m := light
	if dark {
		d, err := packCSS(packFS, true)
		if err != nil {
			return nil, err
		}
		m = map[string]string{}
		for k, v := range light {
			m[k] = v
		}
		for k, v := range d {
			m[k] = v
		}
	}
	return []Token{
		{"band", m["brand-band"]}, {"on-band", m["brand-band-ink"]},
		{"motif", m["brand-motif"]}, {"line", m["brand-line"]},
	}, nil
}
