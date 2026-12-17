package app_test

import (
	"os"
	"testing"

	"github.com/backbar-dev/circuit/backbar/declaration"
)

// TestBackbarYAMLAccepted holds backbar.yaml to Machine's version 1 rules, as
// Circuit's shared offline validator reads them.
func TestBackbarYAMLAccepted(t *testing.T) {
	b, err := os.ReadFile("backbar.yaml")
	if err != nil {
		t.Fatal(err)
	}
	r := declaration.CheckFile(b)
	if v := r.Verdict(); v != declaration.Accepted {
		t.Fatalf("verdict %v, want accepted: %v", v, r.Err())
	}
}
