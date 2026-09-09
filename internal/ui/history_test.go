package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/history"
)

func TestHistoryPrevRecallsNewestFirstThenOlder(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m.cmdHistory = []string{"/theme", "/sort", "/create"}

	m = m.historyPrev()
	if got := m.cmdBar.Value(); got != "/create" {
		t.Fatalf("first ↑ = %q, want newest entry %q", got, "/create")
	}

	m = m.historyPrev()
	if got := m.cmdBar.Value(); got != "/sort" {
		t.Errorf("second ↑ = %q, want %q", got, "/sort")
	}

	m = m.historyPrev()
	if got := m.cmdBar.Value(); got != "/theme" {
		t.Errorf("third ↑ = %q, want oldest entry %q", got, "/theme")
	}

	// Already at the oldest entry: further ↑ is a no-op, not an error.
	m = m.historyPrev()
	if got := m.cmdBar.Value(); got != "/theme" {
		t.Errorf("↑ past the oldest entry = %q, want unchanged %q", got, "/theme")
	}
}

func TestHistoryNextRestoresDraftPastNewest(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m.cmdHistory = []string{"/theme", "/sort"}
	m.cmdBar.SetValue("/what i was typing")

	m = m.historyPrev() // recalls "/sort", saving the draft
	if got := m.cmdBar.Value(); got != "/sort" {
		t.Fatalf("↑ = %q, want %q", got, "/sort")
	}

	m = m.historyNext() // past the newest entry: restore the draft
	if got := m.cmdBar.Value(); got != "/what i was typing" {
		t.Errorf("↓ past newest = %q, want restored draft %q", got, "/what i was typing")
	}
	if m.historyIdx != -1 {
		t.Errorf("historyIdx after restoring draft = %d, want -1 (live typing)", m.historyIdx)
	}
}

func TestHistoryNextWithoutPriorPrevIsNoOp(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m.cmdHistory = []string{"/theme"}
	m.cmdBar.SetValue("something")

	m = m.historyNext()
	if got := m.cmdBar.Value(); got != "something" {
		t.Errorf("↓ without having pressed ↑ first = %q, want unchanged %q", got, "something")
	}
}

func TestTypingWhileBrowsingHistoryExitsRecallMode(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m.cmdHistory = []string{"/theme"}

	newModel, _ := m.updateList(tea.KeyMsg{Type: tea.KeyUp})
	m = newModel.(Model)
	if m.historyIdx == -1 {
		t.Fatal("expected ↑ to enter history-browsing mode")
	}

	newModel, _ = m.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = newModel.(Model)
	if m.historyIdx != -1 {
		t.Errorf("historyIdx after typing = %d, want -1 (editing exits recall mode)", m.historyIdx)
	}
}

func TestRunningACommandRecordsItToHistoryAndPersists(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m = typeIntoList(t, m, "/theme")

	newModel, cmd := m.updateList(tea.KeyMsg{Type: tea.KeyEnter})
	m = newModel.(Model)

	if len(m.cmdHistory) != 1 || m.cmdHistory[0] != "/theme" {
		t.Fatalf("cmdHistory = %v, want [\"/theme\"]", m.cmdHistory)
	}
	if cmd == nil {
		t.Fatal("expected enter to return a command (running + persisting history)")
	}
	// cmd is a tea.Batch of [runCommand's cmd, the history-save cmd];
	// nothing actually runs them but the Bubble Tea event loop, so
	// execute it by hand to trigger the real disk write.
	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		t.Fatalf("expected a tea.BatchMsg, got %T", cmd())
	}
	for _, sub := range batch {
		if sub != nil {
			sub()
		}
	}

	loaded, err := history.Load(m.historyPath)
	if err != nil {
		t.Fatalf("history.Load() error: %v", err)
	}
	if len(loaded.Commands) != 1 || loaded.Commands[0] != "/theme" {
		t.Errorf("persisted history = %v, want [\"/theme\"]", loaded.Commands)
	}
}

func TestEscResetsHistoryBrowsing(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m.cmdHistory = []string{"/theme"}

	newModel, _ := m.updateList(tea.KeyMsg{Type: tea.KeyUp})
	m = newModel.(Model)
	if m.historyIdx == -1 {
		t.Fatal("expected ↑ to enter history-browsing mode")
	}

	newModel, _ = m.updateList(keyMsg("esc"))
	m = newModel.(Model)
	if m.historyIdx != -1 {
		t.Errorf("historyIdx after esc = %d, want -1", m.historyIdx)
	}
	if m.cmdBar.Value() != "" {
		t.Errorf("cmdBar value after esc = %q, want empty", m.cmdBar.Value())
	}
}
