// Package plans stores "collection plans": titles that should go into a Plex collection once they
// have finished downloading and appear in the Plex library.
package plans

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Item struct {
	TMDBID int    `json:"tmdb_id"`
	Title  string `json:"title"`
	Year   string `json:"year,omitempty"`
	Added  bool   `json:"added,omitempty"` // already placed in the Plex collection
}

type Plan struct {
	Library    string `json:"library"`
	Collection string `json:"collection"`
	Items      []Item `json:"items"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	Plans []Plan `json:"plans"`
}

// Open loads (or starts) the store in dir/plans.json.
func Open(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "plans.json")}
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) saveLocked() error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Add merges items into the plan for (library, collection), creating it if needed.
func (s *Store) Add(library, collection string, items []Item) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var p *Plan
	for i := range s.Plans {
		if s.Plans[i].Library == library && s.Plans[i].Collection == collection {
			p = &s.Plans[i]
		}
	}
	if p == nil {
		s.Plans = append(s.Plans, Plan{Library: library, Collection: collection})
		p = &s.Plans[len(s.Plans)-1]
	}
	for _, it := range items {
		found := false
		for _, e := range p.Items {
			if e.TMDBID == it.TMDBID {
				found = true
			}
		}
		if !found {
			p.Items = append(p.Items, Item{TMDBID: it.TMDBID, Title: it.Title, Year: it.Year})
		}
	}
	return s.saveLocked()
}

// Snapshot returns a copy of all plans.
func (s *Store) Snapshot() []Plan {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Plan, len(s.Plans))
	for i, p := range s.Plans {
		out[i] = Plan{Library: p.Library, Collection: p.Collection, Items: append([]Item(nil), p.Items...)}
	}
	return out
}

// MarkAdded records that these TMDB ids are now in the Plex collection.
func (s *Store) MarkAdded(library, collection string, ids []int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.Plans {
		p := &s.Plans[i]
		if p.Library != library || p.Collection != collection {
			continue
		}
		for j := range p.Items {
			for _, id := range ids {
				if p.Items[j].TMDBID == id {
					p.Items[j].Added = true
				}
			}
		}
	}
	return s.saveLocked()
}
