package runner

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/config"
	"github.com/agiannif/bunboard/internal/screens"
	"github.com/agiannif/bunboard/internal/vestaboard"
	"github.com/agiannif/bunboard/internal/weather"
)

// Board is where grids go: the real Vestaboard, or a LogBoard for dry runs.
type Board interface {
	Read(context.Context) (board.Grid, error)
	Write(context.Context, board.Grid) error
}

// Runner keeps the board in sync with the schedule. It only writes when the
// board needs to change, and backs off when someone else posts a message.
type Runner struct {
	Cfg     config.Config
	Screens map[string]screens.Screen
	Board   Board
	Weather func(context.Context, time.Time) (weather.Report, bool)
	Log     *log.Logger

	last        board.Grid // what bunboard believes is on the board
	haveLast    bool
	pausedUntil time.Time
	held        board.Grid // the grid a hold block is showing
	heldFor     time.Time  // start of the block instance held is for
	lastInst    Instance
	mutedLogged bool
	// unconfirmed is a grid whose write returned an error. The server may
	// have accepted it anyway (e.g. a timeout after the POST landed), so
	// seeing it on the board is not a manual post.
	unconfirmed     board.Grid
	haveUnconfirmed bool
}

// Run ticks immediately and then every interval until ctx is done.
func (r *Runner) Run(ctx context.Context, every time.Duration) {
	r.Tick(ctx, time.Now())
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			r.Tick(ctx, now)
		}
	}
}

// Tick does one round: read the board, notice manual posts, work out what
// should be showing, and write it if it differs.
func (r *Runner) Tick(ctx context.Context, now time.Time) {
	now = now.In(r.Cfg.Timezone)

	cur, err := r.Board.Read(ctx)
	if err != nil {
		r.Log.Printf("read failed: %v", err)
		return
	}
	if !r.haveLast {
		// Adopt whatever is showing at startup, so a restart doesn't resend.
		r.last, r.haveLast = cur, true
	} else if r.haveUnconfirmed && cur == r.unconfirmed {
		r.last, r.haveUnconfirmed = cur, false
	} else if cur != r.last {
		r.pausedUntil = now.Add(r.Cfg.ManualBackoff)
		r.last = cur
		r.Log.Printf("board changed outside bunboard; pausing until %s", r.pausedUntil.Format("Mon 15:04"))
		return
	}

	if !r.pausedUntil.IsZero() {
		if now.Before(r.pausedUntil) {
			return
		}
		r.pausedUntil = time.Time{}
		r.Log.Printf("resuming after manual message")
	}

	w, hasWeather := r.Weather(ctx, now)
	desired, ok, inst := Plan(r.Cfg, r.Screens, now, w, hasWeather)
	if inst.Block.Name != r.lastInst.Block.Name || !inst.Start.Equal(r.lastInst.Start) {
		r.Log.Printf("block %s (started %s)", inst.Block.Name, inst.Start.Format("Mon 15:04"))
		r.lastInst = inst
	}
	if inst.Block.Rotate == 0 {
		if r.heldFor.Equal(inst.Start) {
			desired, ok = r.held, true
		} else if ok {
			r.held, r.heldFor = desired, inst.Start
		}
	}
	if !ok || desired == r.last {
		return
	}

	if err := r.Board.Write(ctx, desired); err != nil {
		r.unconfirmed, r.haveUnconfirmed = desired, true
		if errors.Is(err, vestaboard.ErrMuted) {
			if !r.mutedLogged {
				r.Log.Printf("board is muted; will keep trying")
				r.mutedLogged = true
			}
			return
		}
		r.Log.Printf("write failed: %v", err)
		return
	}
	r.mutedLogged, r.haveUnconfirmed = false, false
	r.last = desired
	r.Log.Printf("sent %s/%d", inst.Block.Name, Slot(inst, now))
}
