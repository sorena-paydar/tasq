package ui

import (
	"testing"
	"time"

	"github.com/sorena-paydar/tasq/internal/model"
)

func TestFormBuildRequiresTitle(t *testing.T) {
	f := newFormModel()
	if _, err := f.Build(); err == nil {
		t.Fatal("Build() with blank title expected an error, got nil")
	}
}

func TestFormBuildPopulatesFields(t *testing.T) {
	f := newFormModel()
	f.title.SetValue("write docs")
	f.project.SetValue("tasq")
	f.tags.SetValue(" writing, docs ,, ")
	f.notes.SetValue("some notes")
	f.priority = model.PriorityHigh
	f.dueDate.SetValue("today")

	task, err := f.Build()
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	if task.Title != "write docs" {
		t.Errorf("Title = %q, want %q", task.Title, "write docs")
	}
	if task.Project != "tasq" {
		t.Errorf("Project = %q, want %q", task.Project, "tasq")
	}
	if task.Notes != "some notes" {
		t.Errorf("Notes = %q, want %q", task.Notes, "some notes")
	}
	if task.Priority != model.PriorityHigh {
		t.Errorf("Priority = %v, want %v", task.Priority, model.PriorityHigh)
	}
	wantTags := []string{"writing", "docs"}
	if len(task.Tags) != len(wantTags) {
		t.Fatalf("Tags = %v, want %v", task.Tags, wantTags)
	}
	for i, tag := range wantTags {
		if task.Tags[i] != tag {
			t.Errorf("Tags[%d] = %q, want %q", i, task.Tags[i], tag)
		}
	}
	if task.DueDate == nil {
		t.Fatal("DueDate is nil, want today's date")
	}
}

func TestFormBuildRejectsUnparsableDueDate(t *testing.T) {
	f := newFormModel()
	f.title.SetValue("a task")
	f.dueDate.SetValue("not a date")

	if _, err := f.Build(); err == nil {
		t.Fatal("Build() with an unparsable due date expected an error, got nil")
	}
}

func TestParseDueDate(t *testing.T) {
	today := truncateToDay(time.Now())

	cases := []struct {
		input string
		want  time.Time
	}{
		{"today", today},
		{"tomorrow", today.AddDate(0, 0, 1)},
		{"+3d", today.AddDate(0, 0, 3)},
		{"2026-09-08", time.Date(2026, 9, 8, 0, 0, 0, 0, today.Location())},
	}

	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			got, err := parseDueDate(c.input)
			if err != nil {
				t.Fatalf("parseDueDate(%q) error: %v", c.input, err)
			}
			if !got.Equal(c.want) {
				t.Errorf("parseDueDate(%q) = %v, want %v", c.input, got, c.want)
			}
		})
	}

	if _, err := parseDueDate("nonsense"); err == nil {
		t.Error(`parseDueDate("nonsense") expected an error, got nil`)
	}
}

func TestFormEditModePreservesIdentityAndUpdatesFields(t *testing.T) {
	original := model.NewTask("old title")
	original.Project = "old-project"
	original.Priority = model.PriorityLow
	original.Done = true
	original.AddSubtask("keep me")
	createdAt := original.CreatedAt

	f := newEditFormModel(original)
	if !f.editing() {
		t.Fatal("newEditFormModel: expected editing() = true")
	}
	if f.title.Value() != "old title" {
		t.Errorf("title field = %q, want %q", f.title.Value(), "old title")
	}

	f.title.SetValue("new title")
	f.project.SetValue("new-project")
	f.priority = model.PriorityUrgent

	task, err := f.Build()
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	if task.ID != original.ID {
		t.Errorf("ID = %q, want unchanged %q", task.ID, original.ID)
	}
	if !task.CreatedAt.Equal(createdAt) {
		t.Errorf("CreatedAt = %v, want unchanged %v", task.CreatedAt, createdAt)
	}
	if !task.Done {
		t.Error("Done: expected edit to preserve Done = true")
	}
	if len(task.Subtasks) != 1 {
		t.Errorf("Subtasks: expected edit to preserve subtasks, got %v", task.Subtasks)
	}
	if task.Title != "new title" {
		t.Errorf("Title = %q, want %q", task.Title, "new title")
	}
	if task.Project != "new-project" {
		t.Errorf("Project = %q, want %q", task.Project, "new-project")
	}
	if task.Priority != model.PriorityUrgent {
		t.Errorf("Priority = %v, want %v", task.Priority, model.PriorityUrgent)
	}
}

func TestFormAddModeIsNotEditing(t *testing.T) {
	if newFormModel().editing() {
		t.Error("newFormModel(): expected editing() = false")
	}
}

func TestCyclePriorityWrapsAround(t *testing.T) {
	if got := cyclePriority(model.PriorityUrgent, 1); got != model.PriorityLow {
		t.Errorf("cyclePriority(Urgent, +1) = %v, want %v", got, model.PriorityLow)
	}
	if got := cyclePriority(model.PriorityLow, -1); got != model.PriorityUrgent {
		t.Errorf("cyclePriority(Low, -1) = %v, want %v", got, model.PriorityUrgent)
	}
}

func TestFormAdvanceTabCyclesAndResetsFocus(t *testing.T) {
	f := newFormModel()
	if f.activeTab != tabBasic || f.focus != fieldTitle {
		t.Fatalf("initial state = (tab %v, focus %v), want (tabBasic, fieldTitle)", f.activeTab, f.focus)
	}

	f.focus = fieldTags // simulate having moved within the tab
	f.advanceTab(1)
	if f.activeTab != tabSchedule {
		t.Fatalf("activeTab after advanceTab(1) = %v, want tabSchedule", f.activeTab)
	}
	if f.focus != fieldDueDate {
		t.Errorf("focus after switching to tabSchedule = %v, want fieldDueDate (its first field)", f.focus)
	}

	f.advanceTab(1)
	if f.activeTab != tabNotes || f.focus != fieldNotes {
		t.Fatalf("state after advanceTab(1) twice = (%v, %v), want (tabNotes, fieldNotes)", f.activeTab, f.focus)
	}

	f.advanceTab(1) // wrap back around
	if f.activeTab != tabBasic || f.focus != fieldTitle {
		t.Errorf("state after wrapping = (%v, %v), want (tabBasic, fieldTitle)", f.activeTab, f.focus)
	}

	f.advanceTab(-1) // wrap the other direction
	if f.activeTab != tabNotes {
		t.Errorf("activeTab after advanceTab(-1) from tabBasic = %v, want tabNotes", f.activeTab)
	}
}

func TestFormAdvanceFieldInTabCyclesWithinBasic(t *testing.T) {
	f := newFormModel() // tabBasic, focus fieldTitle
	wantOrder := []formField{fieldProject, fieldTags, fieldPriority, fieldTitle}
	for _, want := range wantOrder {
		f.advanceFieldInTab(1)
		if f.focus != want {
			t.Errorf("focus = %v, want %v", f.focus, want)
		}
	}

	f.advanceFieldInTab(-1)
	if f.focus != fieldPriority {
		t.Errorf("focus after advancing backward from fieldTitle = %v, want fieldPriority", f.focus)
	}
}

func TestFormAdvanceFieldInTabNoOpOnSingleFieldTab(t *testing.T) {
	f := newFormModel()
	f.advanceTab(1) // tabSchedule, one field: fieldDueDate
	f.advanceFieldInTab(1)
	if f.focus != fieldDueDate {
		t.Errorf("focus on a single-field tab changed to %v, want unchanged fieldDueDate", f.focus)
	}
}
