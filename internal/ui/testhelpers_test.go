package ui

import (
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/store"
)

// newTestStore returns a Store backed by a fresh temp file, so update tests
// that trigger a save command exercise a real (if throwaway) store.
func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	return store.New(filepath.Join(t.TempDir(), "tasks.json"))
}

// newTestList returns a minimal list.Model suitable for embedding in a
// Model constructed by hand in tests.
func newTestList() list.Model {
	return list.New(nil, newTaskDelegate(DarkTheme), 0, 0)
}

// keyMsg builds a tea.KeyMsg for the handful of keys tests need to send.
func keyMsg(s string) tea.KeyMsg {
	switch s {
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
}
