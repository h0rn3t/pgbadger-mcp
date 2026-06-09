package pgbadger

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// fixtureServer serves the captured autoindex listings and the day report so
// report discovery and fetching can be tested offline.
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	routes := map[string]string{
		"/2026/":                 "testdata/index_2026.html",
		"/2026/06/":              "testdata/index_2026_06.html",
		"/2026/06/09/index.html": "testdata/day_2026-06-09.html",
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f, ok := routes[r.URL.Path]; ok {
			b, err := os.ReadFile(f)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			w.Write(b)
			return
		}
		http.NotFound(w, r)
	}))
}

func testClient(t *testing.T, base string) *Client {
	t.Helper()
	return &Client{
		baseURL: base,
		http:    &http.Client{Timeout: 10 * time.Second},
		now:     func() time.Time { return time.Date(2026, 6, 9, 12, 0, 0, 0, time.UTC) },
		cache:   map[string]*Report{},
	}
}

func TestPeriodPath(t *testing.T) {
	if got := dayPeriod(2026, 6, 9).Path(); got != "2026/06/09/index.html" {
		t.Errorf("day path = %q", got)
	}
	if got := weekPeriod(2026, 24, "week-24").Path(); got != "2026/week-24/index.html" {
		t.Errorf("week path = %q", got)
	}
	if got := globalPeriod().Path(); got != "index.html" {
		t.Errorf("global path = %q", got)
	}
}

func TestListReports(t *testing.T) {
	srv := fixtureServer(t)
	defer srv.Close()
	c := testClient(t, srv.URL)

	rl, err := c.ListReports(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rl.Days) != 8 {
		t.Errorf("got %d days, want 8", len(rl.Days))
	}
	if len(rl.Days) > 0 && rl.Days[0].Date() != "2026-06-09" {
		t.Errorf("latest day = %s, want 2026-06-09 (sorted most-recent-first)", rl.Days[0].Date())
	}
	if len(rl.Weeks) != 2 {
		t.Errorf("got %d weeks, want 2", len(rl.Weeks))
	}
}

func TestLatestDayAndResolve(t *testing.T) {
	srv := fixtureServer(t)
	defer srv.Close()
	c := testClient(t, srv.URL)

	p, err := c.Resolve(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind != "day" || p.String() != "2026-06-09" {
		t.Errorf("default resolve = %+v, want latest day 2026-06-09", p)
	}

	p, err = c.Resolve(context.Background(), "2026-06-05", "")
	if err != nil || p.Path() != "2026/06/05/index.html" {
		t.Errorf("date resolve = %+v err=%v", p, err)
	}

	if _, err := c.Resolve(context.Background(), "06/05/2026", ""); err == nil {
		t.Error("expected error for malformed date")
	}
}

func TestGetParsesReport(t *testing.T) {
	srv := fixtureServer(t)
	defer srv.Close()
	c := testClient(t, srv.URL)

	rep, err := c.Get(context.Background(), dayPeriod(2026, 6, 9), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rep.GetTable("slowest"); !ok {
		t.Error("expected slowest queries table from fetched report")
	}
	// Second Get is served from cache (same pointer).
	rep2, _ := c.Get(context.Background(), dayPeriod(2026, 6, 9), false)
	if rep2 != rep {
		t.Error("expected cache hit to return the same report")
	}
}

func TestRequireBase(t *testing.T) {
	c := testClient(t, "")
	if _, err := c.ListReports(context.Background()); err == nil {
		t.Error("expected error when PGBADGER_URL is empty")
	}
}
