package board

import "strings"

// ANSI 24-bit background colors approximating each tile.
var tileColors = map[Code]string{
	Red:    "\x1b[48;2;214;40;40m",
	Orange: "\x1b[48;2;247;127;0m",
	Yellow: "\x1b[48;2;252;191;73m",
	Green:  "\x1b[48;2;42;157;84m",
	Blue:   "\x1b[48;2;29;98;199m",
	Violet: "\x1b[48;2;123;63;181m",
	White:  "\x1b[48;2;240;240;240m",
	// Black is left out on purpose: the board shows it as an empty tile,
	// so it renders like Blank.
}

const (
	cellBackground = "\x1b[48;2;60;60;60m\x1b[38;2;255;255;255m"
	reset          = "\x1b[0m"
)

var codeRunes = func() map[Code]rune {
	m := map[Code]rune{}
	for r, c := range runeCodes {
		m[c] = r
	}
	m[Blank] = ' '
	m[Black] = ' '
	return m
}()

// Render draws the grid for a terminal: each cell is two columns wide,
// color tiles are solid blocks and characters are white on dark gray.
func Render(g Grid) string {
	var b strings.Builder
	for _, row := range g {
		for _, code := range row {
			if bg, ok := tileColors[code]; ok {
				b.WriteString(bg + "  " + reset)
				continue
			}
			b.WriteString(cellBackground + string(codeRunes[code]) + " " + reset)
		}
		b.WriteString("\n")
	}
	return b.String()
}
