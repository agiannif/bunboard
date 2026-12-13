package runner

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/config"
	"github.com/agiannif/bunboard/internal/screens"
	"github.com/agiannif/bunboard/internal/vestaboard"
	"github.com/agiannif/bunboard/internal/weather"
)

// fakeBoard behaves like the real board: Read returns whatever is showing.
// Tests change grid directly to simulate a post from the Vestaboard app.
type fakeBoard struct {
	grid     board.Grid
	readErr  error
	writeErr error
	// landsAnyway makes a failing Write still change the board, like a POST
	// the server accepted before the client timed out.
	landsAnyway bool
	writes      []board.Grid
}

func (f *fakeBoard) Read(context.Context) (board.Grid, error) {
	return f.grid, f.readErr
}

func (f *fakeBoard) Write(_ context.Context, g board.Grid) error {
	if f.writeErr != nil {
		if f.landsAnyway {
			f.grid = g
		}
		return f.writeErr
	}
	f.grid = g
	f.writes = append(f.writes, g)
	return nil
}

func text(s string) board.Grid {
	var g board.Grid
	g[0] = board.Left(s)
	return g
}

type harness struct {
	r       *Runner
	board   *fakeBoard
	content string
	logs    bytes.Buffer
}

func newHarness(block config.Block) *harness {
	h := &harness{board: &fakeBoard{}}
	block.Screens = []string{"content"}
	reg := map[string]screens.Screen{"content": func(screens.Context) (board.Grid, bool) {
		return text(h.content), h.content != ""
	}}
	cfg := cfgWith(block)
	cfg.ManualBackoff = 2 * time.Hour
	h.r = &Runner{
		Cfg:     cfg,
		Screens: reg,
		Board:   h.board,
		Weather: func(context.Context, time.Time) (weather.Report, bool) { return weather.Report{}, true },
		Log:     log.New(&h.logs, "", 0),
	}
	return h
}

func rotating() config.Block {
	return config.Block{Name: "day", Start: 0, Rotate: 10 * time.Minute}
}

func holding() config.Block {
	return config.Block{Name: "evening", Start: 19*60 + 30}
}

func (h *harness) tick(now time.Time) { h.r.Tick(context.Background(), now) }

var t0 = at(2026, 12, 5, 8, 0)

func TestTickSendsWhenDifferent(t *testing.T) {
	h := newHarness(rotating())
	h.content = "HELLO"
	h.tick(t0)
	h.tick(t0.Add(time.Minute))
	if len(h.board.writes) != 1 || h.board.writes[0] != text("HELLO") {
		t.Errorf("writes = %v", h.board.writes)
	}
	if !strings.Contains(h.logs.String(), "sent") {
		t.Errorf("logs = %q", h.logs.String())
	}
}

func TestTickSendsWhenContentChanges(t *testing.T) {
	h := newHarness(rotating())
	h.content = "ONE"
	h.tick(t0)
	h.content = "TWO"
	h.tick(t0.Add(time.Minute))
	if len(h.board.writes) != 2 || h.board.writes[1] != text("TWO") {
		t.Errorf("writes = %v", h.board.writes)
	}
}

func TestTickStartupAdoptsBoard(t *testing.T) {
	h := newHarness(rotating())
	h.content = "HELLO"
	h.board.grid = text("HELLO")
	h.tick(t0)
	if len(h.board.writes) != 0 || !h.r.pausedUntil.IsZero() {
		t.Errorf("writes = %v, pausedUntil = %v", h.board.writes, h.r.pausedUntil)
	}
}

func TestTickManualPostPauses(t *testing.T) {
	h := newHarness(rotating())
	h.content = "MINE"
	h.tick(t0)
	h.board.grid = text("FROM APP")

	h.tick(t0.Add(time.Minute))
	if !strings.Contains(h.logs.String(), "pausing until") {
		t.Errorf("logs = %q", h.logs.String())
	}
	h.tick(t0.Add(time.Hour))
	h.tick(t0.Add(2*time.Hour + 59*time.Second))
	if len(h.board.writes) != 1 {
		t.Fatalf("wrote during pause: %v", h.board.writes)
	}

	h.tick(t0.Add(2*time.Hour + time.Minute))
	if len(h.board.writes) != 2 || h.board.grid != text("MINE") {
		t.Errorf("did not resume: writes = %v", h.board.writes)
	}
	if strings.Count(h.logs.String(), "resuming") != 1 {
		t.Errorf("logs = %q", h.logs.String())
	}
}

func TestTickSecondManualPostRestartsPause(t *testing.T) {
	h := newHarness(rotating())
	h.content = "MINE"
	h.tick(t0)
	h.board.grid = text("FIRST")
	h.tick(t0.Add(time.Minute))
	h.board.grid = text("SECOND")
	h.tick(t0.Add(time.Hour))

	h.tick(t0.Add(2*time.Hour + 30*time.Minute))
	if len(h.board.writes) != 1 {
		t.Fatalf("pause did not restart: writes = %v", h.board.writes)
	}
	h.tick(t0.Add(3 * time.Hour))
	if len(h.board.writes) != 2 {
		t.Errorf("did not resume after restarted pause: writes = %v", h.board.writes)
	}
}

