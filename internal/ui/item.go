package ui

import "github.com/sorena-paydar/tasq/internal/model"

// taskItem adapts a model.Task to the bubbles/list.Item interface.
type taskItem struct {
	model.Task
}

func (t taskItem) Title() string       { return t.Task.Title }
func (t taskItem) Description() string { return t.Task.Notes }
func (t taskItem) FilterValue() string { return t.Task.Title }
