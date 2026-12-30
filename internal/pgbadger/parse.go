package pgbadger

import (
	"html"
	"regexp"
	"slices"
	"strings"

	xhtml "golang.org/x/net/html"
)

// logical table name → the HTML table id pgBadger renders.
var tableIDs = map[string]string{
	"slowest":        "slowest-individual-queries-table",
	"time-consuming": "time-consuming-queries-table",
	"frequent":       "most-frequent-queries-table",
	"normalized":     "normalized-slowest-queries-table",
	"bind":           "time-consuming-bind-table",
	"prepare":        "time-consuming-prepare-table",
	"events":         "most-frequent-errors-events-table",
	"temp-largest":   "queries-generating-largest-temporary-files-table",
	"locks-types":    "locks-types-table",
	"locks-waited":   "queries-that-waited-most-table",
}

// logical figure-group name → the report slide whose "Key values" panels hold it.
var groupSlides = map[string]string{
	"overview":    "overview-slide",
	"connections": "connections-slide",
	"sessions":    "sessions-slide",
	"checkpoints": "checkpoints-slide",
	"tempfiles":   "tempfiles-slide",
	"vacuums":     "vacuums-slide",
	"locks":       "locks-slide",
	"events":      "events-slide",
}

var (
	figureRe = regexp.MustCompile(`(?s)<span class="figure">(.*?)</span>\s*<span class="figure-label">(.*?)</span>`)
	tagRe    = regexp.MustCompile(`<[^>]+>`)
	liRe     = regexp.MustCompile(`(?s)<li>(.*?)</li>`)
	logStart = regexp.MustCompile(`Log start from (.+?) to (.+)`)
	slideRe  = regexp.MustCompile(`id="([a-z0-9-]+-slide)"`)
)

// ParseReport parses a pgBadger HTML report into a structured Report.
func ParseReport(htmlStr string, period Period, url string) (*Report, error) {
	r := &Report{
		URL:    url,
		Period: period,
		Groups: map[string][]Stat{},
		Tables: map[string]Table{},
	}

	// 1. Figures, grouped by slide.
	slides := sliceSlides(htmlStr)
	for group, slideID := range groupSlides {
		if seg, ok := slides[slideID]; ok {
			if figs := extractFigures(seg); len(figs) > 0 {
				r.Groups[group] = figs
			}
		}
	}

	// 2. Metadata from the "Global information" block.
	r.Meta = parseMeta(htmlStr)

	// 3. Tables, parsed with a real tokenizer.
	if doc, err := xhtml.Parse(strings.NewReader(htmlStr)); err == nil {
		index := map[string]*xhtml.Node{}
		indexByID(doc, index)
		for name, id := range tableIDs {
			if node, ok := index[id]; ok {
				if t, ok := parseTable(node, slices.Contains(queryRankings, name)); ok {
					r.Tables[name] = t
				}
			}
		}
	}

	return r, nil
}

// sliceSlides splits the document into per-slide HTML fragments keyed by slide id.
func sliceSlides(htmlStr string) map[string]string {
	out := map[string]string{}
	locs := slideRe.FindAllStringSubmatchIndex(htmlStr, -1)
	for i, m := range locs {
		id := htmlStr[m[2]:m[3]]
		start := m[0]
		end := len(htmlStr)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		out[id] = htmlStr[start:end]
	}
	return out
}

// extractFigures pulls the "value → label" pairs from a fragment's key-value panels.
func extractFigures(seg string) []Stat {
	var out []Stat
	for _, m := range figureRe.FindAllStringSubmatch(seg, -1) {
		val := cleanText(m[1])
		lbl := cleanText(m[2])
		if val == "" || lbl == "" || len(lbl) > 80 {
			continue
		}
		out = append(out, Stat{Label: lbl, Value: val})
	}
	return out
}

// parseMeta extracts the "Global information" block (tab-info list items).
func parseMeta(htmlStr string) Meta {
	var m Meta
	i := strings.Index(htmlStr, `id="tab-info"`)
	if i < 0 {
		return m
	}
	end := strings.Index(htmlStr[i:], "</div>")
	if end < 0 {
		end = len(htmlStr) - i
	}
	seg := htmlStr[i : i+end]
	for _, li := range liRe.FindAllStringSubmatch(seg, -1) {
		text := collapse(li[1]) // keep multi-file log lines intact
		switch {
		case strings.HasPrefix(text, "Generated on "):
			m.GeneratedOn = strings.TrimPrefix(text, "Generated on ")
		case strings.HasPrefix(text, "Log file:"):
			m.LogFiles = strings.TrimSpace(strings.TrimPrefix(text, "Log file:"))
		case strings.HasPrefix(text, "Parsed "):
			m.ParsedInfo = text
		default:
			if sm := logStart.FindStringSubmatch(text); sm != nil {
				m.LogStart = strings.TrimSpace(sm[1])
				m.LogEnd = strings.TrimSpace(sm[2])
			}
		}
	}
	return m
}

