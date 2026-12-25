// Package overseerr wraps the Overseerr / Seerr v1 API.
package overseerr

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/chrismuench/quartermarr-mcp/src/internal/api"
)

type Client struct {
	c         *api.Client
	plexToken string // set in session mode: log in as the Plex user instead of using an API key
	mu        sync.Mutex
}

// New authenticates with an Overseerr API key (acts as the admin who owns the key).
func New(baseURL, key string) *Client {
	return &Client{c: api.New(strings.TrimRight(baseURL, "/")+"/api/v1", map[string]string{"X-Api-Key": key})}
}

// NewWithPlexToken signs in the way the Overseerr web app does: it posts the user's Plex token to
// /auth/plex and keeps the session cookie, so requests are made as (and limited to) that Plex user.
func NewWithPlexToken(baseURL, plexToken string) *Client {
	a := api.New(strings.TrimRight(baseURL, "/")+"/api/v1", nil)
	jar, _ := cookiejar.New(nil)
	a.HTTP.Jar = jar
	return &Client{c: a, plexToken: plexToken}
}

func (c *Client) login(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.c.Do(ctx, http.MethodPost, "/auth/plex", nil, map[string]string{"authToken": c.plexToken}, nil)
}

// do sends a request; in session mode it logs in first and once more if the session has expired.
func (c *Client) do(ctx context.Context, method, path string, q url.Values, body, out any) error {
	if c.plexToken == "" {
		return c.c.Do(ctx, method, path, q, body, out)
	}
	if c.c.HTTP.Jar != nil && len(c.c.HTTP.Jar.Cookies(mustURL(c.c.Base))) == 0 {
		if err := c.login(ctx); err != nil {
			return fmt.Errorf("signing in to Overseerr with your Plex token: %w", err)
		}
	}
	err := c.c.Do(ctx, method, path, q, body, out)
	var ae *api.Error
	if errors.As(err, &ae) && ae.Status == http.StatusUnauthorized {
		if lerr := c.login(ctx); lerr != nil {
			return fmt.Errorf("signing in to Overseerr with your Plex token: %w", lerr)
		}
		return c.c.Do(ctx, method, path, q, body, out)
	}
	return err
}

func mustURL(s string) *url.URL {
	u, _ := url.Parse(s)
	return u
}

// Overseerr media status codes.
const (
	StatusUnknown   = 1
	StatusPending   = 2
	StatusProcess   = 3
	StatusPartial   = 4
	StatusAvailable = 5
)

func StatusName(s int) string {
	switch s {
	case StatusPending:
		return "requested (pending approval)"
	case StatusProcess:
		return "requested (processing/downloading)"
	case StatusPartial:
		return "partially available"
	case StatusAvailable:
		return "available"
	}
	return "not requested"
}

type Result struct {
	ID           int     `json:"id"`
	MediaType    string  `json:"mediaType"`
	Title        string  `json:"title,omitempty"`
	Name         string  `json:"name,omitempty"`
	ReleaseDate  string  `json:"releaseDate,omitempty"`
	FirstAirDate string  `json:"firstAirDate,omitempty"`
	Overview     string  `json:"overview,omitempty"`
	VoteAverage  float64 `json:"voteAverage,omitempty"`
	VoteCount    int     `json:"voteCount,omitempty"`
	MediaInfo    *struct {
		Status int `json:"status"`
	} `json:"mediaInfo,omitempty"`
}

func (r Result) DisplayTitle() string {
	if r.Title != "" {
		return r.Title
	}
	return r.Name
}

func (r Result) Year() string {
	d := r.ReleaseDate
	if d == "" {
		d = r.FirstAirDate
	}
	if len(d) >= 4 {
		return d[:4]
	}
	return ""
}

func (r Result) Status() int {
	if r.MediaInfo == nil {
		return StatusUnknown
	}
	return r.MediaInfo.Status
}

