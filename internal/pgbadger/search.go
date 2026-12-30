package pgbadger

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	xhtml "golang.org/x/net/html"
)

// Keep report order stable even when the same query appears in several tables.
var queryRankings = []string{"time-consuming", "frequent", "normalized", "bind", "prepare"}

type localSample struct {
	local, duration string
}

var sampleHeader = regexp.MustCompile(`^Date: (\d{4}-\d\d-\d\d \d\d:\d\d:\d\d)\r?\nDuration: ([0-9][0-9.dhmsuµ ]*)(?:\r?\n|$)`)

// rankedQuery reads only the leading SQL div. Collapsible details can contain
// literal SQL, bind values and connection information, even in normalized rows.
func rankedQuery(td *xhtml.Node) (string, []localSample) {
	divs := childElements(td, "div")
	if len(divs) == 0 || !slices.Contains(strings.Fields(attr(divs[0], "class")), "sql") {
		return "", nil
	}
	sql := maskSQL(nodeText(divs[0]))
	if sql == "" {
		return "", nil
	}
	var samples []localSample
	for _, pre := range findAll(td, "pre") {
		if m := sampleHeader.FindStringSubmatch(nodeText(pre)); m != nil {
			samples = append(samples, localSample{strings.Clone(m[1]), strings.Clone(m[2])})
		}
	}
	return sql, samples
}

// Preserve adjacency across syntax highlighting spans and line breaks in <pre>.
func nodeText(n *xhtml.Node) string {
	var b strings.Builder
	for child := range n.Descendants() {
		if child.Type == xhtml.TextNode {
			b.WriteString(child.Data)
		}
	}
	return b.String()
}

var (
	unsupportedSQL = regexp.MustCompile(`["\\]|--|/\*|\$([^0-9]|$)`)
	sqlToken       = regexp.MustCompile(`(?i)'(?:''|[^'])*'|\$\d+|[\pL_][\pL\pN_]*` +
		`|0x[\da-f_]+|0b[01_]+|0o[0-7_]+` +
		`|(?:\d[\d_]*(?:\.[\d_]*)?|\.\d[\d_]*)(?:e[+-]?[\d_]+)?`)
)

// Bind and prepare rankings can retain constants. Preserve identifiers and
// $1 parameters. Skip ambiguous quoting and comments to avoid partial masking.
func maskSQL(sql string) string {
	if unsupportedSQL.MatchString(sql) {
		return ""
	}
	sql = sqlToken.ReplaceAllStringFunc(sql, func(token string) string {
		if c := token[0]; c == '\'' || c == '.' || ('0' <= c && c <= '9') {
			return "?"
		}
		return token
	})
	if strings.Contains(sql, "'") {
		return ""
	}
	return strings.Join(strings.Fields(sql), " ")
}

// QuerySearch matches every term in the full masked SQL before display limits.
type QuerySearch struct {
	terms    []string
	phase    string
	from, to time.Time
	Location *time.Location
}

// NewQuerySearch validates both interfaces' inputs before fetching a report.
func NewQuerySearch(terms []string, phase, fromUTC, toUTC, timezone string) (QuerySearch, error) {
	q := QuerySearch{phase: phase}
	if len(terms) < 1 || len(terms) > 8 {
		return q, fmt.Errorf("provide 1 to 8 SQL search terms")
	}
	for _, term := range terms {
		term = strings.Join(strings.Fields(term), " ")
		if term == "" || utf8.RuneCountInString(term) > 100 {
			return q, fmt.Errorf("each search term must contain 1 to 100 characters")
		}
		q.terms = append(q.terms, strings.ToLower(term))
	}
	if phase != "" && phase != "query" && phase != "bind" && phase != "prepare" {
		return q, fmt.Errorf("phase must be query, bind or prepare")
	}
	if timezone == "" {
		timezone = os.Getenv("PGBADGER_TIMEZONE")
	}
	var err error
	q.Location, err = time.LoadLocation(timezone)
	if err != nil {
		return q, fmt.Errorf("report timezone: %w", err)
	}
	if q.from, err = parseUTC(fromUTC); err != nil {
		return q, err
	}
	if q.to, err = parseUTC(toUTC); err != nil {
		return q, err
	}
	if !q.to.IsZero() && q.from.After(q.to) {
		return q, fmt.Errorf("the start of the sample window must not follow its end")
	}
	return q, nil
}

func parseUTC(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil || !strings.HasSuffix(value, "Z") {
		return time.Time{}, fmt.Errorf("use UTC timestamps such as 2026-06-09T14:05:00Z")
	}
	return t, nil
}

// QueryMatch holds report-wide totals and the retained samples in the window.
type QueryMatch struct {
	Phase, SQL, Executions, Total string
	Rankings                      []string
	Samples                       []QuerySample
}

// QuerySample is the time and duration of one example retained by pgBadger.
type QuerySample struct {
	At       time.Time
	Duration string
}

func (q QuerySearch) matches(sql string) bool {
	sql = strings.ToLower(sql)
	for _, term := range q.terms {
		if !strings.Contains(sql, term) {
			return false
		}
	}
	return sql != ""
}

// SearchQueries returns distinct matches and whether any selected ranking exists.
func (r *Report) SearchQueries(q QuerySearch) ([]QueryMatch, bool) {
	type key struct{ phase, body, count, total string }
	seen := make(map[key]int)
	var matches []QueryMatch
	present := false
	var day string
	if r.Period.Kind == "day" {
		day = r.Period.String()
	}
	for _, name := range queryRankings {
		phase := "query"
		if name == "bind" || name == "prepare" {
			phase = name
		}
		if q.phase != "" && q.phase != phase {
			continue
		}
		table, ok := r.GetTable(name)
		if !ok {
			continue
		}
		present = true
		for _, row := range table.Rows {
			if !q.matches(row.searchSQL) {
				continue
			}
			count, _ := firstByLabel(row.Cells, "Times executed")
			total, _ := firstByLabel(row.Cells, "Total duration")
			// Compare the original statement so masking cannot merge distinct binds.
			k := key{phase, row.Body, count, total}
			i, found := seen[k]
			if !found {
				i = len(matches)
				seen[k] = i
				matches = append(matches, QueryMatch{Phase: phase, SQL: row.searchSQL, Executions: count, Total: total})
			}
			m := &matches[i]
			section := strings.TrimSuffix(tableIDs[name], "-table")
			if !slices.Contains(m.Rankings, section) {
				m.Rankings = append(m.Rankings, section)
			}
			for _, sample := range row.samples {
				// Daily rankings can carry examples from earlier dates.
				if !strings.HasPrefix(sample.local, day) {
					continue
				}
				at, err := time.ParseInLocation(time.DateTime, sample.local, q.Location)
				if err != nil || at.Format(time.DateTime) != sample.local {
					continue
				}
				if at.Before(q.from) || (!q.to.IsZero() && at.After(q.to)) {
					continue
				}
				s := QuerySample{at, sample.duration}
				if !slices.Contains(m.Samples, s) {
					m.Samples = append(m.Samples, s)
				}
			}
		}
	}
	if !q.from.IsZero() || !q.to.IsZero() {
		matches = slices.DeleteFunc(matches, func(m QueryMatch) bool { return len(m.Samples) == 0 })
	}
	return matches, present
}
