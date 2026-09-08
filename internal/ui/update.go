package ui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
		return m, nil

	case tasksLoadedMsg:
		m.err = msg.err
		if msg.tasks != nil {
			m.tasks = msg.tasks
		}
		m.rebuildItems()
		return m, nil

	case tasksSavedMsg:
		m.err = msg.err
		return m, nil

	case tea.KeyMsg:
		switch m.screen {
		case screenForm:
			return m.updateForm(msg)
		case screenConfirmDelete:
			return m.updateConfirmDelete(msg)
		default:
			return m.updateList(msg)
		}
	}

	var cmd tea.Cmd
	if m.screen == screenForm {
		cmd = m.form.Update(msg)
	} else {
		m.list, cmd = m.list.Update(msg)
	}
	return m, cmd
}

// updateList handles key messages while the list screen is active.
// list.Model's own KeyMap already handles quit/force-quit, nav, and
// filtering; app-level keys are only intercepted while the user isn't
// actively typing into the fuzzy filter.
func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.list.FilterState() != list.Filtering {
		switch {
		case key.Matches(msg, m.keys.New):
			m.form = newFormModel()
			m.screen = screenForm
			m.err = nil
			return m, nil

		case key.Matches(msg, m.keys.Edit):
			if task, ok := m.selectedTask(); ok {
				m.form = newEditFormModel(task)
				m.screen = screenForm
				m.err = nil
			}
			return m, nil

		case key.Matches(msg, m.keys.Delete):
			if task, ok := m.selectedTask(); ok {
				m.deleteTargetID = task.ID
				m.screen = screenConfirmDelete
				m.err = nil
			}
			return m, nil

		case key.Matches(msg, m.keys.Toggle):
			if task, ok := m.selectedTask(); ok {
				if i := m.taskIndex(task.ID); i >= 0 {
					m.tasks[i].Toggle()
					m.rebuildItems()
					return m, m.saveTasks
				}
			}
			return m, nil

		case key.Matches(msg, m.keys.Sort):
			m.sort = nextSortMode(m.sort)
			m.rebuildItems()
			return m, nil

		case key.Matches(msg, m.keys.Filter):
			m.filter.Project = nextFilterValue(distinctProjects(m.tasks), m.filter.Project)
			m.rebuildItems()
			return m, nil

		case key.Matches(msg, m.keys.FilterTag):
			m.filter.Tag = nextFilterValue(distinctTags(m.tasks), m.filter.Tag)
			m.rebuildItems()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// updateForm handles key messages while the add/edit form is active.
func (m Model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenList
		m.err = nil
		return m, nil

	case "ctrl+s":
		task, err := m.form.Build()
		if err != nil {
			m.err = err
			return m, nil
		}
		if i := m.taskIndex(task.ID); i >= 0 {
			m.tasks[i] = task
		} else {
			m.tasks = append(m.tasks, task)
		}
		m.rebuildItems()
		m.screen = screenList
		m.err = nil
		return m, m.saveTasks
	}

	cmd := m.form.Update(msg)
	return m, cmd
}

// updateConfirmDelete handles key messages while the delete confirmation
// prompt is active.
func (m Model) updateConfirmDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "enter":
		if i := m.taskIndex(m.deleteTargetID); i >= 0 {
			m.tasks = append(m.tasks[:i], m.tasks[i+1:]...)
			m.rebuildItems()
			m.deleteTargetID = ""
			m.screen = screenList
			return m, m.saveTasks
		}
		m.deleteTargetID = ""
		m.screen = screenList
		return m, nil

	case "n", "esc":
		m.deleteTargetID = ""
		m.screen = screenList
		return m, nil
	}
	return m, nil
}
