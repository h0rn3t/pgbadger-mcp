## 1. Project scaffolding

- [x] 1.1 `go mod init github.com/h0rn3t/pgbadger-mcp`; `go get github.com/mark3labs/mcp-go` and `golang.org/x/net/html`
- [x] 1.2 Create the directory skeleton: `cmd/pgbadger-mcp/`, `internal/pgbadger/`, `internal/tools/`, `internal/cli/`
- [x] 1.3 Add `.gitignore` (binary, OS cruft) mirroring `redmine-mcp`

## 2. HTTP client & report discovery (internal/pgbadger)

- [x] 2.1 `client.go`: `NewClient()` reading `PGBADGER_URL` (trim trailing `/`), `PGBADGER_TIMEOUT`, optional `PGBADGER_BASIC_AUTH`; `http.Client` with timeout; clear error when `PGBADGER_URL` is unset (deferred to first use, not at construction)
- [x] 2.2 `client.go`: `fetch(ctx, path)` GET helper applying basic auth, non-2xx → descriptive error (URL + status), returns body reader
- [x] 2.3 `reports.go`: `Period` type (day / week / global) with URL mapping (`YYYY/MM/DD/index.html`, `YYYY/week-NN/index.html`, `index.html`) and `String()`
- [x] 2.4 `reports.go`: `ListReports(ctx)` enumerates available days/weeks by parsing autoindex listings (`GET YYYY/`, `GET YYYY/MM/`); most-recent-first; graceful empty result
- [x] 2.5 `reports.go`: `LatestDay(ctx)` resolves the newest available day; clear error when autoindex is unavailable

## 3. Report model & HTML parser (internal/pgbadger)

- [x] 3.1 Capture a fixture from the test host (`2026/06/09/index.html`) into `internal/pgbadger/testdata/` for parser development and tests
- [x] 3.2 `report.go`: `Report` struct with metadata + section fields (summary stats, query lists, events, connections, sessions, checkpoints, temp files, locks, vacuum); each section has a "present" flag and an accessor returning an "absent" signal
- [x] 3.3 `parse.go`: tokenize with `golang.org/x/net/html`; helpers to find a section by anchor/heading and to extract text/numbers (handle thousands separators, durations like `12h35m44s`)
- [x] 3.4 `parse.go`: parse report metadata (global-info: log files, parsed-entry count, log start/end, generated-on) and Global Stats `value → label` pairs into the summary
- [x] 3.5 `parse.go`: parse the query sections (slowest individual, most frequent, time-consuming, normalized slowest) — rank, durations, counts, normalized/sample query text
- [x] 3.6 `parse.go`: parse events (most frequent errors/events + log-level totals) and the operational sections (connections, sessions, checkpoints, temp files, locks, vacuum) that are present
- [x] 3.7 `cache.go`: in-memory cache keyed by resolved report URL; `Get(ctx, period, force)` orchestrates resolve → cache lookup → fetch+parse on miss

## 4. Formatters (internal/tools/format.go)

- [x] 4.1 `FormatReports` — list of available days/weeks
- [x] 4.2 `FormatSummary` — compact headline overview + report metadata
- [x] 4.3 `FormatQueries` — shared renderer for slowest / frequent / time-consuming / normalized views (duration, count, avg, truncated query text; mark truncation)
- [x] 4.4 `FormatEvents` — grouped errors/events + log-level totals
- [x] 4.5 `FormatConnections`, `FormatSessions`, `FormatCheckpoints`, `FormatTempFiles`, `FormatLocks`, `FormatVacuum` — each emitting an explicit "not present in this report" when absent

## 5. MCP tools (internal/tools)

- [x] 5.1 Shared param helper: resolve `Period` from optional `date`/`week` args (default latest), plus `limit`/`max_query_chars`/`force`
- [x] 5.2 `list_reports.go`: enumerate published reports
- [x] 5.3 `summary.go`, `slowest_queries.go`, `frequent_queries.go`, `time_consuming_queries.go`, `normalized_queries.go`: query-insights tools
- [x] 5.4 `events.go`, `connections.go`, `sessions.go`, `checkpoints.go`, `temp_files.go`, `locks.go`, `vacuum.go`: event-insights tools
- [x] 5.5 All tools annotated read-only / non-destructive / idempotent / open-world; failures via `mcp.NewToolResultError`, not Go errors
- [x] 5.6 `registry.go`: `RegisterAll(s, client)` wiring every tool

## 6. CLI dispatcher (internal/cli/cli.go)

- [x] 6.1 `Run(args, client)` switch mapping each kebab-case subcommand to a handler; top-level `help`/`--help`/`-h` usage listing commands + env vars
- [x] 6.2 Per-subcommand `flag.FlagSet` with `--help`, flags-before-positionals enforcement, and the `parseWithFlags`/`parseFlagsOnly`/`checkNoExtraArgs` helpers (ported from `redmine-mcp`); `--date`/`--week`/`--limit`/`--force` flags
- [x] 6.3 Implement every subcommand reusing `tools.Format*` and the `pgbadger.Client`; stdout for results, stderr for diagnostics
- [x] 6.4 Exit codes: `0` success, `1` operation error, `2` usage error

## 7. Entry point (cmd/pgbadger-mcp/main.go)

- [x] 7.1 `main` → `os.Exit(run(os.Args[1:]))`; construct `pgbadger.NewClient()`
- [x] 7.2 Dispatch: no args / `mcp` / `serve` → MCP stdio server; any other first arg → `cli.Run`
- [x] 7.3 `runMCP`: build `server.NewMCPServer` with name/version and `WithInstructions(...)`, `tools.RegisterAll`, `server.ServeStdio`
- [x] 7.4 Embed `version` via `-ldflags -X main.version`

## 8. Build tooling & docs

- [x] 8.1 `Makefile` with `build` (local) and `install` (`go build -o /usr/local/bin/pgbadger-mcp`), `VERSION` var, ldflags — mirror `redmine-mcp`
- [x] 8.2 `README.md`: features table, two-ways-to-run, prerequisites (report host URL), env vars, Claude Code/Desktop config, usage examples, architecture, license
- [x] 8.3 `CLAUDE.md`: build/install, env vars, architecture, routing, CLI subcommands, MCP tools table, conventions, gotchas (tested pgBadger version v13.2, stdio smoke test)

## 9. Testing & validation

- [x] 9.1 Parser unit tests against the captured fixture: metadata, summary, each query/event/operational section, and "section absent" fallbacks
- [x] 9.2 Client/reports tests: period→URL mapping, autoindex enumeration parsing, latest-day resolution (use a small local httptest server or saved listing fixtures)
- [x] 9.3 CLI tests: exit codes (0/1/2), flags-after-positional rejection, unknown subcommand, missing `PGBADGER_URL` error path
- [x] 9.4 MCP stdio smoke test: `(printf '{"jsonrpc":"2.0","id":1,"method":"initialize",...}\n'; sleep 1) | ./pgbadger-mcp` returns a valid response and lists all tools
- [x] 9.5 Live check against `http://10.176.24.93/pgbadger/datahub_test/`: `list-reports`, `summary`, `slowest-queries`; `go vet ./...`, `gofmt`, `go build` clean; `make install` and verify `claude mcp add pgbadger` connects
