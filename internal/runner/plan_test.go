package runner

import (
	"testing"
	"time"

	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/config"
	"github.com/agiannif/bunboard/internal/screens"
	"github.com/agiannif/bunboard/internal/weather"
)

var la = func() *time.Location {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		panic(err)
	}
	return loc
}()

func at(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, la)
}

var dayBlocks = []config.Block{
	{Name: "morning", Start: 6*60 + 30, Rotate: 10 * time.Minute, Screens: []string{"a"}},
	{Name: "daytime", Start: 9 * 60, Rotate: 45 * time.Minute, Screens: []string{"a"}},
	{Name: "afternoon", Start: 16 * 60, Rotate: 15 * time.Minute, Screens: []string{"a"}},
	{Name: "evening", Start: 19*60 + 30, Screens: []string{"a"}},
}

func TestActive(t *testing.T) {
	tests := []struct {
		name      string
		blocks    []config.Block
		now       time.Time
		wantBlock string
		wantStart time.Time
	}{
		{"morning", dayBlocks, at(2026, 12, 5, 7, 0), "morning", at(2026, 12, 5, 6, 30)},
		{"after midnight", dayBlocks, at(2026, 12, 5, 2, 0), "evening", at(2026, 12, 4, 19, 30)},
		{"exact start", dayBlocks, at(2026, 12, 5, 19, 30), "evening", at(2026, 12, 5, 19, 30)},
		{"single block before start", []config.Block{{Name: "only", Start: 8 * 60}}, at(2026, 12, 5, 7, 0), "only", at(2026, 12, 4, 8, 0)},
		{"month boundary", dayBlocks, at(2027, 1, 1, 1, 0), "evening", at(2026, 12, 31, 19, 30)},
	}
	for _, tt := range tests {
		inst := Active(tt.blocks, tt.now)
		if inst.Block.Name != tt.wantBlock || !inst.Start.Equal(tt.wantStart) {
			t.Errorf("%s: got %s at %v, want %s at %v", tt.name, inst.Block.Name, inst.Start, tt.wantBlock, tt.wantStart)
		}
	}
}

var weekdays = []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}
var weekend = []time.Weekday{time.Saturday, time.Sunday}

// Weekday mornings start at 8, weekend mornings at 9, and only weekends
// rotate art during the day. 2026-12-04 is a Friday.
var weekBlocks = []config.Block{
	{Name: "morning", Start: 8 * 60, Days: weekdays, Screens: []string{"a"}},
	{Name: "morning-weekend", Start: 9 * 60, Days: weekend, Screens: []string{"a"}},
	{Name: "daytime", Start: 10 * 60, Days: weekdays, Screens: []string{"a"}},
	{Name: "daytime-weekend", Start: 10 * 60, Days: weekend, Rotate: time.Hour, Screens: []string{"a"}},
	{Name: "evening", Start: 22 * 60, Screens: []string{"a"}},
}

func TestActiveByDay(t *testing.T) {
	onlyMonday := []config.Block{{Name: "monday", Start: 8 * 60, Days: []time.Weekday{time.Monday}}}
	tests := []struct {
		name      string
		blocks    []config.Block
		now       time.Time
		wantBlock string
		wantStart time.Time
	}{
		{"weekday daytime", weekBlocks, at(2026, 12, 4, 11, 0), "daytime", at(2026, 12, 4, 10, 0)},
		{"weekend daytime", weekBlocks, at(2026, 12, 5, 11, 0), "daytime-weekend", at(2026, 12, 5, 10, 0)},
		{"weekday morning", weekBlocks, at(2026, 12, 4, 8, 30), "morning", at(2026, 12, 4, 8, 0)},
		{"friday night runs into saturday", weekBlocks, at(2026, 12, 5, 8, 30), "evening", at(2026, 12, 4, 22, 0)},
		{"weekend morning", weekBlocks, at(2026, 12, 5, 9, 0), "morning-weekend", at(2026, 12, 5, 9, 0)},
		{"sunday night into monday", weekBlocks, at(2026, 12, 7, 7, 59), "evening", at(2026, 12, 6, 22, 0)},
		{"day without its own blocks", onlyMonday, at(2026, 12, 9, 12, 0), "monday", at(2026, 12, 7, 8, 0)},
		{"before its only start", onlyMonday, at(2026, 12, 7, 7, 0), "monday", at(2026, 11, 30, 8, 0)},
	}
	for _, tt := range tests {
		inst := Active(tt.blocks, tt.now)
		if inst.Block.Name != tt.wantBlock || !inst.Start.Equal(tt.wantStart) {
			t.Errorf("%s: got %s at %v, want %s at %v", tt.name, inst.Block.Name, inst.Start, tt.wantBlock, tt.wantStart)
		}
	}
}

