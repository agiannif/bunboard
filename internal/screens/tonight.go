package screens

import (
	"fmt"

	"github.com/agiannif/bunboard/internal/board"
)

// Tonight is the evening's weather until midnight: the overnight low, when
// rain starts (or the chance, or DRY), and the strongest wind.
//
//	TONIGHT LOW 6
//	RAIN FROM 9PM
//	WIND 10 KTS
func Tonight(c Context) (board.Grid, bool) {
	hours := c.restOfDay()
	if len(hours) == 0 {
		return board.Grid{}, false
	}
	heading := "TONIGHT"
	// The overnight low lands before dawn, so it is tomorrow's daily minimum.
	if tomorrow, ok := c.day(1); ok {
		heading += fmt.Sprintf(" LOW %d", roundTemp(tomorrow.Low))
	}

	precip := "DRY"
	if p, ok := firstLikely(hours, c.Now); ok {
		precip = p.word + " FROM " + hourLabel(p.at)
		if p.now {
			precip = p.word + " NOW"
		}
	} else if h, ok := wettest(hours); ok && h.PrecipProb >= precipPossible {
		precip = fmt.Sprintf("%s %d%%", precipWord(h.Code), h.PrecipProb)
	}

	wind := ""
	if knots, ok := strongestWind(hours); ok {
		wind = windText(knots)
	}
	return rows(heading, precip, wind), true
}
