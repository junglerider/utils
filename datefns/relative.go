package datefns

import (
	"fmt"
	"time"
)

// RelativeTime returns an English relative-time phrase for date compared with
// base, such as "3 days ago" or "in 2 months". Month and year estimates use
// fixed 30-day and 365-day durations respectively.
func RelativeTime(date, base time.Time) string {
	difference := date.Sub(base)
	future := difference > 0
	magnitude := uint64(difference) //nolint:gosec // Positive durations are safely widened to uint64.
	if difference < 0 {
		magnitude = uint64(-(difference + 1)) + 1 //nolint:gosec // The negation is overflow-safe for every int64 value.
	}

	const (
		second = uint64(time.Second)
		minute = uint64(time.Minute)
		hour   = uint64(time.Hour)
		day    = uint64(24 * time.Hour)
		month  = 30 * day
		year   = 365 * day
	)

	var phrase string
	switch {
	case magnitude < 45*second:
		phrase = "less than a minute"
	case magnitude < 90*second:
		phrase = "1 minute"
	case magnitude < 45*minute:
		phrase = relativeCount(magnitude, minute, "minute")
	case magnitude < 90*minute:
		phrase = "about 1 hour"
	case magnitude < 22*hour:
		phrase = relativeCount(magnitude, hour, "hour")
	case magnitude < 36*hour:
		phrase = "1 day"
	case magnitude < 26*day:
		phrase = relativeCount(magnitude, day, "day")
	case magnitude < 45*day:
		phrase = "about 1 month"
	case magnitude < 320*day:
		phrase = relativeCount(magnitude, month, "month")
	case magnitude < 548*day:
		phrase = "about 1 year"
	default:
		phrase = relativeCount(magnitude, year, "year")
	}

	if future {
		return "in " + phrase
	}
	return phrase + " ago"
}

func relativeCount(duration, unit uint64, name string) string {
	count := (duration + unit/2) / unit
	if count == 1 {
		return fmt.Sprintf("%d %s", count, name)
	}
	return fmt.Sprintf("%d %ss", count, name)
}