func TestActiveOnDSTDays(t *testing.T) {
	for _, day := range []time.Time{at(2026, 11, 1, 7, 0), at(2027, 3, 14, 7, 0)} {
		inst := Active(dayBlocks, day)
		if inst.Block.Name != "morning" || inst.Start.Hour() != 6 || inst.Start.Minute() != 30 || inst.Start.Day() != day.Day() {
			t.Errorf("%v: got %s at %v", day, inst.Block.Name, inst.Start)
		}
	}
}

func TestSlot(t *testing.T) {
	inst := Instance{Block: config.Block{Rotate: 10 * time.Minute}, Start: at(2026, 12, 5, 6, 30)}
	tests := map[time.Duration]int{0: 0, 9*time.Minute + 59*time.Second: 0, 10 * time.Minute: 1, 35 * time.Minute: 3}
	for offset, want := range tests {
		if got := Slot(inst, inst.Start.Add(offset)); got != want {
			t.Errorf("Slot(+%v) = %d, want %d", offset, got, want)
		}
	}
	hold := Instance{Block: config.Block{}, Start: at(2026, 12, 5, 19, 30)}
	if got := Slot(hold, hold.Start.Add(5*time.Hour)); got != 0 {
		t.Errorf("hold block slot = %d", got)
	}
}

func TestSlotAcrossFallBack(t *testing.T) {
	inst := Instance{Block: config.Block{Rotate: time.Hour}, Start: at(2026, 10, 31, 19, 30)}
	// 01:30 PST, the second 1:30am of the night. time.Date in la would pick
	// the first (PDT), so build it from UTC.
	secondOneThirty := time.Date(2026, 11, 1, 9, 30, 0, 0, time.UTC).In(la)
	if got := Slot(inst, secondOneThirty); got != 7 {
		t.Errorf("Slot = %d, want 7", got)
	}
}

func letterScreen(s string) screens.Screen {
	return func(screens.Context) (board.Grid, bool) {
		var g board.Grid
		g[0] = board.Left(s)
		return g, true
	}
}

func never(screens.Context) (board.Grid, bool) { return board.Grid{}, false }

func cfgWith(blocks ...config.Block) config.Config {
	return config.Config{Timezone: la, Units: "fahrenheit", Blocks: blocks}
}

func TestPlanRotatesEligibleScreens(t *testing.T) {
	reg := map[string]screens.Screen{"a": letterScreen("A"), "b": never, "c": letterScreen("C")}
	cfg := cfgWith(config.Block{Name: "x", Start: 0, Rotate: 10 * time.Minute, Screens: []string{"a", "b", "c"}})
	start := at(2026, 12, 5, 0, 0)
	for slot, want := range []string{"A", "C", "A"} {
		g, ok, _ := Plan(cfg, reg, start.Add(time.Duration(slot)*10*time.Minute), weather.Report{}, false)
		if !ok || g[0] != board.Left(want) {
			t.Errorf("slot %d: got %v, %v; want %s", slot, g[0], ok, want)
		}
	}
}

func TestPlanNoneEligible(t *testing.T) {
	cfg := cfgWith(config.Block{Name: "x", Screens: []string{"b"}})
	if _, ok, _ := Plan(cfg, map[string]screens.Screen{"b": never}, at(2026, 12, 5, 8, 0), weather.Report{}, false); ok {
		t.Error("want ok=false")
	}
}

