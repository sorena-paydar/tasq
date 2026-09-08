package ui

import (
	"testing"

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