func TestTickReadFailureSkips(t *testing.T) {
	h := newHarness(rotating())
	h.content = "HELLO"
	h.board.readErr = errors.New("connection refused")
	h.tick(t0)
	if len(h.board.writes) != 0 || !h.r.pausedUntil.IsZero() {
		t.Errorf("writes = %v, pausedUntil = %v", h.board.writes, h.r.pausedUntil)
	}
	if !strings.Contains(h.logs.String(), "read failed: connection refused") {
		t.Errorf("logs = %q", h.logs.String())
	}
}

func TestTickBadLayoutIsNotManual(t *testing.T) {
	h := newHarness(rotating())
	h.content = "HELLO"
	h.tick(t0)
	h.board.readErr = errors.New("read board: expected 3 rows, got 6")
	h.tick(t0.Add(time.Minute))
	h.board.readErr = nil
	h.tick(t0.Add(2 * time.Minute))
	if !h.r.pausedUntil.IsZero() {
		t.Errorf("bad read triggered a pause until %v", h.r.pausedUntil)
	}
	if len(h.board.writes) != 1 {
		t.Errorf("writes = %v", h.board.writes)
	}
}

func TestTickHoldBlockFreezes(t *testing.T) {
	h := newHarness(holding())
	evening := at(2026, 12, 5, 19, 30)
	h.content = "SUN 34/50"
	h.tick(evening)
	h.content = "SUN 36/52" // forecast refreshed overnight
	h.tick(evening.Add(3 * time.Hour))
	h.tick(evening.Add(7 * time.Hour))
	if len(h.board.writes) != 1 || h.board.grid != text("SUN 34/50") {
		t.Fatalf("held grid changed: writes = %v", h.board.writes)
	}

	h.tick(evening.AddDate(0, 0, 1))
	if h.board.grid != text("SUN 36/52") {
		t.Errorf("next evening should render fresh: %v", h.board.grid)
	}
}

func TestTickHoldWaitsForEligibleScreen(t *testing.T) {
	h := newHarness(holding())
	evening := at(2026, 12, 5, 19, 30)
	h.tick(evening) // nothing to show yet, e.g. weather not fetched
	h.content = "SUN 34/50"
	h.tick(evening.Add(time.Minute))
	if len(h.board.writes) != 1 || h.board.grid != text("SUN 34/50") {
		t.Errorf("writes = %v", h.board.writes)
	}
}

func TestTickHoldResendsAfterPause(t *testing.T) {
	h := newHarness(holding())
	evening := at(2026, 12, 5, 19, 30)
	h.content = "SUN 34/50"
	h.tick(evening)
	h.board.grid = text("FROM APP")
	h.tick(evening.Add(time.Minute))
	h.content = "SUN 36/52"
	h.tick(evening.Add(2*time.Hour + time.Minute))
	if h.board.grid != text("SUN 34/50") {
		t.Errorf("after pause got %v, want held grid", h.board.grid)
	}
}

func TestTickMutedLoggedOnce(t *testing.T) {
	h := newHarness(rotating())
	h.content = "HELLO"
	h.board.writeErr = vestaboard.ErrMuted
	for i := range 3 {
		h.tick(t0.Add(time.Duration(i) * time.Minute))
	}
	if n := strings.Count(h.logs.String(), "muted"); n != 1 {
		t.Errorf("muted logged %d times: %q", n, h.logs.String())
	}

	h.board.writeErr = nil
	h.tick(t0.Add(3 * time.Minute))
	h.board.writeErr = vestaboard.ErrMuted
	h.content = "AGAIN"
	h.tick(t0.Add(4 * time.Minute))
	if n := strings.Count(h.logs.String(), "muted"); n != 2 {
		t.Errorf("muted logged %d times after a success: %q", n, h.logs.String())
	}
}

func TestTickWriteErrorLogged(t *testing.T) {
	h := newHarness(rotating())
	h.content = "HELLO"
	h.board.writeErr = errors.New("write board: HTTP 503: nope")
	h.tick(t0)
	if !strings.Contains(h.logs.String(), "HTTP 503") {
		t.Errorf("logs = %q", h.logs.String())
	}
}

func TestTickLogsBlockChange(t *testing.T) {
	h := newHarness(rotating())
	h.content = "HELLO"
	h.tick(t0)
	h.tick(t0.Add(time.Minute))
	if n := strings.Count(h.logs.String(), "block day"); n != 1 {
		t.Errorf("block logged %d times: %q", n, h.logs.String())
	}
}

func TestTickWriteThatLandedDespiteErrorIsNotManual(t *testing.T) {
	h := newHarness(rotating())
	h.content = "HELLO"
	h.board.writeErr = errors.New("write board: context deadline exceeded")
	h.board.landsAnyway = true
	h.tick(t0)
	h.board.writeErr = nil
	h.tick(t0.Add(time.Minute))
	if !h.r.pausedUntil.IsZero() {
		t.Errorf("our own timed-out write was treated as a manual post; paused until %v", h.r.pausedUntil)
	}
	h.content = "NEXT"
	h.tick(t0.Add(2 * time.Minute))
	if h.board.grid != text("NEXT") {
		t.Errorf("board = %v, want NEXT", h.board.grid)
	}
}
