package config

import (
	"testing"
	"time"
)

func TestChoreDueOn(t *testing.T) {
	la, _ := time.LoadLocation("America/Los_Angeles")
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, la) }
	weekly := Chore{Name: "TRASH", Day: time.Wednesday, EveryWeeks: 1}
	biweekly := Chore{Name: "RECYCLING", Day: time.Wednesday, EveryWeeks: 2, Starting: day(12, 9)}

	tests := []struct {
		name  string
		chore Chore
		date  time.Time
		want  bool
	}{
		{"weekly on its day", weekly, day(12, 9), true},
		{"weekly other day", weekly, day(12, 8), false},
		{"weekly next week", weekly, day(12, 16), true},
		{"biweekly start", biweekly, day(12, 9), true},
		{"biweekly off week", biweekly, day(12, 16), false},
		{"biweekly two weeks on", biweekly, day(12, 23), true},
		{"biweekly across new year", biweekly, time.Date(2027, 1, 6, 0, 0, 0, 0, la), true},
		{"biweekly across DST", biweekly, time.Date(2027, 3, 17, 0, 0, 0, 0, la), true},
		{"biweekly before start", biweekly, day(11, 25), false},
		{"time of day ignored", biweekly, day(12, 9).Add(21 * time.Hour), true},
	}
	for _, tt := range tests {
		if got := tt.chore.DueOn(tt.date); got != tt.want {
			t.Errorf("%s: DueOn(%s) = %v, want %v", tt.name, tt.date.Format("2006-01-02"), got, tt.want)
		}
	}
}
