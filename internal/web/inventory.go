package web

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

// inventory chooses the most specific published identifier for the summary.
// The full image digest and source commit belong on the detail page.
func inventory(a evidence.App) string {
	if a.Image != nil && a.Image.Version != nil && *a.Image.Version != "" {
		return *a.Image.Version
	}
	if a.Version.Revision != nil && *a.Version.Revision != "" {
		return "Revision " + *a.Version.Revision
	}
	if a.Version.Status == "withheld" {
		return "Withheld"
	}
	if a.Image != nil {
		if c := a.Image.Commit; c != nil && *c != "" {
			return "Revision " + fmt.Sprintf("%.12s", *c)
		}
		if d := a.Image.Digest; d != nil && *d != "" {
			return "Digest " + fmt.Sprintf("%.19s", *d)
		}
	}
	if a.Version.Image != nil && *a.Version.Image != "" {
		return "Image " + *a.Version.Image
	}
	return "Not recorded"
}

// Snapshot changes must not redirect an existing link to a different row.
func serviceAnchor(s *evidence.Snapshot, name string) string {
	if s == nil || strings.TrimSpace(s.ID) == "" || strings.TrimSpace(name) == "" {
		return ""
	}
	n := 0
	for _, a := range s.Services.Apps {
		if a.Name == name {
			n++
		}
	}
	if n != 1 {
		return ""
	}
	return fmt.Sprintf("service-%x", sha256.Sum256([]byte(s.ID+"\x00"+name)))
}

type transition struct{ Name, Title, Kind, At string }
type actionSummary struct {
	Stopped *evidence.App
	Latest  *transition
}

func attention(s *evidence.Snapshot) (out actionSummary) {
	if s == nil || s.Services.Status != "measured" {
		return
	}
	var newest time.Time
	for i := range s.Services.Apps {
		a := &s.Services.Apps[i]
		kind, at := "start", a.StartedAt
		switch a.Status {
		case "not running":
			if out.Stopped == nil {
				out.Stopped = a
			}
			kind, at = "stop", a.LastSeen
		case "running":
		default:
			continue
		}
		if at == nil {
			continue
		}
		t, err := time.Parse(time.RFC3339, *at)
		if err == nil && !t.After(s.GeneratedAt) && t.After(newest) {
			newest = t
			out.Latest = &transition{a.Name, a.Title, kind, *at}
		}
	}
	return
}

// Label Share draws one block per container up to twelve. Retain the
// exact reading alongside the shape even when the blocks are scaled.
func containerShare(running, total int) *struct{ Have, Blocks int } {
	if total < 1 || running < 0 || running > total {
		return nil
	}
	blocks := min(12, total)
	have := int(float64(running)/float64(total)*float64(blocks) + 0.5)
	if running > 0 && running < total {
		have = max(1, min(blocks-1, have))
	}
	return &struct{ Have, Blocks int }{have, blocks}
}
