package tools

import (
	"context"

	"github.com/h0rn3t/pgbadger-mcp/internal/pgbadger"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerListReports(s *server.MCPServer, client *pgbadger.Client) {
	tool := newTool("list_reports",
		"List the pgBadger reports published at the host: the available daily reports (YYYY-MM-DD) and weekly reports, most recent first. Use a returned date with the other tools' 'date' parameter.")

	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		rl, err := client.ListReports(ctx)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(FormatReports(rl)), nil
	})
}
