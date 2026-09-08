package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sorena-paydar/tasq/internal/model"
)

func TestLoadMissingFileReturnsDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() on missing file returned error: %v", err)
	}
	if cfg != Default() {
		t.Errorf("Load() on missing file = %+v, want %+v", cfg, Default())
	}
}

func TestSaveThenLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	original := Config{Theme: "dracula", DefaultSort: model.SortByPriority, ShowDone: false}

	if err := Save(path, original); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if loaded != original {
		t.Errorf("Load() = %+v, want %+v", loaded, original)
	}
}

func TestLoadCorruptFileReturnsDefaultAndError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
		t.Fatalf("failed to write corrupt fixture: %v", err)
	}

	cfg, err := Load(path)
	if err == nil {
		t.Fatal("Load() on corrupt file expected an error, got nil")
	}
	if cfg != Default() {
		t.Errorf("Load() on corrupt file = %+v, want %+v", cfg, Default())
	}
}

func TestSaveCreatesMissingDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")

	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected config file to exist at %s: %v", path, err)
	}
}
