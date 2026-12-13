package screens

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/agiannif/bunboard/internal/art"
	"github.com/agiannif/bunboard/internal/weather"
)

func TestArtScreen(t *testing.T) {
	isPicture := func(c Context) bool {
		g, ok := Registry["art"](c)
		if !ok {
			return false
		}
		for _, p := range art.Pictures {
			if p.Grid == g {
				return true
			}
		}
		return false
	}

	withWeather := ctxWith(saturday.Add(10*time.Hour), weather.Day{Date: saturday, High: 50})
	withWeather.RandFor = func(slot int) *rand.Rand { return rand.New(rand.NewPCG(1, uint64(slot))) }
	if !isPicture(withWeather) {
		t.Error("art with weather should return a picture")
	}

	noWeather := ctxWith(saturday.Add(10 * time.Hour))
	noWeather.RandFor = func(slot int) *rand.Rand { return rand.New(rand.NewPCG(1, uint64(slot))) }
	if !isPicture(noWeather) {
		t.Error("art without weather should still return a picture")
	}
}
