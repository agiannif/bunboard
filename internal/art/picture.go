// Package art draws the daytime pictures: weather scenes, holidays, seasons,
// and abstract patterns.
package art

import (
	"fmt"
	"unicode"

	"github.com/agiannif/bunboard/internal/board"
)

// pictureColors is the legend for picture literals: lowercase letters are
// color tiles and '.' is a blank tile. Everything else is a character.
var pictureColors = map[rune]board.Code{
	'r': board.Red, 'o': board.Orange, 'y': board.Yellow, 'g': board.Green,
	'b': board.Blue, 'v': board.Violet, 'w': board.White, 'k': board.Black,
	'.': board.Blank,
}

// Picture parses three 15-rune lines into a grid. Lowercase r o y g b v w k
// are color tiles, '.' is blank, and uppercase letters, digits, punctuation
// and ♥ are shown as characters.
func Picture(lines [3]string) (board.Grid, error) {
	var g board.Grid
	for r, line := range lines {
		runes := []rune(line)
		if len(runes) != board.Cols {
			return g, fmt.Errorf("line %d has %d runes, want %d: %q", r, len(runes), board.Cols, line)
		}
		for c, ch := range runes {
			if code, ok := pictureColors[ch]; ok {
				g[r][c] = code
				continue
			}
			code, ok := board.Encode(ch)
			if !ok || ch == ' ' || unicode.IsLower(ch) {
				return g, fmt.Errorf("line %d col %d: %q is not in the picture legend", r, c, ch)
			}
			g[r][c] = code
		}
	}
	return g, nil
}

// MustPicture is Picture for package-level picture data.
func MustPicture(lines [3]string) board.Grid {
	g, err := Picture(lines)
	if err != nil {
		panic(err)
	}
	return g
}

// Named is a fixed picture and what it is for. Tag selects it within its
// theme: a weather kind, a holiday id, or a season.
type Named struct {
	Name, Theme, Tag string
	Grid             board.Grid
}

// ByTag returns the pictures for one theme and tag.
func ByTag(theme, tag string) []Named {
	var out []Named
	for _, p := range Pictures {
		if p.Theme == theme && p.Tag == tag {
			out = append(out, p)
		}
	}
	return out
}
