package screens

import (
	"testing"
	"time"

	"github.com/agiannif/bunboard/internal/config"
	"github.com/agiannif/bunboard/internal/weather"
)

func TestTomorrow(t *testing.T) {
	evening := saturday.Add(22 * time.Hour)
	sun := weather.Day{Date: sunday, Low: 34, High: 50, Code: 63, PrecipMax: 20}
	at := func(sundayHour int) int { return 24 + sundayHour } // index into hourly()

	ctx := ctxWith(evening, sun)
	ctx.Weather.Hours = hourly(nil)
	got, ok := Tomorrow(ctx)
	assertGrid(t, "no chores shows wind", got, ok, grid("SUNDAY", "34/50F RAIN 20%", "WIND 5 KTS"))

	ctx.Chores = []config.Chore{weekly("TRASH", time.Sunday, true), weekly("PLANTS", time.Sunday, false), weekly("LAUNDRY", time.Saturday, false)}
	got, ok = Tomorrow(ctx)
	assertGrid(t, "chores take the wind row", got, ok, grid("SUNDAY", "34/50F RAIN 20%", "TRASH, PLANTS"))

	ctx.Chores = []config.Chore{weekly("WATER PLANTS", time.Sunday, false), weekly("LAUNDRY", time.Sunday, false)}
	got, ok = Tomorrow(ctx)
	assertGrid(t, "chores too long to join", got, ok, grid("SUNDAY", "34/50F RAIN 20%", "WATER PLANTS +1"))

	ctx.Chores = []config.Chore{weekly("TRASH", time.Sunday, true), weekly("RECYCLING", time.Sunday, true)}
	got, ok = Tomorrow(ctx)
	assertGrid(t, "trash and recycling are 16 wide", got, ok, grid("SUNDAY", "34/50F RAIN 20%", "TRASH +1"))

	ctx.Chores = nil
	ctx.Weather.Hours = hourly(map[int]weather.Hour{at(14): wet(61, 60), at(15): windy(18)})
	got, ok = Tomorrow(ctx)
	assertGrid(t, "rain timing and wind", got, ok, grid("SUNDAY", "34/50F RAIN 2PM", "WIND 18 KTS"))

	ctx.Weather.Hours = hourly(map[int]weather.Hour{20: wet(61, 90), 23: windy(30)})
	got, ok = Tomorrow(ctx)
	assertGrid(t, "tonight's weather doesn't count", got, ok, grid("SUNDAY", "34/50F RAIN 20%", "WIND 5 KTS"))

	ctx.Weather.Hours = nil
	got, ok = Tomorrow(ctx)
	assertGrid(t, "no hourly data", got, ok, grid("SUNDAY", "34/50F RAIN 20%", ""))

	celsius := ctxWith(evening, weather.Day{Date: sunday, Low: 6, High: 10, Code: 63, PrecipMax: 49})
	celsius.Celsius = true
	celsius.Weather.Hours = hourly(nil)
	got, ok = Tomorrow(celsius)
	assertGrid(t, "celsius", got, ok, grid("SUNDAY", "6/10C RAIN 49%", "WIND 5 KTS"))

	// After midnight the anchor is still Saturday, so "tomorrow" is still Sunday.
	late := ctxWith(sunday.Add(time.Hour), sun)
	late.Weather.Hours = hourly(nil)
	got, ok = Tomorrow(late)
	assertGrid(t, "after midnight", got, ok, grid("SUNDAY", "34/50F RAIN 20%", "WIND 5 KTS"))
}

func TestTomorrowIneligible(t *testing.T) {
	onlyToday := ctxWith(saturday, weather.Day{Date: saturday})
	if _, ok := Tomorrow(onlyToday); ok {
		t.Error("no data for tomorrow: want ok=false")
	}
}
