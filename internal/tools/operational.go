package tools

import (
	"context"

	"github.com/h0rn3t/pgbadger-mcp/internal/pgbadger"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerStatsTool wires a tool that renders one logical figure group.
func registerStatsTool(s *server.MCPServer, client *pgbadger.Client, name, desc, title, group string) {
	tool := newTool(name, desc, periodOpts())
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		r, errRes := resolveReport(ctx, client, req)
		if errRes != nil {
			return errRes, nil
		}
		return mcp.NewToolResultText(FormatStats(title, r, group)), nil
	})
}

func registerEvents(s *server.MCPServer, client *pgbadger.Client) {
	tool := newTool("get_events",
		"Error/warning events and log-level totals from the report: the most frequent errors/events with sample messages.",
		periodOpts(), limitOpts())
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		r, errRes := resolveReport(ctx, client, req)
		if errRes != nil {
			return errRes, nil
		}
		return mcp.NewToolResultText(FormatEvents(r, limit(req), maxQuery(req))), nil
	})
}

func registerTempFiles(s *server.MCPServer, client *pgbadger.Client) {
	tool := newTool("get_temp_files",
		"Temporary-file activity: number and size of temp files plus the queries generating the largest ones.",
		periodOpts(), limitOpts())
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		r, errRes := resolveReport(ctx, client, req)
		if errRes != nil {
			return errRes, nil
		}
		return mcp.NewToolResultText(FormatTempFiles(r, limit(req), maxQuery(req))), nil
	})
}

func registerLocks(s *server.MCPServer, client *pgbadger.Client) {
	tool := newTool("get_locks",
		"Lock activity: lock waits by type and the queries that waited the most.",
		periodOpts(), limitOpts())
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		r, errRes := resolveReport(ctx, client, req)
		if errRes != nil {
			return errRes, nil
		}
		return mcp.NewToolResultText(FormatLocks(r, limit(req), maxQuery(req))), nil
	})
}

func registerOperationalTools(s *server.MCPServer, client *pgbadger.Client) {
	registerStatsTool(s, client, "get_connections",
		"Connection activity: total connections, peak, and per database/user/host breakdowns.",
		"Connections", "connections")
	registerStatsTool(s, client, "get_sessions",
		"Session activity: total sessions, peak, durations, and per database/user/host/application breakdowns.",
		"Sessions", "sessions")
	registerStatsTool(s, client, "get_checkpoints",
		"Checkpoint activity: counts, buffers, write/sync times, distance, and WAL file usage.",
		"Checkpoints", "checkpoints")
	registerStatsTool(s, client, "get_vacuum",
		"Autovacuum/autoanalyze activity: counts and the most-affected tables.",
		"Autovacuum", "vacuums")
	registerEvents(s, client)
	registerTempFiles(s, client)
	registerLocks(s, client)
}
