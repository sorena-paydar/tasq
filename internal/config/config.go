package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sorena-paydar/tasq/internal/model"
	"github.com/sorena-paydar/tasq/internal/store"
)

// Config holds tasq's small set of persisted user preferences.
type Config struct {
	// Theme is the name of the active color theme (e.g. "dark", "light",
	// "dracula"). An unrecognized or empty value falls back to the default
	// theme at the call site, not here.
	Theme string `json:"theme"`
	// DefaultSort is the sort mode applied on startup.
	DefaultSort model.SortMode `json:"default_sort"`
	// ShowDone controls whether completed tasks are visible by default.
	ShowDone bool `json:"show_done"`
}

// Default returns tasq's built-in default configuration.
func Default() Config {
	return Config{
		Theme:       "tokyonight",
		DefaultSort: model.SortByCreated,
		ShowDone:    true,
	}
}

// Dir resolves the directory tasq stores its config file in. It's the same
// directory as task data (see store.DataDir).
func Dir() (string, error) {
	return store.DataDir()
}

// File returns the path to tasq's config file, under Dir().
func File() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads and parses the config file at path. A missing file, or any
// read/parse error, is not fatal: it returns Default() so a broken or
// absent settings file never blocks the app from starting. The error is
// still returned (non-nil) so callers may choose to log it.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Default(), fmt.Errorf("config: reading %s: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), fmt.Errorf("config: parsing %s: %w", path, err)
	}
	return cfg, nil
}

// Save writes cfg to path, creating its parent directory if needed.
func Save(path string, cfg Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("config: creating %s: %w", dir, err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("config: encoding config: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("config: writing %s: %w", path, err)
	}
	return nil
}
