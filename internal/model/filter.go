package model

import "time"

// FilterOptions selects a subset of tasks to display. The zero value shows
// everything (including done tasks).
type FilterOptions struct {
	// Project, if non-empty, keeps only tasks with an exact match on
	// Task.Project.
	Project string
	// Tag, if non-empty, keeps only tasks that carry this tag.
	Tag string
	// ShowDone, when false, hides tasks that are done.
	ShowDone bool
	// OverdueOnly, when true, keeps only tasks that are overdue as of Now.
	OverdueOnly bool
	// Now is the reference time used for OverdueOnly. Callers should set it
	// explicitly (e.g. time.Now()); the zero value makes OverdueOnly a no-op
	// since no due date is ever "before" time's zero value in practice.
	Now time.Time
}

// FilterTasks returns the subset of tasks matching opts. The relative order
// of matching tasks is preserved.
func FilterTasks(tasks []Task, opts FilterOptions) []Task {
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		if !opts.ShowDone && t.Done {
			continue
		}
		if opts.Project != "" && t.Project != opts.Project {
			continue
		}
		if opts.Tag != "" && !hasTag(t.Tags, opts.Tag) {
			continue
		}
		if opts.OverdueOnly && !t.IsOverdue(opts.Now) {
			continue
		}
		out = append(out, t)
	}
	return out
}

func hasTag(tags []string, tag string) bool {
	for _, t := range tags {
		if t == tag {
			return true
		}
	}
	return false
}
