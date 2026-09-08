package ui

import "github.com/charmbracelet/bubbles/key"

// keyMap holds tasq's app-level keybindings — the ones layered on top of
// list.Model's own navigation/filter/quit bindings, which are used as-is.
type keyMap struct {
	New        key.Binding
	Edit       key.Binding
	Delete     key.Binding
	Toggle     key.Binding
	Detail     key.Binding
	Sort       key.Binding
	Filter     key.Binding
	FilterTag  key.Binding
	Theme      key.Binding
	Help       key.Binding
	CommandBar key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		New: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "new task"),
		),
		Edit: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "edit task"),
		),
		Delete: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "delete task"),
		),
		Toggle: key.NewBinding(
			key.WithKeys(" ", "enter"),
			key.WithHelp("space/enter", "toggle done"),
		),
		Detail: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "subtasks & notes"),
		),
		Sort: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "cycle sort"),
		),
		Filter: key.NewBinding(
			key.WithKeys("f"),
			key.WithHelp("f", "cycle project filter"),
		),
		FilterTag: key.NewBinding(
			key.WithKeys("F"),
			key.WithHelp("F", "cycle tag filter"),
		),
		Theme: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "cycle theme"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "toggle help"),
		),
		CommandBar: key.NewBinding(
			key.WithKeys(":"),
			key.WithHelp(":", "command bar (/create, /edit, ...)"),
		),
	}
}

// ShortHelp returns keybindings to show in a one-line mini help view.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.New, k.Edit, k.Delete, k.Toggle, k.CommandBar, k.Help}
}

// FullHelp returns keybindings grouped into columns for a full help view.
func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.New, k.Edit, k.Delete, k.Toggle},
		{k.Detail, k.Sort, k.Filter, k.FilterTag},
		{k.Theme, k.Help, k.CommandBar},
	}
}
