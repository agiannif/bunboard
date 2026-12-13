package screens

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/weather"
)

// Today shows the date, today's temperatures and conditions, and then
// today's chores. When rain is likely later it shows when instead of the
// daily chance. With no chores the third row is wind on windy days, else
// air quality. Without a forecast it falls back to the chores alone, so a
// weather outage doesn't hide them.
//
//	SAT DEC 5
//	34/48 RAIN 2PM
//	TRASH
func Today(c Context) (board.Grid, bool) {
	d, ok := c.day(0)
	if !ok {
		return ChoresToday(c)
	}
	date := strings.ToUpper(c.Anchor.Format("Mon Jan 2"))
	hours := c.restOfDay()
	third := choresLine(c.choresDue(c.Anchor, false))
	if third == "" {
		third = airLine(c.Weather.AQI, d.UVMax)
		if knots, ok := strongestWind(hours); ok && knots >= windyKnots {
			third = windText(knots)
		}
	}
	return rows(date, c.weatherLine(d, hours, c.Now), third), true
}

// weatherLine fits a day's temperatures and conditions in one row: when
// rain is likely to start (from hours), else the daily chance, dropping
// either if it doesn't fit.
func (c Context) weatherLine(d weather.Day, hours []weather.Hour, now time.Time) string {
	short := c.tempPair(d) + " " + weather.Condition(d.Code)
	line := c.tempPair(d) + " " + conditionLine(d)
	if p, ok := firstLikely(hours, now); ok {
		short = c.tempPair(d) + " " + p.word
		line = short + " " + hourLabel(p.at)
		if p.now {
			line = short + " NOW"
		}
	}
	if len([]rune(line)) > board.Cols {
		return short
	}
	return line
}

func airLine(aqi int, uv float64) string {
	var parts []string
	if aqi >= 0 {
		parts = append(parts, fmt.Sprintf("AQI %d", aqi))
	}
	if uv >= 0 {
		parts = append(parts, fmt.Sprintf("UV %d", int(math.Round(uv))))
	}
	return strings.Join(parts, "  ")
}
