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
	Name  string
	Count int
}

// Index identifies an occurrence in this immutable, dated run. A rule ID alone
// can name results for several containers. Sorting and filtering never change it.
type checkRow struct {
	Check *evidence.Result
	Index int
	Link  string
}

type checkDetail struct {
	Check                *evidence.Result
	Position, Total      int
	Back, Previous, Next string
}

type checkList struct {
	Run                              *evidence.Run
	Query, Filter, Section           string
	Sections                         []checkSection
	Rows                             []checkRow
	CheckStart, CheckEnd, CheckTotal int
	CheckPrevious, CheckNext         string
	Rule                             *checkDetail
	MissingRule                      bool
}

func listChecks(run *evidence.Run, q url.Values) checkList {
	chars := []rune(strings.TrimSpace(q.Get("q")))
	d := checkList{Run: run, Query: string(chars[:min(len(chars), 120)])}
	if resultFilters[q.Get("result")] {
		d.Filter = q.Get("result")
	}

	// Keep the publisher's section order, even while an active filter has no hits.
	sections := make(map[string]int)
	for i := range run.Results {
		name := run.Results[i].Section
		if strings.TrimSpace(name) == "" {
			continue
		}
		if n, ok := sections[name]; ok {
			d.Sections[n].Count++
		} else {
			sections[name] = len(d.Sections)
			d.Sections = append(d.Sections, checkSection{Name: name, Count: 1})
		}
	}
	if _, ok := sections[q.Get("section")]; ok {
		d.Section = q.Get("section")
	}
	needle := strings.ToLower(d.Query)
	for i := range run.Results {
		res := &run.Results[i]
		if (d.Section == "" || d.Section == res.Section) && (d.Filter == "" || d.Filter == res.Result) && matchesCheck(*res, needle) {
			d.Rows = append(d.Rows, checkRow{Check: res, Index: i + 1})
		}
	}
	// Sort a view, never the evidence shared with other readers.
	order := map[string]int{"fail": 0, "error": 1, "accepted_exception": 2, "not_checked": 3, "pass": 4, "not_applicable": 5}
	sort.SliceStable(d.Rows, func(i, j int) bool { return order[d.Rows[i].Check.Result] < order[d.Rows[j].Check.Result] })
	d.CheckTotal = len(d.Rows)
	if raw := q.Get("rule"); raw != "" {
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
		d.Rows[i].Link = d.link(page, d.Rows[i].Index)
	}
	if page > 1 {
		d.CheckPrevious = d.link(page-1, 0)
	}
	if page < pages {
		d.CheckNext = d.link(page+1, 0)
	}
	return d
}

func (d *checkList) link(page, index int) string {
	q := url.Values{}
	if d.Query != "" {
		q.Set("q", d.Query)
	}
	if d.Filter != "" {
		q.Set("result", d.Filter)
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
		selection := &checkDetail{Check: row.Check, Position: i + 1, Total: len(d.Rows),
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
