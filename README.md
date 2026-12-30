# pgbadger-mcp

A single Go binary that turns a **published [pgBadger](https://pgbadger.darold.net/) report host** into structured tools, through two interfaces:

- an **[MCP](https://modelcontextprotocol.io/) server** over stdio (JSON-RPC) — for Claude Desktop, Claude Code, and any MCP-aware client;
- a **plain CLI** with subcommands — composable from a shell or invoked by agents via `Bash`.

pgBadger renders PostgreSQL log analysis as an incremental directory of HTML reports (a global index plus per-day and per-week reports). `pgbadger-mcp` fetches those reports over HTTP, parses pgBadger's server-rendered sections, and returns compact, agent-readable text — so you can ask *"what were the 10 slowest queries on 2026-06-09?"* directly from Claude. It does **not** run pgBadger or read PostgreSQL logs; it reads the reports a pgBadger run already published.

## Features

Reports are addressed by **period**: a day (`--date 2026-06-09`), a week (`--week 24`), or — with neither — the **latest available day**.

| Tool | CLI | Description |
|------|-----|-------------|
| `list_reports` | `list-reports` | Available daily/weekly reports, most recent first |
| `get_summary` | `summary` | Global stats overview + report metadata |
| `slowest_queries` | `slowest-queries` | Slowest individual queries |
| `most_frequent_queries` | `frequent-queries` | Most frequent (normalized) queries |
| `time_consuming_queries` | `time-consuming-queries` | Most time-consuming queries |
| `normalized_slowest_queries` | `normalized-queries` | Normalized queries by average duration |
| `search_queries` | `search-queries` | Find SQL fragments across query, bind and prepare rankings |
| `get_events` | `events` | Errors/events + log-level totals |
| `get_connections` | `connections` | Connection activity |
| `get_sessions` | `sessions` | Session activity |
| `get_checkpoints` | `checkpoints` | Checkpoint activity |
| `get_temp_files` | `temp-files` | Temporary-file activity + largest-file queries |
| `get_locks` | `locks` | Lock activity |
| `get_vacuum` | `vacuum` | Autovacuum/autoanalyze activity |

## Two ways to run it

The same binary detects how it was invoked:

```bash
pgbadger-mcp                          # MCP stdio server (default — Claude Desktop config)
pgbadger-mcp mcp                      # MCP stdio server (explicit)
pgbadger-mcp help                     # CLI help
pgbadger-mcp <command> [flags]        # CLI mode (see below)
```

### CLI mode

Every MCP tool has a kebab-case CLI equivalent. Each subcommand has its own `--help`:

```bash
pgbadger-mcp list-reports
pgbadger-mcp summary                              # latest day
pgbadger-mcp summary --date 2026-06-08
pgbadger-mcp slowest-queries --limit 10
pgbadger-mcp time-consuming-queries --week 24
pgbadger-mcp events --limit 20 --max-query-chars 200
pgbadger-mcp connections --date 2026-06-07
pgbadger-mcp temp-files
```

Conventions:

- Flags must precede positional arguments (stdlib `flag` limitation).
- Results go to stdout; errors go to stderr.
- Exit codes: `0` success, `1` operation error, `2` usage error.

### Search ranked queries

This search finds statements that mention both `orders` and `status` and
have a saved example in a ten-minute window.

```bash
pgbadger-mcp search-queries --date 2026-06-09 --term orders --term status \
  --timezone Europe/Paris --from-utc 2026-06-09T14:05:00Z --to-utc 2026-06-09T14:15:00Z
```

Pass one to eight `--term` flags (`terms` in MCP). All fragments must occur
in the masked SQL, ignoring case and repeated whitespace. Use `--phase`
to select `query`, `bind` or `prepare`. Matches across rankings share one
set of report totals. The display limits apply after matching.

The optional `from_utc` and `to_utc` bounds are inclusive. They filter the
examples pgBadger saved, so an empty result cannot rule out other executions.
Counts and total duration cover the full report. Search shows up to five
sample timestamps and durations per match and never prints example SQL.
It masks ordinary single-quoted strings and numbers and skips statements
with comments, double or dollar quotes, or backslashes. Identifiers remain
visible. Other query views keep their existing output.

## Prerequisites

- Go 1.25+
- Network access to a host serving pgBadger reports (incremental HTML output).
- Tested against pgBadger **v13.2** reports.

## Installation

### From source

```bash
git clone https://github.com/h0rn3t/pgbadger-mcp.git
cd pgbadger-mcp
make install   # builds and installs to /usr/local/bin/pgbadger-mcp
```

### Go install

```bash
go install github.com/h0rn3t/pgbadger-mcp/cmd/pgbadger-mcp@latest
```

## Configuration

| Variable | Description |
|----------|-------------|
| `PGBADGER_URL` | Base URL of the published pgBadger report directory (required), e.g. `http://reports.example.com/pgbadger/prod/` |
| `PGBADGER_TIMEOUT` | HTTP timeout, e.g. `45s` (default `30s`) |
| `PGBADGER_BASIC_AUTH` | Optional `user:pass` for HTTP Basic auth |
| `PGBADGER_TIMEZONE` | Time zone of the report's local sample timestamps (default `UTC`). Override with `--timezone` or MCP `timezone`. |

### Claude Code

```bash
claude mcp add pgbadger -s user \
  -e PGBADGER_URL=http://reports.example.com/pgbadger/prod/ \
  -- /usr/local/bin/pgbadger-mcp
```

Verify with:

```bash
claude mcp get pgbadger
```

### Claude Desktop

Add to your `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "pgbadger": {
      "command": "/usr/local/bin/pgbadger-mcp",
      "env": {
        "PGBADGER_URL": "http://reports.example.com/pgbadger/prod/"
      }
    }
  }
}
```

Config file location:
- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

## Usage examples

Once connected, you can ask your AI assistant things like:

- *"List the available pgBadger reports."*
- *"Give me the summary for the latest report."*
- *"What were the 10 slowest queries on 2026-06-09?"*
- *"Show the most frequent errors yesterday."*
- *"Which queries generated the largest temporary files this week?"*
- *"How many connections peaked on 2026-06-07 and when?"*

## Architecture

```
cmd/pgbadger-mcp/      → Entry point, routes args[0] → MCP server or CLI dispatcher
internal/
  ├── pgbadger/        → HTTP client, report discovery, HTML parser, report cache
  ├── tools/           → MCP tool handlers + exported formatters (FormatSummary, …)
  └── cli/             → Subcommand dispatcher (stdlib `flag`), reuses tools.Format* and the client
```

Built with:
- [mcp-go](https://github.com/mark3labs/mcp-go) — Go MCP SDK
- [`golang.org/x/net/html`](https://pkg.go.dev/golang.org/x/net/html) — HTML tokenizer for report parsing
- Go standard library (`net/http`, `regexp`, `flag`)

No database driver and no `pgbadger` executable needed — everything is read over HTTP from the published reports.

## License

MIT
