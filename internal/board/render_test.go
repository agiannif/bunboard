package board

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	var g Grid
	g[0] = Left("H")
	g[1][0] = Red
	g[2][0] = Heart

	out := Render(g)
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != Rows {
		t.Fatalf("got %d lines, want %d", len(lines), Rows)
	}
	if !strings.Contains(lines[0], "H ") {
		t.Errorf("row 0 missing glyph: %q", lines[0])
	}
	if !strings.Contains(lines[1], "\x1b[") {
		t.Errorf("row 1 missing ANSI color: %q", lines[1])
	}
	if !strings.Contains(lines[2], "♥") {
		t.Errorf("row 2 missing heart: %q", lines[2])
	}
}

// The Note shows a black tile the same as an empty one, so previews must
// too, or drawings that look fine in the terminal fall apart on the board.
func TestRenderBlackLooksBlank(t *testing.T) {
	var black, blank Grid
	black[0][0] = Black
	if Render(black) != Render(blank) {
		t.Error("a black tile renders differently from a blank one")
	}
}
