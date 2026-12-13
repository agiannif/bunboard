package art

import (
	"testing"

	"github.com/agiannif/bunboard/internal/board"
)

func TestPictureLegend(t *testing.T) {
	g, err := Picture([3]string{
		"roygbvwk.......",
		"HI♥...........r",
		"...............",
	})
	if err != nil {
		t.Fatalf("Picture: %v", err)
	}
	wantColors := []board.Code{board.Red, board.Orange, board.Yellow, board.Green, board.Blue, board.Violet, board.White, board.Black, board.Blank}
	for i, want := range wantColors {
		if g[0][i] != want {
			t.Errorf("row 0 col %d = %d, want %d", i, g[0][i], want)
		}
	}
	if g[1][0] != 8 || g[1][1] != 9 || g[1][2] != board.Heart || g[1][14] != board.Red {
		t.Errorf("row 1 = %v", g[1])
	}
}

func TestPictureErrors(t *testing.T) {
	tests := map[string][3]string{
		"short line":   {"rrrrrrrrrrrrrr", "rrrrrrrrrrrrrrr", "rrrrrrrrrrrrrrr"},
		"long line":    {"rrrrrrrrrrrrrrrr", "rrrrrrrrrrrrrrr", "rrrrrrrrrrrrrrr"},
		"unknown rune": {"rrrrrrr*rrrrrrr", "rrrrrrrrrrrrrrr", "rrrrrrrrrrrrrrr"},
		"space":        {"rrrrrrr rrrrrrr", "rrrrrrrrrrrrrrr", "rrrrrrrrrrrrrrr"},
	}
	for name, lines := range tests {
		if _, err := Picture(lines); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestAllPicturesValid(t *testing.T) {
	themes := map[string]bool{"weather": true, "holiday": true, "season": true, "animal": true}
	seen := map[string]bool{}
	for _, p := range Pictures {
		if p.Grid.IsBlank() {
			t.Errorf("%s is blank", p.Name)
		}
		if !themes[p.Theme] {
			t.Errorf("%s: unknown theme %q", p.Name, p.Theme)
		}
		if p.Tag == "" {
			t.Errorf("%s: empty tag", p.Name)
		}
		if seen[p.Name] {
			t.Errorf("duplicate name %q", p.Name)
		}
		seen[p.Name] = true
	}
}

// WeatherConditions are the weather tags, one per kind of day.
var weatherConditions = []string{"sunny", "partly_cloudy", "cloudy", "rain", "freezing", "snow", "fog", "storm"}

func TestPicturesCoverEveryTag(t *testing.T) {
	want := map[string][]string{
		"weather": append([]string{"hot"}, weatherConditions...),
		"holiday": {"new_year", "valentines", "halloween", "thanksgiving", "christmas"},
		"season":  {"winter", "spring", "summer", "fall"},
	}
	for theme, tags := range want {
		for _, tag := range tags {
			if len(ByTag(theme, tag)) == 0 {
				t.Errorf("no %s picture for %q", theme, tag)
			}
		}
	}
	for _, tag := range weatherConditions {
		if len(ByTag("weather", tag)) < 2 {
			t.Errorf("weather %q needs at least 2 pictures, got %d", tag, len(ByTag("weather", tag)))
		}
	}
	for _, tag := range want["season"] {
		if len(ByTag("season", tag)) < 2 {
			t.Errorf("season %q needs at least 2 pictures, got %d", tag, len(ByTag("season", tag)))
		}
	}
	if len(ByTag("weather", "rain")) < 3 {
		t.Error("rain needs at least 3 pictures")
	}
	for _, dropped := range []string{"st_patricks", "independence"} {
		if len(ByTag("holiday", dropped)) != 0 {
			t.Errorf("holiday %q was dropped", dropped)
		}
	}
	animals := map[string]bool{}
	for _, p := range Pictures {
		if p.Theme == "animal" {
			animals[p.Tag] = true
		}
	}
	if !animals["sheep"] || !animals["dog"] || len(animals) < 12 {
		t.Errorf("want at least 12 animals including a sheep and a dog, got %v", animals)
	}
}

// The board shows a black tile as an empty one, so drawing with black
// reads as a hole. Dark areas are written as blank tiles, deliberately.
func TestPicturesDontUseBlack(t *testing.T) {
	for _, p := range Pictures {
		for _, row := range p.Grid {
			for _, code := range row {
				if code == board.Black {
					t.Errorf("%s uses a black tile", p.Name)
				}
			}
		}
	}
}

// Pictures are drawings: no letters, digits, or symbols.
func TestPicturesHaveNoText(t *testing.T) {
	for _, p := range Pictures {
		for _, row := range p.Grid {
			for _, code := range row {
				if code != board.Blank && (code < board.Red || code > board.Black) {
					t.Errorf("%s contains a character tile (%d)", p.Name, code)
				}
			}
		}
	}
}
