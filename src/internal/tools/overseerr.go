// Package tools registers the MCP tools.
package tools

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/chrismuench/quartermarr-mcp/src/internal/api"
	"github.com/chrismuench/quartermarr-mcp/src/internal/overseerr"
)

var (
	readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true}
	f        = false
	additive = &mcp.ToolAnnotations{DestructiveHint: &f}
)

type Candidate struct {
	TMDBID    int    `json:"tmdb_id"`
	MediaType string `json:"media_type"`
	Title     string `json:"title"`
	Year      string `json:"year,omitempty"`
	Status    string `json:"status"`
	Overview  string `json:"overview,omitempty"`
}

func candidates(rs []overseerr.Result, max int) []Candidate {
	var out []Candidate
	for _, r := range rs {
		ov := r.Overview
		if len(ov) > 160 {
			ov = ov[:160] + "…"
		}
		out = append(out, Candidate{r.ID, r.MediaType, r.DisplayTitle(), r.Year(), overseerr.StatusName(r.Status()), ov})
		if len(out) >= max {
			break
		}
	}
	return out
}

type SearchIn struct {
	Query string `json:"query" jsonschema:"title to search for"`
}
type SearchOut struct {
	Results []Candidate `json:"results"`
}

type RequestTitleIn struct {
	Title     string `json:"title" jsonschema:"movie or show title, e.g. 'Severance'"`
	Year      int    `json:"year,omitempty" jsonschema:"release year, to disambiguate remakes"`
	MediaType string `json:"media_type,omitempty" jsonschema:"movie or tv; leave empty to match either"`
	Seasons   []int  `json:"seasons,omitempty" jsonschema:"TV only: season numbers to request; empty means all seasons"`
	Is4K      bool   `json:"is_4k,omitempty" jsonschema:"request the 4K version"`
}
type RequestOut struct {
	Outcome    string      `json:"outcome" jsonschema:"requested, already_requested, already_available, or needs_choice"`
	Message    string      `json:"message"`
	RequestID  int         `json:"request_id,omitempty"`
	Title      string      `json:"title,omitempty"`
	Candidates []Candidate `json:"candidates,omitempty" jsonschema:"when outcome is needs_choice: pick one and call overseerr_request_by_id"`
}

type RequestIDIn struct {
	MediaType string `json:"media_type" jsonschema:"movie or tv"`
	TMDBID    int    `json:"tmdb_id" jsonschema:"TMDB id from overseerr_search"`
	Seasons   []int  `json:"seasons,omitempty" jsonschema:"TV only: season numbers; empty means all seasons"`
	Is4K      bool   `json:"is_4k,omitempty"`
}

type ListRequestsIn struct {
	Filter string `json:"filter,omitempty" jsonschema:"all, pending, approved, available, or processing (default all)"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max results, default 20"`
}
type ListRequestsOut struct {
	Requests []overseerr.RequestSummary `json:"requests"`
}

// Seerr is the slice of the Overseerr client the tools need (an interface so tests can fake it).
type Seerr interface {
	Search(ctx context.Context, q string) ([]overseerr.Result, error)
	Request(ctx context.Context, mediaType string, id int, seasons []int, is4k bool) (*overseerr.RequestInfo, error)
	ListRequests(ctx context.Context, filter string, take int) ([]overseerr.RequestSummary, error)
}

