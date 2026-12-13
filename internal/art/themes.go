package art

import (
	"math/rand/v2"
	"time"

	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/weather"
)

// Highs at or above these add the heat picture on clear days.
const hotF, hotC = 80, 27

// Input is what the art themes draw from.
type Input struct {
	Anchor     time.Time
	Today      weather.Day
	HasWeather bool
	Celsius    bool
	Rand       *rand.Rand
}

// WeatherTags lists which weather pictures fit a day, by its WMO weather
// code. A hot clear or partly cloudy day also allows the heat picture.
func WeatherTags(d weather.Day, celsius bool) []string {
	var tag string
	switch c := d.Code; {
	case c == 0 || c == 1:
		tag = "sunny"
	case c == 2:
		tag = "partly_cloudy"
	case c == 45 || c == 48:
		tag = "fog"
	case c == 56 || c == 57 || c == 66 || c == 67:
		tag = "freezing"
	case c >= 51 && c <= 65, c >= 80 && c <= 82:
		tag = "rain"
	case c >= 71 && c <= 77, c == 85 || c == 86:
		tag = "snow"
	case c >= 95 && c <= 99:
		tag = "storm"
	default:
		tag = "cloudy"
	}
	hot := float64(hotF)
	if celsius {
		hot = hotC
	}
	if (tag == "sunny" || tag == "partly_cloudy") && d.High >= hot {
		return []string{tag, "hot"}
	}
	return []string{tag}
}

// WeatherTheme draws a picture matching today's weather.
func WeatherTheme(in Input) (board.Grid, bool) {
	if !in.HasWeather {
		return board.Grid{}, false
	}
	var pics []Named
	for _, tag := range WeatherTags(in.Today, in.Celsius) {
		pics = append(pics, ByTag("weather", tag)...)
	}
	return choose(in.Rand, pics), true
}

// HolidayTheme draws an upcoming holiday, or the season when none is near.
func HolidayTheme(in Input) board.Grid {
	if h, ok := UpcomingHoliday(in.Anchor); ok {
		return choose(in.Rand, ByTag("holiday", h.ID))
	}
	return choose(in.Rand, ByTag("season", Season(in.Anchor)))
}

// AnimalTheme draws a random animal.
func AnimalTheme(in Input) board.Grid {
	var animals []Named
	for _, p := range Pictures {
		if p.Theme == "animal" {
			animals = append(animals, p)
		}
	}
	return choose(in.Rand, animals)
}

// Pick chooses a theme at random and draws from it, skipping the weather
// theme when there is no weather data.
func Pick(in Input) board.Grid {
	themes := []func(Input) (board.Grid, bool){
		WeatherTheme,
		func(in Input) (board.Grid, bool) { return HolidayTheme(in), true },
		func(in Input) (board.Grid, bool) { return AnimalTheme(in), true },
	}
	for _, i := range in.Rand.Perm(len(themes)) {
		if g, ok := themes[i](in); ok {
			return g
		}
	}
	return AnimalTheme(in)
}

// PickForSlot picks the picture for one rotation slot so that no picture
// repeats within the block. It is stateless: it replays the block's picks
// from slot 0, drawing slot n's choices from randFor(n), so the same slot
// always gets the same picture.
func PickForSlot(in Input, randFor func(slot int) *rand.Rand, slot int) board.Grid {
	shown := map[board.Grid]bool{}
	var g board.Grid
	for s := 0; s <= slot; s++ {
		in.Rand = randFor(s)
		g = Pick(in)
		// Re-draw from the same stream; bounded so a long block can still
		// repeat once every eligible picture has been shown.
		for try := 0; shown[g] && try < 50; try++ {
			g = Pick(in)
		}
		shown[g] = true
	}
	return g
}

func choose(r *rand.Rand, pics []Named) board.Grid {
	return pics[r.IntN(len(pics))].Grid
}
