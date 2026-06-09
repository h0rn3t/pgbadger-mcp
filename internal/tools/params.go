package tools

import (
	"context"

	"github.com/h0rn3t/pgbadger-mcp/internal/pgbadger"
	"github.com/mark3labs/mcp-go/mcp"
)

// periodOpts are the shared date/week/force parameters every report view accepts.
func periodOpts() []mcp.ToolOption {
	return []mcp.ToolOption{
		mcp.WithString("date", mcp.Description("Report day as YYYY-MM-DD. Defaults to the latest available day.")),
		mcp.WithString("week", mcp.Description("Report week number (e.g. 24) to read a weekly report instead of a day.")),
		mcp.WithBoolean("force", mcp.Description("Bypass the in-process cache and re-fetch the report.")),
	}
}

// limitOpts are the additional parameters for query/event list views.
func limitOpts() []mcp.ToolOption {
	return []mcp.ToolOption{
		mcp.WithNumber("limit", mcp.Description("Maximum number of rows to return (default 20).")),
		mcp.WithNumber("max_query_chars", mcp.Description("Maximum characters of query/error text per row (default 600).")),
	}
}

// readOnly marks a tool as having no side effects.
func readOnly() []mcp.ToolOption {
	return []mcp.ToolOption{
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(true),
	}
}

// newTool builds a read-only tool from a description and extra option groups.
func newTool(name, description string, groups ...[]mcp.ToolOption) mcp.Tool {
	opts := []mcp.ToolOption{mcp.WithDescription(description)}
	opts = append(opts, readOnly()...)
	for _, g := range groups {
		opts = append(opts, g...)
	}
	return mcp.NewTool(name, opts...)
}

// resolveReport fetches the report selected by the request's date/week/force args.
// On failure it returns an MCP error result the handler should return as-is.
func resolveReport(ctx context.Context, client *pgbadger.Client, req mcp.CallToolRequest) (*pgbadger.Report, *mcp.CallToolResult) {
	r, err := client.Report(ctx, req.GetString("date", ""), req.GetString("week", ""), req.GetBool("force", false))
	if err != nil {
		return nil, mcp.NewToolResultError(err.Error())
	}
	return r, nil
}

func limit(req mcp.CallToolRequest) int { return req.GetInt("limit", DefaultLimit) }
func maxQuery(req mcp.CallToolRequest) int {
	return req.GetInt("max_query_chars", DefaultMaxQueryChars)
}
