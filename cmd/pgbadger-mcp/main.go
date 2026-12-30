package main

import (
	"fmt"
	"os"

	"github.com/h0rn3t/pgbadger-mcp/internal/cli"
	"github.com/h0rn3t/pgbadger-mcp/internal/pgbadger"
	"github.com/h0rn3t/pgbadger-mcp/internal/tools"
	"github.com/mark3labs/mcp-go/server"
)

var version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

// run dispatches between MCP stdio mode (default, or explicit "mcp"/"serve")
// and CLI mode (any other subcommand). Returns the process exit code.
func run(args []string) int {
	client, err := pgbadger.NewClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "pgbadger client: %v\n", err)
		return 1
	}

	if len(args) == 0 || args[0] == "mcp" || args[0] == "serve" {
		return runMCP(client)
	}
	return cli.Run(args, client)
}

func runMCP(client *pgbadger.Client) int {
	s := server.NewMCPServer(
		"pgbadger-mcp",
		version,
		server.WithInstructions(`Read published pgBadger PostgreSQL log-analysis reports over HTTP.

Reports are addressed by period: a day (date=YYYY-MM-DD), a week (week=N), or the
latest available day when neither is given. Start with list_reports to discover
what is published, get_summary for an overview, then drill into slowest_queries,
time_consuming_queries, get_events, and the connection/session/checkpoint/temp/lock/vacuum views.
Use search_queries to find SQL fragments across rankings or filter by saved sample time.`),
	)

	tools.RegisterAll(s, client)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
