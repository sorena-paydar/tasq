package ui

import (
	"github.com/charmbracelet/bubbles/list"

	"github.com/sorena-paydar/tasq/internal/model"
)

// numSortModes is the count of model.SortMode values, used to wrap
// sort-cycling.
const numSortModes = int(model.SortByDueDate) + 1

// nextSortMode returns the SortMode that follows mode, wrapping back to the
// first mode after the last.
func nextSortMode(mode model.SortMode) model.SortMode {
	return model.SortMode((int(mode) + 1) % numSortModes)
}

// rebuildItems reapplies the active sort (and, in a later commit, filter)
// to m.tasks and refreshes the list's items to match. m.tasks itself keeps
// its own (load/append) order; only the displayed items are reordered.
func (m *Model) rebuildItems() {
	sorted := model.SortTasks(m.tasks, m.sort)
	items := make([]list.Item, len(sorted))
	for i, t := range sorted {
		items[i] = taskItem{t}
	}
	m.list.SetItems(items)
}
