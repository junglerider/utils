package datefns_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"junglerider/utils/datefns"
)

func TestCalendarBoundaries(t *testing.T) {
	date := time.Date(2024, time.March, 6, 14, 25, 30, 123, time.UTC)

	if got, want := datefns.StartOfDay(date), time.Date(2024, time.March, 6, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("StartOfDay = %v; want %v", got, want)
	}
	if got, want := datefns.EndOfDay(date), time.Date(2024, time.March, 6, 23, 59, 59, 999999999, time.UTC); !got.Equal(want) {
		t.Errorf("EndOfDay = %v; want %v", got, want)
	}
	if got, want := datefns.StartOfMonth(date), time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("StartOfMonth = %v; want %v", got, want)
	}
	if got, want := datefns.EndOfMonth(date), time.Date(2024, time.March, 31, 23, 59, 59, 999999999, time.UTC); !got.Equal(want) {
		t.Errorf("EndOfMonth = %v; want %v", got, want)
	}
}

func TestWeekBoundaries(t *testing.T) {
	date := time.Date(2024, time.March, 6, 14, 0, 0, 0, time.UTC)

	start, err := datefns.StartOfWeek(date, time.Monday)
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2024, time.March, 4, 0, 0, 0, 0, time.UTC); !start.Equal(want) {
		t.Errorf("StartOfWeek Monday = %v; want %v", start, want)
	}
	end, err := datefns.EndOfWeek(date, time.Monday)
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2024, time.March, 10, 23, 59, 59, 999999999, time.UTC); !end.Equal(want) {
		t.Errorf("EndOfWeek Monday = %v; want %v", end, want)
	}
	if _, err := datefns.StartOfWeek(date, time.Weekday(7)); !errors.Is(err, datefns.ErrInvalidWeekStart) {
		t.Errorf("invalid week start error = %v; want ErrInvalidWeekStart", err)
	}
}

func TestCalendarArithmeticAndDifferences(t *testing.T) {
	date := time.Date(2024, time.January, 31, 9, 15, 0, 0, time.UTC)
	if got, want := datefns.AddMonths(date, 1), time.Date(2024, time.February, 29, 9, 15, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("AddMonths = %v; want %v", got, want)
	}
	if got, want := datefns.AddDays(date, 1), time.Date(2024, time.February, 1, 9, 15, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("AddDays = %v; want %v", got, want)
	}

	left := time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC)
	right := time.Date(2024, time.January, 31, 23, 59, 0, 0, time.UTC)
	if got := datefns.DifferenceInCalendarDays(left, right); got != 30 {
		t.Errorf("DifferenceInCalendarDays = %d; want 30", got)
	}
	if got := datefns.DifferenceInCalendarMonths(left, right); got != 2 {
		t.Errorf("DifferenceInCalendarMonths = %d; want 2", got)
	}
	if got := datefns.DifferenceInCalendarYears(left, right); got != 0 {
		t.Errorf("DifferenceInCalendarYears = %d; want 0", got)
	}
}

func TestDifferenceInCalendarDaysAcrossDST(t *testing.T) {
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("time zone data unavailable: %v", err)
	}
	dayBefore := time.Date(2024, time.March, 9, 12, 0, 0, 0, location)
	dayAfter := datefns.AddDays(dayBefore, 1)
	if want := time.Date(2024, time.March, 10, 12, 0, 0, 0, location); !dayAfter.Equal(want) {
		t.Errorf("AddDays across DST = %v; want %v", dayAfter, want)
	}
	if elapsed := dayAfter.Sub(dayBefore); elapsed != 23*time.Hour {
		t.Errorf("AddDays elapsed = %v; want 23h", elapsed)
	}

	before := time.Date(2024, time.March, 10, 0, 0, 0, 0, location)
	after := time.Date(2024, time.March, 11, 0, 0, 0, 0, location)
	if elapsed := after.Sub(before); elapsed != 23*time.Hour {
		t.Fatalf("elapsed = %v; want 23h", elapsed)
	}
	if got := datefns.DifferenceInCalendarDays(after, before); got != 1 {
		t.Errorf("DifferenceInCalendarDays = %d; want 1", got)
	}
}

