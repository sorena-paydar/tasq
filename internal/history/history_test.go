package history

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissingFileReturnsEmptyNoError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")

	h, err := Load(path)
	if err != nil {
		t.Fatalf("Load() on missing file returned error: %v", err)
	}
	if len(h.Commands) != 0 {
		t.Errorf("Load() on missing file = %v, want empty", h.Commands)
	}
}

func TestSaveThenLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	original := History{Commands: []string{"/create", "/theme", "/sort"}}

	if err := Save(path, original); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if len(loaded.Commands) != len(original.Commands) {
		t.Fatalf("Load() = %v, want %v", loaded.Commands, original.Commands)
	}
	for i, want := range original.Commands {
		if loaded.Commands[i] != want {
			t.Errorf("Commands[%d] = %q, want %q", i, loaded.Commands[i], want)
		}
	}
}

func TestLoadCorruptFileReturnsEmptyAndError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
		t.Fatalf("failed to write corrupt fixture: %v", err)
	}

	h, err := Load(path)
	if err == nil {
		t.Fatal("Load() on corrupt file expected an error, got nil")
	}
	if len(h.Commands) != 0 {
		t.Errorf("Load() on corrupt file = %v, want empty", h.Commands)
	}
}

func TestSaveTrimsToMaxEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	commands := make([]string, MaxEntries+50)
	for i := range commands {
		commands[i] = "/cmd"
	}
	commands[len(commands)-1] = "/last"

	if err := Save(path, History{Commands: commands}); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if len(loaded.Commands) != MaxEntries {
		t.Fatalf("Load() returned %d commands, want %d", len(loaded.Commands), MaxEntries)
	}
	if got := loaded.Commands[len(loaded.Commands)-1]; got != "/last" {
		t.Errorf("last command = %q, want %q (trim should drop the oldest, not the newest)", got, "/last")
	}
}

func TestAppendSkipsBlankAndConsecutiveDuplicates(t *testing.T) {
	var commands []string
	commands = Append(commands, "/create")
	commands = Append(commands, "")        // blank: skipped
	commands = Append(commands, "/create") // same as previous: skipped
	commands = Append(commands, "/theme")
	commands = Append(commands, "/theme") // same as previous: skipped
	commands = Append(commands, "/create")

	want := []string{"/create", "/theme", "/create"}
	if len(commands) != len(want) {
		t.Fatalf("Append sequence = %v, want %v", commands, want)
	}
	for i, w := range want {
		if commands[i] != w {
			t.Errorf("commands[%d] = %q, want %q", i, commands[i], w)
		}
	}
}
