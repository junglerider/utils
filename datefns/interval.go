package datefns

import (
	"errors"
	"fmt"
	"iter"
	"time"
)

// ErrInvalidInterval indicates that an interval ends before it starts.
var ErrInvalidInterval = errors.New("datefns: interval start is after end")

// Interval is a closed interval of instants: both Start and End are included.
type Interval struct {
	Start time.Time
	End   time.Time
}

// NewInterval constructs an interval and rejects an end before its start.
func NewInterval(start, end time.Time) (Interval, error) {
	interval := Interval{Start: start, End: end}
	if err := interval.Validate(); err != nil {
		return Interval{}, err
	}
	return interval, nil
}

// Validate reports whether the interval has an end at or after its start.
func (interval Interval) Validate() error {
	if interval.Start.After(interval.End) {
		return fmt.Errorf("%w: %s is after %s", ErrInvalidInterval, interval.Start, interval.End)
	}
	return nil
}

// Contains reports whether date falls within the interval, including its
// endpoints.
func (interval Interval) Contains(date time.Time) (bool, error) {
	if err := interval.Validate(); err != nil {
		return false, err
	}
	return !date.Before(interval.Start) && !date.After(interval.End), nil
}

// Overlaps reports whether interval and other share at least one instant.
// Intervals that touch at one endpoint overlap.
func (interval Interval) Overlaps(other Interval) (bool, error) {
	if err := interval.Validate(); err != nil {
		return false, err
	}
	if err := other.Validate(); err != nil {
		return false, err
	}
	return !interval.Start.After(other.End) && !other.Start.After(interval.End), nil
}

// EachDay returns a lazy sequence of midnight values for every calendar day
// from Start through End, inclusive. Days are interpreted in Start's location.
func (interval Interval) EachDay() (iter.Seq[time.Time], error) {
	if err := interval.Validate(); err != nil {
		return nil, err
	}
	start := StartOfDay(interval.Start)
	end := StartOfDay(interval.End.In(interval.Start.Location()))
	if end.Before(start) {
		return nil, ErrInvalidInterval
	}
	return func(yield func(time.Time) bool) {
		for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
			if !yield(day) {
				return
			}
		}
	}, nil
}
