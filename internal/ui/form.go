package ui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/model"
)

// formField identifies which field of formModel currently has focus.
type formField int

const (
	fieldTitle formField = iota
	fieldProject
	fieldTags
	fieldPriority
	fieldDueDate
	fieldNotes
)

// numFormFields is the count of formField values, used to wrap focus
// cycling.
const numFormFields = int(fieldNotes) + 1

// formModel is the add/edit task form. Editing an existing task is added
// in a later commit; for now it only ever builds a brand new Task.
type formModel struct {
	focus formField

	title   textinput.Model
	project textinput.Model
	tags    textinput.Model
	dueDate textinput.Model
	notes   textarea.Model

	priority model.Priority
}

// newFormModel returns a blank form, focused on the title field, ready for
// entering a new task.
func newFormModel() formModel {
	title := textinput.New()
	title.Placeholder = "Title"
	title.Focus()

	project := textinput.New()
	project.Placeholder = "Project (optional)"

	tags := textinput.New()
	tags.Placeholder = "tags, comma, separated (optional)"

	dueDate := textinput.New()
	dueDate.Placeholder = "2026-09-08, today, tomorrow, +3d (optional)"

	notes := textarea.New()
	notes.Placeholder = "Notes (optional)"
	notes.ShowLineNumbers = false

	return formModel{
		focus:    fieldTitle,
		title:    title,
		project:  project,
		tags:     tags,
		dueDate:  dueDate,
		notes:    notes,
		priority: model.PriorityMedium,
	}
}

// Update routes tab/shift+tab to focus-cycling, left/right on the priority
// field to cycling priority, and everything else to whichever text widget
// currently has focus.
func (f *formModel) Update(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "tab":
			f.advanceFocus(1)
			return nil
		case "shift+tab":
			f.advanceFocus(-1)
			return nil
		case "left", "right":
			if f.focus == fieldPriority {
				delta := 1
				if key.String() == "left" {
					delta = -1
				}
				f.priority = cyclePriority(f.priority, delta)
				return nil
			}
		}
	}

	var cmd tea.Cmd
	switch f.focus {
	case fieldTitle:
		f.title, cmd = f.title.Update(msg)
	case fieldProject:
		f.project, cmd = f.project.Update(msg)
	case fieldTags:
		f.tags, cmd = f.tags.Update(msg)
	case fieldDueDate:
		f.dueDate, cmd = f.dueDate.Update(msg)
	case fieldNotes:
		f.notes, cmd = f.notes.Update(msg)
	case fieldPriority:
		// No underlying widget to forward to; left/right are handled above.
	}
	return cmd
}

func (f *formModel) advanceFocus(delta int) {
	f.blurCurrent()
	f.focus = formField((int(f.focus)+delta+numFormFields) % numFormFields)
	f.focusCurrent()
}

func (f *formModel) blurCurrent() {
	switch f.focus {
	case fieldTitle:
		f.title.Blur()
	case fieldProject:
		f.project.Blur()
	case fieldTags:
		f.tags.Blur()
	case fieldDueDate:
		f.dueDate.Blur()
	case fieldNotes:
		f.notes.Blur()
	}
}

func (f *formModel) focusCurrent() {
	switch f.focus {
	case fieldTitle:
		f.title.Focus()
	case fieldProject:
		f.project.Focus()
	case fieldTags:
		f.tags.Focus()
	case fieldDueDate:
		f.dueDate.Focus()
	case fieldNotes:
		f.notes.Focus()
	}
}

func cyclePriority(p model.Priority, delta int) model.Priority {
	const n = int(model.PriorityUrgent) + 1
	return model.Priority((int(p)+delta+n) % n)
}

// Build validates the form's fields and constructs a new Task from them.
// It's a plain function of form state (no tea.Msg/tea.Cmd involved) so
// it's directly unit-testable.
func (f formModel) Build() (model.Task, error) {
	title := strings.TrimSpace(f.title.Value())
	if title == "" {
		return model.Task{}, errors.New("title is required")
	}

	task := model.NewTask(title)
	task.Project = strings.TrimSpace(f.project.Value())
	task.Priority = f.priority
	task.Notes = strings.TrimSpace(f.notes.Value())

	if raw := strings.TrimSpace(f.tags.Value()); raw != "" {
		var tags []string
		for _, tag := range strings.Split(raw, ",") {
			if tag = strings.TrimSpace(tag); tag != "" {
				tags = append(tags, tag)
			}
		}
		task.Tags = tags
	}

	if raw := strings.TrimSpace(f.dueDate.Value()); raw != "" {
		due, err := parseDueDate(raw)
		if err != nil {
			return model.Task{}, fmt.Errorf("due date: %w", err)
		}
		task.DueDate = &due
	}

	return task, nil
}

// parseDueDate accepts "today", "tomorrow", "+Nd" (N days from today), or
// an explicit YYYY-MM-DD date.
func parseDueDate(s string) (time.Time, error) {
	now := truncateToDay(time.Now())

	switch strings.ToLower(s) {
	case "today":
		return now, nil
	case "tomorrow":
		return now.AddDate(0, 0, 1), nil
	}

	if strings.HasPrefix(s, "+") && strings.HasSuffix(s, "d") {
		if n, err := strconv.Atoi(s[1 : len(s)-1]); err == nil {
			return now.AddDate(0, 0, n), nil
		}
	}

	t, err := time.ParseInLocation("2006-01-02", s, now.Location())
	if err != nil {
		return time.Time{}, fmt.Errorf("unrecognized date %q (use YYYY-MM-DD, today, tomorrow, or +Nd)", s)
	}
	return t, nil
}

// View renders the form.
func (f formModel) View(styles Styles) string {
	var b strings.Builder

	b.WriteString(styles.Title.Render("New Task"))
	b.WriteString("\n\n")

	b.WriteString(f.renderField("Title", fieldTitle, f.title.View()))
	b.WriteString(f.renderField("Project", fieldProject, f.project.View()))
	b.WriteString(f.renderField("Tags", fieldTags, f.tags.View()))
	b.WriteString(f.renderField("Priority", fieldPriority, f.priority.String()+"  (←/→ to change)"))
	b.WriteString(f.renderField("Due", fieldDueDate, f.dueDate.View()))
	b.WriteString(f.renderField("Notes", fieldNotes, ""))
	b.WriteString(f.notes.View())

	b.WriteString("\n\ntab/shift+tab move · ctrl+s save · esc cancel")
	return b.String()
}

func (f formModel) renderField(label string, field formField, content string) string {
	prefix := "  "
	if f.focus == field {
		prefix = "> "
	}
	return fmt.Sprintf("%s%s: %s\n", prefix, label, content)
}
