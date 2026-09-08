package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestFrameContentSize(t *testing.T) {
	cases := []struct {
		name          string
		width, height int
		wantW, wantH  int
	}{
		{"typical terminal", 100, 30, 96, 28},
		{"exact minimum", frameBorderOverhead + framePaddingOverhead, frameBorderOverhead, 0, 0},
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

func TestFrameBoxSizeIsContentSizePlusPadding(t *testing.T) {
	// frameBoxSize is what gets passed to Styles.Frame's Width()/Height().
	// lipgloss's Width() bakes horizontal padding into that same budget
	// (padding is carved out of it, not added on top), so frameBoxSize
	// must be exactly framePaddingOverhead wider than frameContentSize —
	// getting this wrong doesn't error, it just makes content wrap 2
	// cells early (see TestRenderFrameLinesAllMatchTerminalWidth).
	m := Model{width: 100, height: 30}
	contentW, contentH := m.frameContentSize()
	boxW, boxH := m.frameBoxSize()

	if boxW != contentW+framePaddingOverhead {
		t.Errorf("frameBoxSize width = %d, want frameContentSize width (%d) + %d", boxW, contentW, framePaddingOverhead)
	}
	if boxH != contentH {
		t.Errorf("frameBoxSize height = %d, want frameContentSize height (%d) unchanged (no vertical padding)", boxH, contentH)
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

// TestRenderFrameLinesAllMatchTerminalWidth is a regression test for a bug
// where renderFrame passed frameContentSize's (padding-excluded) width to
// Styles.Frame.Width(), which lipgloss treats as *including* padding —
// under-sizing the box by framePaddingOverhead cells and silently
// wrapping any content line that used the full, correctly-computed
// frameContentSize budget (exactly what the status line does).
func TestRenderFrameLinesAllMatchTerminalWidth(t *testing.T) {
	m := Model{width: 100, height: 10, styles: NewStyles(ClaudeTheme)}
	contentW, _ := m.frameContentSize()

	// A content line that uses every cell of the budget list.SetView/
	// statusLine truncation are supposed to respect.
	content := strings.Repeat("x", contentW)
	got := m.renderFrame(content)

	for i, line := range strings.Split(got, "\n") {
		if w := ansi.StringWidth(line); w != m.width {
			t.Errorf("line %d width = %d, want exactly %d (terminal width): %q", i, w, m.width, line)
		}
	}
}
