package ui

import "fmt"

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("tasq: %v\n\n%s", m.err, m.list.View())
	}
	return m.list.View()
}
