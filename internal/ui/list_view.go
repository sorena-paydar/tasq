package ui

import (
	"sort"
	"time"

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

// rebuildItems reapplies the active filter and sort to m.tasks and
// refreshes the list's items to match. m.tasks itself keeps its own
// (load/append) order; only the displayed items are filtered/reordered.
func (m *Model) rebuildItems() {
	m.filter.Now = time.Now()
	visible := model.FilterTasks(m.tasks, m.filter)
	sorted := model.SortTasks(visible, m.sort)

	items := make([]list.Item, len(sorted))
	for i, t := range sorted {
		items[i] = taskItem{t}
	}
	m.list.SetItems(items)
}

// distinctProjects returns the sorted, deduplicated set of non-empty
// project names across tasks.
func distinctProjects(tasks []model.Task) []string {
	seen := make(map[string]bool)
	var projects []string
	for _, t := range tasks {
		if t.Project == "" || seen[t.Project] {
			continue
		}
		seen[t.Project] = true
		projects = append(projects, t.Project)
	}
	sort.Strings(projects)
	return projects
}

// distinctTags returns the sorted, deduplicated set of tags across tasks.
func distinctTags(tasks []model.Task) []string {
	seen := make(map[string]bool)
	var tags []string
	for _, t := range tasks {
		for _, tag := range t.Tags {
			if seen[tag] {
				continue
			}
			seen[tag] = true
			tags = append(tags, tag)
		}
	}
	sort.Strings(tags)
	return tags
}

// nextFilterValue cycles current through "" (no filter) followed by each
// of options in order, wrapping back to "" after the last. If current
// isn't found in the cycle (e.g. its task was deleted), it also wraps to
// "".
func nextFilterValue(options []string, current string) string {
	all := append([]string{""}, options...)
	for i, v := range all {
		if v == current {
			return all[(i+1)%len(all)]
		}
	}
	return ""
}
