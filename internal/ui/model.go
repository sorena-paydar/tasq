package ui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/config"
	"github.com/sorena-paydar/tasq/internal/history"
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
	// cmdBar is the persistent Claude-Code-style command input pinned to
	// the bottom of the list screen. It's always focused and ready to
	// type into — no activation key needed, matching Claude Code's own
	// prompt — so "is it empty" (not Focused()) is what updateList checks
	// to decide whether single-key shortcuts fire or a key gets typed.
	cmdBar textinput.Model
	// historyPath is where cmdHistory is persisted (like a real shell's
	// ~/.bash_history). cmdHistory is oldest-first; historyIdx is -1 while
	// live-typing, or an index into cmdHistory while ↑/↓ are recalling a
	// past command, in which case historyDraft holds what was being typed
	// before recall started, restored when ↓ passes the newest entry.
	historyPath  string
	cmdHistory   []string
	historyIdx   int
	historyDraft string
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
	// toast is a transient success message ("✓ Task created") shown for
	// toastDuration; toastGen guards against a stale clear timer
	// clobbering a newer toast — see showToast.
	toast    string
	toastGen int

	// width and height are the terminal's current size (from the last
	// tea.WindowSizeMsg), used to size the outer frame border (see
	// renderFrame) so it always spans the full terminal.
	width, height int
}

