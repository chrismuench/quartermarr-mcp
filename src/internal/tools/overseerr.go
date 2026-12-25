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
	"github.com/chrismuench/quartermarr-mcp/src/internal/plans"
)

var (
	f, t = false, true
	// readOnly tools only look things up.
	readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true}
	// additive tools add or start something; calling them twice does it twice.
	additive = &mcp.ToolAnnotations{DestructiveHint: &f}
	// addOnce tools add something but skip what is already there, so repeating a call changes nothing.
	addOnce = &mcp.ToolAnnotations{DestructiveHint: &f, IdempotentHint: true}
	// removes takes titles out of a Plex collection (never out of the library).
	removes = &mcp.ToolAnnotations{DestructiveHint: &t, IdempotentHint: true}
	// decides approves or declines a request; a decline cannot be undone from here.
	decides = &mcp.ToolAnnotations{DestructiveHint: &t, IdempotentHint: true}
)

type Candidate struct {
	TMDBID    int     `json:"tmdb_id"`
	MediaType string  `json:"media_type"`
	Title     string  `json:"title"`
	Year      string  `json:"year,omitempty"`
	Status    string  `json:"status"`
	Overview  string  `json:"overview,omitempty"`
	Rating    float64 `json:"rating,omitempty"`
	Votes     int     `json:"votes,omitempty"`
}

