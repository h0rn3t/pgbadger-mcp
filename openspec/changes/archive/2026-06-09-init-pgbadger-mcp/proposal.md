## Why

PostgreSQL teams publish [pgBadger](https://pgbadger.darold.net/) reports to a web server (incremental HTML: a global index plus per-day and per-week reports). Those reports are rich but meant for human eyes — an AI assistant cannot read them, filter them, or reason over them. There is no way to ask "what are the 10 slowest queries on 2026-06-09?" from inside Claude. A thin Go binary that fetches the published reports over HTTP, parses them into structured data, and exposes them as MCP tools (and a composable CLI) lets an assistant drive log analysis directly — exactly the way the sibling `redmine-mcp` (one directory up) turns a remote Redmine server into MCP tools.

## What Changes

- Introduce a new single Go binary, `pgbadger-mcp`, that is an **HTTP client to a published pgBadger report host** (e.g. `http://10.176.24.93/pgbadger/datahub_test/`). It does **not** run pgBadger or read PostgreSQL logs.
- The binary runs in two modes, auto-detected from `args[0]` (same pattern as `redmine-mcp`):
  - **MCP stdio server** (default / `mcp` / `serve`) for Claude Desktop, Claude Code, and any MCP client.
  - **Plain CLI** with kebab-case subcommands, composable from a shell or invoked by agents via `Bash`.
- Reports are addressed by **period**: a day (`2026-06-09`), a week (`week-24`), or the global index. A `list_reports` tool enumerates what is published; every query tool takes an optional date/week and **defaults to the latest available day**.
- The client fetches the report HTML, parses pgBadger's server-rendered sections (Global Stats, query tables, events, connections, sessions, checkpoints, temp files, locks, autovacuum), and returns compact, agent-readable text. Fetched/parsed reports are cached in-process.
- Configuration via environment variables: `PGBADGER_URL` (required, base URL of the report directory), `PGBADGER_TIMEOUT`, optional `PGBADGER_BASIC_AUTH`. No database connection and no `pgbadger` executable required.
- Ship `Makefile` (`build` / `install` to `/usr/local/bin`), `README.md`, and `CLAUDE.md`, matching the `redmine-mcp` project layout.

## Capabilities

### New Capabilities
- `report-access`: Connect to a published pgBadger report host over HTTP; enumerate available reports (days, weeks, global index); select a report by date/week defaulting to the latest; fetch, parse, and cache it.
- `query-insights`: From a selected report, expose the global summary and the query-centric views — slowest individual, most frequent, time-consuming, and normalized slowest queries — with limits.
- `event-insights`: From a selected report, expose operational and error data — error/warning events and log levels, connections, sessions, checkpoints, temp files, lock waits, and autovacuum activity.
- `dual-interface`: Expose every operation through both an MCP stdio server and a Pi-style CLI from one binary, with mode auto-detection, per-command help, and shell-friendly exit codes.

### Modified Capabilities
<!-- None — this is a greenfield project; no existing specs to modify. -->

## Impact

- **New project scaffolding** in `/Users/eugeneshershen/pgbadger-mcp` (currently an empty git repo): `go.mod`, `cmd/pgbadger-mcp/`, `internal/{pgbadger,tools,cli}/`, `Makefile`, `README.md`, `CLAUDE.md`.
- **New dependency**: `github.com/mark3labs/mcp-go` (Go MCP SDK); HTML parsing via `golang.org/x/net/html`; otherwise Go standard library only.
- **External runtime dependency**: network reachability to the pgBadger report host (`PGBADGER_URL`). No PostgreSQL connection, no `pgbadger` binary, no log files.
- **Test data source**: the published report host `http://10.176.24.93/pgbadger/datahub_test/` (pgBadger v13.2), used for parser fixtures and integration checks.
- New MCP server registration in Claude Code / Claude Desktop config (`claude mcp add pgbadger -e PGBADGER_URL=... -- /usr/local/bin/pgbadger-mcp`).