// cleanText strips tags, unescapes entities, drops anything after the first
// newline (which in pgBadger figures marks embedded nested tables), and
// collapses whitespace.
func cleanText(s string) string {
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	if i := strings.IndexAny(s, "\n\r"); i >= 0 {
		s = s[:i]
	}
	return strings.Join(strings.Fields(s), " ")
}

// collapse strips tags and entities and collapses all whitespace to single
// spaces without cutting at newlines (used for multi-line metadata lines).
func collapse(s string) string {
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

// indexByID records every element node that carries an id attribute.
func indexByID(n *xhtml.Node, out map[string]*xhtml.Node) {
	if n.Type == xhtml.ElementNode {
		if id := attr(n, "id"); id != "" {
			if _, seen := out[id]; !seen {
				out[id] = n
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		indexByID(c, out)
	}
}

// parseTable turns a <table> node into a Table. The final column is treated as
// the body (SQL text or error message) and read from its `div.sql` when present.
func parseTable(table *xhtml.Node, ranking bool) (Table, bool) {
	var t Table
	// Column headers from the table's OWN <thead> only (not nested detail tables).
	thead := firstElement(table, "thead")
	if thead == nil {
		return t, false
	}
	for _, th := range findAll(thead, "th") {
		t.Columns = append(t.Columns, cleanNodeText(th, scalarSkip))
	}
	if len(t.Columns) == 0 {
		return t, false
	}
	bodyIdx := len(t.Columns) - 1

	tbody := firstElement(table, "tbody")
	if tbody == nil {
		return t, false
	}
	for _, tr := range childElements(tbody, "tr") {
		tds := childElements(tr, "td")
		if len(tds) == 0 {
			continue
		}
		var row Row
		for i, td := range tds {
			if i == bodyIdx {
				row.Body = bodyText(td)
				if ranking && t.Columns[i] == "Query" && len(tds) == len(t.Columns) {
					row.searchSQL, row.samples = rankedQuery(td)
				}
			} else if i < len(t.Columns) {
				row.Cells = append(row.Cells, Stat{Label: t.Columns[i], Value: cleanNodeText(td, scalarSkip)})
			}
		}
		// pgBadger renders an empty section as a single "NO DATASET" row.
		if len(row.Cells) > 0 && strings.EqualFold(row.Cells[0].Value, "NO DATASET") {
			continue
		}
		t.Rows = append(t.Rows, row)
	}
	return t, len(t.Rows) > 0
}

// bodyText returns the SQL/error text of a query cell: the text of its `div.sql`
// when present, otherwise the cell's scalar text.
func bodyText(td *xhtml.Node) string {
	if sqlDiv := findSQLDiv(td); sqlDiv != nil {
		return cleanNodeText(sqlDiv, func(n *xhtml.Node) bool {
			return n.Data == "script" || n.Data == "style"
		})
	}
	return cleanNodeText(td, scalarSkip)
}

// scalarSkip drops subtrees that pollute a scalar cell: the "Details" link,
// scripts/styles, and the collapsible histogram (nested tables and collapse divs).
func scalarSkip(n *xhtml.Node) bool {
	switch n.Data {
	case "a", "script", "style", "table", "thead", "tbody":
		return true
	}
	if strings.Contains(attr(n, "class"), "collapse") {
		return true
	}
	return false
}

func findSQLDiv(n *xhtml.Node) *xhtml.Node {
	if n.Type == xhtml.ElementNode && n.Data == "div" && strings.Contains(attr(n, "class"), "sql") {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if d := findSQLDiv(c); d != nil {
			return d
		}
	}
	return nil
}

// --- small DOM helpers ---

func attr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// cleanNodeText collects text under n, skipping subtrees for which skip returns true.
func cleanNodeText(n *xhtml.Node, skip func(*xhtml.Node) bool) string {
	var sb strings.Builder
	collectText(n, &sb, skip)
	return strings.Join(strings.Fields(sb.String()), " ")
}

func collectText(n *xhtml.Node, sb *strings.Builder, skip func(*xhtml.Node) bool) {
	if n.Type == xhtml.ElementNode && skip != nil && skip(n) {
		return
	}
	if n.Type == xhtml.TextNode {
		sb.WriteString(n.Data)
		sb.WriteByte(' ')
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		collectText(c, sb, skip)
	}
}

// findAll returns all descendant elements with the given tag name.
func findAll(n *xhtml.Node, tag string) []*xhtml.Node {
	var out []*xhtml.Node
	var walk func(*xhtml.Node)
	walk = func(x *xhtml.Node) {
		if x.Type == xhtml.ElementNode && x.Data == tag {
			out = append(out, x)
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return out
}

// firstElement returns the first descendant element with the given tag name.
func firstElement(n *xhtml.Node, tag string) *xhtml.Node {
	if all := findAll(n, tag); len(all) > 0 {
		return all[0]
	}
	return nil
}

// childElements returns the direct child elements with the given tag name.
func childElements(n *xhtml.Node, tag string) []*xhtml.Node {
	var out []*xhtml.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == xhtml.ElementNode && c.Data == tag {
			out = append(out, c)
		}
	}
	return out
}
