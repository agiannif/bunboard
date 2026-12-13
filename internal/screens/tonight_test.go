package screens

import (
	"testing"
	"time"

	"github.com/agiannif/bunboard/internal/weather"
)

func TestTonight(t *testing.T) {
	now := saturday.Add(16*time.Hour + 30*time.Minute)
	today := weather.Day{Date: saturday, Low: 40, High: 50}
	tomorrow := weather.Day{Date: sunday, Low: 36, High: 50}
	tests := []struct {
		name    string
		changes map[int]weather.Hour
		want    []string
	}{
		{"calm", nil, []string{"TONIGHT LOW 36", "DRY", "WIND 5 KTS"}},
		{"rain later", map[int]weather.Hour{21: wet(61, 60), 22: wet(61, 80)}, []string{"TONIGHT LOW 36", "RAIN FROM 9PM", "WIND 5 KTS"}},
		{"rain this hour", map[int]weather.Hour{16: wet(61, 70)}, []string{"TONIGHT LOW 36", "RAIN NOW", "WIND 5 KTS"}},
		{"rain possible", map[int]weather.Hour{19: wet(61, 25), 20: wet(61, 30)}, []string{"TONIGHT LOW 36", "RAIN 30%", "WIND 5 KTS"}},
		{"snow possible", map[int]weather.Hour{20: wet(73, 30)}, []string{"TONIGHT LOW 36", "SNOW 30%", "WIND 5 KTS"}},
		{"snow", map[int]weather.Hour{23: wet(73, 55)}, []string{"TONIGHT LOW 36", "SNOW FROM 11PM", "WIND 5 KTS"}},
		{"storm", map[int]weather.Hour{20: wet(95, 90)}, []string{"TONIGHT LOW 36", "STORM FROM 8PM", "WIND 5 KTS"}},
		{"unknown code says rain", map[int]weather.Hour{20: wet(-1, 90)}, []string{"TONIGHT LOW 36", "RAIN FROM 8PM", "WIND 5 KTS"}},
		{"windy", map[int]weather.Hour{19: windy(18), 20: windy(21.6)}, []string{"TONIGHT LOW 36", "DRY", "WIND 22 KTS"}},
		{"rain already over", map[int]weather.Hour{15: wet(61, 90)}, []string{"TONIGHT LOW 36", "DRY", "WIND 5 KTS"}},
		{"rain after midnight", map[int]weather.Hour{26: wet(61, 90)}, []string{"TONIGHT LOW 36", "DRY", "WIND 5 KTS"}},
		{"unknown chance", map[int]weather.Hour{20: {Code: 61, PrecipProb: -1, Wind: 5}}, []string{"TONIGHT LOW 36", "DRY", "WIND 5 KTS"}},
	}
	for _, tt := range tests {
		ctx := ctxWith(now, today, tomorrow)
		ctx.Weather.Hours = hourly(tt.changes)
		got, ok := Tonight(ctx)
		assertGrid(t, tt.name, got, ok, grid(tt.want...))
	}
}

func TestTonightColdestFits(t *testing.T) {
	ctx := ctxWith(saturday.Add(17*time.Hour), weather.Day{Date: saturday}, weather.Day{Date: sunday, Low: -12.4})
	ctx.Weather.Hours = hourly(nil)
	got, ok := Tonight(ctx)
	assertGrid(t, "negative low", got, ok, grid("TONIGHT LOW -12", "DRY", "WIND 5 KTS"))
}

func TestTonightWithoutTomorrow(t *testing.T) {
	ctx := ctxWith(saturday.Add(17*time.Hour), weather.Day{Date: saturday})
	ctx.Weather.Hours = hourly(nil)
	got, ok := Tonight(ctx)
	assertGrid(t, "no low without tomorrow", got, ok, grid("TONIGHT", "DRY", "WIND 5 KTS"))
}

func TestTonightIneligible(t *testing.T) {
	if _, ok := Tonight(ctxWith(saturday.Add(17 * time.Hour))); ok {
		t.Error("no weather: want ok=false")
	}
	noHours := ctxWith(saturday.Add(17*time.Hour), weather.Day{Date: saturday}, weather.Day{Date: sunday})
	if _, ok := Tonight(noHours); ok {
		t.Error("no hourly forecast: want ok=false")
	}
}
