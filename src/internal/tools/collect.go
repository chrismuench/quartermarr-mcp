package tools

import (
	"context"
	"fmt"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/chrismuench/quartermarr-mcp/src/internal/plans"
	"github.com/chrismuench/quartermarr-mcp/src/internal/plex"
)

// Collector fills Plex collections from saved plans as titles show up in the library.
type Collector struct {
	P  *plex.Client
	St *plans.Store
	mu sync.Mutex // one sync at a time (avoids creating a collection twice)
}

type CollStatus struct {
	Library    string   `json:"library"`
	Collection string   `json:"collection"`
	AddedNow   []string `json:"added_now,omitempty"`
	AlreadyIn  int      `json:"already_in_collection"`
	Waiting    []string `json:"waiting_for_download,omitempty"`
	Error      string   `json:"error,omitempty"`
}

// Plan saves items for a collection and immediately adds those Plex already has.
func (c *Collector) Plan(ctx context.Context, library, collection string, items []plans.Item) (CollStatus, error) {
	if err := c.St.Add(library, collection, items); err != nil {
		return CollStatus{}, err
	}
	st := c.Sync(ctx, library, collection)
	if len(st) == 0 {
		return CollStatus{}, fmt.Errorf("plan not found")
	}
	return st[0], nil
}

// Sync adds every planned title that is now in Plex. Empty library/collection means all plans.
func (c *Collector) Sync(ctx context.Context, library, collection string) []CollStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []CollStatus
	for _, pl := range c.St.Snapshot() {
		if collection != "" && (pl.Library != library || pl.Collection != collection) {
			continue
		}
		out = append(out, c.syncOne(ctx, pl))
	}
	return out
}

func (c *Collector) syncOne(ctx context.Context, pl plans.Plan) CollStatus {
	st := CollStatus{Library: pl.Library, Collection: pl.Collection}
	var pending []plans.Item
	for _, it := range pl.Items {
		if it.Added {
			st.AlreadyIn++
		} else {
			pending = append(pending, it)
		}
	}
	if len(pending) == 0 {
		return st
	}
	fail := func(err error) CollStatus { st.Error = err.Error(); return st }
	lib, err := c.P.FindLibrary(ctx, pl.Library)
	if err != nil {
		return fail(err)
	}
	have, err := c.P.AllWithGuids(ctx, lib)
	if err != nil {
		return fail(err)
	}
	byTMDB := map[int]string{}
	for _, h := range have {
		if id := h.TMDBID(); id > 0 {
			byTMDB[id] = h.RatingKey
		}
	}
	var keys []string
	var ids []int
	var names []string
	for _, it := range pending {
		if k, ok := byTMDB[it.TMDBID]; ok {
			keys, ids, names = append(keys, k), append(ids, it.TMDBID), append(names, it.Title)
		} else {
			st.Waiting = append(st.Waiting, it.Title)
		}
	}
	if len(keys) == 0 {
		return st
	}
	col, err := findCollection(ctx, c.P, lib, pl.Collection)
	if err != nil {
		return fail(err)
	}
	if col == nil {
		err = c.P.CreateCollection(ctx, lib, pl.Collection, keys)
	} else {
		err = c.P.AddToCollection(ctx, col.RatingKey, keys)
	}
	if err != nil {
		return fail(err)
	}
	if err := c.St.MarkAdded(pl.Library, pl.Collection, ids); err != nil {
		return fail(err)
	}
	st.AddedNow = names
	return st
}

type PlanIn struct {
	Library    string       `json:"library" jsonschema:"Plex library name, e.g. Movies"`
	Collection string       `json:"collection" jsonschema:"collection name"`
	Items      []plans.Item `json:"items" jsonschema:"titles with tmdb_id; those already in Plex are added now, the rest as they arrive"`
}
type SyncOut struct {
	Collections []CollStatus `json:"collections"`
}
type PlansOut struct {
	Plans []plans.Plan `json:"plans"`
}

func RegisterCollector(s *mcp.Server, c *Collector) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "plex_plan_collection", Title: "Queue a Plex collection",
		Description: "Queue titles (by TMDB id) for a Plex collection. Ones already in Plex are added now; the rest are added automatically after they download " +
			"(Plex can only collect titles it has). Usually overseerr_request_many does this for you.",
		Annotations: additive,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in PlanIn) (*mcp.CallToolResult, CollStatus, error) {
		st, err := c.Plan(ctx, in.Library, in.Collection, in.Items)
		return nil, st, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "plex_sync_collections", Title: "Sync queued collections",
		Description: "Check Plex now and add any queued titles that have finished downloading to their collections. Also runs automatically in the background on a server.",
		Annotations: addOnce,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ NoIn) (*mcp.CallToolResult, SyncOut, error) {
		return nil, SyncOut{Collections: c.Sync(ctx, "", "")}, nil
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "plex_collection_plans", Title: "Show queued collections",
		Description: "Show queued collections and which titles are still waiting to download. Does not contact Plex.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ NoIn) (*mcp.CallToolResult, PlansOut, error) {
		return nil, PlansOut{Plans: c.St.Snapshot()}, nil
	})
}
