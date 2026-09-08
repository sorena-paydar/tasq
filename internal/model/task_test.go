package model

import (
	"testing"
	"time"
)

func TestPriorityStringAndParse(t *testing.T) {
	cases := []struct {
		p    Priority
		name string
	}{
		{PriorityLow, "low"},
		{PriorityMedium, "medium"},
		{PriorityHigh, "high"},
		{PriorityUrgent, "urgent"},
	}
	for _, c := range cases {
		if got := c.p.String(); got != c.name {
			t.Errorf("Priority(%d).String() = %q, want %q", c.p, got, c.name)
		}
		parsed, err := ParsePriority(c.name)
		if err != nil {
			t.Errorf("ParsePriority(%q) error: %v", c.name, err)
		}
		if parsed != c.p {
			t.Errorf("ParsePriority(%q) = %d, want %d", c.name, parsed, c.p)
		}
	}

	if _, err := ParsePriority("nonsense"); err == nil {
		t.Error("ParsePriority(\"nonsense\") expected an error, got nil")
	}
}

func TestNewTaskDefaults(t *testing.T) {
	before := time.Now()
	task := NewTask("write tests")
	after := time.Now()

	if task.ID == "" {
		t.Error("NewTask: expected a non-empty ID")
	}
	if task.Title != "write tests" {
		t.Errorf("NewTask: Title = %q, want %q", task.Title, "write tests")
	}
	if task.Done {
		t.Error("NewTask: expected Done = false")
	}
	if task.Priority != PriorityMedium {
		t.Errorf("NewTask: Priority = %v, want %v", task.Priority, PriorityMedium)
	}
	if task.CreatedAt.Before(before) || task.CreatedAt.After(after) {
		t.Errorf("NewTask: CreatedAt %v not within [%v, %v]", task.CreatedAt, before, after)
	}
	if !task.CreatedAt.Equal(task.UpdatedAt) {
		t.Errorf("NewTask: CreatedAt %v != UpdatedAt %v", task.CreatedAt, task.UpdatedAt)
	}
}

func TestTaskToggle(t *testing.T) {
	task := NewTask("do the thing")

	task.Toggle()
	if !task.Done {
		t.Fatal("Toggle: expected Done = true after first toggle")
	}
	if task.CompletedAt == nil {
		t.Fatal("Toggle: expected CompletedAt to be set when Done")
	}

	task.Toggle()
	if task.Done {
		t.Fatal("Toggle: expected Done = false after second toggle")
	}
	if task.CompletedAt != nil {
		t.Error("Toggle: expected CompletedAt to be cleared when not Done")
	}
}

func TestTaskIsOverdue(t *testing.T) {
	now := time.Date(2026, 9, 8, 12, 0, 0, 0, time.UTC)

	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	cases := []struct {
		name string
		task Task
		want bool
	}{
		{"no due date", Task{}, false},
		{"due in the past, not done", Task{DueDate: &past}, true},
		{"due in the past, done", Task{DueDate: &past, Done: true}, false},
		{"due in the future", Task{DueDate: &future}, false},
		{"due exactly now", Task{DueDate: &now}, false}, // Before(now) is false at the boundary
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.task.IsOverdue(now); got != c.want {
				t.Errorf("IsOverdue() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestSubtaskProgress(t *testing.T) {
	task := NewTask("parent")
	if done, total := task.SubtaskProgress(); done != 0 || total != 0 {
		t.Fatalf("SubtaskProgress() on empty task = (%d, %d), want (0, 0)", done, total)
	}

	task.AddSubtask("one")
	task.AddSubtask("two")
	task.AddSubtask("three")

	task.ToggleSubtask(task.Subtasks[0].ID)
	task.ToggleSubtask(task.Subtasks[2].ID)

	done, total := task.SubtaskProgress()
	if done != 2 || total != 3 {
		t.Errorf("SubtaskProgress() = (%d, %d), want (2, 3)", done, total)
	}

	// Toggling an unknown ID is a no-op, not a panic.
	task.ToggleSubtask("does-not-exist")
	done, total = task.SubtaskProgress()
	if done != 2 || total != 3 {
		t.Errorf("SubtaskProgress() after no-op toggle = (%d, %d), want (2, 3)", done, total)
	}
}
