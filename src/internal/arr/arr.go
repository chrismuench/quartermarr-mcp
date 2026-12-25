// Package arr wraps the Sonarr and Radarr v3 APIs (they share a shape).
package arr

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/chrismuench/quartermarr-mcp/src/internal/api"
)

type Kind string

const (
	Sonarr Kind = "sonarr"
	Radarr Kind = "radarr"
)

type Client struct {
	Kind Kind
	c    *api.Client
}

func New(kind Kind, baseURL, key string) *Client {
	return &Client{Kind: kind, c: api.New(strings.TrimRight(baseURL, "/")+"/api/v3", map[string]string{"X-Api-Key": key})}
}

type Item struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Year      int    `json:"year"`
	Monitored bool   `json:"monitored"`
	// Radarr
	HasFile bool `json:"hasFile,omitempty"`
	// Sonarr
	Status     string `json:"status,omitempty"`
	Statistics *struct {
		EpisodeFileCount int `json:"episodeFileCount"`
		EpisodeCount     int `json:"episodeCount"`
	} `json:"statistics,omitempty"`
}

func (c *Client) path() string {
	if c.Kind == Sonarr {
		return "/series"
	}
	return "/movie"
}

// List returns library items whose title contains filter (all if empty), capped at limit.
// List returns up to limit titles containing filter, and how many titles matched in total.
func (c *Client) List(ctx context.Context, filter string, limit int) ([]Item, int, error) {
	var all []Item
	if err := c.c.Do(ctx, http.MethodGet, c.path(), nil, nil, &all); err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 50
	}
	f := strings.ToLower(filter)
	out := []Item{}
	total := 0
	for _, it := range all {
		if f == "" || strings.Contains(strings.ToLower(it.Title), f) {
			total++
			if len(out) < limit {
				out = append(out, it)
			}
		}
	}
	return out, total, nil
}

type QueueItem struct {
	Title                 string  `json:"title"`
	Status                string  `json:"status"`
	TrackedDownloadStatus string  `json:"trackedDownloadStatus,omitempty"`
	Size                  float64 `json:"size"`
	SizeLeft              float64 `json:"sizeleft"`
	TimeLeft              string  `json:"timeleft,omitempty"`
	ErrorMessage          string  `json:"errorMessage,omitempty"`
}

func (c *Client) Queue(ctx context.Context) ([]QueueItem, error) {
	var out struct {
		Records []QueueItem `json:"records"`
	}
	if err := c.c.Do(ctx, http.MethodGet, "/queue", url.Values{"pageSize": {"50"}}, nil, &out); err != nil {
		return nil, err
	}
	return out.Records, nil
}

// Search triggers an automatic search for one library item (series or movie ID).
func (c *Client) Search(ctx context.Context, id int) error {
	var body map[string]any
	if c.Kind == Sonarr {
		body = map[string]any{"name": "SeriesSearch", "seriesId": id}
	} else {
		body = map[string]any{"name": "MoviesSearch", "movieIds": []int{id}}
	}
	return c.c.Do(ctx, http.MethodPost, "/command", nil, body, nil)
}
