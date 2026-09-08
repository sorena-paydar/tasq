package ui

import (
	"testing"

	"github.com/charmbracelet/bubbles/key"
)

func TestHelpKeyMapFullHelpIncludesListAndAppBindings(t *testing.T) {
	m := Model{keys: newKeyMap(), list: newTestList()}
	hk := m.newHelpKeyMap()

	all := flattenBindings(hk.FullHelp())
	wantHelps := []string{"n", "e", "d", "space/enter", "?", "↑/k", "↓/j", "/"}
	for _, want := range wantHelps {
		if !containsBindingKey(all, want) {
			t.Errorf("FullHelp() missing a binding with help key %q", want)
		}
	}
}

func flattenBindings(cols [][]key.Binding) []key.Binding {
	var all []key.Binding
	for _, col := range cols {
		all = append(all, col...)
	}
	return all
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
