package ui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/config"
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
	screenHelp
)

// Model is tasq's root Bubble Tea model.
type Model struct {
	list       list.Model
	store      *store.Store
	configPath string
	theme      Theme
	themeIdx   int
	styles     Styles
	keys       keyMap

	screen screen
	// prevScreen is where screenHelp returns to on any key press; help is
	// only ever opened from the list screen in v1, but tracking this
	// explicitly (rather than hardcoding screenList) keeps that assumption
	// from being silently baked in.
	prevScreen screen
	form       formModel
	detail     detailModel
	// deleteTargetID is the task awaiting confirmation on screenConfirmDelete.
	deleteTargetID string
	// sort is the active display order for the list screen.
	sort model.SortMode
	// filter selects which tasks are visible on the list screen; project/tag
	// cycle via keybindings.
	filter model.FilterOptions

	tasks []model.Task
	// err holds the most recent load/save/validation error, surfaced as a
	// status line rather than crashing the program.
	err error

	// width and height are the terminal's current size (from the last
	// tea.WindowSizeMsg), used to size the outer frame border (see
	// renderFrame) so it always spans the full terminal.
	width, height int
}

// New constructs the root Model backed by st, seeded from cfg (the active
// theme, default sort mode, and show-done preference). Tasks are loaded
// asynchronously in Init, so the list starts empty until the load
// completes. configPath is where theme/sort/show-done changes are
// persisted back to.
func New(st *store.Store, cfg config.Config, configPath string) Model {
	themeIdx := themeIndexByName(cfg.Theme)
	theme := Themes[themeIdx]

	l := list.New(nil, newTaskDelegate(theme), 0, 0)
	l.Title = "tasq"
	applyListChrome(&l, theme)

	return Model{
		list:       l,
		store:      st,
		configPath: configPath,
		theme:      theme,
		themeIdx:   themeIdx,
		styles:     NewStyles(theme),
		keys:       newKeyMap(),
		screen:     screenList,
		sort:       cfg.DefaultSort,
		filter:     model.FilterOptions{ShowDone: cfg.ShowDone},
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

// configSavedMsg reports the result of persisting settings (theme, sort,
// show-done) to the config file.
type configSavedMsg struct {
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

// saveConfig persists the current theme, sort mode, and show-done setting.
func (m Model) saveConfig() tea.Msg {
	cfg := config.Config{
		Theme:       m.theme.Name,
		DefaultSort: m.sort,
		ShowDone:    m.filter.ShowDone,
	}
	return configSavedMsg{err: config.Save(m.configPath, cfg)}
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
