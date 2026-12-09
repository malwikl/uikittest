package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type place struct {
	ID, Name, Category, Notes string
}

var catalog = []place{
	{"cedar-park", "Cedar Park", "Outdoors", "Follow the cedar-lined trail to the pond. Benches along the east path catch the afternoon sun."},
	{"corner-cafe", "Corner Café", "Food & Drink", "A small café with a sunny window seat and fresh pastries in the morning."},
	{"river-gallery", "River Gallery", "Arts & Culture", "A riverside gallery featuring rotating exhibitions by local artists."},
}

var categories = []string{"Outdoors", "Food & Drink", "Arts & Culture", "Other"}

func (p place) icon() string {
	switch p.Category {
	case "Outdoors":
		return "park"
	case "Food & Drink":
		return "food"
	case "Arts & Culture":
		return "culture"
	default:
		return "pin"
	}
}

type state struct {
	Added           []place
	Saved           map[string]bool
	Thumbnails      bool
	Opaque          bool
	MoreTranslucent bool
	HideTabLabels   bool
	Compact         bool
	Accent          string
	DefaultCategory string
	Edited          map[string]place
}

func initialState() state { return state{Saved: make(map[string]bool), Thumbnails: true} }

func (s state) places() []place {
	all := make([]place, 0, len(catalog)+len(s.Added))
	all = append(all, catalog...)
	all = append(all, s.Added...)
	for i, item := range all {
		if edited, ok := s.Edited[item.ID]; ok {
			all[i] = edited
		}
	}
	return all
}

func (s state) find(id string) (place, bool) {
	for _, p := range s.places() {
		if p.ID == id {
			return p, true
		}
	}
	return place{}, false
}

type store struct {
	mu   sync.Mutex
	path string
	data state
}

func openStore(path string) (*store, error) {
	s := &store{path: path, data: initialState()}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &s.data); err != nil {
		return nil, err
	}
	if s.data.Saved == nil {
		s.data.Saved = make(map[string]bool)
	}
	return s, nil
}

// Published states are immutable; updates work on a copy until the file commits.
func (s *store) snapshot() state {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data
}

func (s *store) update(change func(*state)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := initialState()
	next.Thumbnails = s.data.Thumbnails
	next.Opaque, next.DefaultCategory = s.data.Opaque, s.data.DefaultCategory
	next.MoreTranslucent = s.data.MoreTranslucent
	next.HideTabLabels = s.data.HideTabLabels
	next.Compact, next.Accent = s.data.Compact, s.data.Accent
	next.Edited = make(map[string]place, len(s.data.Edited))
	for id, item := range s.data.Edited {
		next.Edited[id] = item
	}
	next.Added = append(next.Added, s.data.Added...)
	for id, saved := range s.data.Saved {
		next.Saved[id] = saved
	}
	change(&next)
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".places-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(next)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(file.Name(), s.path); err != nil {
		return err
	}
	s.data = next
	return nil
}
