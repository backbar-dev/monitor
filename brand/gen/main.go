// Command gen writes brand/brand.css from brand/brand.yaml, copies the
// heading font of the organisation's pack (if brand.yaml names one) into
// brand/fonts/pack/, and prints any colour it had to change to keep text
// readable. Run it from the repository root with make generate.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/monitor/brand"
)

func main() {
	in, err := os.ReadFile("brand/brand.yaml")
	if err != nil {
		fail(err)
	}
	out, err := brand.GenerateFrom(in, os.DirFS("brand/pack"))
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile("brand/brand.css", out.CSS, 0o644); err != nil {
		fail(err)
	}
	// Label owns the reusable appearance; the app serves an exact, fingerprinted
	// copy. No CSS is fetched at runtime and make check-generated detects drift.
	for _, name := range []string{"common.css", "instruments.css", "engineering.css"} {
		css, err := fs.ReadFile(brands.Files(), "ui/"+name)
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile("brand/"+name, css, 0o644); err != nil {
			fail(err)
		}
	}
	// Monitor uses Helm for operator controls and Backbar for the masthead.
	for _, name := range []string{"logo-on-band.svg", "icon.svg"} {
		art, err := fs.ReadFile(brands.Files(), "brands/backbar/"+name)
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile("internal/web/static/backbar-"+name, art, 0o644); err != nil {
			fail(err)
		}
	}
	// The pack folder holds only what the current pack needs.
	if err := os.RemoveAll("brand/fonts/pack"); err != nil {
		fail(err)
	}
	for name, data := range out.Files {
		p := filepath.Join("brand", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			fail(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			fail(err)
		}
	}
	for _, n := range out.Notes {
		fmt.Fprintln(os.Stderr, "brand.css: "+n)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
