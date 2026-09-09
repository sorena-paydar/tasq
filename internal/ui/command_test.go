package ui

import (
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/config"
	"github.com/sorena-paydar/tasq/internal/history"
	"github.com/sorena-paydar/tasq/internal/model"
)

func newTestModelWithTask(t *testing.T, title string) Model {
	t.Helper()
	st := newTestStore(t)
	m := New(st, config.Default(), filepath.Join(t.TempDir(), "config.json"), history.History{}, newTestHistoryPath(t))
	m.tasks = []model.Task{model.NewTask(title)}
	m.rebuildItems()
	return m
}

// typeIntoList sends s to updateList one rune at a time (so per-keystroke
// gating — e.g. "shortcuts only fire while the bar is empty" — is
// exercised the same way a real user typing it would).
func typeIntoList(t *testing.T, m Model, s string) Model {
	t.Helper()
	for _, r := range s {
		newModel, _ := m.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = newModel.(Model)
	}
	return m
}

func TestTypingDirectlyEntersCommandBarNoActivationKeyNeeded(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m = typeIntoList(t, m, "/create")

	if m.cmdBar.Value() != "/create" {
		t.Errorf("cmdBar value = %q, want %q (no ':' or other activation key should be needed)", m.cmdBar.Value(), "/create")
	}
	if m.screen != screenList {
		t.Errorf("screen = %v, want screenList (nothing should run until enter)", m.screen)
	}
}

func TestShortcutFiresOnlyWhileBarIsEmpty(t *testing.T) {
	m := newTestModelWithTask(t, "a task")

	// Bar starts empty: "n" fires the New shortcut immediately.
	newModel, _ := m.updateList(keyMsg("n"))
	got := newModel.(Model)
	if got.screen != screenForm {
		t.Fatalf("'n' with an empty bar: screen = %v, want screenForm", got.screen)
	}

	// Once the bar holds text, the same key types into it instead.
	m = typeIntoList(t, m, "/")
	newModel, _ = m.updateList(keyMsg("n"))
	got = newModel.(Model)
	if got.screen != screenList {
		t.Fatalf("'n' with a non-empty bar: screen = %v, want screenList (should type, not open the form)", got.screen)
	}
	if got.cmdBar.Value() != "/n" {
		t.Errorf("cmdBar value = %q, want %q", got.cmdBar.Value(), "/n")
	}
}

func TestEscClearsCommandBarWithoutRunning(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m = typeIntoList(t, m, "/create")

	newModel, _ := m.updateList(keyMsg("esc"))
	m = newModel.(Model)

	if m.cmdBar.Value() != "" {
		t.Errorf("expected esc to clear the bar, got %q", m.cmdBar.Value())
	}
	if m.screen != screenList {
		t.Errorf("screen = %v, want screenList (esc should not run the typed command)", m.screen)
	}
}

func TestCtrlFOpensListSearchWhileBarIsEmpty(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	newModel, _ := m.updateList(tea.KeyMsg{Type: tea.KeyCtrlF})
	m = newModel.(Model)

	if m.list.FilterState() != list.Filtering {
		t.Errorf("list.FilterState() = %v, want Filtering (ctrl+f should open list's own search)", m.list.FilterState())
	}
}

func TestArrowKeysBrowseHistoryNotListEvenWithBarText(t *testing.T) {
	a := model.NewTask("a")
	b := model.NewTask("b")
	st := newTestStore(t)
	m := New(st, config.Default(), filepath.Join(t.TempDir(), "config.json"), history.History{}, newTestHistoryPath(t))
	m.tasks = []model.Task{a, b}
	m.rebuildItems()
	m.cmdHistory = []string{"/theme"}

	m = typeIntoList(t, m, "hello")
	if m.list.Index() != 0 {
		t.Fatalf("initial list index = %d, want 0", m.list.Index())
	}

	// ↑/↓ recall command history now (like a real shell), not list
	// navigation — see TestPgUpDownHomeEndStillNavigateList for the keys
	// that do still move the list regardless of bar content.
	newModel, _ := m.updateList(tea.KeyMsg{Type: tea.KeyUp})
	m = newModel.(Model)
	if m.list.Index() != 0 {
		t.Errorf("list index after up-arrow = %d, want unchanged 0 (arrows browse history, not the list)", m.list.Index())
	}
	if m.cmdBar.Value() != "/theme" {
		t.Errorf("cmdBar value after up-arrow = %q, want recalled history entry %q", m.cmdBar.Value(), "/theme")
	}
}

func TestCtrlCAlwaysQuits(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m = typeIntoList(t, m, "/create")

	_, cmd := m.updateList(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("expected ctrl+c to return a quit command even mid-typing")
	}
}

