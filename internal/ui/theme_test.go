package ui

import "testing"

func TestThemeIndexByName(t *testing.T) {
	cases := []struct {
		name string
		want int
	}{
		{"tokyonight", 0},
		{"claude", 1},
		{"dark", 2},
		{"light", 3},
		{"dracula", 4},
		{"nonexistent", 0}, // falls back to TokyoNightTheme
		{"", 0},
	}
	for _, c := range cases {
		if got := themeIndexByName(c.name); got != c.want {
			t.Errorf("themeIndexByName(%q) = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestThemesAreUniquelyNamed(t *testing.T) {
	seen := map[string]bool{}
	for _, th := range Themes {
		if seen[th.Name] {
			t.Errorf("duplicate theme name %q", th.Name)
		}
		seen[th.Name] = true
	}
}
