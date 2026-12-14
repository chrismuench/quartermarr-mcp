package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/chrismuench/quartermaster-mcp/src/internal/arr"
)

type ListIn struct {
	Filter string `json:"filter,omitempty" jsonschema:"only titles containing this text"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max results, default 50"`
}
type ListOut struct {
	Items []arr.Item `json:"items"`
}
type QueueIn struct{}
type QueueOut struct {
	Downloads []arr.QueueItem `json:"downloads"`
}
type SearchIDIn struct {
	ID int `json:"id" jsonschema:"library id from the list tool"`
}
type MsgOut struct {
	Message string `json:"message"`
}

// RegisterArr registers list/queue/search tools named after the service ("sonarr" or "radarr").
func RegisterArr(s *mcp.Server, c *arr.Client) {
	name, noun := string(c.Kind), "movies"
	if c.Kind == arr.Sonarr {
		noun = "series"
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        name + "_list",
		Description: "List " + noun + " in the " + name + " library, with monitored and file status.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListIn) (*mcp.CallToolResult, ListOut, error) {
		items, err := c.List(ctx, in.Filter, in.Limit)
		return nil, ListOut{Items: items}, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        name + "_queue",
		Description: "Show what " + name + " is downloading right now, with progress and any errors.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ QueueIn) (*mcp.CallToolResult, QueueOut, error) {
		q, err := c.Queue(ctx)
		return nil, QueueOut{Downloads: q}, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        name + "_search",
		Description: "Tell " + name + " to search for releases of an item already in its library (use after " + name + "_list).",
		Annotations: additive,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in SearchIDIn) (*mcp.CallToolResult, MsgOut, error) {
		if err := c.Search(ctx, in.ID); err != nil {
			return nil, MsgOut{}, err
		}
		return nil, MsgOut{Message: "Search started."}, nil
	})
}
