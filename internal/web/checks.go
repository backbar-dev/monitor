package web

import (
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/backbar-dev/monitor/internal/evidence"
)

const checkPageSize = 25

type checkSection struct {
	Label string
	Name  string
	Count int
}

// Index identifies an occurrence in this immutable, dated run. A rule ID alone
// can name results for several containers. Sorting and filtering never change it.
type checkRow struct {
	SectionLabel             string
	Index                    int
	Link                     string
	Check                    *evidence.Result
	Text                     *evidence.RuleText
	Omission                 *evidence.OmittedRule // Current profile, even if Check has a dated entry.
	Title, Section, Severity string
}

type checkDetail struct {
	checkRow
	Position, Total      int
	Back, Previous, Next string
}

type checkList struct {
	Catalogue           *evidence.Catalogue
	Omitted             bool
	MissingService      bool
	ExceptionLeftOutNow bool

	Run                              *evidence.Run
	Query, Filter, Section, Service  string
	Services                         []string
	Sections                         []checkSection
	Rows                             []checkRow
	CheckStart, CheckEnd, CheckTotal int
	CheckPrevious, CheckNext         string
	Rule                             *checkDetail
	MissingRule                      bool
}

func firstText(value string, fallback *string) string {
	if value == "" && fallback != nil {
		return *fallback
	}
	return value
}

func (r checkRow) matches(needle string) bool {
	if needle == "" {
		return true
	}
	searchable := []string{r.Title, r.SectionLabel, r.Severity}
	if o := r.Omission; o != nil {
		searchable = append(searchable, o.ID, o.Reason)
	}
	if res := r.Check; res != nil {
		searchable = append(searchable, res.ID, res.Detail, res.Service)
		if ex := res.Exception; ex != nil {
			searchable = append(searchable, ex.Title, ex.Section, ex.Reason)
		}
		if ref := r.Text; ref != nil {
			searchable = append(searchable, ref.Requires, ref.Why, firstText("", ref.MetByText))
		}
	}
	for _, label := range searchable {
		if strings.Contains(strings.ToLower(label), needle) {
			return true
		}
	}
	return false
}

