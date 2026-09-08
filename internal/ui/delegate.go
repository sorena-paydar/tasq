package ui

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/sorena-paydar/tasq/internal/model"
)

// taskDelegate is a custom bubbles/list.ItemDelegate that renders each task
// as two lines: a checkbox/priority-chip/title line, and a dimmed metadata
// line (due date, project, tags, subtask progress).
type taskDelegate struct {
	theme  Theme
	styles Styles
}

func newTaskDelegate(theme Theme) taskDelegate {
	return taskDelegate{theme: theme, styles: NewStyles(theme)}
}

func (d taskDelegate) Height() int  { return 2 }
func (d taskDelegate) Spacing() int { return 1 }

// Update is a no-op: tasq handles task mutations (toggle/edit/delete) at
// the root Model level rather than per-item, so there's nothing for the
// delegate itself to react to yet.
func (d taskDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }

func (d taskDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	ti, ok := item.(taskItem)
	if !ok {
		return
	}
	task := ti.Task

	checkbox := "[ ]"
	titleStyle := lipgloss.NewStyle()
	switch {
	case task.Done:
		checkbox = "[x]"
		titleStyle = d.styles.Done
	case task.IsOverdue(time.Now()):
		titleStyle = d.styles.Overdue
	}
	if index == m.Index() {
		titleStyle = d.styles.Selected
	}

	title := d.renderTitle(m, index, task.Title, titleStyle)
	pill := d.priorityPill(task.Priority)
	line := fmt.Sprintf("%s %s %s", checkbox, pill, title)

	meta := d.styles.Dim.Render(metaLine(task))

	fmt.Fprintf(w, "%s\n%s", line, meta)
}

// renderTitle styles title with base, highlighting any fuzzy-filter
// matches (from bubbles/list's built-in sahilm/fuzzy-backed filter) that
// fall within the title itself, since taskItem.FilterValue() also includes
// project/tags that aren't rendered here.
func (d taskDelegate) renderTitle(m list.Model, index int, title string, base lipgloss.Style) string {
	isFiltered := m.FilterState() == list.Filtering || m.FilterState() == list.FilterApplied
	if !isFiltered {
		return base.Render(title)
	}

	matched := matchedTitleRunes(m.MatchesForItem(index), title)
	if len(matched) == 0 {
		return base.Render(title)
	}

	unmatched := base.Inline(true)
	matchedStyle := unmatched.Inherit(d.styles.FilterMatch)
	return lipgloss.StyleRunes(title, matched, matchedStyle, unmatched)
}

// priorityPill renders a task's priority as a colored dot, labeled with
// the priority name for high/urgent tasks so the ones that matter most
// visually stand out — low/medium tasks stay a plain dot so the common
// case doesn't get noisy.
func (d taskDelegate) priorityPill(p model.Priority) string {
	color := d.theme.PriorityColor(p)
	if p == model.PriorityHigh || p == model.PriorityUrgent {
		return lipgloss.NewStyle().Bold(true).Foreground(color).Render("● " + p.String())
	}
	return lipgloss.NewStyle().Foreground(color).Render("●")
}

// matchedTitleRunes keeps only the rune indices from a FilterValue() match
// that fall within title, dropping any that landed in the project/tags
// suffix taskItem.FilterValue() appends after the title.
func matchedTitleRunes(matched []int, title string) []int {
	titleRuneLen := len([]rune(title))
	var inTitle []int
	for _, i := range matched {
		if i < titleRuneLen {
			inTitle = append(inTitle, i)
		}
	}
	return inTitle
}

// metaLine renders a task's secondary line: due date, project, tags, and
// subtask progress, whichever are present. Returns an em dash placeholder
// when a task has none of these, so every row keeps its second line.
func metaLine(task model.Task) string {
	var parts []string

	if task.DueDate != nil {
		parts = append(parts, "due "+relativeDate(*task.DueDate))
	}
	if task.Project != "" {
		parts = append(parts, "#"+task.Project)
	}
	if len(task.Tags) > 0 {
		parts = append(parts, strings.Join(task.Tags, ", "))
	}
	if done, total := task.SubtaskProgress(); total > 0 {
		parts = append(parts, progressBar(done, total, subtaskBarWidth))
	}

	if len(parts) == 0 {
		return "  —"
	}
	return "  " + strings.Join(parts, " · ")
}

// subtaskBarWidth is how many cells wide a task row's subtask progress bar
// is (see progressBar), chosen to keep the compact metadata line from
// getting too wide.
const subtaskBarWidth = 8

// progressBar renders a compact block-character bar like "▓▓▓▓▓░░░ 63%"
// for done/total at the given width in cells.
func progressBar(done, total, width int) string {
	if total <= 0 || width <= 0 {
		return ""
	}
	filled := width * done / total
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	pct := done * 100 / total
	return strings.Repeat("▓", filled) + strings.Repeat("░", width-filled) + fmt.Sprintf(" %d%%", pct)
}

// relativeDate renders due relative to the current day as "today",
// "tomorrow", "in Nd", or "Nd overdue".
func relativeDate(due time.Time) string {
	days := int(truncateToDay(due).Sub(truncateToDay(time.Now())).Hours() / 24)

	switch {
	case days == 0:
		return "today"
	case days == 1:
		return "tomorrow"
	case days == -1:
		return "1d overdue"
	case days < 0:
		return fmt.Sprintf("%dd overdue", -days)
	default:
		return fmt.Sprintf("in %dd", days)
	}
}

func truncateToDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}
