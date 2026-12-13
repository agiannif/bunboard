package runner

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/agiannif/bunboard/internal/board"
)

func TestLogBoard(t *testing.T) {
	var out bytes.Buffer
	b := NewLogBoard(&out)
	ctx := context.Background()

	g, err := b.Read(ctx)
	if err != nil || !g.IsBlank() {
		t.Errorf("initial Read = %v, %v", g, err)
	}

	want := text("HELLO")
	if err := b.Write(ctx, want); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if g, _ := b.Read(ctx); g != want {
		t.Errorf("Read after Write = %v", g)
	}
	if !strings.Contains(out.String(), board.Render(want)) {
		t.Errorf("output missing render: %q", out.String())
	}
}
