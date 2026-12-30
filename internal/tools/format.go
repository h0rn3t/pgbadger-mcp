// Package tools holds the MCP tool registrations plus the exported Format*
// helpers that render parsed pgBadger reports as compact text. The same
// formatters are reused by the CLI package.
package tools

import (
	"fmt"
	"strings"
	"time"

	"github.com/h0rn3t/pgbadger-mcp/internal/pgbadger"
)

// DefaultLimit is the number of rows returned by query/event views when the
// caller does not specify one.
const DefaultLimit = 20

// DefaultMaxQueryChars bounds the length of rendered query/error text.
const DefaultMaxQueryChars = 600

// FormatReports renders the list of available reports.
func FormatReports(rl *pgbadger.ReportList) string {
	if rl == nil || (len(rl.Days) == 0 && len(rl.Weeks) == 0) {
		return "No reports found at the host."
	}
	var b strings.Builder
	if len(rl.Days) > 0 {
		fmt.Fprintf(&b, "Daily reports (%d), most recent first:\n", len(rl.Days))
		for _, d := range rl.Days {
			fmt.Fprintf(&b, "  %s\n", d.Date())
		}
	}
	if len(rl.Weeks) > 0 {
		fmt.Fprintf(&b, "\nWeekly reports (%d):\n", len(rl.Weeks))
		for _, w := range rl.Weeks {
			fmt.Fprintf(&b, "  %d week-%02d\n", w.Year, w.Num)
		}
	}
	return b.String()
}

// header is the "Section — period\n<url>" preamble shared by all views.
func header(title string, r *pgbadger.Report) string {
	return fmt.Sprintf("%s — %s\n%s\n", title, r.Period.String(), r.URL)
}

// FormatSummary renders the report metadata and curated headline figures.
func FormatSummary(r *pgbadger.Report) string {
	var b strings.Builder
	b.WriteString(header("Summary", r))
	m := r.Meta
	if m.GeneratedOn != "" {
		fmt.Fprintf(&b, "\nGenerated: %s", m.GeneratedOn)
	}
	if m.LogStart != "" || m.LogEnd != "" {
		fmt.Fprintf(&b, "\nLog span: %s → %s", m.LogStart, m.LogEnd)
	}
	if m.ParsedInfo != "" {
		fmt.Fprintf(&b, "\n%s", m.ParsedInfo)
	}
	if m.LogFiles != "" {
		fmt.Fprintf(&b, "\nLog files: %s", m.LogFiles)
	}
	b.WriteString("\n\nGlobal stats:\n")
	stats := r.Summary()
	if len(stats) == 0 {
		b.WriteString("  (no global stats found in this report)\n")
		return b.String()
	}
	writeStats(&b, stats)
	return b.String()
}

// FormatStats renders a logical figure group, or a "not present" notice.
func FormatStats(title string, r *pgbadger.Report, group string) string {
	stats, ok := r.Group(group)
	if !ok {
		return header(title, r) + "\n" + notPresent(title, r)
	}
	var b strings.Builder
	b.WriteString(header(title, r))
	b.WriteByte('\n')
	writeStats(&b, stats)
	return b.String()
}

