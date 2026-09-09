package ui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"

	"github.com/sorena-paydar/tasq/internal/model"
)

// Theme is a small palette the rest of the UI derives its styles from.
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

// ClaudeTheme mirrors Claude Code's own terminal palette: a warm off-white
// foreground and its signature rust/orange accent. It's tasq's default.
var ClaudeTheme = Theme{
	Name:    "claude",
	Base:    lipgloss.Color("#F4F0EC"),
	Subtle:  lipgloss.Color("#8A8A86"),
	Accent:  lipgloss.Color("#D97757"),
	Danger:  lipgloss.Color("#E5484D"),
	Warning: lipgloss.Color("#DBAB4E"),
	Success: lipgloss.Color("#4CAF7D"),
}

// TokyoNightTheme ports the popular Tokyo Night color scheme: a deep
// blue-gray background implied by the terminal, lavender/blue accents,
// and muted status colors. It's tasq's default.
var TokyoNightTheme = Theme{
	Name:    "tokyonight",
	Base:    lipgloss.Color("#c0caf5"),
	Subtle:  lipgloss.Color("#565f89"),
	Accent:  lipgloss.Color("#7aa2f7"),
	Danger:  lipgloss.Color("#f7768e"),
	Warning: lipgloss.Color("#e0af68"),
	Success: lipgloss.Color("#9ece6a"),
}

// DarkTheme is a plain, no-brand dark color theme.
var DarkTheme = Theme{
	Name:    "dark",
	Base:    lipgloss.Color("252"),
	Subtle:  lipgloss.Color("243"),
	Accent:  lipgloss.Color("212"),
	Danger:  lipgloss.Color("204"),
	Warning: lipgloss.Color("214"),
	Success: lipgloss.Color("120"),
}

// LightTheme suits light-background terminals.
var LightTheme = Theme{
	Name:    "light",
	Base:    lipgloss.Color("235"),
	Subtle:  lipgloss.Color("243"),
	Accent:  lipgloss.Color("57"),
	Danger:  lipgloss.Color("160"),
	Warning: lipgloss.Color("94"),
	Success: lipgloss.Color("28"),
}

// DraculaTheme is a port of the popular Dracula color scheme.
var DraculaTheme = Theme{
	Name:    "dracula",
	Base:    lipgloss.Color("#f8f8f2"),
	Subtle:  lipgloss.Color("#6272a4"),
	Accent:  lipgloss.Color("#bd93f9"),
	Danger:  lipgloss.Color("#ff5555"),
	Warning: lipgloss.Color("#ffb86c"),
	Success: lipgloss.Color("#50fa7b"),
}

// Themes is every built-in theme, in cycling order. 't' advances through
// them; the first whose Name matches config.Config.Theme is used on
// startup (falling back to Themes[0], TokyoNightTheme, if none match).
var Themes = []Theme{TokyoNightTheme, ClaudeTheme, DarkTheme, LightTheme, DraculaTheme}

// themeIndexByName returns the index of the theme named name in Themes, or
// 0 (TokyoNightTheme) if no theme has that name.
func themeIndexByName(name string) int {
	for i, t := range Themes {
		if t.Name == name {
			return i
		}
	}
	return 0
}

// applyListChrome retints list.Model's own chrome to match theme, since
// list.DefaultStyles() otherwise hardcodes its own colors independent of
// tasq's Theme. The app's own title now lives in the outer frame's border
// (see renderTitledBox) rather than list's own title bar, so that bar is
// hidden entirely — only its "N items" status line remains, retinted here.
func applyListChrome(l *list.Model, theme Theme) {
	l.SetShowTitle(false)
	l.Styles.StatusBar = lipgloss.NewStyle().Foreground(theme.Subtle)
}