// New constructs the root Model backed by st, seeded from cfg (the active
// theme, default sort mode, and show-done preference) and hist (past
// command bar commands, recalled with ↑/↓). Tasks are loaded
// asynchronously in Init, so the list starts empty until the load
// completes. configPath/historyPath are where changes are persisted back
// to.
func New(st *store.Store, cfg config.Config, configPath string, hist history.History, historyPath string) Model {
	themeIdx := themeIndexByName(cfg.Theme)
	theme := Themes[themeIdx]

	l := list.New(nil, newTaskDelegate(theme), 0, 0)
	l.Title = "✦ tasq"
	applyListChrome(&l, theme)
	// Free "/" for the command bar (Claude Code uses it for slash
	// commands); list's own fuzzy search moves to ctrl+f instead.
	l.KeyMap.Filter = key.NewBinding(
		key.WithKeys("ctrl+f"),
		key.WithHelp("ctrl+f", "search"),
	)

	cmdBar := textinput.New()
	cmdBar.Prompt = "> "
	cmdBar.Placeholder = "/create, /edit, /delete, /toggle, /sort, /theme, /help — or just start typing"
	cmdBar.Focus()

	return Model{
		list:        l,
		store:       st,
		configPath:  configPath,
		theme:       theme,
		themeIdx:    themeIdx,
		styles:      NewStyles(theme),
		keys:        newKeyMap(),
		screen:      screenList,
		sort:        cfg.DefaultSort,
		filter:      model.FilterOptions{ShowDone: cfg.ShowDone},
		cmdBar:      cmdBar,
		historyPath: historyPath,
		cmdHistory:  hist.Commands,
		historyIdx:  -1,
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

// historySavedMsg reports the result of persisting command history.
type historySavedMsg struct {
	err error
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadTasks, textinput.Blink)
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

// saveHistory persists the command bar's command history.
func (m Model) saveHistory() tea.Msg {
	return historySavedMsg{err: history.Save(m.historyPath, history.History{Commands: m.cmdHistory})}
}

// recordCommand appends cmd to history (skipping blanks and immediate
// duplicates — see history.Append), exits history-browsing mode, and
// returns a command to persist it. Called once a command bar command has
// actually run, mirroring a real shell recording it to ~/.bash_history.
func (m Model) recordCommand(cmd string) (Model, tea.Cmd) {
	m.cmdHistory = history.Append(m.cmdHistory, cmd)
	m.resetHistoryBrowsing()
	return m, m.saveHistory
}

// historyPrev recalls the previous (older) command into the bar — like a
// real shell's up arrow — saving whatever was being typed as a draft the
// first time it's invoked, so it can be restored by historyNext.
func (m Model) historyPrev() Model {
	if len(m.cmdHistory) == 0 {
		return m
	}
	if m.historyIdx == -1 {
		m.historyDraft = m.cmdBar.Value()
		m.historyIdx = len(m.cmdHistory) - 1
	} else if m.historyIdx > 0 {
		m.historyIdx--
	}
	m.cmdBar.SetValue(m.cmdHistory[m.historyIdx])
	m.cmdBar.CursorEnd()
	return m
}

// historyNext moves forward (newer) through history — a real shell's down
// arrow — restoring the pre-recall draft once it passes the newest entry.
// A no-op while not currently browsing history.
func (m Model) historyNext() Model {
	if m.historyIdx == -1 {
		return m
	}
	if m.historyIdx < len(m.cmdHistory)-1 {
		m.historyIdx++
		m.cmdBar.SetValue(m.cmdHistory[m.historyIdx])
	} else {
		m.historyIdx = -1
		m.cmdBar.SetValue(m.historyDraft)
		m.historyDraft = ""
	}
	m.cmdBar.CursorEnd()
	return m
}

// resetHistoryBrowsing exits history-recall mode without changing the
// bar's current text — called whenever the user types or the bar is
// cleared/submitted, so the next ↑ starts a fresh recall from scratch
// rather than continuing a stale one.
func (m *Model) resetHistoryBrowsing() {
	m.historyIdx = -1
	m.historyDraft = ""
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

// The following actions are each reachable two ways — a single-key
// shortcut and a "/command" typed into the command bar (see
// updateList/runCommand) — so they live here once and both entry points
// call the same method, rather than duplicating the logic.

// startNewTask opens the form to create a new task.
func (m Model) startNewTask() Model {
	m.form = newFormModel()
	m.screen = screenForm
	m.err = nil
	return m
}

// startEditSelected opens the form to edit the selected task, if any.
func (m Model) startEditSelected() Model {
	if task, ok := m.selectedTask(); ok {
		m.form = newEditFormModel(task)
		m.screen = screenForm
		m.err = nil
	}
	return m
}

// startDeleteSelected opens the delete-confirmation screen for the
// selected task, if any.
func (m Model) startDeleteSelected() Model {
	if task, ok := m.selectedTask(); ok {
		m.deleteTargetID = task.ID
		m.screen = screenConfirmDelete
		m.err = nil
	}
	return m
}

// toggleSelected toggles Done on the selected task, if any, returning a
// command to persist the change and show a toast when it did.
func (m Model) toggleSelected() (Model, tea.Cmd) {
	task, ok := m.selectedTask()
	if !ok {
		return m, nil
	}
	i := m.taskIndex(task.ID)
	if i < 0 {
		return m, nil
	}
	m.tasks[i].Toggle()
	m.rebuildItems()

	text := "○ Marked not done"
	if m.tasks[i].Done {
		text = "✓ Marked done"
	}
	toastCmd := m.showToast(text)
	return m, tea.Batch(m.saveTasks, toastCmd)
}

// cycleSort advances to the next sort mode and refreshes the list.
func (m Model) cycleSort() Model {
	m.sort = nextSortMode(m.sort)
	m.rebuildItems()
	return m
}

// cycleTheme advances to the next theme, re-derives every theme-dependent
// style, and returns a command to persist the choice and show a toast.
func (m Model) cycleTheme() (Model, tea.Cmd) {
	m.themeIdx = (m.themeIdx + 1) % len(Themes)
	m.theme = Themes[m.themeIdx]
	m.styles = NewStyles(m.theme)
	m.list.SetDelegate(newTaskDelegate(m.theme))
	applyListChrome(&m.list, m.theme)
	toastCmd := m.showToast("✦ Theme: " + m.theme.Name)
	return m, tea.Batch(m.saveConfig, toastCmd)
}

// openHelp opens the help overlay, remembering the current screen so it
// can return there on close.
func (m Model) openHelp() Model {
	m.prevScreen = m.screen
	m.screen = screenHelp
	return m
}