func candidates(rs []overseerr.Result, max int) []Candidate {
	var out []Candidate
	for _, r := range rs {
		ov := r.Overview
		if len(ov) > 160 {
			ov = ov[:160] + "…"
		}
		out = append(out, Candidate{TMDBID: r.ID, MediaType: r.MediaType, Title: r.DisplayTitle(), Year: r.Year(), Status: overseerr.StatusName(r.Status()), Overview: ov, Rating: r.VoteAverage, Votes: r.VoteCount})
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
	DryRun    bool   `json:"dry_run,omitempty" jsonschema:"preview only: show what would be requested without requesting anything"`
}
type RequestOut struct {
	Outcome    string      `json:"outcome" jsonschema:"requested, would_request (dry run), already_requested, already_available, or needs_choice"`
	Message    string      `json:"message"`
	RequestID  int         `json:"request_id,omitempty"`
	TMDBID     int         `json:"tmdb_id,omitempty"`
	MediaType  string      `json:"media_type,omitempty"`
	Title      string      `json:"title,omitempty"`
	Candidates []Candidate `json:"candidates,omitempty" jsonschema:"when outcome is needs_choice: pick one and call overseerr_request_by_id"`
}

type RequestIDIn struct {
	MediaType string `json:"media_type" jsonschema:"movie or tv"`
	TMDBID    int    `json:"tmdb_id" jsonschema:"TMDB id from overseerr_search"`
	Seasons   []int  `json:"seasons,omitempty" jsonschema:"TV only: season numbers; empty means all seasons"`
	Is4K      bool   `json:"is_4k,omitempty"`
}

type ReviewIn struct {
	RequestID int    `json:"request_id" jsonschema:"request id from overseerr_list_requests"`
	Action    string `json:"action" jsonschema:"approve or decline"`
}
type ReviewOut struct {
	Message string `json:"message"`
}

type ListRequestsIn struct {
	Filter string `json:"filter,omitempty" jsonschema:"all, pending, approved, available, or processing (default all)"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max results, default 20"`
}
type ListRequestsOut struct {
	Requests []overseerr.RequestSummary `json:"requests"`
	Total    int                        `json:"total" jsonschema:"how many requests match the filter"`
	Hint     string                     `json:"hint,omitempty"`
}

// Seerr is the slice of the Overseerr client the tools need (an interface so tests can fake it).
type Seerr interface {
	Search(ctx context.Context, q string) ([]overseerr.Result, error)
	Request(ctx context.Context, mediaType string, id int, seasons []int, is4k bool) (*overseerr.RequestInfo, error)
	ListRequests(ctx context.Context, filter string, take int) ([]overseerr.RequestSummary, int, error)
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
	out, err := requestPick(ctx, o, pick, label, in)
	out.TMDBID, out.MediaType = pick.ID, pick.MediaType
	return out, err
}

func requestPick(ctx context.Context, o Seerr, pick *overseerr.Result, label string, in RequestTitleIn) (RequestOut, error) {
	switch pick.Status() {
	case overseerr.StatusAvailable:
		return RequestOut{Outcome: "already_available", Title: label, Message: label + " is already available."}, nil
	case overseerr.StatusPending, overseerr.StatusProcess:
		return RequestOut{Outcome: "already_requested", Title: label, Message: label + " is already " + overseerr.StatusName(pick.Status()) + "."}, nil
	}
	if in.DryRun {
		return RequestOut{Outcome: "would_request", Title: label, Message: "Would request " + label + " (dry run, nothing requested)."}, nil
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

// requestID files a request by id and maps "already exists" to a normal outcome.
func requestID(ctx context.Context, o Seerr, mediaType string, id int, seasons []int, is4k bool) (RequestOut, error) {
	info, err := o.Request(ctx, mediaType, id, seasons, is4k)
	if isConflict(err) {
		return RequestOut{Outcome: "already_requested", Message: fmt.Sprintf("%s %d is already requested.", mediaType, id)}, nil
	}
	if err != nil {
		return RequestOut{}, err
	}
	return RequestOut{Outcome: "requested", RequestID: info.ID, Message: fmt.Sprintf("Requested %s %d.", mediaType, id)}, nil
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

type ManyItem struct {
	Title     string `json:"title,omitempty" jsonschema:"title to look up; use with year"`
	Year      int    `json:"year,omitempty"`
	MediaType string `json:"media_type,omitempty" jsonschema:"movie or tv"`
	TMDBID    int    `json:"tmdb_id,omitempty" jsonschema:"if known (from overseerr_discover), skips the lookup; media_type is then required"`
}
type RequestManyIn struct {
	Items      []ManyItem `json:"items" jsonschema:"titles to request, at most 40"`
	Collection string     `json:"collection,omitempty" jsonschema:"also queue these titles for this Plex collection (created and filled as they finish downloading)"`
	Library    string     `json:"library,omitempty" jsonschema:"Plex library for the collection, e.g. Movies"`
	DryRun     bool       `json:"dry_run,omitempty" jsonschema:"preview only: look every title up and show what would happen, without requesting or queueing anything"`
}
type RequestManyOut struct {
	Results []RequestOut `json:"results"`
	Plex    *CollStatus  `json:"plex,omitempty" jsonschema:"collection status when a collection was given"`
	Message string       `json:"message"`
}
type DiscoverIn struct {
	MediaType string  `json:"media_type,omitempty" jsonschema:"movie (default) or tv"`
	Keyword   string  `json:"keyword,omitempty" jsonschema:"TMDB keyword such as christmas, heist, time travel. Matching is loose, so review results."`
	Genre     string  `json:"genre,omitempty" jsonschema:"genre name such as Comedy or Horror"`
	MinRating float64 `json:"min_rating,omitempty" jsonschema:"TMDB rating 0-10, default 7"`
	MinVotes  int     `json:"min_votes,omitempty" jsonschema:"minimum number of votes, default 300"`
	YearFrom  int     `json:"year_from,omitempty"`
	YearTo    int     `json:"year_to,omitempty"`
	Sort      string  `json:"sort,omitempty" jsonschema:"rating (default) or popularity"`
	Page      int     `json:"page,omitempty" jsonschema:"page of 20 results, default 1"`
}

func RegisterOverseerr(s *mcp.Server, o *overseerr.Client, col *Collector) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "overseerr_discover", Title: "Discover titles",
		Description: "Find movies or shows by keyword, genre, rating, votes and year (TMDB data via Overseerr). Shows whether each is already requested or available. " +
			"Use it to build lists such as highly rated Christmas movies, then pick the ones that truly fit and request them with overseerr_request_many.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in DiscoverIn) (*mcp.CallToolResult, SearchOut, error) {
		if in.MinRating == 0 {
			in.MinRating = 7
		}
		if in.MinVotes == 0 {
			in.MinVotes = 300
		}
		rs, err := o.Discover(ctx, overseerr.DiscoverParams{MediaType: in.MediaType, Keyword: in.Keyword, Genre: in.Genre,
			MinRating: in.MinRating, MinVotes: in.MinVotes, YearFrom: in.YearFrom, YearTo: in.YearTo, Sort: in.Sort, Page: in.Page})
		return nil, SearchOut{Results: candidates(rs, 20)}, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "overseerr_request_many", Title: "Request several titles",
		Description: "Request several movies or shows at once, by title+year or TMDB id. Skips ones already requested or available. " +
			"Give collection and library to also queue all of them for a Plex collection: Plex can only collect what it has, so titles are added automatically as each finishes downloading.",
		Annotations: addOnce,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in RequestManyIn) (*mcp.CallToolResult, RequestManyOut, error) {
		if len(in.Items) == 0 || len(in.Items) > 40 {
			return nil, RequestManyOut{}, fmt.Errorf("give between 1 and 40 items")
		}
		if (in.Collection != "") != (in.Library != "") {
			return nil, RequestManyOut{}, fmt.Errorf("collection and library go together")
		}
		if in.Collection != "" && col == nil {
			return nil, RequestManyOut{}, fmt.Errorf("Plex is not configured, so collections are unavailable")
		}
		out := RequestManyOut{}
		var planItems []plans.Item
		counts := map[string]int{}
		for _, it := range in.Items {
			var r RequestOut
			var err error
			if it.TMDBID > 0 {
				if it.MediaType != "movie" && it.MediaType != "tv" {
					err = fmt.Errorf("media_type must be movie or tv when tmdb_id is given")
				} else if in.DryRun {
					r = RequestOut{Outcome: "would_request", Message: fmt.Sprintf("Would request %s %d (dry run; not checked whether it is already requested).", it.MediaType, it.TMDBID)}
				} else {
					r, err = requestID(ctx, o, it.MediaType, it.TMDBID, nil, false)
					r.TMDBID, r.MediaType = it.TMDBID, it.MediaType
					if r.Title == "" {
						r.Title = it.Title
					}
				}
			} else {
				r, err = RequestByTitle(ctx, o, RequestTitleIn{Title: it.Title, Year: it.Year, MediaType: it.MediaType, DryRun: in.DryRun})
			}
			if err != nil {
				r = RequestOut{Outcome: "error", Title: it.Title, Message: err.Error()}
			}
			counts[r.Outcome]++
			out.Results = append(out.Results, r)
			if r.TMDBID > 0 && (r.Outcome == "requested" || r.Outcome == "would_request" || r.Outcome == "already_requested" || r.Outcome == "already_available") {
				planItems = append(planItems, plans.Item{TMDBID: r.TMDBID, Title: r.Title})
			}
		}
		out.Message = fmt.Sprintf("%d requested, %d already requested, %d already available, %d need a choice or failed.",
			counts["requested"], counts["already_requested"], counts["already_available"], counts["needs_choice"]+counts["error"])
		if in.DryRun {
			out.Message = fmt.Sprintf("Dry run, nothing requested: %d would be requested, %d already requested, %d already available, %d need a choice or failed.",
				counts["would_request"], counts["already_requested"], counts["already_available"], counts["needs_choice"]+counts["error"])
			if in.Collection != "" {
				out.Message += fmt.Sprintf(" %d title(s) would be queued for the %q collection.", len(planItems), in.Collection)
			}
			return nil, out, nil
		}
		if in.Collection != "" && len(planItems) > 0 {
			st, err := col.Plan(ctx, in.Library, in.Collection, planItems)
			if err != nil {
				out.Message += " Collection step failed: " + err.Error()
			} else {
				out.Plex = &st
			}
		}
		return nil, out, nil
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "overseerr_search", Title: "Search Overseerr",
		Description: "Search Overseerr for movies and TV shows. Shows whether each title is already requested or available.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in SearchIn) (*mcp.CallToolResult, SearchOut, error) {
		rs, err := o.Search(ctx, in.Query)
		return nil, SearchOut{Results: candidates(rs, 10)}, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "overseerr_request_title", Title: "Request a title",
		Description: "Request a movie or TV show in Overseerr by name. Finds the best match and requests it in one step. " +
			"If the title is ambiguous it requests nothing and returns candidates; then use overseerr_request_by_id. " +
			"Skips titles that are already requested or available.",
		Annotations: addOnce,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in RequestTitleIn) (*mcp.CallToolResult, RequestOut, error) {
		out, err := RequestByTitle(ctx, o, in)
		return nil, out, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "overseerr_request_by_id", Title: "Request by TMDB id",
		Description: "Request a specific movie or show in Overseerr by TMDB id (from overseerr_search).",
		Annotations: addOnce,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in RequestIDIn) (*mcp.CallToolResult, RequestOut, error) {
		if in.MediaType != "movie" && in.MediaType != "tv" {
			return nil, RequestOut{}, fmt.Errorf("media_type must be movie or tv")
		}
		out, err := requestID(ctx, o, in.MediaType, in.TMDBID, in.Seasons, in.Is4K)
		return nil, out, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "overseerr_review_request", Title: "Approve or decline a request",
		Description: "Approve or decline a pending Overseerr request (ids from overseerr_list_requests with filter pending). " +
			"Needs an Overseerr user with Manage Requests, or an API key. Confirm with the user before declining.",
		Annotations: decides,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ReviewIn) (*mcp.CallToolResult, ReviewOut, error) {
		if in.Action != "approve" && in.Action != "decline" {
			return nil, ReviewOut{}, fmt.Errorf("action must be approve or decline")
		}
		if in.RequestID <= 0 {
			return nil, ReviewOut{}, fmt.Errorf("request_id is required (from overseerr_list_requests)")
		}
		_, err := o.SetRequestStatus(ctx, in.RequestID, in.Action)
		var ae *api.Error
		if errors.As(err, &ae) && ae.Status == http.StatusForbidden {
			return nil, ReviewOut{}, fmt.Errorf("Overseerr refused: this Overseerr user cannot manage requests. Give it the Manage Requests permission, or set OVERSEERR_API_KEY")
		}
		if errors.As(err, &ae) && ae.Status == http.StatusNotFound {
			return nil, ReviewOut{}, fmt.Errorf("no request %d; check the id with overseerr_list_requests", in.RequestID)
		}
		if err != nil {
			return nil, ReviewOut{}, err
		}
		verb := "Approved"
		if in.Action == "decline" {
			verb = "Declined"
		}
		return nil, ReviewOut{Message: fmt.Sprintf("%s request %d.", verb, in.RequestID)}, nil
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "overseerr_list_requests", Title: "List requests",
		Description: "List recent Overseerr requests and their status.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListRequestsIn) (*mcp.CallToolResult, ListRequestsOut, error) {
		rs, total, err := o.ListRequests(ctx, strings.ToLower(in.Filter), in.Limit)
		out := ListRequestsOut{Requests: rs, Total: total}
		if total > len(rs) {
			out.Hint = fmt.Sprintf("showing the newest %d of %d; use filter to narrow, or raise limit (max 50)", len(rs), total)
		}
		return nil, out, err
	})
}
