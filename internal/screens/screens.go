// Package screens renders the board's content. Each screen is a pure
// function of a Context: no I/O, so screens are easy to test and preview.
package screens

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"time"

	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/config"
	"github.com/agiannif/bunboard/internal/weather"
)

// Context is everything a screen may draw from.
type Context struct {
	Now time.Time
	// Anchor is midnight on the date the current block started. Screens use
	// it for "today" and "tomorrow" so an evening screen keeps meaning the
	// same day after midnight.
	Anchor     time.Time
	Weather    weather.Report
	HasWeather bool
	Chores     []config.Chore
	Celsius    bool
	// Slot is the block's rotation step, and RandFor gives the random
	// stream for any slot, so art can avoid repeating the previous slot.
	Slot    int
	RandFor func(slot int) *rand.Rand
}

// Screen renders a grid, or returns false when it has nothing to show.
type Screen func(Context) (board.Grid, bool)

var Registry = map[string]Screen{
	"today":          Today,
	"chores_today":   ChoresToday,
	"chores_tonight": ChoresTonight,
	"tonight":        Tonight,
	"tomorrow":       Tomorrow,
	"art":            Art,
}

// Names lists the registered screens, sorted.
func Names() []string {
	names := make([]string, 0, len(Registry))
	for n := range Registry {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (c Context) day(offset int) (weather.Day, bool) {
	if !c.HasWeather {
		return weather.Day{}, false
	}
	return c.Weather.Day(c.Anchor.AddDate(0, 0, offset))
}

func rows(lines ...string) board.Grid {
	var g board.Grid
	for i, l := range lines {
		g[i] = board.Left(l)
	}
	return g
}

// tempPair is low/high with the unit, like 6/10C. The board has no degree
// sign, and without a unit the pair reads like a date.
func (c Context) tempPair(d weather.Day) string {
	unit := "F"
	if c.Celsius {
		unit = "C"
	}
	return fmt.Sprintf("%d/%d%s", roundTemp(d.Low), roundTemp(d.High), unit)
}

func roundTemp(t float64) int {
	return int(math.Round(t))
}

// conditionLine is the condition word, plus the precipitation chance when
// it is worth mentioning.
func conditionLine(d weather.Day) string {
	line := weather.Condition(d.Code)
	if d.PrecipMax >= 20 {
		line += fmt.Sprintf(" %d%%", d.PrecipMax)
	}
	return line
}
