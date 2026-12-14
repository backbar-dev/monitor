package brand

import (
	"bytes"
	"io/fs"
	"testing"

	brands "github.com/backbar-dev/label"
)

// An app cannot silently fork the shared stylesheet or keep a stale copy
// after its Label dependency moves. The asset served by the app must match.
func TestEngineeringStylesMatchLabel(t *testing.T) {
	for _, name := range []string{"common.css", "instruments.css", "engineering.css"} {
		t.Run(name, func(t *testing.T) {
			want, err := fs.ReadFile(brands.Files(), "ui/"+name)
			if err != nil {
				t.Fatal(err)
			}
			got, err := fs.ReadFile(Files(), name)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("%s differs from Label; run make generate and commit the generated copy", name)
			}
		})
	}
}
