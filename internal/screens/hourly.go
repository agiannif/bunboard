package screens

import (
	"fmt"
	"math"
	"time"

	"github.com/agiannif/bunboard/internal/weather"
)

const (
	// precipLikely is the hourly chance, in percent, at which rain or snow
	// gets a start time.
	precipLikely = 50
	// precipPossible is the chance below which a stretch of hours is DRY.
	precipPossible = 20
	// windyKnots is the sustained wind speed that takes the morning's
	// air-quality row.
	windyKnots = 15
)

// precipOutlook is when rain (or snow or storms) is first likely.
type precipOutlook struct {
	word string    // RAIN, SNOW, or STORM
	at   time.Time // start of the first likely hour
	now  bool      // that hour has already started
}

// hoursBetween returns the forecast hours that overlap [from, to).
func (c Context) hoursBetween(from, to time.Time) []weather.Hour {
	if !c.HasWeather {
		return nil
	}
	var hours []weather.Hour
	for _, h := range c.Weather.Hours {
		if h.Time.Add(time.Hour).After(from) && h.Time.Before(to) {
			hours = append(hours, h)
		}
	}
	return hours
}

// restOfDay returns the hours from the current one through the end of the
// anchor day.
func (c Context) restOfDay() []weather.Hour {
	return c.hoursBetween(c.Now, c.Anchor.AddDate(0, 0, 1))
}

// dayHours returns all of the hours on date's day.
func (c Context) dayHours(date time.Time) []weather.Hour {
	return c.hoursBetween(date, date.AddDate(0, 0, 1))
}

// firstLikely finds the first hour where precipitation is likely. An hour
// that started at or before now is reported as now; pass a zero now for a
// day that hasn't begun.
func firstLikely(hours []weather.Hour, now time.Time) (precipOutlook, bool) {
	for _, h := range hours {
		if h.PrecipProb >= precipLikely {
			return precipOutlook{word: precipWord(h.Code), at: h.Time, now: !now.IsZero() && !h.Time.After(now)}, true
		}
	}
	return precipOutlook{}, false
}

// wettest returns the hour with the highest known precipitation chance.
func wettest(hours []weather.Hour) (weather.Hour, bool) {
	best, found := weather.Hour{PrecipProb: -1}, false
	for _, h := range hours {
		if h.PrecipProb > best.PrecipProb {
			best, found = h, true
		}
	}
	return best, found
}

// strongestWind returns the highest known sustained wind, in knots.
func strongestWind(hours []weather.Hour) (float64, bool) {
	strongest := -1.0
	for _, h := range hours {
		strongest = max(strongest, h.Wind)
	}
	return strongest, strongest >= 0
}

func windText(knots float64) string {
	return fmt.Sprintf("WIND %d KTS", int(math.Round(knots)))
}

// precipWord names what's falling: SNOW and STORM as themselves, anything
// else (drizzle, showers, unknown) as RAIN.
func precipWord(code int) string {
	if word := weather.Condition(code); word == "SNOW" || word == "STORM" {
		return word
	}
	return "RAIN"
}

// hourLabel formats an hour compactly, like 9PM.
func hourLabel(t time.Time) string {
	return t.Format("3PM")
}
