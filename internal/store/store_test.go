package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sorena-paydar/tasq/internal/model"
)

func TestLoadMissingFileReturnsEmptyNoError(t *testing.T) {
	dir := t.TempDir()
	s := New(filepath.Join(dir, "tasks.json"))

	tasks, err := s.Load()
	if err != nil {
		t.Fatalf("Load() on missing file returned error: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("Load() on missing file = %d tasks, want 0", len(tasks))
	}
}

func TestSaveThenLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.json")
	s := New(path)

	original := []model.Task{
		model.NewTask("first task"),
		model.NewTask("second task"),
	}
	original[1].Project = "work"
	original[1].Tags = []string{"errand"}
	original[1].AddSubtask("a subtask")

	if err := s.Save(original); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if len(loaded) != len(original) {
		t.Fatalf("Load() returned %d tasks, want %d", len(loaded), len(original))
	}
	for i := range original {
		if loaded[i].ID != original[i].ID || loaded[i].Title != original[i].Title {
			t.Errorf("task %d: got %+v, want %+v", i, loaded[i], original[i])
		}
	}
	if loaded[1].Project != "work" {
		t.Errorf("task 1 Project = %q, want %q", loaded[1].Project, "work")
	}
	if len(loaded[1].Subtasks) != 1 {
		t.Errorf("task 1 has %d subtasks, want 1", len(loaded[1].Subtasks))
	}
}

func TestLoadCorruptFileBacksUpAndReturnsSentinelError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(path, []byte("{ not valid json"), 0o600); err != nil {
		t.Fatalf("failed to write corrupt fixture: %v", err)
	}

	s := New(path)
	tasks, err := s.Load()

	if !errors.Is(err, ErrCorruptStore) {
		t.Fatalf("Load() error = %v, want wrapping ErrCorruptStore", err)
	}
	if len(tasks) != 0 {
		t.Errorf("Load() on corrupt file = %d tasks, want 0", len(tasks))
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("expected the original corrupt file to be moved out of the way")
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	foundBackup := false
	for _, e := range entries {
		if filepath.Base(e.Name()) != "tasks.json" {
			foundBackup = true
		}
	}
	if !foundBackup {
		t.Error("expected a backup file to exist after a corrupt load")
	}
}

func TestSaveDoesNotLeaveTempFileBehind(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.json")
	s := New(path)

	if err := s.Save([]model.Task{model.NewTask("a task")}); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "tasks.json" {
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		t.Errorf("directory contents after Save = %v, want only [tasks.json]", names)
	}
}

func TestSaveCreatesMissingDataDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "tasks.json")
	s := New(path)

	if err := s.Save([]model.Task{}); err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected data file to exist at %s: %v", path, err)
	}
}