// Search returns movie and TV matches (people are dropped).
func (c *Client) Search(ctx context.Context, query string) ([]Result, error) {
	var out struct {
		Results []Result `json:"results"`
	}
	if err := c.do(ctx, http.MethodGet, "/search", url.Values{"query": {query}, "page": {"1"}}, nil, &out); err != nil {
		return nil, err
	}
	var res []Result
	for _, r := range out.Results {
		if r.MediaType == "movie" || r.MediaType == "tv" {
			res = append(res, r)
		}
	}
	return res, nil
}

type RequestInfo struct {
	ID     int    `json:"id"`
	Status int    `json:"status"`
	Is4K   bool   `json:"is4k"`
	Type   string `json:"type,omitempty"`
	Media  *struct {
		TmdbID int `json:"tmdbId"`
	} `json:"media,omitempty"`
}

// Request files a request. seasons is nil for movies; for TV nil means all seasons.
func (c *Client) Request(ctx context.Context, mediaType string, tmdbID int, seasons []int, is4k bool) (*RequestInfo, error) {
	body := map[string]any{"mediaType": mediaType, "mediaId": tmdbID, "is4k": is4k}
	if mediaType == "tv" {
		if len(seasons) == 0 {
			body["seasons"] = "all"
		} else {
			body["seasons"] = seasons
		}
	}
	var out RequestInfo
	if err := c.do(ctx, http.MethodPost, "/request", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetRequestStatus approves or declines a request (action "approve" or "decline").
// Overseerr requires the Manage Requests permission or admin.
func (c *Client) SetRequestStatus(ctx context.Context, requestID int, action string) (*RequestInfo, error) {
	var out RequestInfo
	if err := c.do(ctx, http.MethodPost, fmt.Sprintf("/request/%d/%s", requestID, action), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type RequestSummary struct {
	ID        int    `json:"id"`
	Status    string `json:"status"`
	Type      string `json:"type"`
	TmdbID    int    `json:"tmdbId"`
	Title     string `json:"title,omitempty"`
	RequestBy string `json:"requestedBy,omitempty"`
}

// ListRequests returns recent requests. filter is one of all, pending, approved, available, processing.
// ListRequests returns the newest take requests matching filter, and how many match in total.
func (c *Client) ListRequests(ctx context.Context, filter string, take int) ([]RequestSummary, int, error) {
	if filter == "" {
		filter = "all"
	}
	if take <= 0 || take > 50 {
		take = 20
	}
	var out struct {
		PageInfo struct {
			Results int `json:"results"`
		} `json:"pageInfo"`
		Results []struct {
			ID          int    `json:"id"`
			Status      int    `json:"status"`
			Type        string `json:"type"`
			RequestedBy struct {
				DisplayName string `json:"displayName"`
			} `json:"requestedBy"`
			Media struct {
				TmdbID int `json:"tmdbId"`
				Status int `json:"status"`
			} `json:"media"`
		} `json:"results"`
	}
	q := url.Values{"take": {strconv.Itoa(take)}, "sort": {"added"}, "filter": {filter}}
	if err := c.do(ctx, http.MethodGet, "/request", q, nil, &out); err != nil {
		return nil, 0, err
	}
	var res []RequestSummary
	for _, r := range out.Results {
		s := RequestSummary{ID: r.ID, Type: r.Type, TmdbID: r.Media.TmdbID, RequestBy: r.RequestedBy.DisplayName}
		switch r.Status {
		case 1:
			s.Status = "pending approval"
		case 2:
			s.Status = "approved"
		case 3:
			s.Status = "declined"
		default:
			s.Status = "status " + strconv.Itoa(r.Status)
		}
		if r.Media.Status == StatusAvailable {
			s.Status = "available"
		}
		// Titles are not in the list payload; look them up (best effort).
		s.Title = c.title(ctx, r.Type, r.Media.TmdbID)
		res = append(res, s)
	}
	return res, out.PageInfo.Results, nil
}

func (c *Client) title(ctx context.Context, mediaType string, id int) string {
	var out Result
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/%s/%d", mediaType, id), nil, nil, &out); err != nil {
		return ""
	}
	t := out.DisplayTitle()
	if y := out.Year(); y != "" {
		t += " (" + y + ")"
	}
	return t
}

// DiscoverParams filters a TMDB-backed discover query.
type DiscoverParams struct {
	MediaType string // movie (default) or tv
	Keyword   string // e.g. "christmas"
	Genre     string // e.g. "Comedy"
	MinRating float64
	MinVotes  int
	YearFrom  int
	YearTo    int
	Sort      string // "rating" (default) or "popularity"
	Page      int
}

func (c *Client) keywordID(ctx context.Context, name string) (int, error) {
	var out struct {
		Results []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"results"`
	}
	if err := c.do(ctx, http.MethodGet, "/search/keyword", url.Values{"query": {name}}, nil, &out); err != nil {
		return 0, err
	}
	for _, r := range out.Results {
		if strings.EqualFold(r.Name, name) {
			return r.ID, nil
		}
	}
	if len(out.Results) > 0 {
		return out.Results[0].ID, nil
	}
	return 0, fmt.Errorf("no TMDB keyword matches %q", name)
}

func (c *Client) genreID(ctx context.Context, mediaType, name string) (int, error) {
	var out []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	if err := c.do(ctx, http.MethodGet, "/genres/"+mediaType, nil, nil, &out); err != nil {
		return 0, err
	}
	var names []string
	for _, g := range out {
		if strings.EqualFold(g.Name, name) {
			return g.ID, nil
		}
		names = append(names, g.Name)
	}
	return 0, fmt.Errorf("unknown genre %q (options: %s)", name, strings.Join(names, ", "))
}

// Discover finds titles by keyword, genre, rating and year using Overseerr's TMDB discover.
func (c *Client) Discover(ctx context.Context, p DiscoverParams) ([]Result, error) {
	if p.MediaType == "" {
		p.MediaType = "movie"
	}
	if p.MediaType != "movie" && p.MediaType != "tv" {
		return nil, fmt.Errorf("media_type must be movie or tv")
	}
	q := url.Values{"page": {"1"}}
	if p.Page > 1 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	if p.Keyword != "" {
		id, err := c.keywordID(ctx, p.Keyword)
		if err != nil {
			return nil, err
		}
		q.Set("keywords", strconv.Itoa(id))
	}
	if p.Genre != "" {
		id, err := c.genreID(ctx, p.MediaType, p.Genre)
		if err != nil {
			return nil, err
		}
		q.Set("genre", strconv.Itoa(id))
	}
	if p.MinRating > 0 {
		q.Set("voteAverageGte", strconv.FormatFloat(p.MinRating, 'f', 1, 64))
	}
	if p.MinVotes > 0 {
		q.Set("voteCountGte", strconv.Itoa(p.MinVotes))
	}
	from, to := "primaryReleaseDate", "primaryReleaseDate"
	if p.MediaType == "tv" {
		from, to = "firstAirDate", "firstAirDate"
	}
	if p.YearFrom > 0 {
		q.Set(from+"Gte", fmt.Sprintf("%d-01-01", p.YearFrom))
	}
	if p.YearTo > 0 {
		q.Set(to+"Lte", fmt.Sprintf("%d-12-31", p.YearTo))
	}
	if p.Sort == "popularity" {
		q.Set("sortBy", "popularity.desc")
	} else {
		q.Set("sortBy", "vote_average.desc")
	}
	var out struct {
		Results []Result `json:"results"`
	}
	if err := c.do(ctx, http.MethodGet, "/discover/"+map[string]string{"movie": "movies", "tv": "tv"}[p.MediaType], q, nil, &out); err != nil {
		return nil, err
	}
	for i := range out.Results {
		out.Results[i].MediaType = p.MediaType
	}
	return out.Results, nil
}

// Me returns the display name of the Overseerr user the client is acting as.
func (c *Client) Me(ctx context.Context) (string, error) {
	var out struct {
		DisplayName string `json:"displayName"`
		Email       string `json:"email"`
	}
	if err := c.do(ctx, http.MethodGet, "/auth/me", nil, nil, &out); err != nil {
		return "", err
	}
	if out.DisplayName != "" {
		return out.DisplayName, nil
	}
	return out.Email, nil
}

// Normalize lowercases and strips punctuation for title comparison.
func Normalize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