func TestIntervalOperations(t *testing.T) {
	start := time.Date(2024, time.March, 1, 9, 0, 0, 0, time.UTC)
	end := time.Date(2024, time.March, 3, 17, 0, 0, 0, time.UTC)
	interval, err := datefns.NewInterval(start, end)
	if err != nil {
		t.Fatal(err)
	}
	for _, date := range []time.Time{start, end} {
		contains, err := interval.Contains(date)
		if err != nil || !contains {
			t.Errorf("Contains(%v) = %v, %v; want true, nil", date, contains, err)
		}
	}
	overlaps, err := interval.Overlaps(datefns.Interval{Start: end, End: end.Add(time.Hour)})
	if err != nil || !overlaps {
		t.Errorf("touching intervals overlap = %v, %v; want true, nil", overlaps, err)
	}

	days, err := interval.EachDay()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := slices.Collect(days), []time.Time{
		time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, time.March, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2024, time.March, 3, 0, 0, 0, 0, time.UTC),
	}; !slices.Equal(got, want) {
		t.Errorf("EachDay = %v; want %v", got, want)
	}

	if _, err := datefns.NewInterval(end, start); !errors.Is(err, datefns.ErrInvalidInterval) {
		t.Errorf("reversed interval error = %v; want ErrInvalidInterval", err)
	}
}

func TestIntervalSequenceStopsEarly(t *testing.T) {
	interval, err := datefns.NewInterval(
		time.Date(2024, time.January, 1, 12, 0, 0, 0, time.UTC),
		time.Date(2024, time.January, 10, 12, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	days, err := interval.EachDay()
	if err != nil {
		t.Fatal(err)
	}
	visited := 0
	var first time.Time
	days(func(day time.Time) bool {
		visited++
		first = day
		return false
	})
	if visited != 1 || first.Hour() != 0 {
		t.Errorf("early iteration visited %d days, first = %v; want one midnight", visited, first)
	}
}

func TestBusinessCalendar(t *testing.T) {
	holiday := time.Date(2024, time.March, 8, 0, 0, 0, 0, time.UTC)
	calendar := datefns.NewBusinessCalendar(holiday)
	friday := time.Date(2024, time.March, 8, 10, 0, 0, 0, time.UTC)
	if calendar.IsBusinessDay(friday) {
		t.Error("configured holiday treated as business day")
	}
	if calendar.IsBusinessDay(time.Date(2024, time.March, 9, 10, 0, 0, 0, time.UTC)) {
		t.Error("Saturday treated as business day")
	}
	if !calendar.IsBusinessDay(time.Date(2024, time.March, 11, 10, 0, 0, 0, time.UTC)) {
		t.Error("Monday treated as non-business day")
	}

	thursday := time.Date(2024, time.March, 7, 10, 0, 0, 0, time.UTC)
	if got, want := calendar.AddBusinessDays(thursday, 1), time.Date(2024, time.March, 11, 10, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("AddBusinessDays forward = %v; want %v", got, want)
	}
	if got, want := calendar.AddBusinessDays(time.Date(2024, time.March, 11, 10, 0, 0, 0, time.UTC), -1), thursday; !got.Equal(want) {
		t.Errorf("AddBusinessDays backward = %v; want %v", got, want)
	}

	monday := time.Date(2024, time.March, 11, 0, 0, 0, 0, time.UTC)
	if got := calendar.DifferenceInBusinessDays(monday, thursday); got != 1 {
		t.Errorf("DifferenceInBusinessDays forward = %d; want 1", got)
	}
	if got := calendar.DifferenceInBusinessDays(thursday, monday); got != -1 {
		t.Errorf("DifferenceInBusinessDays backward = %d; want -1", got)
	}
	if got := (datefns.BusinessCalendar{}).AddBusinessDays(thursday, 0); !got.Equal(thursday) {
		t.Errorf("zero AddBusinessDays = %v; want original %v", got, thursday)
	}
}

func TestRelativeTime(t *testing.T) {
	base := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		date time.Time
		want string
	}{
		{"past", base.Add(-3 * 24 * time.Hour), "3 days ago"},
		{"future", base.Add(80 * time.Minute), "in about 1 hour"},
		{"under a minute", base.Add(-20 * time.Second), "less than a minute ago"},
		{"singular", base.Add(-time.Minute), "1 minute ago"},
		{"about a month", base.Add(40 * 24 * time.Hour), "in about 1 month"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := datefns.RelativeTime(test.date, base); got != test.want {
				t.Errorf("RelativeTime = %q; want %q", got, test.want)
			}
		})
	}
}
