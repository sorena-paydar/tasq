package ui

import (
	"testing"

	"github.com/sorena-paydar/tasq/internal/model"
)

func TestTaskItemFilterValueIncludesProjectAndTags(t *testing.T) {
	task := model.NewTask("buy milk")
	task.Project = "errands"
	task.Tags = []string{"grocery", "urgent"}

	got := taskItem{task}.FilterValue()
	want := "buy milk errands grocery urgent"
	if got != want {
		t.Errorf("FilterValue() = %q, want %q", got, want)
	}
}

func TestTaskItemFilterValueBareTitle(t *testing.T) {
	task := model.NewTask("buy milk")
	if got, want := (taskItem{task}).FilterValue(), "buy milk"; got != want {
		t.Errorf("FilterValue() = %q, want %q", got, want)
	}
}
