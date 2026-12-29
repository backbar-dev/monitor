package evidence

import (
	"errors"
	"strings"
)

// Catalogue is the reference text supplied with a suite. A rule absent from
// a benchmark profile is listed separately and has no measured result.
type Catalogue struct {
	Sections map[string]string    `json:"sections,omitempty"`
	Schema   string               `json:"schema"`
	Kind     string               `json:"kind"`
	Suite    string               `json:"suite"`
	Version  string               `json:"version"`
	Source   CatalogueSource      `json:"source"`
	Checks   map[string]*RuleText `json:"checks"`
	LeftOut  []OmittedRule        `json:"left_out"`
}

type CatalogueSource struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
	Licence string  `json:"licence"`
	Notice  string  `json:"notice"`
	URL     *string `json:"url"`
}

type RuleText struct {
	Title     *string `json:"title"`
	Section   *string `json:"section"`
	Severity  *string `json:"severity"`
	Requires  string  `json:"requires"`
	Why       string  `json:"why"`
	Fix       *string `json:"fix"`
	MetBy     string  `json:"met_by"`
	MetByText *string `json:"met_by_text"`
}

type OmittedRule struct {
	ID       string  `json:"id"`
	Title    *string `json:"title"`
	Section  *string `json:"section"`
	Severity *string `json:"severity"`
	Reason   string  `json:"reason"`
}

// These exact names are the only catalogue paths Monitor ever reads.
var catalogueSuites = map[string]string{
	"catalogue/cis-host.json":         "cis-host",
	"catalogue/docker-host.json":      "docker-host",
	"catalogue/container-policy.json": "container-policy",
	"catalogue/ssh.json":              "ssh",
	"catalogue/gateway.json":          "gateway",
}

func (s *Snapshot) attachCatalogue(path string, data []byte) error {
	suite := catalogueSuites[path]
	var c Catalogue
	if err := decode(data, &c, "check catalogue"); err != nil || suite == "" || c.Suite != suite || strings.TrimSpace(c.Source.Notice) == "" {
		return errors.New("invalid catalogue or missing notice")
	}
	for _, item := range s.Index.Suites {
		if item.Suite == suite && item.Catalogue == path {
			if s.Catalogues == nil {
				s.Catalogues = make(map[string]*Catalogue)
			}
			s.Catalogues[suite] = &c
			return nil
		}
	}
	return errors.New("unlisted catalogue")
}
