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

	// FrameBorder colors the outer box's border line characters; FrameTitle
	// styles the app name spliced directly into its top border line — see
	// renderTitledBox — rather than as a separate title bar inside the
	// content.
	FrameBorder lipgloss.Style
	FrameTitle  lipgloss.Style

	// SectionHeader/SectionRule render a "── Label ──────" full-width
	// divider (see sectionDivider) that separates parts of a screen, e.g.
	// Notes from Subtasks on the detail screen.
	SectionHeader lipgloss.Style
	SectionRule   lipgloss.Style
}

// NewStyles derives a Styles set from t.
func NewStyles(t Theme) Styles {
	return Styles{
		Title:         lipgloss.NewStyle().Bold(true).Foreground(t.Base),
		Selected:      lipgloss.NewStyle().Bold(true).Foreground(t.Accent),
		Overdue:       lipgloss.NewStyle().Bold(true).Foreground(t.Danger),
		Done:          lipgloss.NewStyle().Strikethrough(true).Foreground(t.Subtle),
		Dim:           lipgloss.NewStyle().Foreground(t.Subtle),
		Success:       lipgloss.NewStyle().Bold(true).Foreground(t.Success),
		FilterMatch:   lipgloss.NewStyle().Foreground(t.Accent).Underline(true).Bold(true),
		FrameBorder:   lipgloss.NewStyle().Foreground(t.Accent),
		FrameTitle:    lipgloss.NewStyle().Bold(true).Foreground(t.Accent),
		SectionHeader: lipgloss.NewStyle().Bold(true).Foreground(t.Accent),
		SectionRule:   lipgloss.NewStyle().Foreground(t.Subtle),
	}
}
