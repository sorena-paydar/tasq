package ui

import (
	"strings"
	"testing"

	"github.com/sorena-paydar/tasq/internal/model"
)

func TestDetailViewShowsNotesAndSubtaskProgress(t *testing.T) {
	task := model.NewTask("plan trip")
	task.Notes = "remember passports"
	task.AddSubtask("book flights")
	task.AddSubtask("pack bags")
	task.ToggleSubtask(task.Subtasks[0].ID)

	d := newDetailModel(task)
	got := d.View(task, NewStyles(DarkTheme), 60)

	for _, want := range []string{"plan trip", "remember passports", "Subtasks (1/2)", "book flights", "pack bags"} {
		if !strings.Contains(got, want) {
			t.Errorf("View() missing %q in:\n%s", want, got)
		}
	}
}

func TestDetailViewNoSubtasksShowsHint(t *testing.T) {
	task := model.NewTask("bare task")
	d := newDetailModel(task)

	got := d.View(task, NewStyles(DarkTheme), 60)
	if !strings.Contains(got, "none yet") {
		t.Errorf("View() with no subtasks expected a hint, got:\n%s", got)
	}
}

func TestUpdateDetailTogglesSubtaskAndPersists(t *testing.T) {
	task := model.NewTask("task with subtasks")
	task.AddSubtask("first")
	task.AddSubtask("second")

	st := newTestStore(t)

	m := Model{
		tasks:  []model.Task{task},
		store:  st,
		filter: model.FilterOptions{ShowDone: true},
		list:   newTestList(),
		detail: newDetailModel(task),
		screen: screenDetail,
	}

	newModel, cmd := m.updateDetail(keyMsg(" "))
	m = newModel.(Model)
	if !m.tasks[0].Subtasks[0].Done {
		t.Error("expected first subtask to be toggled done")
	}
	if cmd == nil {
		t.Error("expected a save command after toggling a subtask")
	}
}

func TestUpdateDetailAddsSubtask(t *testing.T) {
	task := model.NewTask("task")
	st := newTestStore(t)

	m := Model{
		tasks:  []model.Task{task},
		store:  st,
		filter: model.FilterOptions{ShowDone: true},
		list:   newTestList(),
		detail: newDetailModel(task),
		screen: screenDetail,
	}

	newModel, _ := m.updateDetail(keyMsg("n"))
	m = newModel.(Model)
	if !m.detail.adding {
		t.Fatal("expected 'n' to enter adding mode")
	}

	m.detail.newSubtask.SetValue("new subtask")
	newModel, cmd := m.updateDetail(keyMsg("enter"))
	m = newModel.(Model)

	if len(m.tasks[0].Subtasks) != 1 || m.tasks[0].Subtasks[0].Title != "new subtask" {
		t.Fatalf("expected one subtask titled %q, got %v", "new subtask", m.tasks[0].Subtasks)
	}
	if m.detail.adding {
		t.Error("expected adding mode to end after enter")
	}
	if cmd == nil {
		t.Error("expected a save command after adding a subtask")
	}
}

func TestUpdateDetailRemovesSubtask(t *testing.T) {
	task := model.NewTask("task")
	task.AddSubtask("only one")
	st := newTestStore(t)

	m := Model{
		tasks:  []model.Task{task},
		store:  st,
		filter: model.FilterOptions{ShowDone: true},
		list:   newTestList(),
		detail: newDetailModel(task),
		screen: screenDetail,
	}

	newModel, cmd := m.updateDetail(keyMsg("d"))
	m = newModel.(Model)
	if len(m.tasks[0].Subtasks) != 0 {
		t.Errorf("expected subtask to be removed, got %v", m.tasks[0].Subtasks)
	}
	if cmd == nil {
		t.Error("expected a save command after removing a subtask")
	}
}
