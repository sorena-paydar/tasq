package ui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/model"
	"github.com/sorena-paydar/tasq/internal/store"
)

// Model is tasq's root Bubble Tea model. Forms and the rest of the app's
// screens are wired in over subsequent commits.
type Model struct {
	list  list.Model
	store *store.Store
	theme Theme

	tasks []model.Task
	// err holds the most recent load/save error, surfaced as a status line
	// rather than crashing the program.
	err error
}

// New constructs the root Model backed by st. Tasks are loaded
// asynchronously in Init, so the list starts empty until the load
// completes.
func New(st *store.Store) Model {
	theme := DarkTheme
	l := list.New(nil, newTaskDelegate(theme), 0, 0)
	l.Title = "tasq"

	return Model{list: l, store: st, theme: theme}
}

// tasksLoadedMsg reports the result of loading tasks from the store.
type tasksLoadedMsg struct {
	tasks []model.Task
	err   error
}

func (m Model) Init() tea.Cmd {
	return m.loadTasks
}

func (m Model) loadTasks() tea.Msg {
	tasks, err := m.store.Load()
	return tasksLoadedMsg{tasks: tasks, err: err}
}

// setItems rebuilds the list's items from m.tasks. Filtering and sorting
// are layered on in later commits; for now this just reflects load order.
func (m *Model) setItems() {
	items := make([]list.Item, len(m.tasks))
	for i, t := range m.tasks {
		items[i] = taskItem{t}
	}
	m.list.SetItems(items)
}