func TestPgUpDownHomeEndStillNavigateList(t *testing.T) {
	a := model.NewTask("a")
	b := model.NewTask("b")
	st := newTestStore(t)
	m := New(st, config.Default(), filepath.Join(t.TempDir(), "config.json"), history.History{}, newTestHistoryPath(t))
	m.tasks = []model.Task{a, b}
	m.rebuildItems()

	newModel, _ := m.updateList(tea.KeyMsg{Type: tea.KeyEnd})
	m = newModel.(Model)
	if m.list.Index() != 1 {
		t.Errorf("list index after 'end' = %d, want 1", m.list.Index())
	}

	newModel, _ = m.updateList(tea.KeyMsg{Type: tea.KeyHome})
	m = newModel.(Model)
	if m.list.Index() != 0 {
		t.Errorf("list index after 'home' = %d, want 0", m.list.Index())
	}
}

func TestRunCommandCreate(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	for _, cmdText := range []string{"/create", "create", "/new"} {
		t.Run(cmdText, func(t *testing.T) {
			newModel, _ := m.runCommand(cmdText)
			got := newModel.(Model)
			if got.screen != screenForm {
				t.Errorf("runCommand(%q): screen = %v, want screenForm", cmdText, got.screen)
			}
			if got.form.editing() {
				t.Errorf("runCommand(%q): form should be in add mode, not editing", cmdText)
			}
		})
	}
}

func TestRunCommandEditOperatesOnSelectedTask(t *testing.T) {
	m := newTestModelWithTask(t, "edit me")
	newModel, _ := m.runCommand("/edit")
	got := newModel.(Model)

	if got.screen != screenForm {
		t.Fatalf("screen = %v, want screenForm", got.screen)
	}
	if !got.form.editing() {
		t.Fatal("expected form to be in edit mode")
	}
	if got.form.title.Value() != "edit me" {
		t.Errorf("form title = %q, want %q", got.form.title.Value(), "edit me")
	}
}

func TestRunCommandDeleteOpensConfirmation(t *testing.T) {
	m := newTestModelWithTask(t, "delete me")
	newModel, _ := m.runCommand("/delete")
	got := newModel.(Model)

	if got.screen != screenConfirmDelete {
		t.Errorf("screen = %v, want screenConfirmDelete", got.screen)
	}
	if got.deleteTargetID != m.tasks[0].ID {
		t.Errorf("deleteTargetID = %q, want %q", got.deleteTargetID, m.tasks[0].ID)
	}
}

func TestRunCommandToggle(t *testing.T) {
	m := newTestModelWithTask(t, "toggle me")
	newModel, cmd := m.runCommand("/toggle")
	got := newModel.(Model)

	if !got.tasks[0].Done {
		t.Error("expected /toggle to mark the selected task done")
	}
	if cmd == nil {
		t.Error("expected /toggle to return a save command")
	}
	if got.toast != "✓ Marked done" {
		t.Errorf("toast = %q, want %q", got.toast, "✓ Marked done")
	}
}

func TestRunCommandSort(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	startSort := m.sort
	newModel, _ := m.runCommand("/sort")
	got := newModel.(Model)

	if got.sort != nextSortMode(startSort) {
		t.Errorf("sort = %v, want %v", got.sort, nextSortMode(startSort))
	}
}

func TestRunCommandTheme(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	startIdx := m.themeIdx
	newModel, cmd := m.runCommand("/theme")
	got := newModel.(Model)

	if got.themeIdx != (startIdx+1)%len(Themes) {
		t.Errorf("themeIdx = %d, want %d", got.themeIdx, (startIdx+1)%len(Themes))
	}
	if cmd == nil {
		t.Error("expected /theme to return a save-config command")
	}
	wantToast := "✦ Theme: " + Themes[(startIdx+1)%len(Themes)].Name
	if got.toast != wantToast {
		t.Errorf("toast = %q, want %q", got.toast, wantToast)
	}
}

func TestRunCommandHelp(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	newModel, _ := m.runCommand("/help")
	got := newModel.(Model)

	if got.screen != screenHelp {
		t.Errorf("screen = %v, want screenHelp", got.screen)
	}
	if got.prevScreen != screenList {
		t.Errorf("prevScreen = %v, want screenList", got.prevScreen)
	}
}

func TestRunCommandQuit(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	_, cmd := m.runCommand("/quit")
	if cmd == nil {
		t.Fatal("expected /quit to return tea.Quit")
	}
}

func TestRunCommandEmptyIsNoOp(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	newModel, cmd := m.runCommand("")
	got := newModel.(Model)

	if got.screen != screenList || cmd != nil {
		t.Errorf("runCommand(\"\") = (screen %v, cmd %v), want (screenList, nil)", got.screen, cmd)
	}
}

func TestRunCommandUnknownSetsError(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	newModel, _ := m.runCommand("/bogus")
	got := newModel.(Model)

	if got.err == nil {
		t.Fatal("expected an error for an unknown command")
	}
	if got.screen != screenList {
		t.Errorf("screen after unknown command = %v, want screenList", got.screen)
	}
}

func TestEnterInCommandBarClearsAndRunsCommand(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	m = typeIntoList(t, m, "/create")

	newModel, _ := m.updateList(keyMsg("enter"))
	m = newModel.(Model)

	if m.cmdBar.Value() != "" {
		t.Errorf("expected enter to clear the bar, got %q", m.cmdBar.Value())
	}
	if m.screen != screenForm {
		t.Errorf("screen = %v, want screenForm", m.screen)
	}
}
