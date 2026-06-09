## Context

This is a greenfield project in an empty git repository at `/Users/eugeneshershen/pgbadger-mcp`, to be modeled on the sibling `redmine-mcp` project (one directory up): a single-binary Go MCP server that doubles as a Pi-style CLI, built on `github.com/mark3labs/mcp-go`.

The data source is a **published pgBadger report host** — a web server serving pgBadger's incremental HTML output. The confirmed test host is `http://10.176.24.93/pgbadger/datahub_test/` (pgBadger v13.2), which exposes:
- a **global index** (`index.html`),
- **per-day reports** at `YYYY/MM/DD/index.html` (self-contained, multi‑MB HTML),
- **per-week reports** at `YYYY/week-NN/index.html`,
- directory **autoindex** enabled for `YYYY/` and `YYYY/MM/` (so available periods can be enumerated).
There is **no JSON, no `.bin`, and no log files** exposed — only rendered HTML.

This makes `pgbadger-mcp` directly analogous to `redmine-mcp`: an HTTP client to a remote server (`redmine.Client` → `pgbadger.Client`), parsing the server's responses into Go types and formatting them for an agent. It does **not** run the `pgbadger` executable.

Constraints:
- The only structured contract is pgBadger's HTML. Query/event tables and Global Stats are **server-rendered static HTML** (parseable); graphs are embedded JSON we do not need.
- pgBadger HTML markup is version-dependent; parsing must be tolerant and degrade per-section.
- The MCP server is long-lived (one process, many calls); the CLI is short-lived (one process per call).

## Goals / Non-Goals

**Goals:**
- One Go binary, two interfaces (MCP stdio + CLI), mode auto-detected from `args[0]` — identical pattern to `redmine-mcp`.
- Fetch published pgBadger reports over HTTP and expose their data as structured, compact, agent-readable tools.
- Address reports by period (day / week / global) with a latest-day default and a `list_reports` discovery tool.
- Cache fetched/parsed reports in process.
- Match `redmine-mcp`'s layout, `Makefile`, `README.md`, and `CLAUDE.md` conventions.

**Non-Goals:**
- No running of `pgbadger`, no reading of PostgreSQL logs, no database connection.
- No write operations of any kind — every tool is read-only.
- No scraping of graph/canvas pixels; we parse tables and stats, not charts.
- No authentication beyond optional HTTP Basic auth (the test host needs none).

## Decisions

### D1. Language & SDK: Go + `mark3labs/mcp-go`
Mirror `redmine-mcp` exactly: `module github.com/h0rn3t/pgbadger-mcp`, dependency on `github.com/mark3labs/mcp-go`, plus `golang.org/x/net/html` for parsing. Rationale: the instruction is "by example of redmine-mcp"; reuse the same `main.go` dispatch, tool-registration, and CLI-dispatcher idioms. *(Module owner path `h0rn3t` matches the clone URL in `redmine-mcp`'s README; the build is local via `make install`, so it is not load-bearing.)*

### D2. Project layout (parallel to redmine-mcp)
```
cmd/pgbadger-mcp/main.go     → entry point; routes args[0] → MCP server or CLI
internal/
  ├── pgbadger/              → HTTP Client, report types, HTML parser, cache
  │     ├── client.go        → NewClient() from env; fetch(url); period resolution
  │     ├── reports.go       → ListReports() via autoindex; latest-day resolution
  │     ├── report.go        → Report struct + section accessors ("absent" signals)
  │     ├── parse.go         → golang.org/x/net/html parsing of report sections
  │     └── cache.go         → in-memory map keyed by resolved report URL
  ├── tools/                 → one file per MCP tool + exported Format* helpers
  │     ├── registry.go      → RegisterAll(s, client)
  │     ├── list_reports.go, summary.go, slowest_queries.go, ...
  │     └── format.go        → FormatSummary, FormatQueries, FormatEvents, ...
  └── cli/cli.go             → subcommand dispatcher reusing tools.Format* + Client
```
This is the `redmine.Client` → `pgbadger.Client` substitution; everything else maps 1:1.

### D3. Period model: day / week / global, default latest
A report is addressed by a `Period`: a day (`2026-06-09` → `2026/06/09/index.html`), a week (`week-24` → `2026/week-24/index.html`), or the global index (`index.html`). Tools accept an optional `--date`/`--week`; with neither, the client resolves the **latest available day**. Rationale: matches the published structure and keeps the common case ("what happened most recently?") zero-argument.

### D4. Report discovery via autoindex, with explicit-probe fallback
`ListReports()` walks the host's directory listings: `GET YYYY/` → months/weeks, `GET YYYY/MM/` → days, parsing `href="NN/"` entries (the global index's JS calendar is minified and not parsed). Latest-day resolution reuses this. If autoindex is disabled (no listing returned), the client falls back to probing an explicitly requested period and surfaces a clear error for "latest" requests. *Alternative considered:* parse the minified global-index JS — rejected as brittle.

