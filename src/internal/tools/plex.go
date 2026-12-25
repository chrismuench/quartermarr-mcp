package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/chrismuench/quartermarr-mcp/src/internal/overseerr"
	"github.com/chrismuench/quartermarr-mcp/src/internal/plex"
)

type NoIn struct{}
type LibrariesOut struct {
	Libraries []plex.Library `json:"libraries"`
}
type PlexSearchIn struct {
	Library string `json:"library" jsonschema:"library name, e.g. Movies"`
	Query   string `json:"query" jsonschema:"title text to look for"`
}
type PlexItemsOut struct {
	Items []plex.Item `json:"items"`
}
type CollectionsIn struct {
	Library    string `json:"library" jsonschema:"library name, e.g. Movies"`
	Collection string `json:"collection,omitempty" jsonschema:"if set, list the titles inside this collection"`
}
type CollectionEditIn struct {
	Library    string   `json:"library" jsonschema:"library name, e.g. Movies"`
	Collection string   `json:"collection" jsonschema:"collection name; created on add if it does not exist"`
	Titles     []string `json:"titles" jsonschema:"titles already in the Plex library"`
	DryRun     bool     `json:"dry_run,omitempty" jsonschema:"preview only: show which titles would change, without changing the collection"`
}
type CollectionEditOut struct {
	Changed  []string `json:"changed"`
	NotFound []string `json:"not_found,omitempty" jsonschema:"titles not found, or ambiguous, in the library; nothing was done for these"`
	Message  string   `json:"message"`
}

// resolve maps titles to unique library items.
func resolve(ctx context.Context, p *plex.Client, lib *plex.Library, titles []string) (keys, names, missing []string, err error) {
	for _, t := range titles {
		items, err := p.Search(ctx, lib, t)
		if err != nil {
			return nil, nil, nil, err
		}
		var exact []plex.Item
		for _, it := range items {
			if overseerr.Normalize(it.Title) == overseerr.Normalize(t) {
				exact = append(exact, it)
			}
		}
		switch {
		case len(exact) == 1:
			keys, names = append(keys, exact[0].RatingKey), append(names, exact[0].Title)
		case len(exact) == 0 && len(items) == 1:
			keys, names = append(keys, items[0].RatingKey), append(names, items[0].Title)
		default:
			missing = append(missing, t)
		}
	}
	return
}

func findCollection(ctx context.Context, p *plex.Client, lib *plex.Library, name string) (*plex.Item, error) {
	cols, err := p.Collections(ctx, lib)
	if err != nil {
		return nil, err
	}
	for _, c := range cols {
		if strings.EqualFold(c.Title, name) {
			c := c
			return &c, nil
		}
	}
	return nil, nil
}

