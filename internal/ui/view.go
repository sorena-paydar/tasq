package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Frame geometry: Styles.Frame draws a rounded border (1 column/row per
// side) with 1 column of horizontal padding per side. lipgloss's Width()/
// Height() set the box's OUTER size *including* that padding — padding is
// carved out of the budget you pass in, not added on top of it — so two
// different numbers matter here:
//   - frameBoxSize: what to pass to .Width()/.Height() so the rendered box
//     (border included) exactly fills the terminal.
//   - frameContentSize: the actual text budget inside the padding, which
//     is what list.SetSize, cmdBar.Width, and the status line's truncation
//     must respect. Getting this distinction wrong doesn't error or panic
//     — it just makes any content sized to frameBoxSize's numbers 2 cells
//     too wide, silently wrapping in a way that goes unnoticed until
//     something long enough triggers it.
const (
	frameBorderOverhead  = 2 // left+right border, consumed by Width()/Height()
	framePaddingOverhead = 2 // left+right padding, ALSO consumed by Width() (no vertical padding, so Height() has none)
)

// listBottomChromeHeight is the number of lines the list screen renders
// below m.list.View() itself: a toast line, the status line, a divider
// rule, and the persistent command bar. Each of those four must always
// render as exactly one terminal line — see listView, which truncates the
// status line and renders the toast line even when empty (a blank line)
// to guarantee that — or this budget (and list.SetSize, which reserves
// exactly this much room) silently goes out of sync with what's actually
// on screen.
const listBottomChromeHeight = 4

func (m Model) View() string {
	var body string
	switch m.screen {
	case screenForm:
		body = m.form.View(m.styles)
	case screenConfirmDelete:
		body = m.confirmDeleteView()
	case screenDetail:
		body = m.detailView()
	case screenHelp:
		body = m.helpView()
	default:
		body = m.listView()
	}

	if m.err != nil {
		body = fmt.Sprintf("tasq: %v\n\n%s", m.err, body)
	}

	return m.renderFrame(body)
}

// listView renders the task list plus its bottom chrome: a toast line, a
// status line, a divider, and the persistent command bar — tasq's answer
// to Claude Code's own always-present prompt.
func (m Model) listView() string {
	innerW, _ := m.frameContentSize()
	// The status line's content is dynamic (sort mode, filenames-shaped
	// project/tag names) and otherwise has no hard length limit, so it's
	// truncated defensively to one line — a wrapped second line would
	// silently throw off listBottomChromeHeight's fixed budget and push
	// the command bar (or the frame's own bottom border) out of place.
	status := ansi.Truncate(m.statusLine(), max(0, innerW), "…")
	divider := strings.Repeat("─", max(0, innerW))
	// Rendered even when empty (as a blank line) so the toast doesn't
	// change how many lines listView produces — see listBottomChromeHeight.
	toast := m.styles.Success.Render(ansi.Truncate(m.toast, max(0, innerW), "…"))
	return m.list.View() + "\n" +
		toast + "\n" +
		m.styles.Dim.Render(status) + "\n" +
		m.styles.Dim.Render(divider) + "\n" +
		m.cmdBar.View()
}

// frameBoxSize returns the size to pass to Styles.Frame's Width()/
// Height() so the rendered box (border included) exactly fills the
// terminal's current size (m.width/m.height, from the last
// tea.WindowSizeMsg).
func (m Model) frameBoxSize() (width, height int) {
	return max(0, m.width-frameBorderOverhead), max(0, m.height-frameBorderOverhead)
}

// frameContentSize returns the actual text budget available inside the
// frame's border and padding — what list.SetSize, cmdBar.Width, and any
// manual line-truncation must be sized to. Always <= frameBoxSize.
func (m Model) frameContentSize() (width, height int) {
	boxW, boxH := m.frameBoxSize()
	return max(0, boxW-framePaddingOverhead), boxH // no vertical padding
}

// renderFrame wraps content in tasq's outer rounded, accent-colored
// border, sized to fill the terminal — the Claude-Code-style boxed panel
// every screen renders inside of.
func (m Model) renderFrame(content string) string {
	w, h := m.frameBoxSize()
	return m.styles.Frame.Width(w).Height(h).Render(content)
}

// statusLine summarizes the active sort mode, project/tag filter, and how
// to reach the command bar and help — most useful info first, since
// listView truncates this on narrow terminals.
func (m Model) statusLine() string {
	line := fmt.Sprintf("sort: %s (s)", m.sort)
	if m.filter.Project != "" {
		line += fmt.Sprintf(" · project: %s (f)", m.filter.Project)
	} else {
		line += " · project: all (f)"
	}
	if m.filter.Tag != "" {
		line += fmt.Sprintf(" · tag: %s (F)", m.filter.Tag)
	} else {
		line += " · tag: all (F)"
	}
	return line + " · n new · ? help"
}

func (m Model) detailView() string {
	i := m.taskIndex(m.detail.taskID)
	if i < 0 {
		return "task not found"
	}
	return m.detail.View(m.tasks[i], m.styles)
}

func (m Model) confirmDeleteView() string {
	title := "this task"
	if i := m.taskIndex(m.deleteTargetID); i >= 0 {
		title = fmt.Sprintf("%q", m.tasks[i].Title)
	}
	return m.styles.Overdue.Render(fmt.Sprintf("Delete %s?", title)) + "\n\ny: confirm · n/esc: cancel"
}
