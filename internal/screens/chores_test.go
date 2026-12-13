package screens

import (
	"testing"
	"time"

	"github.com/agiannif/bunboard/internal/config"
)

func weekly(name string, day time.Weekday, nightBefore bool) config.Chore {
	return config.Chore{Name: name, Day: day, EveryWeeks: 1, NightBefore: nightBefore}
}

func TestChoresToday(t *testing.T) {
	ctx := ctxWith(saturday.Add(8 * time.Hour))
	ctx.Chores = []config.Chore{weekly("LAUNDRY", time.Saturday, false)}
	got, ok := ChoresToday(ctx)
	assertGrid(t, "one chore", got, ok, grid("TODAY", "LAUNDRY"))

	ctx.Chores = append(ctx.Chores, weekly("TRASH", time.Saturday, true))
	got, ok = ChoresToday(ctx)
	assertGrid(t, "night-before chore still shows on its day", got, ok, grid("TODAY", "LAUNDRY", "TRASH"))
}

func TestChoresTonight(t *testing.T) {
	ctx := ctxWith(saturday.Add(17 * time.Hour))
	ctx.Chores = []config.Chore{
		weekly("LAUNDRY", time.Saturday, false),
		weekly("TRASH", time.Saturday, true),
		weekly("BINS OUT", time.Sunday, true),
		weekly("PLANTS", time.Sunday, false),
	}
	got, ok := ChoresTonight(ctx)
	assertGrid(t, "today's plain chores and tomorrow's night-before chores", got, ok, grid("TONIGHT", "LAUNDRY", "BINS OUT"))
}

func TestChoresTonightFollowsTheRepeat(t *testing.T) {
	ctx := ctxWith(saturday.Add(17 * time.Hour))
	offWeek := config.Chore{Name: "RECYCLING", Day: time.Sunday, EveryWeeks: 2, Starting: sunday.AddDate(0, 0, 7), NightBefore: true}
	ctx.Chores = []config.Chore{offWeek}
	if _, ok := ChoresTonight(ctx); ok {
		t.Error("ChoresTonight on an off week: want ok=false")
	}
	onWeek := offWeek
	onWeek.Starting = sunday
	ctx.Chores = []config.Chore{onWeek}
	got, ok := ChoresTonight(ctx)
	assertGrid(t, "on week", got, ok, grid("TONIGHT", "RECYCLING"))
}

func TestChoresNone(t *testing.T) {
	ctx := ctxWith(saturday)
	ctx.Chores = []config.Chore{weekly("NOT TODAY", time.Sunday, false)}
	if _, ok := ChoresToday(ctx); ok {
		t.Error("ChoresToday with no chores: want ok=false")
	}
	if _, ok := ChoresTonight(ctx); ok {
		t.Error("ChoresTonight with no chores: want ok=false")
	}
}

// Tonight combines two days, so it can have more chores than rows.
func TestChoresTonightOverflow(t *testing.T) {
	ctx := ctxWith(saturday.Add(17 * time.Hour))
	ctx.Chores = []config.Chore{
		weekly("LAUNDRY", time.Saturday, false),
		weekly("TRASH", time.Sunday, true),
		weekly("RECYCLING", time.Sunday, true),
	}
	got, ok := ChoresTonight(ctx)
	assertGrid(t, "three chores", got, ok, grid("TONIGHT", "LAUNDRY", "TRASH +1"))

	ctx.Chores = append(ctx.Chores, weekly("CLEAN BATHROOMS", time.Saturday, false))
	got, ok = ChoresTonight(ctx)
	assertGrid(t, "four chores, second too long for a count", got, ok, grid("TONIGHT", "LAUNDRY", "+3 MORE"))
}
