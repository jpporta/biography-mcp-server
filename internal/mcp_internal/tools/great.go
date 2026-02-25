package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type input struct {
	Name string `json:"name" jsonschema:"the name of the person to great"`
}

type output struct {
	Message string `json:"message" jsonschema:"the message to the user greating them"`
}

func sayhi(ctx context.Context, req *mcp.CallToolRequest, in input) (*mcp.CallToolResult, output, error) {
	return nil, output{ Message: "Hi " + in.Name + "! Nice to meet you!" }, nil
}

func registerGreatTool(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: "great_user",
		Description: "Creates a greating message to the user",
	}, sayhi)
}

