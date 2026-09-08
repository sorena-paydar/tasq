package model

import (
	"testing"
	"time"
)

func TestFilterTasksShowDone(t *testing.T) {
	done := NewTask("done")
	done.Done = true
	notDone := NewTask("not-done")

	tasks := []Task{done, notDone}

	got := FilterTasks(tasks, FilterOptions{ShowDone: false})
	assertTitleOrder(t, got, []string{"not-done"})

	got = FilterTasks(tasks, FilterOptions{ShowDone: true})
	assertTitleOrder(t, got, []string{"done", "not-done"})
}

func TestFilterTasksByProject(t *testing.T) {
	work := NewTask("work-task")
	work.Project = "work"
	home := NewTask("home-task")
	home.Project = "home"
	none := NewTask("no-project-task")

	tasks := []Task{work, home, none}

	got := FilterTasks(tasks, FilterOptions{Project: "work", ShowDone: true})
	assertTitleOrder(t, got, []string{"work-task"})

	got = FilterTasks(tasks, FilterOptions{Project: "", ShowDone: true})
	assertTitleOrder(t, got, []string{"work-task", "home-task", "no-project-task"})
}

func TestFilterTasksByTag(t *testing.T) {
	tagged := NewTask("tagged")
	tagged.Tags = []string{"urgent", "errand"}
	untagged := NewTask("untagged")

	tasks := []Task{tagged, untagged}

	got := FilterTasks(tasks, FilterOptions{Tag: "errand", ShowDone: true})
	assertTitleOrder(t, got, []string{"tagged"})

	got = FilterTasks(tasks, FilterOptions{Tag: "nonexistent", ShowDone: true})
	assertTitleOrder(t, got, nil)
}

func TestFilterTasksOverdueOnly(t *testing.T) {
	now := time.Date(2026, 9, 8, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	overdue := NewTask("overdue")
	overdue.DueDate = &past
	notOverdue := NewTask("not-overdue")
	notOverdue.DueDate = &future
	noDue := NewTask("no-due")

	tasks := []Task{overdue, notOverdue, noDue}

	got := FilterTasks(tasks, FilterOptions{OverdueOnly: true, ShowDone: true, Now: now})
	assertTitleOrder(t, got, []string{"overdue"})
}

func TestFilterTasksNoOptionsIsIdentityOverVisibleTasks(t *testing.T) {
	a := NewTask("a")
	b := NewTask("b")
	tasks := []Task{a, b}

	got := FilterTasks(tasks, FilterOptions{ShowDone: true})
	assertTitleOrder(t, got, []string{"a", "b"})
}

func TestFilterTasksNoMatches(t *testing.T) {
	a := NewTask("a")
	a.Project = "work"

	got := FilterTasks([]Task{a}, FilterOptions{Project: "home", ShowDone: true})
	if len(got) != 0 {
		t.Errorf("expected no matches, got %d", len(got))
	}
}
