package mcp_internal

import (
	"github.com/jpporta/joaoporta/internal/mcp_internal/registry"
	"github.com/jpporta/joaoporta/internal/mcp_internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterServer(server *mcp.Server) {
	tools.RegisterTools(server)
	registry.RegisterRegistries(server)
}

