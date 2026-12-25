package tools

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/chrismuench/quartermarr-mcp/src/internal/arr"
	"github.com/chrismuench/quartermarr-mcp/src/internal/overseerr"
	"github.com/chrismuench/quartermarr-mcp/src/internal/plans"
	"github.com/chrismuench/quartermarr-mcp/src/internal/plex"
)

// Every tool has a title and says whether it changes anything; only collection removal and
// approving/declining requests are marked destructive.
func TestToolAnnotations(t *testing.T) {
	st, _ := plans.Open(t.TempDir())
	col := &Collector{P: plex.New("http://plex.invalid", "tok"), St: st}
	s := mcp.NewServer(&mcp.Implementation{Name: "t"}, nil)
	RegisterOverseerr(s, overseerr.New("http://seerr.invalid", "key"), col)
	RegisterPlex(s, col.P)
	RegisterCollector(s, col)
	RegisterArr(s, arr.New(arr.Sonarr, "http://sonarr.invalid", "key"))
	RegisterArr(s, arr.New(arr.Radarr, "http://radarr.invalid", "key"))

	ct, stt := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := s.Connect(ctx, stt, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	res, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) != 21 {
		t.Errorf("got %d tools, want 21", len(res.Tools))
	}
	for _, tool := range res.Tools {
		a := tool.Annotations
		switch {
		case tool.Title == "":
			t.Errorf("%s: no title", tool.Name)
		case a == nil:
			t.Errorf("%s: no annotations", tool.Name)
		case tool.Name == "plex_remove_from_collection" || tool.Name == "overseerr_review_request":
			if a.DestructiveHint == nil || !*a.DestructiveHint || !a.IdempotentHint {
				t.Errorf("%s: want destructive and idempotent", tool.Name)
			}
		case !a.ReadOnlyHint && (a.DestructiveHint == nil || *a.DestructiveHint):
			t.Errorf("%s: writes but is not marked non-destructive", tool.Name)
		}
	}
}
