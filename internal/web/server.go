// Package web holds the app's pages. Routes are registered in one place,
// Routes below, each with its access level; the Caddy snippet in deploy/ is
// generated from the same list (make generate).
package web

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/backbar-dev/circuit/access"
	"github.com/backbar-dev/circuit/assets"
	"github.com/backbar-dev/circuit/gateway"
	"github.com/backbar-dev/circuit/ownership"
	"github.com/backbar-dev/circuit/router"

	"github.com/backbar-dev/monitor/brand"
	"github.com/backbar-dev/monitor/internal/config"
	"github.com/backbar-dev/monitor/internal/evidence"
	"github.com/backbar-dev/monitor/internal/livemonitor"
	"github.com/backbar-dev/monitor/internal/store"
)

//go:embed static all:templates
var embedded embed.FS

// AdminRole is empty: Monitor has no roles. Every page is public, and no
// page shows or changes anything about a person.
const AdminRole = ""

// Deps are what the server is built from. main.go fills every field.
type Deps struct {
	Config config.Config
	Store  *store.Store
	Log    *slog.Logger
	// HTTP is the only client for outside services. It reaches only the
	// hosts listed under outbound in backbar.yaml (see docs/RECIPES.md).
	HTTP *http.Client
	// Members reads a group's members from the gateway, for work done when
	// nobody is signed in. It answers ErrMembersNotConfigured until the
	// platform owner has enabled it for the app (see docs/RECIPES.md).
	Members *gateway.MembersClient
	Site    Site
	// Evidence reads the collector's snapshots. New makes one from
	// Config.EvidenceDir when it is nil.
	Evidence *evidence.Source
}

// Server holds what the handlers share.
type Server struct {
	live  *livemonitor.Hub
	cfg   config.Config
	store *store.Store
	// own checks which records a person may reach within a page, under
	// records in backbar.yaml (see docs/RECIPES.md).
	own      *ownership.Policy
	log      *slog.Logger
	http     *http.Client
	members  *gateway.MembersClient
	static   *assets.Set
	brand    *assets.Set
	pages    *pages
	site     Site
	evidence *evidence.Source
	now      func() time.Time
}

// Site is what every page shows about the app.
type Site struct {
	// Name is backbar.yaml's name, which the gateway signs each identity for.
	Name             string
	Title            string
	Organisation     string
	ContactEmail     string
	HealthUnattested bool
	AuthURL          string
	// SignOutURL is the gateway's sign-out page, carrying this app's home
	// page as rd, so that signing in again returns here rather than to the
	// gateway's welcome page. New sets it from AuthURL and PUBLIC_URL.
	SignOutURL string
	AdminRole  string
	// DataClass is backbar.yaml's data_class: none, personal or health.
	DataClass string
	// Pack is brand.yaml's pack, the organisation's shared brand, or empty
	// when the app uses its own palette.
	Pack string
	// HeadingFont is the heading font's path under the brand files, for the
	// layout's preload; empty when the headings use the body font.
	HeadingFont string
}

