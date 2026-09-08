package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/sorena-paydar/tasq/internal/model"
)

// currentSchemaVersion is written to every saved file. Future format
// changes bump this and add a migration step in Load.
const currentSchemaVersion = 1

// ErrCorruptStore is returned by Load when the data file exists but cannot
// be parsed as valid tasq data. The unreadable file is renamed alongside a
// timestamp before this error is returned, so no data is silently lost.
var ErrCorruptStore = errors.New("store: data file is corrupt")

// schema is the on-disk JSON shape of the task data file.
type schema struct {
	Version int          `json:"schema_version"`
	Tasks   []model.Task `json:"tasks"`
}

// Store reads and writes tasq task data at a fixed file path.
type Store struct {
	path string
}

// New returns a Store backed by the file at path.
func New(path string) *Store {
	return &Store{path: path}
}

// Path returns the file path this Store reads from and writes to.
func (s *Store) Path() string {
	return s.path
}

// Load reads and parses the task data file. A missing file is not an
// error: it returns an empty, nil-free slice, since a fresh install has no
// data yet. A corrupt file is backed up next to itself and returns
// ErrCorruptStore (wrapped with the underlying decode error) alongside an
// empty slice, so callers can warn the user without crashing or destroying
// the unreadable file.
func (s *Store) Load() ([]model.Task, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []model.Task{}, nil
		}
		return []model.Task{}, fmt.Errorf("store: reading %s: %w", s.path, err)
	}

	var sch schema
	if err := json.Unmarshal(data, &sch); err != nil {
		backupPath := fmt.Sprintf("%s.bak-%d", s.path, time.Now().Unix())
		_ = os.Rename(s.path, backupPath) // best-effort; nothing more we can do if this fails
		return []model.Task{}, fmt.Errorf("%w (backed up to %s): %v", ErrCorruptStore, backupPath, err)
	}

	if sch.Tasks == nil {
		return []model.Task{}, nil
	}
	return sch.Tasks, nil
}

// Save writes tasks to the data file atomically: it writes to a temporary
// file in the same directory, fsyncs it, then renames it over the real
// path, so a crash mid-write never leaves a half-written file in place.
func (s *Store) Save(tasks []model.Task) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("store: creating %s: %w", dir, err)
	}

	sch := schema{Version: currentSchemaVersion, Tasks: tasks}
	data, err := json.MarshalIndent(sch, "", "  ")
	if err != nil {
		return fmt.Errorf("store: encoding tasks: %w", err)
	}

	tmp, err := os.CreateTemp(dir, filepath.Base(s.path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("store: creating temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath) // no-op once the rename below succeeds

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("store: writing temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("store: syncing temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("store: closing temp file: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return fmt.Errorf("store: setting permissions: %w", err)
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		return fmt.Errorf("store: renaming temp file into place: %w", err)
	}
	return nil
}
