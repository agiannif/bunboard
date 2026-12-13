package board

import (
	"maps"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		r    rune
		want Code
		ok   bool
	}{
		{'A', 1, true},
		{'z', 26, true},
		{'1', 27, true},
		{'9', 35, true},
		{'0', 36, true},
		{'!', 37, true},
		{'?', 60, true},
		{'/', 59, true},
		{'%', 54, true},
		{'♥', Heart, true},
		{' ', Blank, true},
		{'°', Blank, false},
		{'*', Blank, false},
		{'<', Blank, false},
		{'é', Blank, false},
	}
	for _, tt := range tests {
		got, ok := Encode(tt.r)
		if got != tt.want || ok != tt.ok {
			t.Errorf("Encode(%q) = %d, %v; want %d, %v", tt.r, got, ok, tt.want, tt.ok)
		}
	}
}

func TestEncodeEveryDocumentedCode(t *testing.T) {
	want := map[rune]Code{}
	for i, r := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		want[r] = Code(1 + i)
	}
	for i, r := range "123456789" {
		want[r] = Code(27 + i)
	}
	want['0'] = 36
	punct := map[rune]Code{
		'!': 37, '@': 38, '#': 39, '$': 40, '(': 41, ')': 42, '-': 44, '+': 46,
		'&': 47, '=': 48, ';': 49, ':': 50, '\'': 52, '"': 53, '%': 54, ',': 55,
		'.': 56, '/': 59, '?': 60,
	}
	maps.Copy(want, punct)
	for r, c := range want {
		got, ok := Encode(r)
		if !ok || got != c {
			t.Errorf("Encode(%q) = %d, %v; want %d", r, got, ok, c)
		}
	}
}

func TestLeftAndCenter(t *testing.T) {
	var hi [Cols]Code
	hi[0], hi[1] = 8, 9
	if got := Left("HI"); got != hi {
		t.Errorf("Left(HI) = %v", got)
	}

	var centered [Cols]Code
	centered[6], centered[7] = 8, 9
	if got := Center("HI"); got != centered {
		t.Errorf("Center(HI) = %v", got)
	}

	long := Left("ABCDEFGHIJKLMNOPQRST")
	if long[14] != 15 {
		t.Errorf("Left truncation: col 14 = %d, want 15 (O)", long[14])
	}

	var mixed [Cols]Code
	mixed[0], mixed[1], mixed[2] = 1, Blank, 2
	if got := Left("a°b"); got != mixed {
		t.Errorf("Left(a°b) = %v", got)
	}
}

func TestSupported(t *testing.T) {
	tests := map[string]bool{
		"TRASH OUT": true,
		"trash":     true,
		"50°":       false,
		"":          true,
	}
	for s, want := range tests {
		if got := Supported(s); got != want {
			t.Errorf("Supported(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestColorByName(t *testing.T) {
	tests := map[string]Code{
		"red": Red, "orange": Orange, "yellow": Yellow, "green": Green,
		"blue": Blue, "violet": Violet, "white": White, "black": Black,
	}
	for name, want := range tests {
		got, ok := ColorByName(name)
		if !ok || got != want {
			t.Errorf("ColorByName(%q) = %d, %v", name, got, ok)
		}
	}
	if _, ok := ColorByName("pink"); ok {
		t.Error("ColorByName(pink) should not be ok")
	}
}

func TestFromIntsRoundTrip(t *testing.T) {
	var g Grid
	g[0] = Left("HELLO")
	g[2][14] = Violet
	back, err := FromInts(g.Ints())
	if err != nil {
		t.Fatalf("FromInts: %v", err)
	}
	if back != g {
		t.Errorf("round trip mismatch: %v", back)
	}
}

func TestFromIntsRejectsBadShapes(t *testing.T) {
	rows := func(n, m, v int) [][]int {
		out := make([][]int, n)
		for i := range out {
			out[i] = make([]int, m)
			for j := range out[i] {
				out[i][j] = v
			}
		}
		return out
	}
	tests := map[string][][]int{
		"6x22":      rows(6, 22, 0),
		"two rows":  rows(2, 15, 0),
		"value 256": rows(3, 15, 256),
		"negative":  rows(3, 15, -1),
		"short row": append(rows(2, 15, 0), make([]int, 14)),
	}
	for name, in := range tests {
		if _, err := FromInts(in); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestIsBlank(t *testing.T) {
	var g Grid
	if !g.IsBlank() {
		t.Error("zero grid should be blank")
	}
	g[1][3] = 1
	if g.IsBlank() {
		t.Error("grid with a letter should not be blank")
	}
}

// Messages posted from the Vestaboard app can use codes bunboard never
// sends (like 71, "filled"). Reading them must work so bunboard can tell
// the board changed and resume after the manual backoff.
func TestFromIntsAcceptsCodesBunboardNeverSends(t *testing.T) {
	rows := Grid{}.Ints()
	rows[0][0] = 71
	g, err := FromInts(rows)
	if err != nil {
		t.Fatalf("FromInts: %v", err)
	}
	if g[0][0] != 71 {
		t.Errorf("code = %d, want 71", g[0][0])
	}
}
