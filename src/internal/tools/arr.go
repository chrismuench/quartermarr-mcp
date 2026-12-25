package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/chrismuench/quartermarr-mcp/src/internal/arr"
)

type ListIn struct {
	Filter string `json:"filter,omitempty" jsonschema:"only titles containing this text"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max results, default 50"`
}
type ListOut struct {
	Items     []arr.Item `json:"items"`
	Total     int        `json:"total" jsonschema:"how many titles matched the filter"`
	Truncated bool       `json:"truncated,omitempty" jsonschema:"true when more titles matched than were returned"`
	Hint      string     `json:"hint,omitempty"`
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
	label := strings.ToUpper(name[:1]) + name[1:]
	if c.Kind == arr.Sonarr {
		noun = "series"
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        name + "_list",
		Title:       "List " + label + " " + noun,
		Description: "List " + noun + " in the " + name + " library, with monitored and file status.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListIn) (*mcp.CallToolResult, ListOut, error) {
		items, total, err := c.List(ctx, in.Filter, in.Limit)
		out := ListOut{Items: items, Total: total}
		if total > len(items) {
			out.Truncated = true
			out.Hint = fmt.Sprintf("showing %d of %d; use filter to narrow, or raise limit", len(items), total)
		}
		return nil, out, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        name + "_queue",
		Title:       label + " downloads",
		Description: "Show what " + name + " is downloading right now, with progress and any errors.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ QueueIn) (*mcp.CallToolResult, QueueOut, error) {
		q, err := c.Queue(ctx)
		return nil, QueueOut{Downloads: q}, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        name + "_search",
		Title:       label + " release search",
		Description: "Tell " + name + " to search for releases of an item already in its library (use after " + name + "_list).",
		Annotations: additive,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in SearchIDIn) (*mcp.CallToolResult, MsgOut, error) {
		if err := c.Search(ctx, in.ID); err != nil {
			return nil, MsgOut{}, err
		}
		return nil, MsgOut{Message: "Search started."}, nil
	})
}
