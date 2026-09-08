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

// formTab groups the form's fields into Claude-Code-style tabs: tab/
// shift+tab switch tabs, ↑/↓ move between fields within the active tab.
type formTab int

const (
	tabBasic formTab = iota
	tabSchedule
	tabNotes
)

// numFormTabs is the count of formTab values, used to wrap tab-cycling.
const numFormTabs = int(tabNotes) + 1

func (t formTab) String() string {
	switch t {
	case tabBasic:
		return "Basic"
	case tabSchedule:
		return "Schedule"
	case tabNotes:
		return "Notes"
	default:
		return "?"
	}
}

// formTabFields lists which fields live on each tab, in the order ↑/↓
// cycles through them.
var formTabFields = map[formTab][]formField{
	tabBasic:    {fieldTitle, fieldProject, fieldTags, fieldPriority},
	tabSchedule: {fieldDueDate},
	tabNotes:    {fieldNotes},
}

// formModel is the add/edit task form. original is the zero Task in add
// mode; in edit mode it holds the task being edited (identified by a
// non-empty ID), so Build() can preserve fields the form doesn't expose
// (CreatedAt, Done, CompletedAt, Subtasks).
type formModel struct {
	activeTab formTab
	focus     formField

	title   textinput.Model
	project textinput.Model
	tags    textinput.Model
	dueDate textinput.Model
	notes   textarea.Model

	priority model.Priority
	original model.Task
}

// newFormModel returns a blank form, focused on the title field on the
// Basic tab, ready for entering a new task.
func newFormModel() formModel {
	return newFormModelFrom(model.Task{Priority: model.PriorityMedium})
}

// newEditFormModel returns a form pre-populated from an existing task, for
// editing it in place.
func newEditFormModel(t model.Task) formModel {
	return newFormModelFrom(t)
}

func newFormModelFrom(t model.Task) formModel {
	title := textinput.New()
	title.Placeholder = "Title"
	title.SetValue(t.Title)
	title.Focus()

	project := textinput.New()
	project.Placeholder = "Project (optional)"
	project.SetValue(t.Project)

	tags := textinput.New()
	tags.Placeholder = "tags, comma, separated (optional)"
	tags.SetValue(strings.Join(t.Tags, ", "))

	dueDate := textinput.New()
	dueDate.Placeholder = "2026-09-08 or 1405-06-17, today, tomorrow, +3d (optional)"
	if t.DueDate != nil {
		dueDate.SetValue(t.DueDate.Format("2006-01-02"))
	}

	notes := textarea.New()
	notes.Placeholder = "Notes (optional)"
	notes.ShowLineNumbers = false
	notes.SetValue(t.Notes)

	return formModel{
		activeTab: tabBasic,
		focus:     fieldTitle,
		title:     title,
		project:   project,
		tags:      tags,
		dueDate:   dueDate,
		notes:     notes,
		priority:  t.Priority,
		original:  t,
	}
}

// editing reports whether the form is editing an existing task rather than
// creating a new one.
func (f formModel) editing() bool {
	return f.original.ID != ""
}

