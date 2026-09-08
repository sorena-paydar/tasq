package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Priority indicates how urgently a task needs attention.
type Priority int

const (
	PriorityLow Priority = iota
	PriorityMedium
	PriorityHigh
	PriorityUrgent
)

// String renders a Priority as its lowercase name.
func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "low"
	case PriorityMedium:
		return "medium"
	case PriorityHigh:
		return "high"
	case PriorityUrgent:
		return "urgent"
	default:
		return "unknown"
	}
}

// ParsePriority parses a Priority from its string name (case-insensitive
// names are not handled here; callers should normalize case first).
func ParsePriority(s string) (Priority, error) {
	switch s {
	case "low":
		return PriorityLow, nil
	case "medium":
		return PriorityMedium, nil
	case "high":
		return PriorityHigh, nil
	case "urgent":
		return PriorityUrgent, nil
	default:
		return 0, fmt.Errorf("model: unknown priority %q", s)
	}
}

// Subtask is a single checklist item nested under a Task.
type Subtask struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Task is a single todo item, optionally organized under a project, tagged,
// prioritized, due by a date, and broken down into subtasks.
type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Notes       string     `json:"notes,omitempty"`
	Done        bool       `json:"done"`
	Priority    Priority   `json:"priority"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Project     string     `json:"project,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
	Subtasks    []Subtask  `json:"subtasks,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// NewTask creates a Task with a fresh ID and timestamps set to now.
func NewTask(title string) Task {
	now := time.Now()
	return Task{
		ID:        uuid.NewString(),
		Title:     title,
		Priority:  PriorityMedium,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Toggle flips the task's Done state, setting or clearing CompletedAt and
// bumping UpdatedAt to now.
func (t *Task) Toggle() {
	t.Done = !t.Done
	now := time.Now()
	if t.Done {
		t.CompletedAt = &now
	} else {
		t.CompletedAt = nil
	}
	t.UpdatedAt = now
}

// IsOverdue reports whether the task has a due date strictly before now and
// is not yet done.
func (t Task) IsOverdue(now time.Time) bool {
	if t.Done || t.DueDate == nil {
		return false
	}
	return t.DueDate.Before(now)
}

// SubtaskProgress returns how many of the task's subtasks are done, and how
// many exist in total.
func (t Task) SubtaskProgress() (done, total int) {
	for _, s := range t.Subtasks {
		total++
		if s.Done {
			done++
		}
	}
	return done, total
}

// AddSubtask appends a new, not-done subtask with the given title and bumps
// UpdatedAt.
func (t *Task) AddSubtask(title string) {
	t.Subtasks = append(t.Subtasks, Subtask{ID: uuid.NewString(), Title: title})
	t.UpdatedAt = time.Now()
}

// ToggleSubtask flips the Done state of the subtask with the given ID, if
// present, and bumps UpdatedAt.
func (t *Task) ToggleSubtask(id string) {
	for i := range t.Subtasks {
		if t.Subtasks[i].ID == id {
			t.Subtasks[i].Done = !t.Subtasks[i].Done
			t.UpdatedAt = time.Now()
			return
		}
	}
}
