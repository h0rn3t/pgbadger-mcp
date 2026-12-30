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
	registerQuerySearch(s, client)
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

func registerQuerySearch(s *server.MCPServer, client *pgbadger.Client) {
	tool := newTool("search_queries",
		"Find masked SQL across query, bind and prepare rankings. Time bounds select saved examples only. Execution counts and total duration cover the whole report.",
		periodOpts(), limitOpts(), []mcp.ToolOption{
			mcp.WithArray("terms", mcp.Required(), mcp.MinItems(1), mcp.MaxItems(8),
				mcp.WithStringItems(mcp.MinLength(1), mcp.MaxLength(100)),
				mcp.Description("All SQL fragments must match, ignoring case and repeated whitespace.")),
			mcp.WithString("phase", mcp.Enum("query", "bind", "prepare"), mcp.Description("Restrict the statement phase.")),
			mcp.WithString("from_utc", mcp.Description("Inclusive sample start, e.g. 2026-06-09T14:05:00Z.")),
			mcp.WithString("to_utc", mcp.Description("Inclusive sample end in UTC.")),
			mcp.WithString("timezone", mcp.Description("Report time zone, e.g. Europe/Paris. Defaults to PGBADGER_TIMEZONE or UTC.")),
		})
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		terms, err := req.RequireStringSlice("terms")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		q, err := pgbadger.NewQuerySearch(terms, req.GetString("phase", ""),
			req.GetString("from_utc", ""), req.GetString("to_utc", ""), req.GetString("timezone", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		r, errRes := resolveReport(ctx, client, req)
		if errRes != nil {
			return errRes, nil
		}
		return mcp.NewToolResultText(FormatQuerySearch(r, q, limit(req), maxQuery(req))), nil
	})
}
