// Package history persists the command bar's command history, the same
// way a real shell keeps ~/.bash_history — so recalling a command with
// the up arrow survives restarting tasq.
package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sorena-paydar/tasq/internal/store"
)

// MaxEntries caps how many commands are kept, oldest dropped first, so
// the file can't grow unbounded over a long-lived install.
const MaxEntries = 200

// History is the on-disk shape of the command history file: commands in
// the order they were run, oldest first.
type History struct {
	Commands []string `json:"commands"`
}

// Dir resolves the directory tasq stores its history file in — the same
// directory as task data and config (see store.DataDir).
func Dir() (string, error) {
	return store.DataDir()
}

// File returns the path to tasq's command history file, under Dir().
func File() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "history.json"), nil
}

// Load reads and parses the history file at path. A missing file, or any
// read/parse error, is not fatal: it returns an empty History (with the
// error still returned, non-nil, so callers may choose to log it) rather
// than blocking startup — losing command recall is a minor
// inconvenience, not a reason to fail.
func Load(path string) (History, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return History{}, nil
		}
		return History{}, fmt.Errorf("history: reading %s: %w", path, err)
	}

	var h History
	if err := json.Unmarshal(data, &h); err != nil {
		return History{}, fmt.Errorf("history: parsing %s: %w", path, err)
	}
	return h, nil
}

// Save writes h to path, creating its parent directory if needed, and
// trims to the most recent MaxEntries commands.
func Save(path string, h History) error {
	if len(h.Commands) > MaxEntries {
		h.Commands = h.Commands[len(h.Commands)-MaxEntries:]
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("history: creating %s: %w", dir, err)
	}

	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return fmt.Errorf("history: encoding history: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("history: writing %s: %w", path, err)
	}
	return nil
}

// Append adds cmd to commands, mirroring a real shell's
// HISTCONTROL=ignoredups: a blank command isn't recorded, and a command
// identical to the immediately preceding one isn't duplicated (so
// repeatedly running the same command doesn't clutter recall with
// copies of it).
func Append(commands []string, cmd string) []string {
	if cmd == "" {
		return commands
	}
	if len(commands) > 0 && commands[len(commands)-1] == cmd {
		return commands
	}
	return append(commands, cmd)
}
