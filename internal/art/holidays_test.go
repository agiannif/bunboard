package art

import (
	"testing"
	"time"
)

var la = func() *time.Location {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		panic(err)
	}
	return loc
}()

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, la)
}

func TestThanksgiving(t *testing.T) {
	for year, day := range map[int]int{2026: 26, 2027: 25, 2028: 23} {
		got := thanksgiving(year, la)
		if !got.Equal(date(year, time.November, day)) {
			t.Errorf("%d: got %v, want Nov %d", year, got, day)
		}
	}
}

func TestUpcomingHoliday(t *testing.T) {
	tests := []struct {
		anchor time.Time
		want   string // "" = none
	}{
		{date(2026, 12, 19), ""},
		{date(2026, 12, 20), "christmas"},
		{date(2026, 12, 25), "christmas"},
		{date(2026, 12, 26), ""}, // never after, and New Year's is 6 days away
		{date(2026, 12, 27), "new_year"},
		{date(2027, 1, 1), "new_year"},
		{date(2027, 1, 2), ""},
		{date(2026, 11, 20), ""},
		{date(2026, 11, 21), "thanksgiving"},
		{date(2026, 10, 31), "halloween"},
		{date(2027, 2, 14), "valentines"},
		{date(2027, 7, 4), ""},  // no July 4th
		{date(2027, 3, 17), ""}, // no St. Patrick's
	}
	for _, tt := range tests {
		h, ok := UpcomingHoliday(tt.anchor)
		got := ""
		if ok {
			got = h.ID
		}
		if got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.anchor.Format("2006-01-02"), got, tt.want)
		}
	}
}

func TestSeason(t *testing.T) {
	tests := map[time.Month]string{
		time.December: "winter", time.January: "winter", time.February: "winter",
		time.March: "spring", time.May: "spring",
		time.June: "summer", time.August: "summer",
		time.September: "fall", time.November: "fall",
	}
	for m, want := range tests {
		if got := Season(date(2026, m, 15)); got != want {
			t.Errorf("%v: got %q, want %q", m, got, want)
		}
	}
}
