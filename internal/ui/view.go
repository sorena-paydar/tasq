package ui

import "fmt"

func (m Model) View() string {
	var body string
	switch m.screen {
	case screenForm:
		body = m.form.View(m.styles)
	case screenConfirmDelete:
		body = m.confirmDeleteView()
	default:
		body = m.list.View() + "\n" + m.styles.Dim.Render(fmt.Sprintf("sort: %s (s to change)", m.sort))
	}

	if m.err != nil {
		return fmt.Sprintf("tasq: %v\n\n%s", m.err, body)
	}
	return body
}

func (m Model) confirmDeleteView() string {
	title := "this task"
	if i := m.taskIndex(m.deleteTargetID); i >= 0 {
		title = fmt.Sprintf("%q", m.tasks[i].Title)
	}
	return m.styles.Overdue.Render(fmt.Sprintf("Delete %s?", title)) + "\n\ny: confirm · n/esc: cancel"
}
