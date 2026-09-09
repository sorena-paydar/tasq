package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

func TestHelpCategoriesIncludeListAndAppBindings(t *testing.T) {
	m := Model{keys: newKeyMap(), list: newTestList(), styles: NewStyles(TokyoNightTheme)}

	var all []key.Binding
	for _, cat := range m.helpCategories() {
		all = append(all, cat.bindings...)
	}

	wantHelps := []string{"n", "e", "d", "space/enter", "?", "↑/k", "↓/j", "/"}
	for _, want := range wantHelps {
		if !containsBindingKey(all, want) {
			t.Errorf("helpCategories() missing a binding with help key %q", want)
		}
	}
}

// containsBindingKey reports whether any binding matches k, checking both
// its raw keys (e.g. "n") and its displayed help key (e.g. "space/enter",
// which bubbles/list also uses for compound bindings like "up/k").
func containsBindingKey(bindings []key.Binding, k string) bool {
	for _, b := range bindings {
		if b.Help().Key == k {
			return true
		}
		for _, raw := range b.Keys() {
			if raw == k {
				return true
			}
		}
	}
	return false
}

func TestHelpViewRendersAsACenteredPopup(t *testing.T) {
	m := newTestModelWithTask(t, "a task")
	newModel, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m = newModel.(Model)

	got := m.helpView()
	_, wantHeight := m.frameContentSize()
	lines := strings.Split(got, "\n")
	if len(lines) != wantHeight {
		t.Fatalf("helpView() produced %d lines, want exactly the frame content height (%d)", len(lines), wantHeight)
	}

	if !strings.Contains(got, "Keybindings") {
		t.Error("helpView() missing the popup title")
	}
	if !strings.Contains(got, "new task") {
		t.Error("helpView() missing a keybinding description")
	}

	// It's a popup, not the whole content area: the first and last lines
	// should be blank (padding above/below the centered box), not part of
	// the box itself.
	if strings.TrimSpace(lines[0]) != "" {
		t.Errorf("first line = %q, want blank padding above a centered popup", lines[0])
	}
}

func TestHelpKeyTogglesScreenAndRestoresPrevious(t *testing.T) {
	m := Model{keys: newKeyMap(), list: newTestList(), screen: screenList}

	newModel, _ := m.updateList(keyMsg("?"))
	m = newModel.(Model)
	if m.screen != screenHelp {
		t.Fatalf("screen = %v, want screenHelp", m.screen)
	}
	if m.prevScreen != screenList {
		t.Errorf("prevScreen = %v, want screenList", m.prevScreen)
	}

	newModel, _ = m.Update(keyMsg("x"))
	m = newModel.(Model)
	if m.screen != screenList {
		t.Errorf("screen after closing help = %v, want screenList", m.screen)
	}
}
