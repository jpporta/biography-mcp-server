package main

import (
	"context"

	"github.com/jpporta/joaoporta"
	"github.com/jpporta/joaoporta/internal/mcp_internal"
	"github.com/jpporta/joaoporta/internal/user"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	user.Data = joaoporta.GetFS()

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "João Porta biography server",
		Title:   "João Porta biograph server",
		Version: "0.1.0",
	}, nil)

	mcp_internal.RegisterServer(server)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		panic(err)
	}
}