// Update routes tab/shift+tab to switching tabs, ↑/↓ to moving between
// fields within the active tab, left/right on the priority field to
// cycling priority, and everything else to whichever text widget
// currently has focus.
func (f *formModel) Update(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "tab":
			f.advanceTab(1)
			return nil
		case "shift+tab":
			f.advanceTab(-1)
			return nil
		case "up", "down":
			// Notes is the one tab where up/down has its own obvious
			// meaning (moving the cursor across lines in the textarea),
			// and it's also the only field on its tab, so there's nothing
			// else to move focus to there anyway.
			if f.focus != fieldNotes {
				delta := 1
				if key.String() == "up" {
					delta = -1
				}
				f.advanceFieldInTab(delta)
				return nil
			}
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

// advanceTab switches to the next/previous tab (wrapping), landing focus
// on that tab's first field.
func (f *formModel) advanceTab(delta int) {
	f.blurCurrent()
	f.activeTab = formTab((int(f.activeTab) + delta + numFormTabs) % numFormTabs)
	f.focus = formTabFields[f.activeTab][0]
	f.focusCurrent()
}

// advanceFieldInTab moves focus between fields within the active tab
// (wrapping); a no-op on a tab with only one field.
func (f *formModel) advanceFieldInTab(delta int) {
	fields := formTabFields[f.activeTab]
	if len(fields) < 2 {
		return
	}
	idx := indexOfField(fields, f.focus)
	f.blurCurrent()
	f.focus = fields[(idx+delta+len(fields))%len(fields)]
	f.focusCurrent()
}

func indexOfField(fields []formField, target formField) int {
	for i, fld := range fields {
		if fld == target {
			return i
		}
	}
	return 0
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
	return model.Priority((int(p) + delta + n) % n)
}

// Build validates the form's fields and constructs a new Task from them.
// It's a plain function of form state (no tea.Msg/tea.Cmd involved) so
// it's directly unit-testable.
func (f formModel) Build() (model.Task, error) {
	title := strings.TrimSpace(f.title.Value())
	if title == "" {
		return model.Task{}, errors.New("title is required")
	}

	var task model.Task
	if f.editing() {
		task = f.original
		task.Title = title
		task.UpdatedAt = time.Now()
	} else {
		task = model.NewTask(title)
	}

	task.Project = strings.TrimSpace(f.project.Value())
	task.Priority = f.priority
	task.Notes = strings.TrimSpace(f.notes.Value())

	task.Tags = nil
	if raw := strings.TrimSpace(f.tags.Value()); raw != "" {
		var tags []string
		for _, tag := range strings.Split(raw, ",") {
			if tag = strings.TrimSpace(tag); tag != "" {
				tags = append(tags, tag)
			}
		}
		task.Tags = tags
	}

	task.DueDate = nil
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
// an explicit YYYY-MM-DD date in either the Gregorian or Jalali (Persian/
// Shamsi) calendar (see parseCalendarDate).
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

	t, err := parseCalendarDate(s)
	if err != nil {
		return time.Time{}, fmt.Errorf("unrecognized date %q (use YYYY-MM-DD in either calendar, today, tomorrow, or +Nd)", s)
	}
	return t, nil
}

// View renders the form: a tab bar, then whichever tab is active.
func (f formModel) View(styles Styles) string {
	var b strings.Builder

	heading := "New Task"
	if f.editing() {
		heading = "Edit Task"
	}
	b.WriteString(styles.Title.Render(heading))
	b.WriteString("\n")
	b.WriteString(f.renderTabBar(styles))
	b.WriteString("\n\n")

	switch f.activeTab {
	case tabBasic:
		b.WriteString(f.renderField("Title", fieldTitle, f.title.View()))
		b.WriteString(f.renderField("Project", fieldProject, f.project.View()))
		b.WriteString(f.renderField("Tags", fieldTags, f.tags.View()))
		b.WriteString(f.renderField("Priority", fieldPriority, f.priority.String()+"  (←/→ to change)"))
	case tabSchedule:
		b.WriteString(f.renderField("Due", fieldDueDate, f.dueDate.View()))
		b.WriteString(f.dueDatePreview(styles))
	case tabNotes:
		b.WriteString(styles.Dim.Render("Notes"))
		b.WriteString("\n")
		b.WriteString(f.notes.View())
	}

	saveHint := "enter/ctrl+s save"
	if f.focus == fieldNotes {
		saveHint = "enter newline · ctrl+s save"
	}
	b.WriteString("\n\ntab/shift+tab section · ↑/↓ field · " + saveHint + " · esc cancel")
	return b.String()
}

// renderTabBar renders the Basic/Schedule/Notes tab strip, highlighting
// whichever tab is active.
func (f formModel) renderTabBar(styles Styles) string {
	tabs := []formTab{tabBasic, tabSchedule, tabNotes}
	rendered := make([]string, len(tabs))
	for i, tab := range tabs {
		label := " " + tab.String() + " "
		if tab == f.activeTab {
			rendered[i] = styles.Selected.Render(label)
		} else {
			rendered[i] = styles.Dim.Render(label)
		}
	}
	return strings.Join(rendered, styles.Dim.Render("│"))
}

// dueDatePreview renders a live preview of what the Due field's current
// text parses to, in both calendars — so typing a Jalali or Gregorian
// date shows its equivalent in the other calendar immediately, before
// saving. Renders nothing for a blank field, and the parse error (dimmed
// as a hint, not alarming) for text that doesn't parse yet.
func (f formModel) dueDatePreview(styles Styles) string {
	raw := strings.TrimSpace(f.dueDate.Value())
	if raw == "" {
		return ""
	}
	due, err := parseDueDate(raw)
	if err != nil {
		return "      " + styles.Dim.Render(err.Error()) + "\n"
	}
	return "      " + styles.Dim.Render("→ "+formatBothCalendars(due)) + "\n"
}

func (f formModel) renderField(label string, field formField, content string) string {
	prefix := "  "
	if f.focus == field {
		prefix = "> "
	}
	return fmt.Sprintf("%s%s: %s\n", prefix, label, content)
}
