package registry

import "github.com/modelcontextprotocol/go-sdk/mcp"

func RegisterRegistries(server *mcp.Server) {
	registerPersonalInfoRegistry(server)
}

