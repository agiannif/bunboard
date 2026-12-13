package config

import "time"

// Chore is a recurring household task shown on its day.
type Chore struct {
	Name       string
	Day        time.Weekday
	EveryWeeks int // 1 = every week, 2 = every other week, ...
	// Starting is a date the chore falls on; required when EveryWeeks > 1
	// to know which weeks are on. Zero for weekly chores.
	Starting time.Time
	// NightBefore also shows the chore the afternoon and evening before,
	// for things like putting the bins out.
	NightBefore bool
}

// DueOn reports whether the chore falls on date's calendar day.
func (c Chore) DueOn(date time.Time) bool {
	if date.Weekday() != c.Day {
		return false
	}
	if c.Starting.IsZero() {
		return true
	}
	days := daysBetween(c.Starting, date)
	return days >= 0 && (days/7)%c.EveryWeeks == 0
}

// daysBetween counts calendar days from a to b, ignoring time of day and
// DST, by comparing the dates in UTC.
func daysBetween(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	ua := time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)
	ub := time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC)
	return int(ub.Sub(ua).Hours() / 24)
}