func listChecks(run *evidence.Run, cat *evidence.Catalogue, q url.Values) checkList {
	chars := []rune(strings.TrimSpace(q.Get("q")))
	d := checkList{Run: run, Catalogue: cat, Query: string(chars[:min(len(chars), 120)]), Omitted: q.Get("view") == "omitted"}
	// Omissions belong to the reference, never to a run's result totals.
	if d.Omitted {
		if cat == nil {
			return d
		}
		// A dated run can predate this profile. Only link an unambiguous entry.
		var positions map[checkKey]int
		if run.Suite != "container-policy" && len(cat.LeftOut) > 0 {
			positions = rulePositions(run)
		}
		results := checkList{Run: run}
		for i := range cat.LeftOut {
			o := &cat.LeftOut[i]
			row := checkRow{Omission: o, Title: firstText("", o.Title), Section: firstText("", o.Section), Severity: firstText("", o.Severity)}
			if n := positions[checkKey{id: o.ID}]; n > 0 {
				row.Link = results.link(1, n)
			}
			d.Rows = append(d.Rows, row)
		}
	} else {
		if resultFilters[q.Get("result")] {
			d.Filter = q.Get("result")
		}
		if run.Suite == "container-policy" {
			d.serviceOptions(q.Get("service"))
			if d.MissingService {
				return d
			}
		}
		// Every run in the snapshot shares the latest reference. Keep the
		// run's original result even when today's profile omits that rule.
		var omitted map[string]*evidence.OmittedRule
		if cat != nil && len(cat.LeftOut) > 0 {
			omitted = make(map[string]*evidence.OmittedRule, len(cat.LeftOut))
			for i := range cat.LeftOut {
				o := &cat.LeftOut[i]
				omitted[o.ID] = o
			}
		}
		for i := range run.Results {
			res := &run.Results[i]
			row := checkRow{Check: res, Index: i + 1, Title: res.Title, Section: res.Section, Severity: res.Severity}
			if o := omitted[res.ID]; o != nil {
				row.Omission = o
				row.Title = firstText(row.Title, o.Title)
				if res.Result == "accepted_exception" {
					d.ExceptionLeftOutNow = true
				}
			} else if cat != nil {
				if ref := cat.Checks[res.ID]; ref != nil {
					row.Text = ref
					row.Title = firstText(row.Title, ref.Title)
					row.Section = firstText(row.Section, ref.Section)
					row.Severity = firstText(row.Severity, ref.Severity)
				}
			}
			d.Rows = append(d.Rows, row)
		}
	}
	d.sectionOptions(q.Get("section"))
	needle := strings.ToLower(d.Query)
	filtered := d.Rows[:0]
	for _, row := range d.Rows {
		if (d.Section == "" || row.Section == d.Section || strings.HasPrefix(row.Section, d.Section+".")) &&
			(d.Service == "" || (row.Check != nil && row.Check.Service == d.Service)) &&
			(d.Filter == "" || (row.Check != nil && row.Check.Result == d.Filter)) && row.matches(needle) {
			filtered = append(filtered, row)
		}
	}
	d.Rows = filtered
	if !d.Omitted {
		// Sort a view, never the evidence shared with other readers.
		order := map[string]int{"fail": 0, "error": 1, "accepted_exception": 2, "not_checked": 3, "pass": 4, "not_applicable": 5}
		sort.SliceStable(d.Rows, func(i, j int) bool { return order[d.Rows[i].Check.Result] < order[d.Rows[j].Check.Result] })
	}
	d.CheckTotal = len(d.Rows)
	if raw := q.Get("rule"); !d.Omitted && raw != "" {
		index, err := strconv.Atoi(raw)
		if err == nil {
			d.Rule = d.position(index)
		}
		d.MissingRule = d.Rule == nil
	}
	if d.Rule != nil || d.CheckTotal == 0 {
		d.Rows = nil
		return d
	}
	wanted, _ := strconv.Atoi(q.Get("page"))
	pages := (d.CheckTotal-1)/checkPageSize + 1
	page := min(max(wanted, 1), pages)
	d.CheckStart = (page-1)*checkPageSize + 1
	d.CheckEnd = min(page*checkPageSize, d.CheckTotal)
	d.Rows = d.Rows[d.CheckStart-1 : d.CheckEnd]
	for i := range d.Rows {
		if d.Rows[i].Check != nil {
			d.Rows[i].Link = d.link(page, d.Rows[i].Index)
		}
	}
	if page > 1 {
		d.CheckPrevious = d.link(page-1, 0)
	}
	if page < pages {
		d.CheckNext = d.link(page+1, 0)
	}
	return d
}

// Text search for "api" would include "api-worker". Keep service
// selection exact and independent of the other filters.
func (d *checkList) serviceOptions(name string) {
	seen := runServices(d.Run)
	for service := range seen {
		if service != "" && len(seen) > 1 {
			d.Services = append(d.Services, service)
		}
	}
	sort.Strings(d.Services)
	if name != "" && !seen[name] {
		d.MissingService = true
		return
	}
	d.Service = name
}

// The publisher can label both "5" and "5.1". Keep their order and
// count each rule once in every section that contains it.
func (d *checkList) sectionOptions(requested string) {
	var names map[string]string
	if d.Catalogue != nil {
		names = d.Catalogue.Sections
	}
	seen := make(map[string]int)
	add := func(name string) string {
		if n, ok := seen[name]; ok {
			d.Sections[n].Count++
			return d.Sections[n].Label
		}
		label := name
		if text := names[name]; text != "" && text != name {
			label += " · " + text
		}
		seen[name] = len(d.Sections)
		d.Sections = append(d.Sections, checkSection{Name: name, Label: label, Count: 1})
		return label
	}
	for i, row := range d.Rows {
		name := row.Section
		if strings.TrimSpace(name) == "" {
			continue
		}
		if len(name) <= 64 {
			for j, c := range name {
				if c == '.' && j > 0 {
					add(name[:j])
				}
			}
		}
		d.Rows[i].SectionLabel = add(name)
	}
	if _, ok := seen[requested]; ok {
		d.Section = requested
	}
}

