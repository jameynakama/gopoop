package stats

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const appDir = "gopoop"
const statsFile = "stats.json"

// Store manages reading and writing Stats to disk.
type Store struct {
	path string
}

// New returns a Store rooted at os.UserConfigDir()/gopoop/.
// Creates the directory if it does not exist.
func New() (*Store, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("user config dir: %w", err)
	}
	dir := filepath.Join(base, appDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create stats dir: %w", err)
	}
	return &Store{path: filepath.Join(dir, statsFile)}, nil
}

// NewWithPath returns a Store at an explicit path (for testing).
func NewWithPath(path string) *Store {
	return &Store{path: path}
}

// Load reads Stats from disk. Missing file returns zero-value Stats.
func (s *Store) Load() (*Stats, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return &Stats{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read stats: %w", err)
	}
	var st Stats
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("parse stats: %w", err)
	}
	return &st, nil
}

// Save writes Stats to disk atomically (write to .tmp, then rename).
func (s *Store) Save(st *Stats) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal stats: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write stats tmp: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("rename stats: %w", err)
	}
	return nil
}