// New builds the server. Store may be nil when only the route list is
// needed (make generate), since no handler runs then.
func New(d Deps) (*Server, error) {
	staticFS, _ := fs.Sub(embedded, "static")
	static, err := assets.New(staticFS, "/static/")
	if err != nil {
		return nil, err
	}
	brandSet, err := assets.New(brand.Files(), "/brand/")
	if err != nil {
		return nil, err
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	d.Site.AdminRole = AdminRole
	if d.Site.AuthURL != "" && d.Config.PublicURL != "" {
		d.Site.SignOutURL = d.Site.AuthURL + "/logout?rd=" + url.QueryEscape(d.Config.PublicURL+"/")
	} else if d.Site.AuthURL != "" {
		d.Site.SignOutURL = d.Site.AuthURL + "/logout"
	}
	if d.Evidence == nil {
		d.Evidence = &evidence.Source{Dir: d.Config.EvidenceDir, Log: d.Log}
	}
	s := &Server{live: livemonitor.New(), cfg: d.Config, store: d.Store, log: d.Log, http: d.HTTP, members: d.Members,
		static: static, brand: brandSet, site: d.Site, evidence: d.Evidence, now: time.Now}
	if d.Evidence.Now != nil {
		s.now = d.Evidence.Now
	}
	if d.Store != nil {
		s.own = d.Store.Records()
	}
	s.pages, err = parsePages(s)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// Routes registers every route. Read it as the app's access policy: each
// line says who may reach a path. Add a route here and run make generate.
func (s *Server) Routes() *router.Router {
	rt := router.New(router.Options{PublicOrigin: s.cfg.PublicURL, App: s.site.Name, Log: s.log, Deny: s.deny,
		AppName: s.site.Title, Busy: s.busy})

	rt.Handle("GET /static/", access.Public("stylesheets, scripts and fonts"), s.static.Handler())
	rt.Handle("GET /brand/", access.Public("logo and icons"), s.brand.Handler())
	rt.HandleFunc("GET /privacy", access.Public("the privacy policy"), s.privacy)

	// Monitor is public, read-only evidence about the shared server: every
	// page and API answer is built from the collector's sanitised snapshot,
	// and nothing here starts a check or names a person.
	pub := access.Public("public evidence from the collector's sanitised snapshot")
	rt.HandleFunc("GET /{$}", pub, s.overviewPage)
	rt.HandleFunc("GET /system/{$}", pub, s.systemPage)
	rt.HandleFunc("GET /packages/{$}", pub, s.packagesPage)
	rt.HandleFunc("GET /updates/{$}", pub, s.updatesPage)
	rt.HandleFunc("GET /vulnerabilities/{$}", pub, s.vulnerabilitiesPage)
	rt.HandleFunc("GET /resources/{$}", pub, s.resourcesPage)
	rt.HandleFunc("GET /services/{$}", pub, s.servicesPage)
	rt.HandleFunc("GET /deployments/{$}", pub, s.deploymentsPage)
	rt.HandleFunc("GET /assurance/{$}", pub, s.assurancePage)
	rt.HandleFunc("GET /assurance/{suite}/{run}/{$}", pub, s.runPage)
	rt.HandleFunc("GET /method/{$}", pub, s.methodPage)
	rt.HandleFunc("GET /services/{name}/{$}", pub, s.appPage)
	rt.HandleFunc("GET /records/{id}/{$}", pub, s.recordPage)
	rt.HandleFunc("GET /timeline/{$}", pub, s.timelinePage)
	rt.HandleFunc("GET /costs/{$}", pub, s.costsPage)
	rt.HandleFunc("GET /load/{$}", pub, s.loadPage)
	rt.HandleFunc("GET /drills/{$}", pub, s.drillsPage)
	rt.HandleFunc("GET /security/{$}", pub, s.securityPage)
	rt.HandleFunc("GET /outside/{$}", pub, s.outsidePage)

	api := access.Public("the public evidence API, versioned JSON from the same snapshot")
	live := access.Public("live Monitor process CPU, memory and stream byte counts")
	rt.HandleFunc("GET /api/monitor/v1/live", live, s.live.Stream)
	rt.HandleFunc("GET /api/monitor/v1/live/snapshot", live, s.live.Snapshot)
	rt.HandleFunc("GET /api/monitor/v1/summary", api, s.apiSummary)
	rt.HandleFunc("GET /api/monitor/v1/system", api, s.detailAPI("system", func(sn *evidence.Snapshot) any { return sn.System }))
	rt.HandleFunc("GET /api/monitor/v1/jobs", api, s.detailAPI("jobs", func(sn *evidence.Snapshot) any { return sn.Jobs }))
	rt.HandleFunc("GET /api/monitor/v1/packages", api, s.detailAPI("packages", func(sn *evidence.Snapshot) any { return sn.Packages }))
	rt.HandleFunc("GET /api/monitor/v1/updates", api, s.detailAPI("updates", func(sn *evidence.Snapshot) any { return sn.Updates }))
	rt.HandleFunc("GET /api/monitor/v1/vulnerabilities", api, s.detailAPI("vulnerabilities", func(sn *evidence.Snapshot) any { return sn.Vulnerabilities }))
	rt.HandleFunc("GET /api/monitor/v1/history", api, s.apiHistory)
	rt.HandleFunc("GET /api/monitor/v1/services", api, s.apiServices)
	rt.HandleFunc("GET /api/monitor/v1/deployments", api, s.apiDeployments)
	rt.HandleFunc("GET /api/monitor/v1/assurance", api, s.apiAssurance)
	rt.HandleFunc("GET /api/monitor/v1/assurance/{suite}/{run}", api, s.apiRun)
	rt.HandleFunc("GET /api/monitor/v1/services/{name}", api, s.apiApp)
	rt.HandleFunc("GET /api/monitor/v1/records", api, s.apiRecords)
	rt.HandleFunc("GET /api/monitor/v1/records/{id}", api, s.apiRecord)
	rt.HandleFunc("GET /api/monitor/v1/timeline", api, s.apiTimeline)
	rt.HandleFunc("GET /api/monitor/v1/costs", api, s.apiCosts)
	rt.HandleFunc("GET /api/monitor/v1/traffic", api, s.apiTraffic)

	s.cockpitRoutes(rt)
	s.devRoutes(rt)

	return rt
}

// Handler is Routes as an http.Handler.
func (s *Server) Handler() http.Handler { return s.Routes() }

// RunLive shares one sampler across all open pages.
func (s *Server) RunLive(ctx context.Context) error { return s.live.Run(ctx) }
