package ui

import (
	"testing"

	"github.com/charmbracelet/bubbles/list"

	"github.com/sorena-paydar/tasq/internal/model"
)

func TestTaskIndex(t *testing.T) {
	a := model.NewTask("a")
	b := model.NewTask("b")
	m := Model{tasks: []model.Task{a, b}}

	if got := m.taskIndex(b.ID); got != 1 {
		t.Errorf("taskIndex(b.ID) = %d, want 1", got)
	}
	if got := m.taskIndex("missing"); got != -1 {
		t.Errorf("taskIndex(\"missing\") = %d, want -1", got)
	}
}

func TestRebuildItemsAppliesProjectFilter(t *testing.T) {
	work := model.NewTask("work task")
	work.Project = "work"
	home := model.NewTask("home task")
	home.Project = "home"

	m := Model{
		tasks:  []model.Task{work, home},
		filter: model.FilterOptions{Project: "work", ShowDone: true},
		list:   list.New(nil, newTaskDelegate(DarkTheme), 0, 0),
	}
	m.rebuildItems()

	items := m.list.Items()
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	if got := items[0].(taskItem).Title(); got != work.Title {
		t.Errorf("visible item = %q, want %q", got, work.Title)
	}
}
