package web

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/backbar-dev/monitor/internal/evidence"
)

type description struct {
	Group, Purpose string
	Sites          []string
}

// Examples describe the catalogue, never a discovery of installed sites.
func inventory(name string) description {
	switch name {
	case "website":
		return description{"Shared websites", "Serves published pages for several sites.", []string{"Backbar", "Build Journal", "South Bay"}}
	case "caddy":
		return description{"Infrastructure", "Routes requests to services.", nil}
	case "interlock-internal":
		return description{"Infrastructure", "Runs the internal Interlock sign-in service.", nil}
	case "gateway":
		return description{"Infrastructure", "Checks sign-in before passing requests to apps.", nil}
	case "monitor":
		return description{"Observability", "Shows collector readings and recorded checks.", nil}
	case "bookings":
		return description{"Application", "Manages reservations.", nil}
	case "register":
		return description{"Application", "Keeps membership records.", nil}
	case "requests":
		return description{"Application", "Tracks requests and replies.", nil}
	case "ntfy":
		return description{"Infrastructure", "Delivers notifications.", nil}
	}
	return description{"Service", "Purpose not recorded.", nil}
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
