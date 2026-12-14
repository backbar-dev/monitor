package web

import (
	"math"
	"net/http"
	"time"

	"github.com/backbar-dev/circuit/access"
	"github.com/backbar-dev/circuit/router"
	"github.com/backbar-dev/monitor/internal/evidence"
)

// The cockpit reads one verified snapshot across all panels.
func (s *Server) cockpitRoutes(rt *router.Router) {
	pub := access.Public("live dashboard of public server measurements")
	rt.HandleFunc("GET /cockpit/{$}", pub, func(w http.ResponseWriter, r *http.Request) {
		s.render(w, r, http.StatusOK, "cockpit.html", "Monitor", nil)
	})
	rt.HandleFunc("GET /cockpit/data", pub, func(w http.ResponseWriter, r *http.Request) {
		st := s.state()
		s.writeAPI(w, r, st, liveETag(st, "cockpit"), liveMaxAge, func(sn *evidence.Snapshot) any {
			suites := evidence.Suites(sn, st.Now)
			var configuration *evidence.Run
			for _, suite := range suites {
				if suite.Suite == "conformance" && suite.LastSuccess != nil {
					configuration, _, _ = sn.Run(suite.Suite, suite.LastSuccess.RunID)
				}
			}
			return map[string]any{
				"access": accessDay(sn), "summary": sn.Summary, "services": sn.Services, "history": sn.History,
				"deployments": sn.Deployments, "timeline": sn.Timeline, "traffic": sn.Traffic,
				"assurance": apiAssuranceData{Schema: sn.Index.Schema, Kind: sn.Index.Kind, GeneratedAt: sn.Index.GeneratedAt, Suites: suites}, "configuration": configuration,
			}
		})
	})
}

// Allow only aggregate counts from the published host report into the panel.
// Missing counters remain absent. A ban may follow several failed attempts.
func accessDay(sn *evidence.Snapshot) map[string]any {
	r := sn.Recs["access-daily"]
	if r == nil || r.Schema != evidence.RecordSchema || r.Source.Kind != "host" || r.ObservedAt == nil || r.Outcome != "pass" {
		return nil
	}
	end, err := time.Parse(time.RFC3339, *r.ObservedAt)
	if err != nil || !end.Equal(end.Truncate(24*time.Hour)) || end.After(sn.GeneratedAt) {
		return nil
	}
	counts := map[string]int64{}
	for _, m := range r.Measures {
		if !m.OK() || m.Unit != "events" || *m.Value < 0 || *m.Value > 1e12 || *m.Value != math.Trunc(*m.Value) {
			continue
		}
		switch m.Name {
		case "ssh_bans", "ssh_failures", "firewall_blocks", "app_denials", "ssh_bans_00", "ssh_bans_04", "ssh_bans_08", "ssh_bans_12", "ssh_bans_16", "ssh_bans_20":
			counts[m.Name] = int64(*m.Value)
		}
	}
	return map[string]any{"day": end.UTC().AddDate(0, 0, -1).Format(time.DateOnly), "counts": counts}
}
