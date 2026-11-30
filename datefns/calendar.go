// Package datefns provides a small set of date-fns-inspired helpers for
// manipulating Go time.Time values.
package datefns

import (
	"errors"
	"fmt"
	"time"
)

// ErrInvalidWeekStart indicates that a weekday outside Sunday through Saturday
// was supplied as the start of a week.
var ErrInvalidWeekStart = errors.New("datefns: invalid week start")

// StartOfDay returns the start of date's calendar day in date's location.
func StartOfDay(date time.Time) time.Time {
	year, month, day := date.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, date.Location())
}

// EndOfDay returns the final nanosecond of date's calendar day in its location.
func EndOfDay(date time.Time) time.Time {
	return StartOfDay(date).AddDate(0, 0, 1).Add(-time.Nanosecond)
}

// StartOfWeek returns the start of date's week in date's location.
// weekStartsOn must be a time.Weekday from Sunday through Saturday.
func StartOfWeek(date time.Time, weekStartsOn time.Weekday) (time.Time, error) {
	if weekStartsOn < time.Sunday || weekStartsOn > time.Saturday {
		return time.Time{}, fmt.Errorf("%w: %d", ErrInvalidWeekStart, weekStartsOn)
	}
	daysSinceStart := (int(date.Weekday()) - int(weekStartsOn) + 7) % 7
	return StartOfDay(date).AddDate(0, 0, -daysSinceStart), nil
}

// EndOfWeek returns the final nanosecond of date's week in date's location.
// weekStartsOn must be a time.Weekday from Sunday through Saturday.
func EndOfWeek(date time.Time, weekStartsOn time.Weekday) (time.Time, error) {
	start, err := StartOfWeek(date, weekStartsOn)
	if err != nil {
		return time.Time{}, err
	}
	return start.AddDate(0, 0, 7).Add(-time.Nanosecond), nil
}

// StartOfMonth returns the start of date's month in date's location.
func StartOfMonth(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
}

// EndOfMonth returns the final nanosecond of date's month in its location.
func EndOfMonth(date time.Time) time.Time {
	return StartOfMonth(date).AddDate(0, 1, 0).Add(-time.Nanosecond)
}

// AddDays adds calendar days to date, preserving its local clock time.
func AddDays(date time.Time, amount int) time.Time {
	return date.AddDate(0, 0, amount)
}

// AddMonths adds calendar months to date, clamping the day to the last day of
// the target month when necessary. The local clock time and location are kept.
func AddMonths(date time.Time, amount int) time.Time {
	monthIndex := int(date.Month()) - 1 + amount
	yearOffset, monthIndex := monthIndex/12, monthIndex%12
	if monthIndex < 0 {
		yearOffset--
		monthIndex += 12
	}
	year := date.Year() + yearOffset
	month := time.Month(monthIndex + 1)

	lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, date.Location()).Day()
	day := date.Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(
		year, month, day,
		date.Hour(), date.Minute(), date.Second(), date.Nanosecond(),
		date.Location(),
	)
}

// DifferenceInCalendarDays returns the difference in calendar dates,
// dateLeft minus dateRight. It does not divide elapsed time by 24 hours, so
// daylight-saving transitions do not change the result.
func DifferenceInCalendarDays(dateLeft, dateRight time.Time) int {
	return int(calendarDayNumber(dateLeft) - calendarDayNumber(dateRight))
}

// DifferenceInCalendarMonths returns the difference in calendar months,
// dateLeft minus dateRight, without considering the day or time of either date.
func DifferenceInCalendarMonths(dateLeft, dateRight time.Time) int {
	return (dateLeft.Year()-dateRight.Year())*12 +
		int(dateLeft.Month()-dateRight.Month())
}

// DifferenceInCalendarYears returns the difference in calendar years,
// dateLeft minus dateRight, without considering the month, day, or time.
func DifferenceInCalendarYears(dateLeft, dateRight time.Time) int {
	return dateLeft.Year() - dateRight.Year()
}

func calendarDayNumber(date time.Time) int64 {
	year, month, day := date.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / int64(24*time.Hour/time.Second)
}
