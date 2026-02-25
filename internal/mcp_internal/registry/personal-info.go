package registry

import (
	"context"
	"encoding/json"

	"github.com/jpporta/joaoporta/internal/user"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerPersonalInfoRegistry(server *mcp.Server) {
	u := user.GetUser()

	server.AddResource(&mcp.Resource{
		Name:        "personal_info",
		Description: "Personal information about the user",
		MIMEType:    "application/json",
		URI:         "personal_info",
	}, func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		uData, err := json.Marshal(u)
		if err != nil {
			return nil, err
		}

		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{URI: req.Params.URI, MIMEType: "application/json", Text: string(uData)},
			},
		}, nil
	})
}
