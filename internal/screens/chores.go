package screens

import (
	"fmt"
	"time"

	"github.com/agiannif/bunboard/internal/board"
)

// ChoresToday lists the chores due today under a TODAY heading.
func ChoresToday(c Context) (board.Grid, bool) {
	return choresScreen("TODAY", c.choresDue(c.Anchor, false))
}

// ChoresTonight is the late-afternoon reminder: today's chores, plus
// tomorrow's night-before chores (like putting the bins out). Today's
// night-before chores were shown last night, so they are left out.
func ChoresTonight(c Context) (board.Grid, bool) {
	var chores []string
	for _, ch := range c.Chores {
		if ch.DueOn(c.Anchor) && !ch.NightBefore {
			chores = append(chores, ch.Name)
		}
	}
	chores = append(chores, c.choresDue(c.Anchor.AddDate(0, 0, 1), true)...)
	return choresScreen("TONIGHT", chores)
}

// choresDue names the chores due on date, or only the night-before ones.
func (c Context) choresDue(date time.Time, nightBeforeOnly bool) []string {
	var names []string
	for _, ch := range c.Chores {
		if ch.DueOn(date) && (ch.NightBefore || !nightBeforeOnly) {
			names = append(names, ch.Name)
		}
	}
	return names
}

func choresScreen(heading string, chores []string) (board.Grid, bool) {
	if len(chores) == 0 {
		return board.Grid{}, false
	}
	if len(chores) <= 2 {
		return rows(append([]string{heading}, chores...)...), true
	}
	// Two rows for chores: the first in full, then the second with a count
	// of the rest, or just the count if that doesn't fit.
	second := fmt.Sprintf("%s +%d", chores[1], len(chores)-2)
	if len([]rune(second)) > board.Cols {
		second = fmt.Sprintf("+%d MORE", len(chores)-1)
	}
	return rows(heading, chores[0], second), true
}
