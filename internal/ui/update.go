package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// list.Model's own Update already handles "q" and "ctrl+c" (quit /
	// force-quit) via its default KeyMap, so no explicit quit handling is
	// needed here yet. Later commits will intercept app-level keys (n, e,
	// d, ...) before falling through to m.list.Update.
	if wsm, ok := msg.(tea.WindowSizeMsg); ok {
		m.list.SetSize(wsm.Width, wsm.Height)
		return m, nil
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}
