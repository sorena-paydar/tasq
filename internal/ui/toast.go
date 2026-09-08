package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// toastDuration is how long a toast stays visible before auto-clearing.
const toastDuration = 2 * time.Second

// toastClearMsg asks to clear the toast, but only if gen still matches
// Model.toastGen — otherwise a newer toast shown after this one was
// scheduled would get clobbered by the older timer firing late.
type toastClearMsg struct{ gen int }

// showToast sets text as the current toast and returns a command that
// clears it after toastDuration (unless superseded by a newer toast in
// the meantime). Called as m.showToast(...) on an addressable local
// Model value — see e.g. submitForm — so the pointer receiver mutates
// that value in place before it's returned.
func (m *Model) showToast(text string) tea.Cmd {
	m.toastGen++
	m.toast = text
	gen := m.toastGen
	return tea.Tick(toastDuration, func(time.Time) tea.Msg {
		return toastClearMsg{gen: gen}
	})
}
