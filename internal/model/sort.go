package model

import "sort"

// SortMode selects how a list of tasks should be ordered.
type SortMode int

const (
	// SortByCreated orders tasks by creation time, oldest first.
	SortByCreated SortMode = iota
	// SortByPriority orders tasks by priority, highest first.
	SortByPriority
	// SortByDueDate orders tasks by due date, soonest first; tasks with no
	// due date sort last.
	SortByDueDate
)

// String renders a SortMode as a short human-readable label.
func (m SortMode) String() string {
	switch m {
	case SortByCreated:
		return "created"
	case SortByPriority:
		return "priority"
	case SortByDueDate:
		return "due date"
	default:
		return "unknown"
	}
}

// SortTasks returns a stably-sorted copy of tasks according to mode. Ties
// are always broken by CreatedAt (oldest first) so ordering stays
// deterministic across repeated sorts.
func SortTasks(tasks []Task, mode SortMode) []Task {
	sorted := make([]Task, len(tasks))
	copy(sorted, tasks)

	less := func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		switch mode {
		case SortByPriority:
			if a.Priority != b.Priority {
				return a.Priority > b.Priority
			}
		case SortByDueDate:
			switch {
			case a.DueDate == nil && b.DueDate == nil:
				// fall through to CreatedAt tiebreak below
			case a.DueDate == nil:
				return false
			case b.DueDate == nil:
				return true
			case !a.DueDate.Equal(*b.DueDate):
				return a.DueDate.Before(*b.DueDate)
			}
		case SortByCreated:
			// handled by the tiebreak below
		}
		return a.CreatedAt.Before(b.CreatedAt)
	}

	sort.SliceStable(sorted, less)
	return sorted
}