func TestPlanFallback(t *testing.T) {
	reg := map[string]screens.Screen{"a": letterScreen("A"), "b": never, "f": letterScreen("F")}
	empty := cfgWith(config.Block{Name: "x", Rotate: 10 * time.Minute, Screens: []string{"b"}, Fallback: "f"})
	g, ok, _ := Plan(empty, reg, at(2026, 12, 5, 8, 0), weather.Report{}, false)
	if !ok || g[0] != board.Left("F") {
		t.Errorf("nothing eligible: got %v, %v; want fallback F", g[0], ok)
	}
	some := cfgWith(config.Block{Name: "x", Rotate: 10 * time.Minute, Screens: []string{"a", "b"}, Fallback: "f"})
	for slot := range 3 {
		g, ok, _ := Plan(some, reg, at(2026, 12, 5, 8, 0).Add(time.Duration(slot)*10*time.Minute), weather.Report{}, false)
		if !ok || g[0] != board.Left("A") {
			t.Errorf("slot %d: got %v, %v; want A (fallback only when nothing else)", slot, g[0], ok)
		}
	}
	noneAtAll := cfgWith(config.Block{Name: "x", Screens: []string{"b"}, Fallback: "b"})
	if _, ok, _ := Plan(noneAtAll, reg, at(2026, 12, 5, 8, 0), weather.Report{}, false); ok {
		t.Error("fallback with nothing to show: want ok=false")
	}
}

func TestPlanAnchorIsBlockStartDate(t *testing.T) {
	var got screens.Context
	capture := func(c screens.Context) (board.Grid, bool) {
		got = c
		return board.Grid{}, false
	}
	cfg := cfgWith(dayBlocks...)
	reg := map[string]screens.Screen{"a": capture}
	Plan(cfg, reg, at(2026, 12, 6, 1, 0), weather.Report{}, false)
	if !got.Anchor.Equal(at(2026, 12, 5, 0, 0)) {
		t.Errorf("Anchor = %v, want Sat midnight", got.Anchor)
	}
	if got.Celsius {
		t.Error("Celsius should be false for fahrenheit config")
	}
}

func TestPlanSameSlotSameRand(t *testing.T) {
	random := func(c screens.Context) (board.Grid, bool) {
		r := c.RandFor(c.Slot)
		var g board.Grid
		for i := range g[0] {
			g[0][i] = board.Code(r.IntN(26) + 1)
		}
		return g, true
	}
	cfg := cfgWith(config.Block{Name: "x", Start: 9 * 60, Rotate: 45 * time.Minute, Screens: []string{"r"}})
	reg := map[string]screens.Screen{"r": random}
	g1, _, _ := Plan(cfg, reg, at(2026, 12, 5, 9, 1), weather.Report{}, false)
	g2, _, _ := Plan(cfg, reg, at(2026, 12, 5, 9, 40), weather.Report{}, false)
	g3, _, _ := Plan(cfg, reg, at(2026, 12, 5, 9, 46), weather.Report{}, false)
	if g1 != g2 {
		t.Error("same slot should render the same grid")
	}
	if g1 == g3 {
		t.Error("next slot should render a different grid")
	}
}

// Rotating art must change every slot, or a rotation looks like it didn't
// happen.
func TestPlanArtChangesEverySlot(t *testing.T) {
	cfg := cfgWith(config.Block{Name: "daytime", Start: 10 * 60, Rotate: time.Hour, Screens: []string{"art"}})
	for day := 1; day <= 28; day++ {
		start := at(2026, 12, day, 10, 0)
		prev, _, _ := Plan(cfg, screens.Registry, start, weather.Report{}, false)
		for slot := 1; slot < 6; slot++ {
			g, _, _ := Plan(cfg, screens.Registry, start.Add(time.Duration(slot)*time.Hour), weather.Report{}, false)
			if g == prev {
				t.Errorf("Dec %d: slot %d shows the same picture as slot %d", day, slot, slot-1)
			}
			prev = g
		}
	}
}
