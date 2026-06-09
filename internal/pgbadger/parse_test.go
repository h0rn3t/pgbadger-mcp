package pgbadger

import (
	"os"
	"strings"
	"testing"
)

func loadFixture(t *testing.T) *Report {
	t.Helper()
	b, err := os.ReadFile("testdata/day_2026-06-09.html")
	if err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	r, err := ParseReport(string(b), dayPeriod(2026, 6, 9), "fixture")
	if err != nil {
		t.Fatalf("ParseReport: %v", err)
	}
	return r
}

func TestParseMeta(t *testing.T) {
	r := loadFixture(t)
	if r.Meta.LogStart != "2026-06-09 00:00:00" {
		t.Errorf("LogStart = %q", r.Meta.LogStart)
	}
	if r.Meta.LogEnd != "2026-06-09 10:55:54" {
		t.Errorf("LogEnd = %q", r.Meta.LogEnd)
	}
	if !strings.Contains(r.Meta.ParsedInfo, "1,502,208") {
		t.Errorf("ParsedInfo = %q", r.Meta.ParsedInfo)
	}
	if !strings.Contains(r.Meta.LogFiles, "serverlog-Fri.log") || !strings.Contains(r.Meta.LogFiles, "serverlog-Wed.log") {
		t.Errorf("LogFiles did not keep the full multi-file line: %q", r.Meta.LogFiles)
	}
}

func TestParseSummary(t *testing.T) {
	r := loadFixture(t)
	want := map[string]string{
		"Number of queries":                   "4,883",
		"Number of unique normalized queries": "284",
		"Total query duration":                "12h35m44s",
		"Total number of connections":         "172,615",
	}
	got := map[string]string{}
	for _, s := range r.Summary() {
		got[s.Label] = s.Value
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("summary[%q] = %q, want %q", k, got[k], v)
		}
	}
}

func TestParseQueryTables(t *testing.T) {
	r := loadFixture(t)
	for _, name := range []string{"slowest", "frequent", "time-consuming", "normalized"} {
		tbl, ok := r.GetTable(name)
		if !ok {
			t.Errorf("table %q not present", name)
			continue
		}
		if len(tbl.Rows) == 0 || tbl.Rows[0].Body == "" {
			t.Errorf("table %q first row has empty body", name)
		}
		// Columns must not be polluted by nested detail tables.
		if got := len(tbl.Columns); got > 8 {
			t.Errorf("table %q has %d columns (nested-table pollution?)", name, got)
		}
	}
	slow, _ := r.GetTable("slowest")
	if !strings.HasPrefix(slow.Rows[0].Body, "DO $$") {
		t.Errorf("slowest #1 body = %q", slow.Rows[0].Body[:min(40, len(slow.Rows[0].Body))])
	}
}

func TestParseEvents(t *testing.T) {
	r := loadFixture(t)
	tbl, ok := r.GetTable("events")
	if !ok {
		t.Fatal("events table not present")
	}
	if !strings.Contains(tbl.Rows[0].Body, "AccountingPoint") {
		t.Errorf("event #1 body = %q", tbl.Rows[0].Body)
	}
	levels, ok := r.Group("events")
	if !ok {
		t.Fatal("events group not present")
	}
	if _, found := firstByLabel(levels, "FATAL entries"); !found {
		t.Error("expected a 'FATAL entries' figure")
	}
}

func TestSectionAbsentIsNotPresent(t *testing.T) {
	r := loadFixture(t)
	// This report logged no locks; pgBadger renders them as NO DATASET rows,
	// which the parser drops, so the tables must report absent.
	if _, ok := r.GetTable("locks-types"); ok {
		t.Error("locks-types should be absent (NO DATASET)")
	}
	if _, ok := r.GetTable("locks-waited"); ok {
		t.Error("locks-waited should be absent (NO DATASET)")
	}
	// Operational figure groups that do exist:
	for _, g := range []string{"connections", "sessions", "checkpoints", "tempfiles", "vacuums"} {
		if _, ok := r.Group(g); !ok {
			t.Errorf("group %q expected present", g)
		}
	}
}
