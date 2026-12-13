// Package board models a Vestaboard Note: a 3x15 grid of character codes.
package board

import (
	"fmt"
	"maps"
	"math"
	"unicode"
)

const (
	Rows = 3
	Cols = 15
)

// Code is a Vestaboard character code: a letter, digit, punctuation mark,
// symbol, or solid color tile.
type Code uint8

// Grid is the full contents of the board.
type Grid [Rows][Cols]Code

const (
	Blank  Code = 0
	Heart  Code = 62 // the Note shows a heart here; the Flagship shows a degree sign
	Red    Code = 63
	Orange Code = 64
	Yellow Code = 65
	Green  Code = 66
	Blue   Code = 67
	Violet Code = 68
	White  Code = 69
	Black  Code = 70
)

var runeCodes = func() map[rune]Code {
	m := map[rune]Code{' ': Blank, '♥': Heart}
	for i, r := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		m[r] = Code(1 + i)
	}
	for i, r := range "123456789" {
		m[r] = Code(27 + i)
	}
	m['0'] = 36
	maps.Copy(m, map[rune]Code{
		'!': 37, '@': 38, '#': 39, '$': 40, '(': 41, ')': 42, '-': 44, '+': 46,
		'&': 47, '=': 48, ';': 49, ':': 50, '\'': 52, '"': 53, '%': 54, ',': 55,
		'.': 56, '/': 59, '?': 60,
	})
	return m
}()

var colorNames = map[string]Code{
	"red": Red, "orange": Orange, "yellow": Yellow, "green": Green,
	"blue": Blue, "violet": Violet, "white": White, "black": Black,
}

// Encode returns the code for r, uppercasing letters. Unsupported runes
// return Blank and false.
func Encode(r rune) (Code, bool) {
	c, ok := runeCodes[unicode.ToUpper(r)]
	return c, ok
}

// Supported reports whether every rune in s can be shown on the board.
func Supported(s string) bool {
	for _, r := range s {
		if _, ok := Encode(r); !ok {
			return false
		}
	}
	return true
}

// Left lays s out left-aligned in one row. Unsupported runes become blank
// and anything past 15 columns is cut off.
func Left(s string) [Cols]Code {
	var row [Cols]Code
	for i, r := range []rune(s) {
		if i >= Cols {
			break
		}
		row[i], _ = Encode(r)
	}
	return row
}

// Center lays s out centered in one row, leaning left when the padding is
// uneven.
func Center(s string) [Cols]Code {
	runes := []rune(s)
	if len(runes) >= Cols {
		return Left(s)
	}
	var row [Cols]Code
	offset := (Cols - len(runes)) / 2
	for i, r := range runes {
		row[offset+i], _ = Encode(r)
	}
	return row
}

// ColorByName maps a lowercase color name to its tile code.
func ColorByName(name string) (Code, bool) {
	c, ok := colorNames[name]
	return c, ok
}

// IsBlank reports whether every cell is blank.
func (g Grid) IsBlank() bool {
	return g == Grid{}
}

// Ints converts the grid to the [][]int shape the Vestaboard API uses.
func (g Grid) Ints() [][]int {
	out := make([][]int, Rows)
	for r := range g {
		out[r] = make([]int, Cols)
		for c, code := range g[r] {
			out[r][c] = int(code)
		}
	}
	return out
}

// FromInts converts API rows back to a Grid, rejecting anything that isn't
// exactly 3x15. Any code that fits in a Code is accepted: messages posted
// from the Vestaboard app may use codes bunboard never sends itself.
func FromInts(rows [][]int) (Grid, error) {
	var g Grid
	if len(rows) != Rows {
		return g, fmt.Errorf("expected %d rows, got %d", Rows, len(rows))
	}
	for r, row := range rows {
		if len(row) != Cols {
			return g, fmt.Errorf("row %d: expected %d columns, got %d", r, Cols, len(row))
		}
		for c, v := range row {
			if v < 0 || v > math.MaxUint8 {
				return g, fmt.Errorf("row %d col %d: invalid code %d", r, c, v)
			}
			g[r][c] = Code(v)
		}
	}
	return g, nil
}