func (d *checkList) link(page, index int) string {
	q := url.Values{}
	if d.Omitted {
		q.Set("view", "omitted")
	}
	if d.Query != "" {
		q.Set("q", d.Query)
	}
	if d.Filter != "" {
		q.Set("result", d.Filter)
	}
	if d.Service != "" {
		q.Set("service", d.Service)
	}
	if d.Section != "" {
		q.Set("section", d.Section)
	}
	if page > 1 {
		q.Set("page", strconv.Itoa(page))
	}
	if index > 0 {
		q.Set("rule", strconv.Itoa(index))
	}
	path := "/assurance/" + d.Run.Suite + "/" + d.Run.RunID + "/"
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}

// Compute page numbers from the selected position, not the source index.
func (d *checkList) position(index int) *checkDetail {
	for i, row := range d.Rows {
		if row.Index != index {
			continue
		}
		selection := &checkDetail{checkRow: row, Position: i + 1, Total: len(d.Rows),
			Back: d.link(i/checkPageSize+1, 0) + "#rule-" + strconv.Itoa(row.Index)}
		if i > 0 {
			selection.Previous = d.link((i-1)/checkPageSize+1, d.Rows[i-1].Index)
		}
		if i+1 < len(d.Rows) {
			selection.Next = d.link((i+1)/checkPageSize+1, d.Rows[i+1].Index)
		}
		return selection
	}
	return nil
}

func runServices(run *evidence.Run) map[string]bool {
	services := make(map[string]bool)
	for _, r := range run.Results {
		services[r.Service] = true
	}
	return services
}

type auditLink struct {
	Service, Path string
	Completed     *string
}

// Only connect services named by both the inventory and the dated run.
// The app name need not be a Compose service. Do not infer a match from it.
func containerChecks(sn *evidence.Snapshot, app evidence.App) []auditLink {
	if len(app.Containers) == 0 {
		return nil
	}
	for _, suite := range sn.Index.Suites {
		if suite.Suite != "container-policy" || suite.LastSuccess == nil {
			continue
		}
		run, _, ok := sn.Run(suite.Suite, suite.LastSuccess.RunID)
		if !ok {
			return nil
		}
		found := runServices(run)
		var links []auditLink
		for _, c := range app.Containers {
			if c.Service == "" || !found[c.Service] {
				continue
			}
			delete(found, c.Service)
			filter := checkList{Run: run, Service: c.Service}
			links = append(links, auditLink{c.Service, filter.link(1, 0), run.Completed})
		}
		return links
	}
	return nil
}

type auditChange struct {
	evidence.CheckChangeRow
	Action, Link string
}

type auditChanges struct {
	*evidence.CheckChanges
	Rows           []auditChange
	MissingService bool
}

// Link only a unique occurrence in the dated run. Do not recompute the
// collector's findings or assume a service from the order of the rows.
func (d pageData) AuditChanges(suite evidence.SuiteView) *auditChanges {
	if suite.Change == nil {
		return nil
	}
	c := &auditChanges{CheckChanges: suite.Change}
	var current, previous string
	if len(suite.Runs) > 0 {
		current = suite.Runs[0].RunID
	}
	if c.SinceRunID != nil {
		previous = *c.SinceRunID
	}
	links := map[string]map[checkKey]int{}
	add := func(action, runID string, rows []evidence.CheckChangeRow) {
		if len(rows) == 0 {
			return
		}
		run, _, _ := d.Snap.Run(suite.Suite, runID)
		if run != nil && links[runID] == nil {
			links[runID] = rulePositions(run)
		}
		for _, row := range rows {
			if suite.Suite == "container-policy" && row.Service == "" {
				c.MissingService = true
				continue
			}
			item := auditChange{CheckChangeRow: row, Action: action}
			if n := links[runID][checkKey{row.Service, row.ID}]; n > 0 {
				view := checkList{Run: run, Service: row.Service}
				item.Link = view.link(1, n)
			}
			c.Rows = append(c.Rows, item)
		}
	}
	add("Changed", current, c.Changed)
	add("Added", current, c.Added)
	add("Removed", previous, c.Removed)
	return c
}

type checkKey struct{ service, id string }

func rulePositions(run *evidence.Run) map[checkKey]int {
	positions := make(map[checkKey]int, len(run.Results))
	for i, r := range run.Results {
		k := checkKey{r.Service, r.ID}
		if _, duplicate := positions[k]; duplicate {
			positions[k] = 0
		} else {
			positions[k] = i + 1
		}
	}
	return positions
}
