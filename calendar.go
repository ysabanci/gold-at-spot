package goldspot

import (
	"time"
	_ "time/tzdata" // New York's clock, for a machine without one
)

var newYork = func() *time.Location {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	return loc
}()

// rollHour is when a trading day ends in New York and the next one opens.
const rollHour = 17

// shut reports whether the calendar has gold shut at t: from Friday's 17:00 New
// York to Sunday's, on Christmas Day and on New Year's Day. A holiday runs from
// 17:00 to 17:00 too, like any day. The days that end early are not in it; Factor
// finds those by itself.
func shut(t time.Time) bool {
	// Seven hours later New York's date is the trading day's.
	day := t.In(newYork).Add((24 - rollHour) * time.Hour)
	if wd := day.Weekday(); wd == time.Saturday || wd == time.Sunday {
		return true
	}
	_, month, d := day.Date()
	return month == time.December && d == 25 || month == time.January && d == 1
}

// Opens is when the trading day of a date opens, at 17:00 New York the evening
// before, so Monday's on Sunday. It reports false for a date with no trading day.
func Opens(date time.Time) (time.Time, bool) {
	y, m, d := date.Date()
	start := time.Date(y, m, d-1, rollHour, 0, 0, 0, newYork)
	return start.UTC(), !shut(start)
}

// Date is the date of the trading day that opens at start.
func Date(start time.Time) time.Time {
	y, m, d := start.In(newYork).Date()
	return time.Date(y, m, d+1, 0, 0, 0, 0, time.UTC)
}

// after is when the trading day after the one that opens at start does.
func after(start time.Time) time.Time {
	for date := Date(start); ; {
		date = date.AddDate(0, 0, 1)
		if next, open := Opens(date); open {
			return next
		}
	}
}
