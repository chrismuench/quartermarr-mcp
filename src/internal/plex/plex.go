// Package plex wraps the parts of the Plex Media Server API needed for browsing and collections.
package plex

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/chrismuench/quartermarr-mcp/src/internal/api"
)

type Client struct {
	c         *api.Client
	machineID string
}

func New(baseURL, token string) *Client {
	return &Client{c: api.New(baseURL, map[string]string{"X-Plex-Token": token})}
}

type Library struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Type  string `json:"type"`
}

type Item struct {
	RatingKey string `json:"ratingKey"`
	Title     string `json:"title"`
	Year      int    `json:"year,omitempty"`
	Type      string `json:"type"`
	// Plex sends both "guid" (its own id, a string like plex://movie/...) and "Guid" (external ids).
	// encoding/json matches keys case-insensitively unless a field matches exactly, so PlexGUID must
	// exist for the string to land here instead of failing to decode into Guid.
	PlexGUID string `json:"guid,omitempty"`
	Guid     []struct {
		ID string `json:"id"`
	} `json:"Guid,omitempty"`
}

// TMDBID returns the item's TMDB id (from a tmdb:// guid), or 0 if Plex has none.
func (i Item) TMDBID() int {
	for _, g := range i.Guid {
		if rest, ok := strings.CutPrefix(g.ID, "tmdb://"); ok {
			n, _ := strconv.Atoi(rest)
			return n
		}
	}
	return 0
}

type container struct {
	MediaContainer struct {
		MachineIdentifier string    `json:"machineIdentifier"`
		Directory         []Library `json:"Directory"`
		Metadata          []Item    `json:"Metadata"`
	} `json:"MediaContainer"`
}

func (c *Client) Libraries(ctx context.Context) ([]Library, error) {
	var out container
	if err := c.c.Do(ctx, http.MethodGet, "/library/sections", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.MediaContainer.Directory, nil
}

// FindLibrary resolves a library by title (case-insensitive) or key.
func (c *Client) FindLibrary(ctx context.Context, nameOrKey string) (*Library, error) {
	libs, err := c.Libraries(ctx)
	if err != nil {
		return nil, err
	}
	for _, l := range libs {
		if strings.EqualFold(l.Title, nameOrKey) || l.Key == nameOrKey {
			l := l
			return &l, nil
		}
	}
	var names []string
	for _, l := range libs {
		names = append(names, l.Title)
	}
	return nil, fmt.Errorf("no Plex library named %q (libraries: %s)", nameOrKey, strings.Join(names, ", "))
}

func typeNum(libType string) string {
	if libType == "show" {
		return "2"
	}
	return "1"
}

// Search finds titles in a library (substring match).
func (c *Client) Search(ctx context.Context, lib *Library, title string) ([]Item, error) {
	var out container
	q := url.Values{"title": {title}, "type": {typeNum(lib.Type)}}
	if err := c.c.Do(ctx, http.MethodGet, "/library/sections/"+lib.Key+"/all", q, nil, &out); err != nil {
		return nil, err
	}
	return out.MediaContainer.Metadata, nil
}

// AllWithGuids lists every item in a library including its external ids (TMDB etc).
func (c *Client) AllWithGuids(ctx context.Context, lib *Library) ([]Item, error) {
	var out container
	q := url.Values{"includeGuids": {"1"}, "type": {typeNum(lib.Type)}}
	if err := c.c.Do(ctx, http.MethodGet, "/library/sections/"+lib.Key+"/all", q, nil, &out); err != nil {
		return nil, err
	}
	return out.MediaContainer.Metadata, nil
}

func (c *Client) Collections(ctx context.Context, lib *Library) ([]Item, error) {
	var out container
	if err := c.c.Do(ctx, http.MethodGet, "/library/sections/"+lib.Key+"/collections", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.MediaContainer.Metadata, nil
}

func (c *Client) CollectionItems(ctx context.Context, collectionKey string) ([]Item, error) {
	var out container
	if err := c.c.Do(ctx, http.MethodGet, "/library/collections/"+collectionKey+"/children", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.MediaContainer.Metadata, nil
}

func (c *Client) uri(ctx context.Context, keys []string) (string, error) {
	if c.machineID == "" {
		var out container
		if err := c.c.Do(ctx, http.MethodGet, "/identity", nil, nil, &out); err != nil {
			return "", err
		}
		c.machineID = out.MediaContainer.MachineIdentifier
		if c.machineID == "" {
			return "", fmt.Errorf("Plex did not report a machine identifier")
		}
	}
	return fmt.Sprintf("server://%s/com.plexapp.plugins.library/library/metadata/%s", c.machineID, strings.Join(keys, ",")), nil
}

// CreateCollection makes a new regular collection containing the given items.
func (c *Client) CreateCollection(ctx context.Context, lib *Library, title string, keys []string) error {
	uri, err := c.uri(ctx, keys)
	if err != nil {
		return err
	}
	q := url.Values{"type": {typeNum(lib.Type)}, "title": {title}, "smart": {"0"}, "sectionId": {lib.Key}, "uri": {uri}}
	return c.c.Do(ctx, http.MethodPost, "/library/collections", q, nil, nil)
}

func (c *Client) AddToCollection(ctx context.Context, collectionKey string, keys []string) error {
	uri, err := c.uri(ctx, keys)
	if err != nil {
		return err
	}
	return c.c.Do(ctx, http.MethodPut, "/library/collections/"+collectionKey+"/items", url.Values{"uri": {uri}}, nil, nil)
}

func (c *Client) RemoveFromCollection(ctx context.Context, collectionKey, itemKey string) error {
	return c.c.Do(ctx, http.MethodDelete, "/library/collections/"+collectionKey+"/items/"+itemKey, nil, nil, nil)
}
