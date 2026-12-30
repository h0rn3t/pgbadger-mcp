package pgbadger

// Stat is a single "value → label" figure from a report's key-values panel,
// e.g. {Label: "Number of queries", Value: "4,883"}.
type Stat struct {
	Label string
	Value string
}

// Meta holds the report's "Global information" block.
type Meta struct {
	GeneratedOn string
	LogFiles    string // the "Log file:" line, verbatim
	ParsedInfo  string // e.g. "Parsed 1,502,208 log entries in 5m13s"
	LogStart    string // e.g. "2026-06-09 00:00:00"
	LogEnd      string // e.g. "2026-06-09 10:55:54"
}

// Row is one parsed table row: the scalar columns plus the trailing query/error
// body (the SQL text or error message), which the formatter may truncate.
type Row struct {
	Cells []Stat // scalar columns (column header → value), excluding the body column
	Body  string // SQL text or error message from the last column

	// Only normalized rankings have searchable SQL and saved example metadata.
	searchSQL string
	samples   []localSample
}

// Table is a parsed report table (query lists, events, etc.).
type Table struct {
	Columns []string // all column headers, including the trailing body column
	Rows    []Row
}

// Report is a parsed pgBadger report for a single period.
type Report struct {
	URL    string
	Period Period
	Meta   Meta
	Groups map[string][]Stat // key-value figures by logical section
	Tables map[string]Table  // parsed tables by logical name
}

// Group returns the figures for a logical section (e.g. "connections") and
// whether that section was present in the report.
func (r *Report) Group(name string) ([]Stat, bool) {
	g, ok := r.Groups[name]
	return g, ok && len(g) > 0
}

// GetTable returns a parsed table by logical name and whether it was present
// and non-empty.
func (r *Report) GetTable(name string) (Table, bool) {
	t, ok := r.Tables[name]
	return t, ok && len(t.Rows) > 0
}

// summaryLabels are the headline figures surfaced by Summary, in display order.
var summaryLabels = []string{
	"Number of unique normalized queries",
	"Number of queries",
	"Total query duration",
	"First query",
	"Last query",
	"Query peak",
	"Number of events",
	"Number of unique normalized events",
	"Total number of sessions",
	"Total number of connections",
	"Total number of databases",
	"Number temporary file",
	"Total number of automatic vacuums",
	"Total number of automatic analyzes",
}

// Summary returns the curated headline figures for the report, drawn from the
// overview dashboard. Figures absent from the report are simply omitted.
func (r *Report) Summary() []Stat {
	ov := r.Groups["overview"]
	var out []Stat
	for _, label := range summaryLabels {
		if v, ok := firstByLabel(ov, label); ok {
			out = append(out, Stat{Label: label, Value: v})
		}
	}
	return out
}

// firstByLabel returns the value of the first figure with an exact label match.
func firstByLabel(stats []Stat, label string) (string, bool) {
	for _, s := range stats {
		if s.Label == label {
			return s.Value, true
		}
	}
	return "", false
}
