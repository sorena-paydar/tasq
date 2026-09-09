package ui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
)

// helpKeyMap merges tasq's own app-level keybindings with the ones
// list.Model already binds itself (nav, filter, quit), so the help
// overlay documents every key that actually does something on the list
// screen — not just the app-level additions.
type helpKeyMap struct {
	app  keyMap
	list list.KeyMap
}

// ShortHelp returns the app-level bindings shown in the one-line status
// help; list.Model's own bindings (nav/filter/quit) are common enough not
// to need repeating there.
func (h helpKeyMap) ShortHelp() []key.Binding {
	return h.app.ShortHelp()
}

// FullHelp groups app-level bindings first, then list.Model's own
// browsing/filtering/quitting bindings, for the '?' overlay.
func (h helpKeyMap) FullHelp() [][]key.Binding {
	cols := h.app.FullHelp()
	cols = append(cols,
		[]key.Binding{h.list.CursorUp, h.list.CursorDown, h.list.GoToStart, h.list.GoToEnd},
		[]key.Binding{h.list.Filter, h.list.ClearFilter},
		[]key.Binding{h.list.Quit, h.list.ForceQuit},
	)
	return cols
}

// newHelpKeyMap builds the merged keymap the help overlay renders.
func (m Model) newHelpKeyMap() helpKeyMap {
	return helpKeyMap{app: m.keys, list: m.list.KeyMap}
}

// helpView renders the full help overlay.
func (m Model) helpView() string {
	hv := help.New()
	hv.ShowAll = true
	// Without this, FullHelpView doesn't wrap or truncate at all — a wide
	// enough set of columns would render a line wider than the frame,
	// breaking the border's alignment on just that row. Width tells it to
	// drop trailing columns (with an ellipsis) instead once it would
	// overflow, which is the library's own built-in fix for exactly this.
	innerW, _ := m.frameContentSize()
	hv.Width = innerW

	return m.styles.Title.Render("tasq — keybindings") + "\n\n" +
		hv.View(m.newHelpKeyMap()) + "\n\n" +
		m.styles.Dim.Render("press any key to close")
}
