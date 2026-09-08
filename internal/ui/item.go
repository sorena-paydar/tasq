package ui

import (
	"strings"

	"github.com/sorena-paydar/tasq/internal/model"
)

// taskItem adapts a model.Task to the bubbles/list.Item interface.
type taskItem struct {
	model.Task
}

func (t taskItem) Title() string       { return t.Task.Title }
func (t taskItem) Description() string { return t.Task.Notes }

// FilterValue is what bubbles/list's built-in fuzzy filter (backed by
// sahilm/fuzzy) matches against, so it includes title, project, and tags —
// searching "work" or a tag finds a task even if neither appears in the
// title. Match-highlighting in the delegate only highlights runes that
// fall within the title portion (see matchedTitleRunes), so this order
// (title first) matters.
func (t taskItem) FilterValue() string {
	parts := []string{t.Task.Title}
	if t.Task.Project != "" {
		parts = append(parts, t.Task.Project)
	}
	parts = append(parts, t.Task.Tags...)
	return strings.Join(parts, " ")
}
