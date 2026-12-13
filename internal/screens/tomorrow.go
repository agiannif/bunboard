package screens

import (
	"strings"
	"time"

	"github.com/agiannif/bunboard/internal/board"
)

// Tomorrow previews the day after the anchor: weather, then chores, or the
// strongest wind when there are no chores.
//
//	SUNDAY
//	34/50F RAIN 2PM
//	TRASH, PLANTS
func Tomorrow(c Context) (board.Grid, bool) {
	d, ok := c.day(1)
	if !ok {
		return board.Grid{}, false
	}
	hours := c.dayHours(d.Date)
	third := choresLine(c.choresDue(d.Date, false))
	if third == "" {
		if knots, ok := strongestWind(hours); ok {
			third = windText(knots)
		}
	}
	// A zero now: none of tomorrow has started, so nothing is "NOW".
	line := c.weatherLine(d, hours, time.Time{})
	return rows(strings.ToUpper(d.Date.Format("Monday")), line, third), true
}

// choresLine fits up to two chores in one row: joined if they fit, otherwise
// the first plus a count of the rest.
func choresLine(chores []string) string {
	switch len(chores) {
	case 0:
		return ""
	case 1:
		return chores[0]
	}
	joined := strings.Join(chores, ", ")
	if len([]rune(joined)) <= board.Cols {
		return joined
	}
	return chores[0] + " +1"
}
