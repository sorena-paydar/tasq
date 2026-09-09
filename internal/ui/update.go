package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		innerW, innerH := m.frameContentSize()
		// Reserve three lines under the list: the status line, a divider,
		// and the persistent command bar (see view.go's default case).
		m.list.SetSize(innerW, max(0, innerH-listBottomChromeHeight))
		// Without an explicit Width, textinput doesn't constrain its own
		// render width at all, so a long typed command (or the bar's own
		// placeholder hint) could grow the frame wider than the terminal.
		m.cmdBar.Width = max(0, innerW-len(m.cmdBar.Prompt)-1)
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

	case configSavedMsg:
		m.err = msg.err
		return m, nil

	case historySavedMsg:
		m.err = msg.err
		return m, nil

	case toastClearMsg:
		if msg.gen == m.toastGen {
			m.toast = ""
		}
		return m, nil

	case tea.KeyMsg:
		switch m.screen {
		case screenForm:
			return m.updateForm(msg)
		case screenConfirmDelete:
			return m.updateConfirmDelete(msg)
		case screenDetail:
			return m.updateDetail(msg)
		case screenHelp:
			// Any key closes the overlay and returns to whichever screen
			// was active before it opened.
			m.screen = m.prevScreen
			return m, nil
		default:
			return m.updateList(msg)
		}
	}

	var cmd1, cmd2 tea.Cmd
	switch {
	case m.screen == screenForm:
		cmd1 = m.form.Update(msg)
	case m.screen == screenDetail && m.detail.adding:
		m.detail.newSubtask, cmd1 = m.detail.newSubtask.Update(msg)
	case m.screen == screenList:
		// Both stay "live" for non-key messages (e.g. the cursor-blink
		// tick) regardless of which one keystrokes are currently going to.
		m.cmdBar, cmd1 = m.cmdBar.Update(msg)
		m.list, cmd2 = m.list.Update(msg)
	}
	return m, tea.Batch(cmd1, cmd2)
}

// updateList handles key messages while the list screen is active. The
// command bar has no separate "focus" step — it's always ready to type
// into, Claude-Code-style — so the rule is: while it's empty, a key that
// matches one of tasq's own shortcuts (or list.Model's search/quit) fires
// immediately; once it holds any text, every key goes into it until enter
// runs the command or esc clears it. ↑/↓ recall command history, like a
// real shell, rather than moving the list — pgup/pgdn/home/end and
// ctrl+c always work regardless, so paging and quitting never require
// clearing the bar first.
func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	if m.list.FilterState() == list.Filtering {
		// list.Model's own built-in fuzzy filter (ctrl+f) owns every key
		// until it's accepted or canceled.
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	switch msg.Type {
	case tea.KeyUp:
		return m.historyPrev(), nil
	case tea.KeyDown:
		return m.historyNext(), nil
	case tea.KeyPgUp, tea.KeyPgDown, tea.KeyHome, tea.KeyEnd:
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	if m.cmdBar.Value() == "" {
		switch {
		case key.Matches(msg, m.keys.New):
			return m.startNewTask(), nil

		case key.Matches(msg, m.keys.Edit):
			return m.startEditSelected(), nil

		case key.Matches(msg, m.keys.Delete):
			return m.startDeleteSelected(), nil

		case key.Matches(msg, m.keys.Toggle):
			return m.toggleSelected()

		case key.Matches(msg, m.keys.Detail):
			if task, ok := m.selectedTask(); ok {
				m.detail = newDetailModel(task)
				m.screen = screenDetail
				m.err = nil
			}
			return m, nil

		case key.Matches(msg, m.keys.Sort):
			return m.cycleSort(), nil

		case key.Matches(msg, m.keys.Filter):
			m.filter.Project = nextFilterValue(distinctProjects(m.tasks), m.filter.Project)
			m.rebuildItems()
			return m, nil

		case key.Matches(msg, m.keys.FilterTag):
			m.filter.Tag = nextFilterValue(distinctTags(m.tasks), m.filter.Tag)
			m.rebuildItems()
			return m, nil

		case key.Matches(msg, m.keys.Theme):
			return m.cycleTheme()

		case key.Matches(msg, m.keys.Help):
			return m.openHelp(), nil

		case key.Matches(msg, m.list.KeyMap.Filter), key.Matches(msg, m.list.KeyMap.Quit):
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd
		}
	}

	switch msg.String() {
	case "esc":
		m.cmdBar.SetValue("")
		m.err = nil
		m.resetHistoryBrowsing()
		return m, nil

	case "enter":
		text := strings.TrimSpace(m.cmdBar.Value())
		m.cmdBar.SetValue("")
		newModel, runCmd := m.runCommand(text)
		m = newModel.(Model)
		m, recordCmd := m.recordCommand(text)
		return m, tea.Batch(runCmd, recordCmd)
	}

	// Any other key is typed into the bar — editing it exits history-
	// recall mode (see resetHistoryBrowsing), matching a real shell: once
	// you start changing a recalled line, ↑/↓ start a fresh recall rather
	// than continuing the old one.
	m.resetHistoryBrowsing()
	var cmd tea.Cmd
	m.cmdBar, cmd = m.cmdBar.Update(msg)
	return m, cmd
}

// runCommand executes a command typed into the command bar (with or
// without a leading "/"). Each command shares its implementation with the
// equivalent single-key shortcut in updateList — see the helpers on Model
// (startNewTask, cycleTheme, etc.) — so the two entry points can't drift.
func (m Model) runCommand(text string) (tea.Model, tea.Cmd) {
	verb := strings.ToLower(strings.TrimPrefix(text, "/"))
	switch verb {
	case "":
		return m, nil
	case "create", "new":
		return m.startNewTask(), nil
	case "edit":
		return m.startEditSelected(), nil
	case "delete":
		return m.startDeleteSelected(), nil
	case "toggle", "done":
		return m.toggleSelected()
	case "sort":
		return m.cycleSort(), nil
	case "filter":
		m.filter.Project = nextFilterValue(distinctProjects(m.tasks), m.filter.Project)
		m.rebuildItems()
		return m, nil
	case "theme":
		return m.cycleTheme()
	case "help":
		return m.openHelp(), nil
	case "quit", "exit":
		return m, tea.Quit
	default:
		m.err = fmt.Errorf("unknown command %q — try /create, /edit, /delete, /toggle, /sort, /theme, /help, or /quit", "/"+verb)
		return m, nil
	}
}

// updateForm handles key messages while the add/edit form is active.
func (m Model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenList
		m.err = nil
		return m, nil

	case "ctrl+s":
		return m.submitForm()

	case "enter":
		// textinput.Model has no built-in behavior for Enter, so without
		// this a form full of single-line fields would submit on nothing
		// but ctrl+s — easy to miss. Notes is the one field where Enter
		// has an obvious meaning of its own (a newline in the textarea),
		// so it's excluded here and still saved via ctrl+s.
		if m.form.focus != fieldNotes {
			return m.submitForm()
		}
	}

	cmd := m.form.Update(msg)
	return m, cmd
}