func RegisterPlex(s *mcp.Server, p *plex.Client) {
	mcp.AddTool(s, &mcp.Tool{Name: "plex_libraries", Title: "List Plex libraries", Description: "List Plex libraries.", Annotations: readOnly},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ NoIn) (*mcp.CallToolResult, LibrariesOut, error) {
			l, err := p.Libraries(ctx)
			return nil, LibrariesOut{Libraries: l}, err
		})
	mcp.AddTool(s, &mcp.Tool{Name: "plex_search", Title: "Search Plex", Description: "Search one Plex library by title.", Annotations: readOnly},
		func(ctx context.Context, _ *mcp.CallToolRequest, in PlexSearchIn) (*mcp.CallToolResult, PlexItemsOut, error) {
			lib, err := p.FindLibrary(ctx, in.Library)
			if err != nil {
				return nil, PlexItemsOut{}, err
			}
			items, err := p.Search(ctx, lib, in.Query)
			return nil, PlexItemsOut{Items: items}, err
		})
	mcp.AddTool(s, &mcp.Tool{Name: "plex_collections", Title: "List Plex collections", Description: "List collections in a Plex library, or the titles inside one collection.", Annotations: readOnly},
		func(ctx context.Context, _ *mcp.CallToolRequest, in CollectionsIn) (*mcp.CallToolResult, PlexItemsOut, error) {
			lib, err := p.FindLibrary(ctx, in.Library)
			if err != nil {
				return nil, PlexItemsOut{}, err
			}
			if in.Collection == "" {
				cols, err := p.Collections(ctx, lib)
				return nil, PlexItemsOut{Items: cols}, err
			}
			col, err := findCollection(ctx, p, lib, in.Collection)
			if err != nil {
				return nil, PlexItemsOut{}, err
			}
			if col == nil {
				return nil, PlexItemsOut{}, fmt.Errorf("no collection named %q in %s", in.Collection, lib.Title)
			}
			items, err := p.CollectionItems(ctx, col.RatingKey)
			return nil, PlexItemsOut{Items: items}, err
		})
	mcp.AddTool(s, &mcp.Tool{
		Name: "plex_add_to_collection", Title: "Add to Plex collection",
		Description: "Add titles (by name) to a Plex collection, creating the collection if needed. Titles must already be in the Plex library.",
		Annotations: addOnce,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in CollectionEditIn) (*mcp.CallToolResult, CollectionEditOut, error) {
		lib, err := p.FindLibrary(ctx, in.Library)
		if err != nil {
			return nil, CollectionEditOut{}, err
		}
		keys, names, missing, err := resolve(ctx, p, lib, in.Titles)
		if err != nil {
			return nil, CollectionEditOut{}, err
		}
		out := CollectionEditOut{Changed: names, NotFound: missing}
		if len(keys) == 0 {
			out.Message = "None of those titles were found in " + lib.Title + "; nothing changed."
			return nil, out, nil
		}
		if in.DryRun {
			out.Message = fmt.Sprintf("Dry run: would add %d title(s) to %q. Nothing changed.", len(keys), in.Collection)
			return nil, out, nil
		}
		col, err := findCollection(ctx, p, lib, in.Collection)
		if err != nil {
			return nil, out, err
		}
		if col == nil {
			err = p.CreateCollection(ctx, lib, in.Collection, keys)
			out.Message = fmt.Sprintf("Created collection %q with %d title(s).", in.Collection, len(keys))
		} else {
			err = p.AddToCollection(ctx, col.RatingKey, keys)
			out.Message = fmt.Sprintf("Added %d title(s) to %q.", len(keys), in.Collection)
		}
		return nil, out, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "plex_remove_from_collection", Title: "Remove from Plex collection",
		Description: "Remove titles (by name) from a Plex collection. The titles stay in the library. Use dry_run to show the user what would be removed first.",
		Annotations: removes,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in CollectionEditIn) (*mcp.CallToolResult, CollectionEditOut, error) {
		lib, err := p.FindLibrary(ctx, in.Library)
		if err != nil {
			return nil, CollectionEditOut{}, err
		}
		col, err := findCollection(ctx, p, lib, in.Collection)
		if err != nil {
			return nil, CollectionEditOut{}, err
		}
		if col == nil {
			return nil, CollectionEditOut{}, fmt.Errorf("no collection named %q in %s", in.Collection, lib.Title)
		}
		members, err := p.CollectionItems(ctx, col.RatingKey)
		if err != nil {
			return nil, CollectionEditOut{}, err
		}
		out := CollectionEditOut{}
		for _, t := range in.Titles {
			found := false
			for _, m := range members {
				if overseerr.Normalize(m.Title) == overseerr.Normalize(t) {
					if in.DryRun {
						out.Changed = append(out.Changed, m.Title)
						found = true
						break
					}
					if err := p.RemoveFromCollection(ctx, col.RatingKey, m.RatingKey); err != nil {
						return nil, out, err
					}
					out.Changed = append(out.Changed, m.Title)
					found = true
					break
				}
			}
			if !found {
				out.NotFound = append(out.NotFound, t)
			}
		}
		out.Message = fmt.Sprintf("Removed %d title(s) from %q.", len(out.Changed), in.Collection)
		if in.DryRun {
			out.Message = fmt.Sprintf("Dry run: would remove %d title(s) from %q. Nothing changed.", len(out.Changed), in.Collection)
		}
		return nil, out, nil
	})
}
