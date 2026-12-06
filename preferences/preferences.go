// Package preferences keeps the page's settings in the desktop app, where
// the page's own storage is lost on every launch because the app's server
// listens on a new port each time. The browser build has no store, and the
// page keeps its settings in localStorage instead.
package preferences

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

type Preferences struct {
	AutoRefresh bool `json:"autoRefresh"`
	// Watching maps the SteamIDs of watched hosts to their names.
	Watching map[string]string `json:"watching"`
}

type Store interface {
	Load(ctx context.Context) (Preferences, error)
	Save(ctx context.Context, p Preferences) error
}

// File is a Store in a JSON file; safe for concurrent use.
type File struct {
	path string
	mu   sync.Mutex
}

func NewFile(path string) *File {
	return &File{path: path}
}

func (f *File) Load(context.Context) (Preferences, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	p := Preferences{Watching: map[string]string{}}
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, fmt.Errorf("reading preferences: %w", err)
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return Preferences{Watching: map[string]string{}}, nil
	}
	if p.Watching == nil {
		p.Watching = map[string]string{}
	}

	return p, nil
}

func (f *File) Save(_ context.Context, p Preferences) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if p.Watching == nil {
		p.Watching = map[string]string{}
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}

	// Write beside it and rename, so a crash mid-write never leaves half a file...
	temp, err := os.CreateTemp(filepath.Dir(f.path), "preferences-*.json")
	if err != nil {
		return fmt.Errorf("saving preferences: %w", err)
	}
	defer os.Remove(temp.Name())
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return fmt.Errorf("saving preferences: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("saving preferences: %w", err)
	}
	if err := os.Rename(temp.Name(), f.path); err != nil {
		return fmt.Errorf("saving preferences: %w", err)
	}

	return nil
}
