package ui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/model"
)

// Model is tasq's root Bubble Tea model. It currently holds only what's
// needed to render a static list of sample tasks; storage, forms, and the
// rest of the app's screens are wired in over subsequent commits.
type Model struct {
	list list.Model
}

// New constructs the root Model with a hardcoded sample task list, purely
// to prove out the Bubble Tea plumbing before real data is wired in.
func New() Model {
	sample := []model.Task{
		model.NewTask("write the tasq README"),
		model.NewTask("wire up the JSON store"),
		model.NewTask("add priorities and due dates"),
	}

	items := make([]list.Item, len(sample))
	for i, t := range sample {
		items[i] = taskItem{t}
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "tasq"

	return Model{list: l}
}

func (m Model) Init() tea.Cmd {
	return nil
}
