package ui

import "testing"

func TestShowToastSetsTextAndReturnsCmd(t *testing.T) {
	var m Model
	cmd := m.showToast("✓ Task created")

	if m.toast != "✓ Task created" {
		t.Errorf("toast = %q, want %q", m.toast, "✓ Task created")
	}
	if cmd == nil {
		t.Fatal("expected showToast to return a non-nil command")
	}
}

func TestToastClearMsgOnlyClearsMatchingGeneration(t *testing.T) {
	var m Model
	m.showToast("first")
	firstGen := m.toastGen

	newModel, _ := m.Update(toastClearMsg{gen: firstGen - 1}) // stale
	m = newModel.(Model)
	if m.toast != "first" {
		t.Errorf("a stale-generation clear cleared the toast: got %q, want %q", m.toast, "first")
	}

	newModel, _ = m.Update(toastClearMsg{gen: firstGen}) // current
	m = newModel.(Model)
	if m.toast != "" {
		t.Errorf("a current-generation clear left toast = %q, want cleared", m.toast)
	}
}

func TestNewerToastSupersedesOlderClearTimer(t *testing.T) {
	var m Model
	m.showToast("first")
	staleGen := m.toastGen

	m.showToast("second")

	newModel, _ := m.Update(toastClearMsg{gen: staleGen})
	m = newModel.(Model)
	if m.toast != "second" {
		t.Errorf("an old timer clobbered a newer toast: got %q, want %q", m.toast, "second")
	}
}
