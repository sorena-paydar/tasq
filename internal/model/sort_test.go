package model

import (
	"testing"
	"time"
)

func mustTask(title string, priority Priority, created time.Time, due *time.Time) Task {
	t := NewTask(title)
	t.Priority = priority
	t.CreatedAt = created
	t.UpdatedAt = created
	t.DueDate = due
	return t
}

func TestSortTasksByCreated(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a := mustTask("a", PriorityLow, base.Add(2*time.Hour), nil)
	b := mustTask("b", PriorityLow, base, nil)
	c := mustTask("c", PriorityLow, base.Add(time.Hour), nil)

	got := SortTasks([]Task{a, b, c}, SortByCreated)
	wantOrder := []string{"b", "c", "a"}
	assertTitleOrder(t, got, wantOrder)
}

func TestSortTasksByPriority(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	low := mustTask("low", PriorityLow, base, nil)
	urgent := mustTask("urgent", PriorityUrgent, base.Add(time.Hour), nil)
	medium := mustTask("medium", PriorityMedium, base.Add(2*time.Hour), nil)
	// second urgent task, created later, to verify tiebreak on CreatedAt
	urgent2 := mustTask("urgent2", PriorityUrgent, base.Add(3*time.Hour), nil)

	got := SortTasks([]Task{low, urgent2, medium, urgent}, SortByPriority)
	wantOrder := []string{"urgent", "urgent2", "medium", "low"}
	assertTitleOrder(t, got, wantOrder)
}

func TestSortTasksByDueDate(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	soon := base.Add(time.Hour)
	later := base.Add(24 * time.Hour)

	withSoon := mustTask("soon", PriorityLow, base, &soon)
	withLater := mustTask("later", PriorityLow, base, &later)
	noDue := mustTask("no-due", PriorityLow, base, nil)

	got := SortTasks([]Task{noDue, withLater, withSoon}, SortByDueDate)
	// tasks with a due date come first (soonest first), no-due-date last
	wantOrder := []string{"soon", "later", "no-due"}
	assertTitleOrder(t, got, wantOrder)
}

func TestSortTasksDoesNotMutateInput(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	original := []Task{
		mustTask("b", PriorityLow, base.Add(time.Hour), nil),
		mustTask("a", PriorityLow, base, nil),
	}
	originalFirstTitle := original[0].Title

	_ = SortTasks(original, SortByCreated)

	if original[0].Title != originalFirstTitle {
		t.Errorf("SortTasks mutated its input slice: got %q, want %q", original[0].Title, originalFirstTitle)
	}
}

func assertTitleOrder(t *testing.T, tasks []Task, want []string) {
	t.Helper()
	if len(tasks) != len(want) {
		t.Fatalf("got %d tasks, want %d", len(tasks), len(want))
	}
	for i, task := range tasks {
		if task.Title != want[i] {
			t.Errorf("position %d: got %q, want %q", i, task.Title, want[i])
		}
	}
}
