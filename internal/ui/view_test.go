package ui

import (
	"strings"
	"testing"
)

func TestFrameContentSize(t *testing.T) {
	cases := []struct {
		name          string
		width, height int
		wantW, wantH  int
	}{
		{"typical terminal", 100, 30, 96, 28},
		{"exact minimum", frameHorizontalOverhead, frameVerticalOverhead, 0, 0},
		{"smaller than overhead clamps to zero", 2, 1, 0, 0},
		{"zero size before first WindowSizeMsg", 0, 0, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := Model{width: c.width, height: c.height}
			gotW, gotH := m.frameContentSize()
			if gotW != c.wantW || gotH != c.wantH {
				t.Errorf("frameContentSize() = (%d, %d), want (%d, %d)", gotW, gotH, c.wantW, c.wantH)
			}
		})
	}
}

func TestRenderFrameProducesABorderedBox(t *testing.T) {
	m := Model{width: 40, height: 10, styles: NewStyles(ClaudeTheme)}
	got := m.renderFrame("hello")

	if !strings.Contains(got, "hello") {
		t.Errorf("renderFrame() output missing content:\n%s", got)
	}
	// A rounded border's corner runes should appear exactly once each.
	for _, corner := range []string{"╭", "╮", "╰", "╯"} {
		if strings.Count(got, corner) != 1 {
			t.Errorf("renderFrame() output should contain exactly one %q, got %d in:\n%s", corner, strings.Count(got, corner), got)
		}
	}
}
