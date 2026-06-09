package tools

import (
	"github.com/h0rn3t/pgbadger-mcp/internal/pgbadger"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterAll registers every MCP tool on the server.
func RegisterAll(s *server.MCPServer, client *pgbadger.Client) {
	registerListReports(s, client)
	registerSummary(s, client)
	registerQueryTools(s, client)
	registerOperationalTools(s, client)
}
