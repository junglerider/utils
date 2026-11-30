package datefns

import "time"

type calendarDate struct {
	year  int
	month time.Month
	day   int
}

// BusinessCalendar treats Monday through Friday as business days and excludes
// the supplied holidays. The zero value has no holidays.
type BusinessCalendar struct {
	holidays map[calendarDate]struct{}
}

// NewBusinessCalendar creates a calendar with the given holiday dates.
// Holiday comparisons use year, month, and day, ignoring time and location.
func NewBusinessCalendar(holidays ...time.Time) BusinessCalendar {
	if len(holidays) == 0 {
		return BusinessCalendar{}
	}
	calendar := BusinessCalendar{holidays: make(map[calendarDate]struct{}, len(holidays))}
	for _, holiday := range holidays {
		calendar.holidays[dateKey(holiday)] = struct{}{}
	}
	return calendar
}

// IsBusinessDay reports whether date is a weekday and is not a configured
// holiday.
func (calendar BusinessCalendar) IsBusinessDay(date time.Time) bool {
	if date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
		return false
	}
	_, holiday := calendar.holidays[dateKey(date)]
	return !holiday
}

// AddBusinessDays adds amount business days, skipping weekends and configured
// holidays. A zero amount returns date unchanged.
func (calendar BusinessCalendar) AddBusinessDays(date time.Time, amount int) time.Time {
	step := 1
	if amount < 0 {
		step = -1
	}
	for amount != 0 {
		date = date.AddDate(0, 0, step)
		if calendar.IsBusinessDay(date) {
			amount -= step
		}
	}
	return date
}

// DifferenceInBusinessDays returns the number of business calendar dates
// between dateRight and dateLeft. It counts dateLeft and excludes dateRight;
// the result is negative when dateLeft precedes dateRight.
func (calendar BusinessCalendar) DifferenceInBusinessDays(dateLeft, dateRight time.Time) int {
	remaining := DifferenceInCalendarDays(dateLeft, dateRight)
	if remaining == 0 {
		return 0
	}
	step := 1
	if remaining < 0 {
		step = -1
	}
	count := 0
	for remaining != 0 {
		dateRight = dateRight.AddDate(0, 0, step)
		if calendar.IsBusinessDay(dateRight) {
			count += step
		}
		remaining -= step
	}
	return count
}

func dateKey(date time.Time) calendarDate {
	year, month, day := date.Date()
	return calendarDate{year: year, month: month, day: day}
}
