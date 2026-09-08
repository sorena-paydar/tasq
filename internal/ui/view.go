package ui

import "fmt"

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
		return fmt.Sprintf("tasq: %v\n\n%s", m.err, body)
	}
	return body
}

// statusLine summarizes the active sort mode and any project/tag filter.
func (m Model) statusLine() string {
	line := fmt.Sprintf("sort: %s (s)", m.sort)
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
