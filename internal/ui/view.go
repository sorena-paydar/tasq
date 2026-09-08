package ui

import "fmt"

// Frame overhead: Styles.Frame's rounded border consumes 1 column/row on
// each side, plus 1 column of horizontal padding on each side.
const (
	frameHorizontalOverhead = 4 // left+right border (2) + left+right padding (2)
	frameVerticalOverhead   = 2 // top+bottom border
)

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
		body = m.list.View() + "\n" + m.styles.Dim.Render(m.statusLine())
	}

	if m.err != nil {
		body = fmt.Sprintf("tasq: %v\n\n%s", m.err, body)
	}

	return m.renderFrame(body)
}

// frameContentSize returns the content area available inside the outer
// frame border, given the terminal's current size (m.width/m.height, from
// the last tea.WindowSizeMsg).
func (m Model) frameContentSize() (width, height int) {
	return max(0, m.width-frameHorizontalOverhead), max(0, m.height-frameVerticalOverhead)
}

// renderFrame wraps content in tasq's outer rounded, accent-colored
// border, sized to fill the terminal — the Claude-Code-style boxed panel
// every screen renders inside of.
func (m Model) renderFrame(content string) string {
	w, h := m.frameContentSize()
	return m.styles.Frame.Width(w).Height(h).Render(content)
}

// statusLine summarizes the active sort mode and any project/tag filter.
func (m Model) statusLine() string {
	line := "n new task"
	line += fmt.Sprintf("  ·  sort: %s (s)", m.sort)
	if m.filter.Project != "" {
		line += fmt.Sprintf("  ·  project: %s (f)", m.filter.Project)
	} else {
		line += "  ·  project: all (f)"
	}
	if m.filter.Tag != "" {
		line += fmt.Sprintf("  ·  tag: %s (F)", m.filter.Tag)
	} else {
		line += "  ·  tag: all (F)"
	}
	return line + "  ·  ? help"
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
