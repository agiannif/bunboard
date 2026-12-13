// Package runner decides what the board should show and keeps it updated.
package runner

import (
	"math/rand/v2"
	"time"

	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/config"
	"github.com/agiannif/bunboard/internal/screens"
	"github.com/agiannif/bunboard/internal/weather"
)

// Instance is one occurrence of a block: the evening block that started on
// Saturday is a different instance from Sunday's.
type Instance struct {
	Block config.Block
	Start time.Time
}

// Active returns the block instance running at now. Blocks must be sorted by
// Start. Only blocks that run on a given weekday start that day; before the
// first of today's blocks, the latest block from an earlier day (usually
// last night's) is still running.
func Active(blocks []config.Block, now time.Time) Instance {
	minutes := now.Hour()*60 + now.Minute()
	y, m, d := now.Date()
	// Every block runs on at least one weekday, so a week back always
	// finds one.
	for back := 0; back <= 7; back++ {
		// Noon is never skipped or repeated by DST, so its weekday is safe.
		weekday := time.Date(y, m, d-back, 12, 0, 0, 0, now.Location()).Weekday()
		var b config.Block
		found := false
		for _, candidate := range blocks {
			if candidate.RunsOn(weekday) && (back > 0 || candidate.Start <= minutes) {
				b, found = candidate, true
			}
		}
		if found {
			// Wall-clock construction keeps start times right across DST
			// changes; time.Date normalizes day overflow across months.
			start := time.Date(y, m, d-back, b.Start/60, b.Start%60, 0, 0, now.Location())
			return Instance{Block: b, Start: start}
		}
	}
	panic("runner.Active: no block runs on any weekday")
}

// Slot is which rotation step the instance is on at now. Hold blocks (no
// rotation) are always on slot 0.
func Slot(inst Instance, now time.Time) int {
	if inst.Block.Rotate <= 0 {
		return 0
	}
	return int(now.Sub(inst.Start) / inst.Block.Rotate)
}

// Plan works out what the board should show at now. It is stateless, so the
// service and `bunboard preview --at` always agree.
func Plan(cfg config.Config, reg map[string]screens.Screen, now time.Time, w weather.Report, hasWeather bool) (board.Grid, bool, Instance) {
	ctx, inst := ScreenContext(cfg, now, w, hasWeather)
	slot := Slot(inst, ctx.Now)

	var eligible []board.Grid
	for _, name := range inst.Block.Screens {
		if g, ok := reg[name](ctx); ok {
			eligible = append(eligible, g)
		}
	}
	if len(eligible) == 0 {
		if fb := inst.Block.Fallback; fb != "" {
			g, ok := reg[fb](ctx)
			return g, ok, inst
		}
		return board.Grid{}, false, inst
	}
	return eligible[slot%len(eligible)], true, inst
}

// ScreenContext builds the context screens render from at now, along with
// the block instance it belongs to.
func ScreenContext(cfg config.Config, now time.Time, w weather.Report, hasWeather bool) (screens.Context, Instance) {
	now = now.In(cfg.Timezone)
	inst := Active(cfg.Blocks, now)
	slot := Slot(inst, now)
	sy, sm, sd := inst.Start.Date()

	ctx := screens.Context{
		Now:        now,
		Anchor:     time.Date(sy, sm, sd, 0, 0, 0, 0, cfg.Timezone),
		Weather:    w,
		HasWeather: hasWeather,
		Chores:     cfg.Chores,
		Celsius:    cfg.Units == "celsius",
		Slot:       slot,
		// Seeded per block instance and slot, so art stays the same picture
		// for a whole slot instead of changing every tick.
		RandFor: func(s int) *rand.Rand {
			return rand.New(rand.NewPCG(uint64(inst.Start.Unix()), uint64(s)))
		},
	}
	return ctx, inst
}
