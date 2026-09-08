package ui

import "fmt"

func (m Model) View() string {
	body := m.list.View()
	if m.screen == screenForm {
		body = m.form.View(m.styles)
	}

	if m.err != nil {
		return fmt.Sprintf("tasq: %v\n\n%s", m.err, body)
	}
	return body
}