### D5. HTML parsing with `golang.org/x/net/html`, section-by-section, tolerant
The parser locates each section by pgBadger's stable anchors/headings (`#global-stats`/overview, `#slowest-individual-queries`, `#time-consuming-queries`, `#most-frequent-queries`, `#normalized-slowest-queries`, `#most-frequent-errors-events`, connections/sessions/checkpoints/temp-files/locks/autovacuum) and extracts:
- **Global Stats** as `value → label` pairs (e.g. `284 Number of unique normalized queries`, `4,883 Number of queries`, `12h35m44s Total query duration`, `Query peak`, `Number of events`).
- **Report metadata** from the global-info block (`Log file:`, `Parsed N log entries`, `Log start from X to Y`, generation time).
- **Query/event tables** row-by-row (rank, durations, counts, query text from the detail blocks).
Each section accessor returns a typed value plus a "present" flag; missing sections yield an explicit "not present in this report" result (per spec). Rationale: tolerant decoding survives pgBadger version drift and sparse reports. *Alternative considered:* regex over raw HTML — rejected as fragile; a real tokenizer is sturdier. The parser is developed against a captured fixture from the v13.2 test host.

### D6. Tool/subcommand surface
| MCP tool | CLI subcommand | Capability |
|----------|----------------|------------|
| `list_reports` | `list-reports` | report-access |
| `get_summary` | `summary` | query-insights |
| `slowest_queries` | `slowest-queries` | query-insights |
| `most_frequent_queries` | `frequent-queries` | query-insights |
| `time_consuming_queries` | `time-consuming-queries` | query-insights |
| `normalized_slowest_queries` | `normalized-queries` | query-insights |
| `get_events` | `events` | event-insights |
| `get_connections` | `connections` | event-insights |
| `get_sessions` | `sessions` | event-insights |
| `get_checkpoints` | `checkpoints` | event-insights |
| `get_temp_files` | `temp-files` | event-insights |
| `get_locks` | `locks` | event-insights |
| `get_vacuum` | `vacuum` | event-insights |
Every query/event tool takes optional `date` (`YYYY-MM-DD`) **or** `week` (`NN`), plus `limit`/`max_query_chars` where relevant, and a `force` refresh flag. All tools annotated read-only / non-destructive / idempotent / open-world (it reaches a network host).

### D7. Caching keyed by resolved report URL
The long-lived MCP server caches parsed reports in an in-memory map keyed by the resolved report URL (`<base>/2026/06/09/index.html`). A `force` flag bypasses the cache and re-fetches. The short-lived CLI gets no cross-process reuse (acceptable: one fetch per command). *No on-disk cache* in v1 — reports are fetched fresh, which is simpler and avoids staleness for a frequently-republished host.

### D8. Configuration via environment
`PGBADGER_URL` (required — base URL of the report directory), `PGBADGER_TIMEOUT` (HTTP timeout, default 30s), `PGBADGER_BASIC_AUTH` (optional `user:pass`). Unlike a database tool, no credentials are required for the test host. The server starts even if `PGBADGER_URL` is unset and only errors (gracefully) when a tool is actually invoked, so `tools/list` always works.

## Risks / Trade-offs

- **pgBadger HTML markup drift across versions** → biggest risk. Mitigation: anchor-based, section-by-section tolerant parsing (D5); per-section "absent" fallback; a captured fixture pinned to the tested version (v13.2); document the tested version in `README.md`/`CLAUDE.md`.
- **Autoindex disabled on some hosts** → `list_reports` and latest-day resolution depend on directory listings. Mitigation: explicit `--date`/`--week` always works by direct fetch; clear error when "latest" cannot be resolved (D4).
- **Large daily reports (multi-MB)** → fetching/parsing costs time and memory. Mitigation: in-process cache (D7); stream the response into the tokenizer; `ctx`-aware fetch with timeout; we keep only the extracted sections, not the raw HTML.
- **Network dependency / unreachable host** → returned as a graceful tool/CLI error, never a crash (per spec).
- **Truncated/normalized query text** → query bodies can be huge; we truncate to a bounded length and mark truncation (per spec).

## Migration Plan

Greenfield — no migration. Deployment mirrors `redmine-mcp`:
1. `make install` builds to `/usr/local/bin/pgbadger-mcp`.
2. `claude mcp add pgbadger -s user -e PGBADGER_URL=http://10.176.24.93/pgbadger/datahub_test/ -- /usr/local/bin/pgbadger-mcp`.
3. Rollback = remove the MCP registration and delete the binary; nothing else is touched.

## Open Questions

- **Exact table cell layout per query section** — finalized during implementation by iterating the parser against the captured v13.2 fixture. The specs are written section-by-section so they survive whatever the precise markup turns out to be.
- **Weekly vs daily field differences** — weekly reports may omit or aggregate some sections; the tolerant "absent" handling covers this, but the formatter wording may note the period type.
- **Pagination of very large query lists** — v1 returns top-N with a default limit; full pagination is deferred unless requested.