// submitForm validates and builds a task from the form, then adds/updates
// it in m.tasks and persists.
func (m Model) submitForm() (tea.Model, tea.Cmd) {
	task, err := m.form.Build()
	if err != nil {
		m.err = err
		return m, nil
	}

	toastText := "✓ Task created"
	if i := m.taskIndex(task.ID); i >= 0 {
		m.tasks[i] = task
		toastText = "✓ Task updated"
	} else {
		m.tasks = append(m.tasks, task)
	}
	m.rebuildItems()
	m.screen = screenList
	m.err = nil
	toastCmd := m.showToast(toastText)
	return m, tea.Batch(m.saveTasks, toastCmd)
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
			toastCmd := m.showToast("✓ Task deleted")
			return m, tea.Batch(m.saveTasks, toastCmd)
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

// updateDetail handles key messages while the subtasks/notes detail screen
// is active. It always mutates m.tasks directly (looked up by
// m.detail.taskID) rather than a local copy, since Model.tasks is the
// single source of truth for task data.
func (m Model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	i := m.taskIndex(m.detail.taskID)
	if i < 0 {
		// The task was deleted from elsewhere; there's nothing left to show.
		m.screen = screenList
		return m, nil
	}

	if m.detail.adding {
		return m.updateDetailAdding(msg, i)
	}

	switch msg.String() {
	case "esc":
		m.screen = screenList
		return m, nil

	case "j", "down":
		if m.detail.cursor < len(m.tasks[i].Subtasks)-1 {
			m.detail.cursor++
		}
		return m, nil

	case "k", "up":
		if m.detail.cursor > 0 {
			m.detail.cursor--
		}
		return m, nil

	case " ", "enter":
		if subs := m.tasks[i].Subtasks; len(subs) > 0 {
			m.tasks[i].ToggleSubtask(subs[m.detail.cursor].ID)
			m.rebuildItems()
			return m, m.saveTasks
		}
		return m, nil

	case "n":
		m.detail.adding = true
		m.detail.newSubtask.Focus()
		return m, textinput.Blink

	case "d":
		if subs := m.tasks[i].Subtasks; len(subs) > 0 {
			m.tasks[i].Subtasks = append(subs[:m.detail.cursor], subs[m.detail.cursor+1:]...)
			if m.detail.cursor >= len(m.tasks[i].Subtasks) && m.detail.cursor > 0 {
				m.detail.cursor--
			}
			m.rebuildItems()
			return m, m.saveTasks
		}
		return m, nil
	}
	return m, nil
}

// updateDetailAdding handles key messages while the inline "new subtask"
// text input is focused.
func (m Model) updateDetailAdding(msg tea.KeyMsg, taskIndex int) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.detail.adding = false
		m.detail.newSubtask.Blur()
		m.detail.newSubtask.SetValue("")
		return m, nil

	case "enter":
		if title := strings.TrimSpace(m.detail.newSubtask.Value()); title != "" {
			m.tasks[taskIndex].AddSubtask(title)
			m.rebuildItems()
		}
		m.detail.adding = false
		m.detail.newSubtask.Blur()
		m.detail.newSubtask.SetValue("")
		return m, m.saveTasks
	}

	var cmd tea.Cmd
	m.detail.newSubtask, cmd = m.detail.newSubtask.Update(msg)
	return m, cmd
}
