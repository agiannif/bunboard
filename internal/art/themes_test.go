package art

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/weather"
)

func seeded(n uint64) *rand.Rand { return rand.New(rand.NewPCG(n, n)) }

func gridsOf(pics []Named) []board.Grid {
	var out []board.Grid
	for _, p := range pics {
		out = append(out, p.Grid)
	}
	return out
}

func TestWeatherTags(t *testing.T) {
	tests := []struct {
		name    string
		day     weather.Day
		celsius bool
		want    []string
	}{
		{"clear", weather.Day{High: 60, Code: 0}, false, []string{"sunny"}},
		{"mainly clear", weather.Day{High: 60, Code: 1}, false, []string{"sunny"}},
		{"cold but clear is still sunny", weather.Day{High: 2, Code: 0}, true, []string{"sunny"}},
		{"hot and clear adds heat", weather.Day{High: 85, Code: 0}, false, []string{"sunny", "hot"}},
		{"hot C", weather.Day{High: 28, Code: 1}, true, []string{"sunny", "hot"}},
		{"partly cloudy", weather.Day{High: 60, Code: 2}, false, []string{"partly_cloudy"}},
		{"hot and partly cloudy adds heat", weather.Day{High: 90, Code: 2}, false, []string{"partly_cloudy", "hot"}},
		{"overcast", weather.Day{High: 60, Code: 3}, false, []string{"cloudy"}},
		{"hot but overcast", weather.Day{High: 90, Code: 3}, false, []string{"cloudy"}},
		{"fog", weather.Day{High: 55, Code: 45}, false, []string{"fog"}},
		{"rime fog", weather.Day{High: 30, Code: 48}, false, []string{"fog"}},
		{"drizzle", weather.Day{High: 50, Code: 53}, false, []string{"rain"}},
		{"rain beats heat", weather.Day{High: 90, Code: 63}, false, []string{"rain"}},
		{"showers", weather.Day{High: 50, Code: 81}, false, []string{"rain"}},
		{"freezing drizzle", weather.Day{High: 30, Code: 56}, false, []string{"freezing"}},
		{"freezing rain", weather.Day{High: 30, Code: 67}, false, []string{"freezing"}},
		{"snow", weather.Day{High: 30, Code: 73}, false, []string{"snow"}},
		{"snow showers", weather.Day{High: 30, Code: 86}, false, []string{"snow"}},
		{"storm", weather.Day{High: 80, Code: 95}, false, []string{"storm"}},
	}
	for _, tt := range tests {
		if got := WeatherTags(tt.day, tt.celsius); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestWeatherTheme(t *testing.T) {
	sunny := gridsOf(append(ByTag("weather", "sunny"), ByTag("weather", "hot")...))
	for seed := uint64(0); seed < 20; seed++ {
		in := Input{Anchor: date(2026, 8, 1), Today: weather.Day{High: 90, Code: 0}, HasWeather: true, Rand: seeded(seed)}
		g, ok := WeatherTheme(in)
		if !ok || !slices.Contains(sunny, g) {
			t.Fatalf("seed %d: a hot sunny day got a picture that isn't sunny or hot", seed)
		}
	}
	in := Input{Anchor: date(2026, 8, 1), Today: weather.Day{High: 90}, HasWeather: false, Rand: seeded(1)}
	if _, ok := WeatherTheme(in); ok {
		t.Error("no weather: want ok=false")
	}
}

func TestHolidayTheme(t *testing.T) {
	g := HolidayTheme(Input{Anchor: date(2026, 12, 22), Rand: seeded(1)})
	if !slices.Contains(gridsOf(ByTag("holiday", "christmas")), g) {
		t.Error("Dec 22 should show a Christmas picture")
	}
	g = HolidayTheme(Input{Anchor: date(2026, 8, 1), Rand: seeded(1)})
	if !slices.Contains(gridsOf(ByTag("season", "summer")), g) {
		t.Error("Aug 1 should fall back to a summer picture")
	}
}

func TestAnimalTheme(t *testing.T) {
	var animals []board.Grid
	for _, p := range Pictures {
		if p.Theme == "animal" {
			animals = append(animals, p.Grid)
		}
	}
	if g := AnimalTheme(Input{Rand: seeded(1)}); !slices.Contains(animals, g) {
		t.Error("AnimalTheme returned a non-animal picture")
	}
}

func TestPickDeterministic(t *testing.T) {
	in := func() Input {
		return Input{Anchor: date(2026, 8, 1), Today: weather.Day{High: 90}, HasWeather: true, Rand: seeded(7)}
	}
	first, second := Pick(in()), Pick(in())
	if first != second {
		t.Error("same seed should pick the same picture")
	}
}

func TestPickUsesEveryThemeAndOnlyPictures(t *testing.T) {
	themes := map[string]bool{}
	for seed := range uint64(60) {
		g := Pick(Input{Anchor: date(2026, 8, 1), Today: weather.Day{High: 90}, HasWeather: true, Rand: seeded(seed)})
		found := false
		for _, p := range Pictures {
			if p.Grid == g {
				themes[p.Theme], found = true, true
				break
			}
		}
		if !found {
			t.Fatalf("seed %d: picked a grid that isn't a picture", seed)
		}
	}
	for _, theme := range []string{"weather", "season", "animal"} {
		if !themes[theme] {
			t.Errorf("theme %q never picked in 60 seeds", theme)
		}
	}
}

func TestPickWithoutWeather(t *testing.T) {
	for seed := range uint64(30) {
		g := Pick(Input{Anchor: date(2026, 8, 1), Rand: seeded(seed)})
		for _, p := range Pictures {
			if p.Grid == g && p.Theme == "weather" {
				t.Fatalf("seed %d: picked weather art with no weather", seed)
			}
		}
	}
}

func TestPickForSlotNeverRepeatsWithinABlock(t *testing.T) {
	in := Input{Anchor: date(2026, 12, 12), Today: weather.Day{High: 40, Code: 73, PrecipMax: 80}, HasWeather: true}
	for block := uint64(0); block < 20; block++ {
		randFor := func(slot int) *rand.Rand { return rand.New(rand.NewPCG(block, uint64(slot))) }
		shown := map[board.Grid]int{}
		for slot := 0; slot < 12; slot++ {
			g := PickForSlot(in, randFor, slot)
			if earlier, ok := shown[g]; ok {
				t.Fatalf("block %d: slot %d repeats slot %d's picture", block, slot, earlier)
			}
			if again := PickForSlot(in, randFor, slot); again != g {
				t.Fatalf("block %d slot %d: not deterministic", block, slot)
			}
			shown[g] = slot
		}
	}
}
