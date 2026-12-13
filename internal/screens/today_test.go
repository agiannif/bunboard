package screens

import (
	"testing"
	"time"

	"github.com/agiannif/bunboard/internal/config"
	"github.com/agiannif/bunboard/internal/weather"
)

func TestToday(t *testing.T) {
	morning := saturday.Add(7 * time.Hour)
	day := func(low, high float64, code, precip int, uv float64) weather.Day {
		return weather.Day{Date: saturday, Low: low, High: high, Code: code, PrecipMax: precip, UVMax: uv}
	}
	tests := []struct {
		name    string
		day     weather.Day
		aqi     int
		celsius bool
		want    []string
	}{
		{"rainy", day(34, 48, 63, 60, 2.6), 42, false, []string{"SAT DEC 5", "34/48F RAIN 60%", "AQI 42  UV 3"}},
		{"dry, no percent", day(34, 48, 0, 10, 2.6), 42, false, []string{"SAT DEC 5", "34/48F SUNNY", "AQI 42  UV 3"}},
		{"celsius", day(3.4, 7, 45, 0, 1), 42, true, []string{"SAT DEC 5", "3/7C FOG", "AQI 42  UV 1"}},
		{"percent dropped", day(-12.4, -3.5, 73, 80, 1), 42, true, []string{"SAT DEC 5", "-12/-4C SNOW", "AQI 42  UV 1"}},
		{"no AQI", day(34, 48, 0, 0, 3.2), -1, false, []string{"SAT DEC 5", "34/48F SUNNY", "UV 3"}},
		{"no UV", day(34, 48, 0, 0, -1), 42, false, []string{"SAT DEC 5", "34/48F SUNNY", "AQI 42"}},
		{"neither", day(34, 48, 0, 0, -1), -1, false, []string{"SAT DEC 5", "34/48F SUNNY", ""}},
	}
	for _, tt := range tests {
		ctx := ctxWith(morning, tt.day)
		ctx.Weather.AQI = tt.aqi
		ctx.Celsius = tt.celsius
		got, ok := Today(ctx)
		assertGrid(t, tt.name, got, ok, grid(tt.want...))
	}
}

func TestTodayIneligible(t *testing.T) {
	if _, ok := Today(ctxWith(saturday)); ok {
		t.Error("no weather: want ok=false")
	}
	onlyTomorrow := ctxWith(saturday, weather.Day{Date: sunday})
	if _, ok := Today(onlyTomorrow); ok {
		t.Error("only tomorrow's weather: want ok=false")
	}
}

func TestTodayHourly(t *testing.T) {
	morning := saturday.Add(8*time.Hour + 10*time.Minute)
	tests := []struct {
		name    string
		day     weather.Day
		changes map[int]weather.Hour
		want    []string
	}{
		{"rain later", weather.Day{Date: saturday, Low: 34, High: 48, Code: 63, PrecipMax: 60, UVMax: 1}, map[int]weather.Hour{14: wet(61, 60)}, []string{"SAT DEC 5", "34/48F RAIN 2PM", "AQI 42  UV 1"}},
		{"rain now", weather.Day{Date: saturday, Low: 34, High: 48, Code: 63, PrecipMax: 60, UVMax: 1}, map[int]weather.Hour{8: wet(61, 70)}, []string{"SAT DEC 5", "34/48F RAIN NOW", "AQI 42  UV 1"}},
		{"too long drops the time", weather.Day{Date: saturday, Low: -12, High: -4, Code: 73, PrecipMax: 80, UVMax: 1}, map[int]weather.Hour{23: wet(73, 60)}, []string{"SAT DEC 5", "-12/-4F SNOW", "AQI 42  UV 1"}},
		{"windy replaces air", weather.Day{Date: saturday, Low: 34, High: 48, Code: 3, PrecipMax: 10, UVMax: 1}, map[int]weather.Hour{15: windy(21.6)}, []string{"SAT DEC 5", "34/48F CLOUDY", "WIND 22 KTS"}},
		{"no likely hour keeps daily chance", weather.Day{Date: saturday, Low: 34, High: 48, Code: 63, PrecipMax: 40, UVMax: 1}, map[int]weather.Hour{14: wet(61, 40)}, []string{"SAT DEC 5", "34/48F RAIN 40%", "AQI 42  UV 1"}},
	}
	for _, tt := range tests {
		ctx := ctxWith(morning, tt.day)
		ctx.Weather.AQI = 42
		ctx.Weather.Hours = hourly(tt.changes)
		got, ok := Today(ctx)
		assertGrid(t, tt.name, got, ok, grid(tt.want...))
	}
}

func TestTodayChores(t *testing.T) {
	morning := saturday.Add(8 * time.Hour)
	ctx := ctxWith(morning, weather.Day{Date: saturday, Low: 34, High: 48, Code: 3, PrecipMax: 10, UVMax: 1})
	ctx.Weather.AQI = 42
	ctx.Weather.Hours = hourly(map[int]weather.Hour{15: windy(21.6)})

	ctx.Chores = []config.Chore{weekly("TRASH", time.Saturday, true), weekly("LAUNDRY", time.Sunday, false)}
	got, ok := Today(ctx)
	assertGrid(t, "today's chore takes the wind row", got, ok, grid("SAT DEC 5", "34/48F CLOUDY", "TRASH"))

	ctx.Chores = []config.Chore{weekly("TRASH", time.Saturday, true), weekly("RECYCLING", time.Saturday, true)}
	got, ok = Today(ctx)
	assertGrid(t, "two chores too long to join", got, ok, grid("SAT DEC 5", "34/48F CLOUDY", "TRASH +1"))

	ctx.Chores = []config.Chore{weekly("LAUNDRY", time.Sunday, false)}
	got, ok = Today(ctx)
	assertGrid(t, "no chore today keeps wind", got, ok, grid("SAT DEC 5", "34/48F CLOUDY", "WIND 22 KTS"))
}

func TestTodayChoresWithoutWeather(t *testing.T) {
	ctx := ctxWith(saturday.Add(8 * time.Hour))
	ctx.Chores = []config.Chore{weekly("TRASH", time.Saturday, true)}
	got, ok := Today(ctx)
	assertGrid(t, "chores still show without a forecast", got, ok, grid("TODAY", "TRASH"))
}
