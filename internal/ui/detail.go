package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"

	"github.com/sorena-paydar/tasq/internal/model"
)

// detailModel is the subtasks/notes screen for a single task. It holds no
// copy of the task's data itself (beyond taskID) — Model.tasks stays the
// single source of truth, and every render/mutation looks the current
// task up by ID, so edits made elsewhere (e.g. via the form) are always
// reflected here without needing to be synced in.
//
// Notes are rendered as plain text rather than in a scrolling viewport:
// v1 doesn't expect notes long enough to need scrolling, and a viewport
// would need its content reset on every render (since the task's Notes
// live in Model.tasks, not in detailModel), which would fight any manual
// scroll position the user set. Revisit with bubbles/viewport if long
// notes turn out to be common.
type detailModel struct {
	taskID string
	cursor int

	adding     bool
	newSubtask textinput.Model
}

// newDetailModel returns a detail screen for t, cursor on its first
// subtask.
func newDetailModel(t model.Task) detailModel {
	ni := textinput.New()
	ni.Placeholder = "New subtask title"
	return detailModel{taskID: t.ID, newSubtask: ni}
}

// View renders the detail screen for task, the live data behind d.taskID.
func (d detailModel) View(task model.Task, styles Styles, width int) string {
	var b strings.Builder

	b.WriteString(styles.Title.Render(task.Title))
	b.WriteString("\n\n")

	if task.DueDate != nil {
		due := formatBothCalendars(*task.DueDate)
		if task.IsOverdue(time.Now()) {
			due = styles.Overdue.Render(due)
		}
		b.WriteString(styles.Dim.Render("Due: ") + due + "  (" + relativeDate(*task.DueDate) + ")")
		b.WriteString("\n\n")
	}

	b.WriteString(sectionDivider("Notes", width, styles))
	b.WriteString("\n")
	if task.Notes == "" {
		b.WriteString(styles.Dim.Render("(none)"))
	} else {
		b.WriteString(task.Notes)
	}
	b.WriteString("\n\n")

	done, total := task.SubtaskProgress()
	b.WriteString(sectionDivider(fmt.Sprintf("Subtasks (%d/%d)", done, total), width, styles))
	b.WriteString("\n")

	if total == 0 {
		b.WriteString(styles.Dim.Render("  (none yet — press n to add one)"))
		b.WriteString("\n")
	}
	for i, s := range task.Subtasks {
		cursor := "  "
		if i == d.cursor {
			cursor = "> "
		}
		checkbox := "[ ]"
		title := s.Title
		if s.Done {
			checkbox = "[x]"
			title = styles.Done.Render(title)
		}
		fmt.Fprintf(&b, "%s%s %s\n", cursor, checkbox, title)
	}

	if d.adding {
		b.WriteString("\n" + d.newSubtask.View() + "\n")
	}

	b.WriteString("\nj/k move · space/enter toggle · n add · d remove · esc back")
	return b.String()
}
