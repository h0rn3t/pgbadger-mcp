# pgbadger-mcp

Single binary exposing a **published pgBadger report host** via two interfaces:
- **MCP stdio server** (JSON-RPC over stdin/stdout) — default mode, compatible with Claude Desktop and any MCP client.
- **CLI subcommands** (Pi-style, composable via Bash) — same operations, invoked as `pgbadger-mcp <command> [flags]`.

It is an **HTTP client** to pgBadger's incremental HTML report directory (global index + per-day + per-week reports). It does **not** run `pgbadger` and does **not** read PostgreSQL logs — it fetches and parses the reports a pgBadger run already published. This mirrors the sibling `redmine-mcp` project (an HTTP client to a remote server), with `redmine.Client` → `pgbadger.Client`.

## Build & Deploy

```bash
make build     # builds ./pgbadger-mcp (local)
make install   # builds directly to /usr/local/bin/pgbadger-mcp
make test      # go test ./...
```

**Always use `make install`** after changes — Claude Desktop loads the binary from `/usr/local/bin/`.

## Environment Variables

- `PGBADGER_URL` — base URL of the published pgBadger report directory (required at call time, e.g. `http://10.10.10.10/pgbadger/datahub_test/`)
- `PGBADGER_TIMEOUT` — HTTP timeout (default `30s`)
- `PGBADGER_BASIC_AUTH` — optional `user:pass` for HTTP Basic auth
- `PGBADGER_TIMEZONE` — report time zone for search samples (default `UTC`)

The server starts even when `PGBADGER_URL` is unset (so `tools/list` works); the missing-URL error surfaces on the first tool call.

## Architecture

```
cmd/pgbadger-mcp/      → Entry point, routes args[0] → MCP server or CLI
internal/
  ├── pgbadger/        → HTTP client + report model + HTML parser + cache
  │     ├── client.go  → NewClient() from env, fetch() helper
  │     ├── reports.go → Period type, ListReports() (autoindex walk), LatestDay(), Resolve()
  │     ├── report.go  → Report/Stat/Table/Row types + section accessors
  │     ├── parse.go   → slide-slice figure extraction + x/net/html table parsing
  │     └── cache.go   → Get()/Report() with in-memory cache keyed by report URL
  ├── tools/           → MCP tool registrations + exported formatters (FormatSummary, FormatQueries, …)
  └── cli/cli.go       → CLI dispatcher (flag-based subcommands), reuses tools.Format* and pgbadger.Client
```

Routing in `cmd/pgbadger-mcp/main.go`:
- no args, `mcp`, or `serve` → `server.ServeStdio` (MCP mode, Claude Desktop)
- any other first arg → `cli.Run` (e.g. `pgbadger-mcp slowest-queries`)

## Period model

Reports are addressed by period; query/event tools accept `--date YYYY-MM-DD` or `--week N`, defaulting to the **latest available day**:
- day  → `<base>/YYYY/MM/DD/index.html`
- week → `<base>/YYYY/week-NN/index.html`
- global index → `<base>/index.html`

`ListReports`/`LatestDay` enumerate periods by walking Apache **autoindex** listings (`GET YYYY/`, `GET YYYY/MM/`). The base URL itself returns pgBadger's global `index.html`, so years are probed (current year and the prior three).

## CLI subcommands

Each MCP tool has a CLI equivalent (kebab-case). Help is per-command:

```bash
pgbadger-mcp                          # → MCP stdio server
pgbadger-mcp mcp                      # → MCP stdio (explicit)
pgbadger-mcp help                     # → top-level help
pgbadger-mcp summary --help           # → flags for a subcommand
pgbadger-mcp list-reports
pgbadger-mcp summary --date 2026-06-09
pgbadger-mcp slowest-queries --limit 10 --max-query-chars 200
pgbadger-mcp events --week 24
```

Flags must precede positional args (stdlib `flag` limitation).

## MCP Tools

| Tool | Description |
|------|-------------|
| `list_reports` | Available daily/weekly reports |
| `get_summary` | Global stats overview + report metadata |
| `slowest_queries` | Slowest individual queries |
| `most_frequent_queries` | Most frequent queries |
| `time_consuming_queries` | Most time-consuming queries |
| `normalized_slowest_queries` | Normalized queries by average duration |
| `search_queries` | Search SQL rankings by fragment, phase and saved sample time |
| `get_events` | Errors/events + log-level totals |
| `get_connections` / `get_sessions` | Connection / session activity |
| `get_checkpoints` / `get_temp_files` / `get_locks` / `get_vacuum` | Operational sections |

## Conventions

- Go stdlib + `mcp-go` + `golang.org/x/net/html` only (no database driver, no pgbadger binary)
- Parsing is **tolerant and section-by-section**: figures come from each slide's "Key values" panels (`<span class="figure">…`), tables from `<table id="…-table">` via the tokenizer
- Missing sections return an explicit "not present in this report" rather than an error (pgBadger renders empty sections as a single `NO DATASET` row, which the parser drops)
- Parsed reports are cached in process, keyed by resolved report URL; `--force` / `force` re-fetches
- Tool failures returned as `mcp.NewToolResultError()`, not Go errors

## Gotchas

- **Tested pgBadger version: v13.2.** The parser keys off pgBadger's stable anchors/classes (slide ids like `connections-slide`, table ids like `slowest-individual-queries-table`, `span.figure`/`span.figure-label`). A different pgBadger major version may move markup — re-capture `internal/pgbadger/testdata/day_*.html` and adjust `parse.go`.
- **Report discovery needs directory autoindex** on the host (it is on for the test host). With autoindex off, `list-reports`/latest-day can't enumerate; pass an explicit `--date`/`--week`, which fetches directly.
- **Test MCP stdio**: `printf '{"jsonrpc":"2.0","id":1,"method":"initialize",...}\n' | PGBADGER_URL=... ./pgbadger-mcp` to verify the server responds and lists 14 tools.
- **Claude Code MCP config**: managed via `claude mcp add/remove -s user`, stored in `~/.claude.json`.
- **Test host**: `http://10.10.10.10/pgbadger/datahub_test/` (pgBadger v13.2) is used for the parser fixture and live checks.
