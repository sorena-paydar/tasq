package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/sorena-paydar/tasq/internal/model"
)

// Theme is a small palette the rest of the UI derives its styles from.
// Additional built-in themes (light, dracula) are added in a later commit
// alongside theme-cycling; for now DarkTheme is the only one wired in.
type Theme struct {
	Name string

	Base    lipgloss.Color
	Subtle  lipgloss.Color
	Accent  lipgloss.Color
	Danger  lipgloss.Color
	Warning lipgloss.Color
	Success lipgloss.Color
}

// PriorityColor returns the color a task's priority chip should render in.
func (t Theme) PriorityColor(p model.Priority) lipgloss.Color {
	switch p {
	case model.PriorityLow:
		return t.Subtle
	case model.PriorityMedium:
		return t.Base
	case model.PriorityHigh:
		return t.Warning
	case model.PriorityUrgent:
		return t.Danger
	default:
		return t.Base
	}
}

// DarkTheme is tasq's default color theme.
var DarkTheme = Theme{
	Name:    "dark",
	Base:    lipgloss.Color("252"),
	Subtle:  lipgloss.Color("243"),
	Accent:  lipgloss.Color("212"),
	Danger:  lipgloss.Color("204"),
	Warning: lipgloss.Color("214"),
	Success: lipgloss.Color("120"),
}
