package art

import (
	"math"
	"time"
)

// holidayLeadDays is how many days before a holiday its picture starts
// showing. Pictures show through the day itself and never after.
const holidayLeadDays = 5

// Holiday is one built-in holiday on a specific date. ID matches the tag of
// its pictures.
type Holiday struct {
	ID   string
	Date time.Time
}

// holidaysFor lists the built-in holidays in year, at midnight in tz.
func holidaysFor(year int, tz *time.Location) []Holiday {
	on := func(m time.Month, d int) time.Time { return time.Date(year, m, d, 0, 0, 0, 0, tz) }
	return []Holiday{
		{"new_year", on(time.January, 1)},
		{"valentines", on(time.February, 14)},
		{"halloween", on(time.October, 31)},
		{"thanksgiving", thanksgiving(year, tz)},
		{"christmas", on(time.December, 25)},
	}
}

// thanksgiving is the fourth Thursday of November.
func thanksgiving(year int, tz *time.Location) time.Time {
	first := time.Date(year, time.November, 1, 0, 0, 0, 0, tz)
	offset := (int(time.Thursday) - int(first.Weekday()) + 7) % 7
	return first.AddDate(0, 0, offset+21)
}

// UpcomingHoliday returns the holiday happening on anchor's date or within
// the next five days. Next year's holidays are included so late December
// sees New Year's.
func UpcomingHoliday(anchor time.Time) (Holiday, bool) {
	y, m, d := anchor.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, anchor.Location())
	candidates := append(holidaysFor(y, day.Location()), holidaysFor(y+1, day.Location())...)
	for _, h := range candidates {
		// Rounding absorbs the hour a DST change adds or removes.
		days := int(math.Round(h.Date.Sub(day).Hours() / 24))
		if days >= 0 && days <= holidayLeadDays {
			return h, true
		}
	}
	return Holiday{}, false
}

// Season names the meteorological season for t (northern hemisphere).
func Season(t time.Time) string {
	switch t.Month() {
	case time.December, time.January, time.February:
		return "winter"
	case time.March, time.April, time.May:
		return "spring"
	case time.June, time.July, time.August:
		return "summer"
	default:
		return "fall"
	}
}
