package tools

import (
	"context"

	"github.com/h0rn3t/pgbadger-mcp/internal/pgbadger"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerSummary(s *server.MCPServer, client *pgbadger.Client) {
	tool := newTool("get_summary",
		"Global summary of a pgBadger report: log time span, query counts, total duration, query peak, and event/session/connection/vacuum totals. Defaults to the latest day.",
		periodOpts())
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		r, errRes := resolveReport(ctx, client, req)
		if errRes != nil {
			return errRes, nil
		}
		return mcp.NewToolResultText(FormatSummary(r)), nil
	})
}

// registerQueryTool wires a tool backed by one of the report's query tables.
func registerQueryTool(s *server.MCPServer, client *pgbadger.Client, name, desc, title, table string) {
	tool := newTool(name, desc, periodOpts(), limitOpts())
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		r, errRes := resolveReport(ctx, client, req)
		if errRes != nil {
			return errRes, nil
		}
		return mcp.NewToolResultText(FormatQueries(title, r, table, limit(req), maxQuery(req))), nil
	})
}

func registerQueryTools(s *server.MCPServer, client *pgbadger.Client) {
	registerQueryTool(s, client, "slowest_queries",
		"The slowest individual queries by execution time, with timestamps and query text.",
		"Slowest individual queries", "slowest")
	registerQueryTool(s, client, "most_frequent_queries",
		"The most frequently executed (normalized) queries, with counts and durations.",
		"Most frequent queries", "frequent")
	registerQueryTool(s, client, "time_consuming_queries",
		"The (normalized) queries that consumed the most cumulative execution time.",
		"Time consuming queries", "time-consuming")
	registerQueryTool(s, client, "normalized_slowest_queries",
		"The normalized queries ranked by average duration (min/max/avg, count, total).",
		"Normalized slowest queries", "normalized")
}
