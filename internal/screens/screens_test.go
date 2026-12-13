package screens

import (
	"slices"
	"testing"
	"time"

	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/weather"
)

var la = func() *time.Location {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		panic(err)
	}
	return loc
}()

// Saturday 2026-12-05.
var saturday = time.Date(2026, 12, 5, 0, 0, 0, 0, la)
var sunday = saturday.AddDate(0, 0, 1)

func grid(rows ...string) board.Grid {
	var g board.Grid
	for i, r := range rows {
		g[i] = board.Left(r)
	}
	return g
}

func ctxWith(now time.Time, days ...weather.Day) Context {
	return Context{
		Now:        now,
		Anchor:     saturday,
		Weather:    weather.Report{Days: days, AQI: -1},
		HasWeather: len(days) > 0,
	}
}

func assertGrid(t *testing.T, name string, got board.Grid, ok bool, want board.Grid) {
	t.Helper()
	if !ok {
		t.Errorf("%s: ok = false, want grid", name)
		return
	}
	if got != want {
		t.Errorf("%s:\n got:\n%s want:\n%s", name, board.Render(got), board.Render(want))
	}
}

func TestNamesSorted(t *testing.T) {
	names := Names()
	if !slices.IsSorted(names) {
		t.Errorf("Names() not sorted: %v", names)
	}
	for _, n := range []string{"today", "chores_today", "chores_tonight", "tonight", "tomorrow", "art"} {
		if !slices.Contains(names, n) {
			t.Errorf("Names() missing %q", n)
		}
	}
}

// hourly builds Saturday's forecast for the given hours: dry and calm unless
// a change for that hour is given.
func hourly(changes map[int]weather.Hour) []weather.Hour {
	var hours []weather.Hour
	for h := range 48 {
		hour := weather.Hour{Time: saturday.Add(time.Duration(h) * time.Hour), Code: 3, PrecipProb: 10, Wind: 5}
		if c, ok := changes[h]; ok {
			hour.Code, hour.PrecipProb, hour.Wind = c.Code, c.PrecipProb, c.Wind
		}
		hours = append(hours, hour)
	}
	return hours
}

func wet(code, prob int) weather.Hour  { return weather.Hour{Code: code, PrecipProb: prob, Wind: 5} }
func windy(knots float64) weather.Hour { return weather.Hour{Code: 3, PrecipProb: 10, Wind: knots} }