// RequestByTitle searches and requests the single best match, or returns candidates when unsure.
func RequestByTitle(ctx context.Context, o Seerr, in RequestTitleIn) (RequestOut, error) {
	results, err := o.Search(ctx, in.Title)
	if err != nil {
		return RequestOut{}, err
	}
	var pool []overseerr.Result
	for _, r := range results {
		if in.MediaType == "" || r.MediaType == in.MediaType {
			pool = append(pool, r)
		}
	}
	if len(pool) == 0 {
		return RequestOut{}, fmt.Errorf("no results for %q", in.Title)
	}
	want := overseerr.Normalize(in.Title)
	var exact []overseerr.Result
	for _, r := range pool {
		if overseerr.Normalize(r.DisplayTitle()) != want {
			continue
		}
		if in.Year != 0 && r.Year() != fmt.Sprint(in.Year) {
			continue
		}
		exact = append(exact, r)
	}
	var pick *overseerr.Result
	switch {
	case len(exact) == 1:
		pick = &exact[0]
	case len(exact) == 0 && len(pool) == 1:
		pick = &pool[0]
	}
	if pick == nil {
		return RequestOut{
			Outcome:    "needs_choice",
			Message:    "Several titles match; nothing was requested. Pick one and call overseerr_request_by_id.",
			Candidates: candidates(firstNonEmpty(exact, pool), 6),
		}, nil
	}
	label := pick.DisplayTitle()
	if y := pick.Year(); y != "" {
		label += " (" + y + ")"
	}
	switch pick.Status() {
	case overseerr.StatusAvailable:
		return RequestOut{Outcome: "already_available", Title: label, Message: label + " is already available."}, nil
	case overseerr.StatusPending, overseerr.StatusProcess:
		return RequestOut{Outcome: "already_requested", Title: label, Message: label + " is already " + overseerr.StatusName(pick.Status()) + "."}, nil
	}
	info, err := o.Request(ctx, pick.MediaType, pick.ID, in.Seasons, in.Is4K)
	if isConflict(err) {
		return RequestOut{Outcome: "already_requested", Title: label, Message: label + " is already requested."}, nil
	}
	if err != nil {
		return RequestOut{}, fmt.Errorf("requesting %s: %w", label, err)
	}
	msg := "Requested " + label + "."
	if info.Status == 1 {
		msg += " It is waiting for approval in Overseerr."
	}
	return RequestOut{Outcome: "requested", Title: label, RequestID: info.ID, Message: msg}, nil
}

// isConflict reports Overseerr's HTTP 409 ("Request for this media already exists").
func isConflict(err error) bool {
	var ae *api.Error
	return errors.As(err, &ae) && ae.Status == http.StatusConflict
}

func firstNonEmpty(a, b []overseerr.Result) []overseerr.Result {
	if len(a) > 0 {
		return a
	}
	return b
}

func RegisterOverseerr(s *mcp.Server, o *overseerr.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "overseerr_search",
		Description: "Search Overseerr for movies and TV shows. Shows whether each title is already requested or available.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in SearchIn) (*mcp.CallToolResult, SearchOut, error) {
		rs, err := o.Search(ctx, in.Query)
		return nil, SearchOut{Results: candidates(rs, 10)}, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "overseerr_request_title",
		Description: "Request a movie or TV show in Overseerr by name. Finds the best match and requests it in one step. " +
			"If the title is ambiguous it requests nothing and returns candidates; then use overseerr_request_by_id. " +
			"Skips titles that are already requested or available.",
		Annotations: additive,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in RequestTitleIn) (*mcp.CallToolResult, RequestOut, error) {
		out, err := RequestByTitle(ctx, o, in)
		return nil, out, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "overseerr_request_by_id",
		Description: "Request a specific movie or show in Overseerr by TMDB id (from overseerr_search).",
		Annotations: additive,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in RequestIDIn) (*mcp.CallToolResult, RequestOut, error) {
		if in.MediaType != "movie" && in.MediaType != "tv" {
			return nil, RequestOut{}, fmt.Errorf("media_type must be movie or tv")
		}
		info, err := o.Request(ctx, in.MediaType, in.TMDBID, in.Seasons, in.Is4K)
		if isConflict(err) {
			return nil, RequestOut{Outcome: "already_requested", Message: fmt.Sprintf("%s %d is already requested.", in.MediaType, in.TMDBID)}, nil
		}
		if err != nil {
			return nil, RequestOut{}, err
		}
		return nil, RequestOut{Outcome: "requested", RequestID: info.ID, Message: fmt.Sprintf("Requested %s %d.", in.MediaType, in.TMDBID)}, nil
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "overseerr_list_requests",
		Description: "List recent Overseerr requests and their status.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListRequestsIn) (*mcp.CallToolResult, ListRequestsOut, error) {
		rs, err := o.ListRequests(ctx, strings.ToLower(in.Filter), in.Limit)
		return nil, ListRequestsOut{Requests: rs}, err
	})
}
