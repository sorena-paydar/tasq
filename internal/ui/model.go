package ui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/model"
	"github.com/sorena-paydar/tasq/internal/store"
)

// screen identifies which of tasq's screens is currently active.
type screen int

const (
	screenList screen = iota
	screenForm
	screenConfirmDelete
	screenDetail
)

// Model is tasq's root Bubble Tea model. Editing, deletion, and the rest
// of the app's screens are wired in over subsequent commits.
type Model struct {
	list   list.Model
	store  *store.Store
	theme  Theme
	styles Styles
	keys   keyMap

	screen screen
	form   formModel
	detail detailModel
	// deleteTargetID is the task awaiting confirmation on screenConfirmDelete.
	deleteTargetID string
	// sort is the active display order for the list screen; model.SortByCreated
	// (the zero value) is the default.
	sort model.SortMode
	// filter selects which tasks are visible on the list screen; project/tag
	// cycle via keybindings, ShowDone defaults to true so completed tasks
	// stay visible (struck through) unless the user hides them.
	filter model.FilterOptions

	tasks []model.Task
	// err holds the most recent load/save/validation error, surfaced as a
	// status line rather than crashing the program.
	err error
}

// New constructs the root Model backed by st. Tasks are loaded
// asynchronously in Init, so the list starts empty until the load
// completes.
func New(st *store.Store) Model {
	theme := DarkTheme
	l := list.New(nil, newTaskDelegate(theme), 0, 0)
	l.Title = "tasq"

	return Model{
		list:   l,
		store:  st,
		theme:  theme,
		styles: NewStyles(theme),
		keys:   newKeyMap(),
		screen: screenList,
		filter: model.FilterOptions{ShowDone: true},
	}
}

// tasksLoadedMsg reports the result of loading tasks from the store.
type tasksLoadedMsg struct {
	tasks []model.Task
	err   error
}

// tasksSavedMsg reports the result of persisting tasks to the store.
type tasksSavedMsg struct {
	err error
}

func (m Model) Init() tea.Cmd {
	return m.loadTasks
}

func (m Model) loadTasks() tea.Msg {
	tasks, err := m.store.Load()
	return tasksLoadedMsg{tasks: tasks, err: err}
}

func (m Model) saveTasks() tea.Msg {
	return tasksSavedMsg{err: m.store.Save(m.tasks)}
}

// selectedTask returns the task backing the list's currently highlighted
// row, if any.
func (m Model) selectedTask() (model.Task, bool) {
	item, ok := m.list.SelectedItem().(taskItem)
	if !ok {
		return model.Task{}, false
	}
	return item.Task, true
}

// taskIndex returns the index of the task with the given ID in m.tasks, or
// -1 if it's not found (e.g. it was deleted from elsewhere between an
// action being queued and applied).
func (m Model) taskIndex(id string) int {
	for i, t := range m.tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}
