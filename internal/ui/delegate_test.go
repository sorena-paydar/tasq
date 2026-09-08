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

func TestMatchedTitleRunesKeepsOnlyIndicesWithinTitle(t *testing.T) {
	title := "buy milk" // 8 runes: indices 0-7

	cases := []struct {
		name    string
		matched []int
		want    []int
	}{
		{"all within title", []int{0, 4}, []int{0, 4}},
		{"mix of in and out of range", []int{0, 8, 9}, []int{0}},
		{"all out of range (matched project/tags)", []int{8, 12}, nil},
		{"empty", nil, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := matchedTitleRunes(c.matched, title)
			if len(got) != len(c.want) {
				t.Fatalf("matchedTitleRunes(%v, %q) = %v, want %v", c.matched, title, got, c.want)
			}
			for i := range c.want {
				if got[i] != c.want[i] {
					t.Errorf("matchedTitleRunes(%v, %q)[%d] = %d, want %d", c.matched, title, i, got[i], c.want[i])
				}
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
