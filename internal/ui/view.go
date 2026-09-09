package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Frame geometry: the outer box is a rounded border (1 column/row per
// side) with 1 column of padding per side, drawn by hand in
// renderTitledBox (rather than via lipgloss's own Border()+Width()) so
// the app name can be spliced directly into the top border line instead
// of rendered as a separate row inside the content. Two different widths
// matter here:
//   - frameBoxSize: the box size *excluding* the border's own corner/edge
//     characters — border chars are added on top of it.
//   - frameContentSize: the actual text budget inside the padding, which
//     is what list.SetSize, cmdBar.Width, and the status line's truncation
//     must respect. Always frameBoxSize - framePaddingOverhead. Getting
//     this distinction wrong doesn't error or panic — it just makes
//     content sized to the wrong number 2 cells too wide, silently
//     wrapping in a way that goes unnoticed until something long enough
//     triggers it (as happened once already — see
//     TestRenderFrameLinesAllMatchTerminalWidth).
const (
	frameBorderOverhead  = 2 // left+right border, added on top of frameBoxSize
	framePaddingOverhead = 2 // left+right padding, inside frameBoxSize
)

// frameTitle is the app name spliced into the outer frame's top border.
const frameTitle = "✦ tasq"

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
// status line, a divider, and the persistent command bar.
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

// frameBoxSize returns the outer box's size, excluding the border
// characters themselves (see renderTitledBox), sized to fill the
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

// renderFrame wraps content in tasq's outer rounded border with the app
// name spliced into the top border line, sized to fill the terminal.
func (m Model) renderFrame(content string) string {
	w, h := m.frameBoxSize()
	return renderTitledBox(frameTitle, content, w, h, m.styles.FrameBorder, m.styles.FrameTitle)
}

// renderTitledBox draws content inside a rounded border box. boxW/boxH
// (as returned by frameBoxSize) exclude the border characters — the
// rendered box ends up boxW+2 columns by boxH+2 rows — with 1 column of
// padding inside the border on each side and title spliced directly into
// the top border line, e.g. "╭─ ✦ tasq ─────╮", instead of as a separate
// row inside the content.
func renderTitledBox(title, content string, boxW, boxH int, borderStyle, titleStyle lipgloss.Style) string {
	contentW := max(0, boxW-framePaddingOverhead)

	var b strings.Builder

	styledTitle := " " + titleStyle.Render(title) + " "
	fillW := max(0, boxW-lipgloss.Width(styledTitle))
	b.WriteString(borderStyle.Render("╭") + styledTitle + borderStyle.Render(strings.Repeat("─", fillW)) + borderStyle.Render("╮"))

	lines := strings.Split(content, "\n")
	for i := 0; i < boxH; i++ {
		var line string
		if i < len(lines) {
			line = lines[i]
		}
		if w := lipgloss.Width(line); w < contentW {
			line += strings.Repeat(" ", contentW-w)
		}
		b.WriteString("\n")
		b.WriteString(borderStyle.Render("│") + " " + line + " " + borderStyle.Render("│"))
	}

	b.WriteString("\n")
	b.WriteString(borderStyle.Render("╰" + strings.Repeat("─", boxW) + "╯"))
	return b.String()
}

// sectionDivider renders a full-width "── Label ──────" rule used to
// separate parts of a screen (e.g. Notes from Subtasks on the detail
// screen). An empty label renders a plain rule.
func sectionDivider(label string, width int, styles Styles) string {
	width = max(0, width)
	if label == "" {
		return styles.SectionRule.Render(strings.Repeat("─", width))
	}
	styledLabel := " " + styles.SectionHeader.Render(label) + " "
	remaining := max(0, width-lipgloss.Width(styledLabel)-1)
	return styles.SectionRule.Render("─") + styledLabel + styles.SectionRule.Render(strings.Repeat("─", remaining))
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
	innerW, _ := m.frameContentSize()
	return m.detail.View(m.tasks[i], m.styles, innerW)
}

func (m Model) confirmDeleteView() string {
	title := "this task"
	if i := m.taskIndex(m.deleteTargetID); i >= 0 {
		title = fmt.Sprintf("%q", m.tasks[i].Title)
	}
	return m.styles.Overdue.Render(fmt.Sprintf("Delete %s?", title)) + "\n\ny: confirm · n/esc: cancel"
}
