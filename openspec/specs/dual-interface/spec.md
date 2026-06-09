# dual-interface Specification

## Purpose

Deliver a single binary that auto-detects whether to run as an MCP stdio server or a CLI tool, exposing one MCP tool per supported operation and a matching kebab-case CLI subcommand with per-command help and shell-friendly exit codes.

## Requirements

### Requirement: Single binary with mode auto-detection

The system SHALL be a single executable that selects its mode from the first command-line argument: no arguments, `mcp`, or `serve` start the MCP stdio server; any other first argument is dispatched as a CLI subcommand.

#### Scenario: Default to MCP server

- **WHEN** the binary is invoked with no arguments (as in a Claude Desktop config)
- **THEN** it starts the MCP server speaking JSON-RPC over stdio

#### Scenario: Explicit server mode

- **WHEN** the binary is invoked with `mcp` or `serve`
- **THEN** it starts the MCP stdio server

#### Scenario: CLI subcommand dispatch

- **WHEN** the binary is invoked with a recognized subcommand as the first argument (e.g. `list-reports`)
- **THEN** it runs that subcommand in CLI mode and exits

### Requirement: MCP tool surface

The system SHALL register, on the MCP server, one tool per supported operation (report listing plus the query and event views), each with a description and input schema, and each annotated as read-only (the server only fetches published reports — it never writes to the host or any database).

#### Scenario: Tools advertised on initialize

- **WHEN** an MCP client lists tools
- **THEN** the server returns the `list_reports` tool and every query/event tool with descriptions and parameter schemas

#### Scenario: Tool errors returned as results

- **WHEN** a tool invocation fails (e.g. `PGBADGER_URL` unset, host unreachable, period not published)
- **THEN** the server returns an MCP error result describing the failure rather than terminating the connection

### Requirement: CLI subcommands with per-command help

The system SHALL provide a kebab-case CLI subcommand for every MCP tool, a top-level help listing, and per-subcommand `--help`, following the convention that flags precede positional arguments.

#### Scenario: Top-level help

- **WHEN** the binary is invoked with `help`, `--help`, or `-h`
- **THEN** it prints usage listing all subcommands and the required environment variables (`PGBADGER_URL`)

#### Scenario: Per-command help

- **WHEN** a subcommand is invoked with `--help`
- **THEN** it prints that subcommand's flags and usage

#### Scenario: Unknown subcommand

- **WHEN** the first argument is not a recognized subcommand
- **THEN** the binary prints an error and usage to stderr and exits with a usage error code

### Requirement: Shell-friendly output and exit codes

The system SHALL write results to stdout and diagnostics to stderr, and SHALL use distinct exit codes: `0` on success, `1` on operation error, and `2` on usage error.

#### Scenario: Successful CLI run

- **WHEN** a CLI subcommand completes successfully
- **THEN** results are printed to stdout and the process exits with code `0`

#### Scenario: Operation failure

- **WHEN** a CLI subcommand fails at runtime (e.g. the report host is unreachable)
- **THEN** the error is printed to stderr and the process exits with code `1`

#### Scenario: Usage error

- **WHEN** a CLI subcommand is invoked with invalid flags or missing required arguments
- **THEN** the usage error is printed to stderr and the process exits with code `2`
