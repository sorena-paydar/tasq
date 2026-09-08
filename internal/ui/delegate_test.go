package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/sorena-paydar/tasq/internal/model"
)

func TestRelativeDate(t *testing.T) {
	now := truncateToDay(time.Now())

	cases := []struct {
		name string
		due  time.Time
		want string
	}{
		{"today", now, "today"},
		{"tomorrow", now.AddDate(0, 0, 1), "tomorrow"},
		{"in 3 days", now.AddDate(0, 0, 3), "in 3d"},
		{"1 day overdue", now.AddDate(0, 0, -1), "1d overdue"},
		{"3 days overdue", now.AddDate(0, 0, -3), "3d overdue"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := relativeDate(c.due); got != c.want {
				t.Errorf("relativeDate(%v) = %q, want %q", c.due, got, c.want)
			}
		})
	}
}

func TestMetaLineEmptyTask(t *testing.T) {
	task := model.NewTask("bare task")
	if got, want := metaLine(task), "  —"; got != want {
		t.Errorf("metaLine() = %q, want %q", got, want)
	}
}

func TestMetaLineIncludesProjectTagsAndProgress(t *testing.T) {
	task := model.NewTask("full task")
	task.Project = "work"
	task.Tags = []string{"errand", "urgent"}
	task.AddSubtask("a")
	task.AddSubtask("b")
	task.ToggleSubtask(task.Subtasks[0].ID)

	got := metaLine(task)
	for _, want := range []string{"#work", "errand, urgent", "[1/2]"} {
		if !strings.Contains(got, want) {
			t.Errorf("metaLine() = %q, want it to contain %q", got, want)
		}
	}
}
