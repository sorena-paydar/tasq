package ui

import "github.com/charmbracelet/lipgloss"

// Styles are lipgloss.Style values derived once from an active Theme, so
// delegate/form/detail rendering never hardcodes colors directly.
type Styles struct {
	Title       lipgloss.Style
	Selected    lipgloss.Style
	Overdue     lipgloss.Style
	Done        lipgloss.Style
	Dim         lipgloss.Style
	Success     lipgloss.Style
	FilterMatch lipgloss.Style
	// Frame is the rounded, accent-colored border every screen renders
	// inside of (see Model.renderFrame), echoing Claude Code's own boxed
	// panels. Its Width/Height are set per-render from the terminal size,
	// not baked in here.
	Frame lipgloss.Style
}

// NewStyles derives a Styles set from t.
func NewStyles(t Theme) Styles {
	return Styles{
		Title:       lipgloss.NewStyle().Bold(true).Foreground(t.Base),
		Selected:    lipgloss.NewStyle().Bold(true).Foreground(t.Accent),
		Overdue:     lipgloss.NewStyle().Bold(true).Foreground(t.Danger),
		Done:        lipgloss.NewStyle().Strikethrough(true).Foreground(t.Subtle),
		Dim:         lipgloss.NewStyle().Foreground(t.Subtle),
		Success:     lipgloss.NewStyle().Bold(true).Foreground(t.Success),
		FilterMatch: lipgloss.NewStyle().Foreground(t.Accent).Underline(true).Bold(true),
		Frame: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.Accent).
			Padding(0, 1),
	}
}