// FormatQueries renders one of the query tables (slowest/frequent/time-consuming/normalized).
func FormatQueries(title string, r *pgbadger.Report, table string, limit, maxQuery int) string {
	t, ok := r.GetTable(table)
	if !ok {
		return header(title, r) + "\n" + notPresent(title, r)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s — %s (top %d of %d)\n%s\n", title, r.Period.String(), min(limit, len(t.Rows)), len(t.Rows), r.URL)
	writeRows(&b, t, limit, maxQuery)
	return b.String()
}

// FormatQuerySearch renders report totals separately from retained examples.
func FormatQuerySearch(r *pgbadger.Report, q pgbadger.QuerySearch, limit, maxQuery int) string {
	matches, present := r.SearchQueries(q)
	var b strings.Builder
	b.WriteString(header("Query search", r))
	if !present {
		return b.String() + "\n" + notPresent("Selected query ranking", r)
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	if maxQuery <= 0 {
		maxQuery = DefaultMaxQueryChars
	}
	shown := min(limit, len(matches))
	fmt.Fprintf(&b, "\nShowing %d of %d matches. Totals cover the full report.\n", shown, len(matches))
	fmt.Fprintf(&b, "Times cover saved examples only (report zone: %s).\n", q.Location)
	for _, m := range matches[:shown] {
		fmt.Fprintf(&b, "\n%s [%s]  Executions=%s  Total duration=%s\n",
			m.Phase, strings.Join(m.Rankings, ", "), m.Executions, m.Total)
		fmt.Fprintf(&b, "    %s\n", truncate(m.SQL, maxQuery))
		const maxSamples = 5
		for _, sample := range m.Samples[:min(maxSamples, len(m.Samples))] {
			fmt.Fprintf(&b, "    %s", sample.At.UTC().Format(time.RFC3339))
			if q.Location != time.UTC {
				fmt.Fprintf(&b, " (%s local)", sample.At.Format(time.DateTime))
			}
			fmt.Fprintf(&b, "  %s\n", sample.Duration)
		}
		if len(m.Samples) > maxSamples {
			fmt.Fprintf(&b, "    … %d more samples\n", len(m.Samples)-maxSamples)
		}
	}
	return b.String()
}

// FormatEvents renders log-level totals plus the most-frequent errors/events.
func FormatEvents(r *pgbadger.Report, limit, maxQuery int) string {
	var b strings.Builder
	b.WriteString(header("Events", r))
	if levels, ok := r.Group("events"); ok {
		b.WriteString("\nLog levels:\n")
		writeStats(&b, levels)
	}
	t, ok := r.GetTable("events")
	if !ok {
		b.WriteString("\nNo error/warning events found in this report.\n")
		return b.String()
	}
	fmt.Fprintf(&b, "\nMost frequent errors/events (top %d of %d):\n", min(limit, len(t.Rows)), len(t.Rows))
	writeRows(&b, t, limit, maxQuery)
	return b.String()
}

// FormatTempFiles renders temp-file figures plus the largest-file queries.
func FormatTempFiles(r *pgbadger.Report, limit, maxQuery int) string {
	var b strings.Builder
	b.WriteString(FormatStats("Temporary files", r, "tempfiles"))
	if t, ok := r.GetTable("temp-largest"); ok {
		fmt.Fprintf(&b, "\n\nQueries generating the largest temporary files (top %d of %d):\n", min(limit, len(t.Rows)), len(t.Rows))
		writeRows(&b, t, limit, maxQuery)
	}
	return b.String()
}

// FormatLocks renders lock figures plus lock-type and most-waited-query tables.
func FormatLocks(r *pgbadger.Report, limit, maxQuery int) string {
	var b strings.Builder
	b.WriteString(FormatStats("Locks", r, "locks"))
	if t, ok := r.GetTable("locks-types"); ok {
		b.WriteString("\n\nLocks by type:\n")
		writeRows(&b, t, limit, maxQuery)
	}
	if t, ok := r.GetTable("locks-waited"); ok {
		fmt.Fprintf(&b, "\n\nQueries that waited the most (top %d of %d):\n", min(limit, len(t.Rows)), len(t.Rows))
		writeRows(&b, t, limit, maxQuery)
	}
	return b.String()
}

// --- shared rendering helpers ---

func writeStats(b *strings.Builder, stats []pgbadger.Stat) {
	for _, s := range stats {
		fmt.Fprintf(b, "  %s: %s\n", s.Label, s.Value)
	}
}

// writeRows renders up to limit rows of a table: a header line with the scalar
// columns, then the (truncated) query/error body indented beneath.
func writeRows(b *strings.Builder, t pgbadger.Table, limit, maxQuery int) {
	if limit <= 0 {
		limit = DefaultLimit
	}
	if maxQuery <= 0 {
		maxQuery = DefaultMaxQueryChars
	}
	for i, row := range t.Rows {
		if i >= limit {
			break
		}
		var rank, meta string
		var parts []string
		for _, c := range row.Cells {
			if c.Label == "Rank" {
				rank = c.Value
				continue
			}
			parts = append(parts, fmt.Sprintf("%s=%s", c.Label, c.Value))
		}
		meta = strings.Join(parts, "  ")
		if rank != "" {
			fmt.Fprintf(b, "#%s  %s\n", rank, meta)
		} else {
			fmt.Fprintf(b, "- %s\n", meta)
		}
		if body := truncate(row.Body, maxQuery); body != "" {
			fmt.Fprintf(b, "    %s\n", body)
		}
	}
}

func notPresent(title string, r *pgbadger.Report) string {
	return fmt.Sprintf("%s is not present in the %s report.\n", title, r.Period.String())
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if n > 0 && len(s) > n {
		return s[:n] + "…"
	}
	return s
}
