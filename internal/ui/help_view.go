package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

// helpCategory groups related keybindings for the help popup.
type helpCategory struct {
	label    string
	bindings []key.Binding
}

// helpCategories returns every keybinding tasq documents, grouped for the
// help popup — tasq's own app-level bindings first, then list.Model's own
// navigation/search/quit bindings, so the popup documents every key that
// actually does something on the list screen, not just the app-level
// additions.
func (m Model) helpCategories() []helpCategory {
	k, l := m.keys, m.list.KeyMap
	return []helpCategory{
		{"Tasks", []key.Binding{k.New, k.Edit, k.Delete, k.Toggle, k.Detail}},
		{"Organize", []key.Binding{k.Sort, k.Filter, k.FilterTag, k.Theme}},
		{"Browse", []key.Binding{l.CursorUp, l.CursorDown, l.GoToStart, l.GoToEnd, l.Filter, l.ClearFilter}},
		{"App", []key.Binding{k.Help, l.Quit, l.ForceQuit}},
	}
}

// helpView renders the full keybinding list as a small, centered popup —
// rather than replacing the whole screen with it — so it reads like a
// dialog dropped in over the list rather than a separate full-screen mode.
// Categories are laid out in two columns specifically to keep the popup
// short: one long vertical list of every binding would take up most of
// the screen on a typical terminal, undermining the "small dialog" look.
func (m Model) helpView() string {
	categories := m.helpCategories()

	keyColWidth := 0
	for _, cat := range categories {
		for _, kb := range cat.bindings {
			if kb.Enabled() {
				keyColWidth = max(keyColWidth, lipgloss.Width(kb.Help().Key))
			}
		}
	}

	renderCategory := func(cat helpCategory) string {
		var b strings.Builder
		b.WriteString(m.styles.SectionHeader.Render(cat.label))
		for _, kb := range cat.bindings {
			if !kb.Enabled() {
				continue
			}
			h := kb.Help()
			key := m.styles.Selected.Render(padRight(h.Key, keyColWidth))
			fmt.Fprintf(&b, "\n%s  %s", key, m.styles.Dim.Render(h.Desc))
		}
		return b.String()
	}

	left := renderCategory(categories[0]) + "\n\n" + renderCategory(categories[1])
	right := renderCategory(categories[2]) + "\n\n" + renderCategory(categories[3])
	columns := lipgloss.JoinHorizontal(lipgloss.Top, left, "    ", right)
	content := columns + "\n\n" + m.styles.Dim.Render("press any key to close")

	lineW := 0
	for _, line := range strings.Split(content, "\n") {
		lineW = max(lineW, lipgloss.Width(line))
	}
	contentLines := strings.Count(content, "\n") + 1

	outerW, outerH := m.frameContentSize()
	popupW := min(lineW+framePaddingOverhead, max(0, outerW-frameBorderOverhead))
	popupH := min(contentLines, max(0, outerH-frameBorderOverhead))

	popup := renderTitledBox("Keybindings", content, popupW, popupH, m.styles.FrameBorder, m.styles.FrameTitle)
	return lipgloss.Place(outerW, outerH, lipgloss.Center, lipgloss.Center, popup)
}

// padRight pads s with spaces to width, measuring width the same way
// lipgloss does (so it stays correct for any multi-byte runes a key's
// help text might contain, e.g. "↑/k").
func padRight(s string, width int) string {
	if w := lipgloss.Width(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}
