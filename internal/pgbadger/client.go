// Package pgbadger is an HTTP client for a published pgBadger report host.
//
// pgBadger (https://pgbadger.darold.net/) renders PostgreSQL log analysis as an
// incremental directory of HTML reports: a global index, per-day reports at
// YYYY/MM/DD/index.html, and per-week reports at YYYY/week-NN/index.html. This
// package fetches those reports over HTTP and parses their server-rendered
// sections into structured Go values. It never runs the pgbadger executable and
// never reads PostgreSQL logs directly.
package pgbadger

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Client fetches and parses pgBadger reports from a published report host.
type Client struct {
	baseURL string
	auth    string // "user:pass" for HTTP Basic, or ""
	http    *http.Client

	now func() time.Time // overridable for tests

	mu    sync.Mutex
	cache map[string]*Report // keyed by resolved report URL
}

// NewClient builds a Client from the environment:
//
//	PGBADGER_URL         base URL of the report directory (required at call time)
//	PGBADGER_TIMEOUT     HTTP timeout, e.g. "45s" (default 30s)
//	PGBADGER_BASIC_AUTH  optional "user:pass" for HTTP Basic auth
//
// It never fails when PGBADGER_URL is unset so the MCP server can still start
// and advertise its tools; the missing-URL error is surfaced on first use.
func NewClient() (*Client, error) {
	timeout := 30 * time.Second
	if v := os.Getenv("PGBADGER_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			timeout = d
		}
	}
	return &Client{
		baseURL: strings.TrimRight(os.Getenv("PGBADGER_URL"), "/"),
		auth:    os.Getenv("PGBADGER_BASIC_AUTH"),
		http:    &http.Client{Timeout: timeout},
		now:     time.Now,
		cache:   make(map[string]*Report),
	}, nil
}

// BaseURL returns the configured report root (without a trailing slash).
func (c *Client) BaseURL() string { return c.baseURL }

func (c *Client) requireBase() error {
	if c.baseURL == "" {
		return fmt.Errorf("PGBADGER_URL is not set (point it at a published pgBadger report directory)")
	}
	return nil
}

// fetch performs a GET for a path relative to the base URL and returns the body.
// The caller must close the returned ReadCloser.
func (c *Client) fetch(ctx context.Context, relPath string) (io.ReadCloser, error) {
	if err := c.requireBase(); err != nil {
		return nil, err
	}
	url := c.baseURL + "/" + strings.TrimLeft(relPath, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if c.auth != "" {
		if user, pass, ok := strings.Cut(c.auth, ":"); ok {
			req.SetBasicAuth(user, pass)
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: HTTP %d %s", url, resp.StatusCode, http.StatusText(resp.StatusCode))
	}
	return resp.Body, nil
}

// fetchString fetches a path and returns the whole body as a string.
func (c *Client) fetchString(ctx context.Context, relPath string) (string, error) {
	body, err := c.fetch(ctx, relPath)
	if err != nil {
		return "", err
	}
	defer body.Close()
	b, err := io.ReadAll(body)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", relPath, err)
	}
	return string(b), nil
}

// atoi is a forgiving parse used when reading directory listings.
func atoi(s string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	return n, err == nil
}
