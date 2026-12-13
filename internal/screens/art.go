package screens

import (
	"github.com/agiannif/bunboard/internal/art"
	"github.com/agiannif/bunboard/internal/board"
)

// Art draws a daytime picture: today's weather, an upcoming holiday or the
// season, or an animal. It never shows the same picture two slots in a row.
func Art(c Context) (board.Grid, bool) {
	today, hasToday := c.day(0)
	in := art.Input{Anchor: c.Anchor, Today: today, HasWeather: hasToday, Celsius: c.Celsius}
	return art.PickForSlot(in, c.RandFor, c.Slot), true
}
