package cli

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/h0rn3t/pgbadger-mcp/internal/pgbadger"
)

func newClient(t *testing.T, url string) *pgbadger.Client {
	t.Helper()
	t.Setenv("PGBADGER_URL", url)
	c, err := pgbadger.NewClient()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestUnknownCommandExit2(t *testing.T) {
	c := newClient(t, "http://example.invalid")
	if code := Run([]string{"bogus"}, c); code != 2 {
		t.Errorf("unknown command exit = %d, want 2", code)
	}
}

func TestFlagsAfterPositionalExit2(t *testing.T) {
	c := newClient(t, "http://example.invalid")
	if code := Run([]string{"summary", "x", "--date", "2026-06-09"}, c); code != 2 {
		t.Errorf("flags-after-positional exit = %d, want 2", code)
	}
}

func TestMissingURLExit1(t *testing.T) {
	c := newClient(t, "") // empty PGBADGER_URL
	if code := Run([]string{"summary"}, c); code != 1 {
		t.Errorf("missing-URL exit = %d, want 1", code)
	}
}

func TestSummaryExit0(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/2026/06/09/index.html" {
			w.Write([]byte("<html><body>ok</body></html>"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c := newClient(t, srv.URL)
	if code := Run([]string{"summary", "--date", "2026-06-09"}, c); code != 0 {
		t.Errorf("summary exit = %d, want 0", code)
	}
}
