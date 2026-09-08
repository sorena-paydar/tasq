package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/sorena-paydar/tasq/internal/model"
)

func TestProgressBar(t *testing.T) {
	cases := []struct {
		name             string
		done, total, w   int
		wantFilled       int
		wantEmpty        int
		wantPctSubstring string
	}{
		{"empty", 0, 4, 8, 0, 8, "0%"},
		{"half", 2, 4, 8, 4, 4, "50%"},
		{"full", 4, 4, 8, 8, 0, "100%"},
		{"uneven rounds down", 1, 3, 8, 2, 6, "33%"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := progressBar(c.done, c.total, c.w)
			if n := strings.Count(got, "▓"); n != c.wantFilled {
				t.Errorf("progressBar(%d,%d,%d) filled cells = %d, want %d (in %q)", c.done, c.total, c.w, n, c.wantFilled, got)
			}
			if n := strings.Count(got, "░"); n != c.wantEmpty {
				t.Errorf("progressBar(%d,%d,%d) empty cells = %d, want %d (in %q)", c.done, c.total, c.w, n, c.wantEmpty, got)
			}
			if !strings.Contains(got, c.wantPctSubstring) {
				t.Errorf("progressBar(%d,%d,%d) = %q, want it to contain %q", c.done, c.total, c.w, got, c.wantPctSubstring)
			}
		})
	}
}

func TestProgressBarZeroTotalOrWidth(t *testing.T) {
	if got := progressBar(0, 0, 8); got != "" {
		t.Errorf("progressBar(0,0,8) = %q, want empty string", got)
	}
	if got := progressBar(1, 4, 0); got != "" {
		t.Errorf("progressBar(1,4,0) = %q, want empty string", got)
	}
}

func TestPriorityPillLabelsOnlyHighAndUrgent(t *testing.T) {
	d := newTaskDelegate(ClaudeTheme)

	for _, p := range []model.Priority{model.PriorityLow, model.PriorityMedium} {
		if got := d.priorityPill(p); strings.Contains(got, p.String()) {
			t.Errorf("priorityPill(%v) = %q, expected no priority-name label for low/medium", p, got)
		}
	}
	for _, p := range []model.Priority{model.PriorityHigh, model.PriorityUrgent} {
		if got := d.priorityPill(p); !strings.Contains(got, p.String()) {
			t.Errorf("priorityPill(%v) = %q, expected it to contain %q", p, got, p.String())
		}
	}
}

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
	for _, want := range []string{"#work", "errand, urgent", "50%"} {
		if !strings.Contains(got, want) {
			t.Errorf("metaLine() = %q, want it to contain %q", got, want)
		}
	}
}
