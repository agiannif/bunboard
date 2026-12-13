package runner

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/agiannif/bunboard/internal/board"
)

// LogBoard stands in for the real board in dry-run mode: writes are printed
// to out, and reads return the last write.
type LogBoard struct {
	out  io.Writer
	grid board.Grid
}

func NewLogBoard(out io.Writer) *LogBoard {
	return &LogBoard{out: out}
}

func (b *LogBoard) Read(context.Context) (board.Grid, error) {
	return b.grid, nil
}

func (b *LogBoard) Write(_ context.Context, g board.Grid) error {
	b.grid = g
	_, err := fmt.Fprintf(b.out, "%s board:\n%s", time.Now().Format("2006/01/02 15:04:05"), board.Render(g))
	return err
}
