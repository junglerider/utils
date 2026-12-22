package datefns_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/junglerider/utils/datefns"
	_ "github.com/junglerider/utils/datefns/locales/de"
	_ "github.com/junglerider/utils/datefns/locales/es"
	_ "github.com/junglerider/utils/datefns/locales/fr"
	_ "github.com/junglerider/utils/datefns/locales/it"
	_ "github.com/junglerider/utils/datefns/locales/ja"
	_ "github.com/junglerider/utils/datefns/locales/ptbr"
	_ "github.com/junglerider/utils/datefns/locales/ptpt"
	_ "github.com/junglerider/utils/datefns/locales/ru"
	_ "github.com/junglerider/utils/datefns/locales/zhhanscn"
	_ "github.com/junglerider/utils/datefns/locales/zhhanttw"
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

func TestLocalizedParseAndFormat(t *testing.T) {
	date := time.Date(2024, time.March, 6, 15, 4, 5, 0, time.UTC)
	reference := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	if got, err := datefns.Format(date, "P", ""); err != nil || got != "03/06/2024" {
		t.Errorf("Format with empty locale = %q, %v; want built-in English", got, err)
	}
	tests := []struct {
		language string
		short    string
		full     string
	}{
		{"en-US", "03/06/2024", "Wednesday, March 6, 2024"},
		{"de-DE", "06.03.2024", "Mittwoch, 6. März 2024"},
		{"es-ES", "06/03/2024", "miércoles, 6 de marzo de 2024"},
		{"fr-FR", "06/03/2024", "mercredi 6 mars 2024"},
		{"it-IT", "06/03/2024", "mercoledì 6 marzo 2024"},
		{"ja-JP", "2024/03/06", "2024年3月6日水曜日"},
		{"pt-BR", "06/03/2024", "quarta-feira, 6 de março de 2024"},
		{"pt-PT", "06/03/2024", "quarta-feira, 6 de março de 2024"},
		{"ru-RU", "06.03.2024", "среда, 6 марта 2024 г."},
		{"zh-Hans-CN", "2024/3/6", "2024年3月6日星期三"},
		{"zh-Hant-TW", "2024/3/6", "2024年3月6日星期三"},
	}
	for _, test := range tests {
		t.Run(test.language, func(t *testing.T) {
			got, err := datefns.Format(date, "P", test.language)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.short {
				t.Errorf("Format(P) = %q; want %q", got, test.short)
			}

			full, err := datefns.Format(date, "PPPP", test.language)
			if err != nil {
				t.Fatal(err)
			}
			if full != test.full {
				t.Errorf("Format(PPPP) = %q; want %q", full, test.full)
			}
			parsed, err := datefns.Parse(full, "PPPP", test.language, reference)
			if err != nil {
				t.Fatal(err)
			}
			if !parsed.Equal(time.Date(2024, time.March, 6, 0, 0, 0, 0, time.UTC)) {
				t.Errorf("Parse(PPPP) = %v; want localized date at midnight", parsed)
			}
		})
	}
}

func TestLocalizedTimeAndQuotedPattern(t *testing.T) {
	date := time.Date(2024, time.March, 6, 15, 4, 5, 0, time.UTC)
	for _, test := range []struct {
		language string
		want     string
	}{
		{"en", "3:04:05 PM"},
		{"de", "15:04:05"},
		{"ja", "15:04:05"},
		{"zh-Hans-CN", "下午 3:04:05"},
	} {
		got, err := datefns.Format(date, "pp", test.language)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("Format(pp, %q) = %q; want %q", test.language, got, test.want)
		}
	}
	combined, err := datefns.Format(date, "PPpp", "pt-BR")
	if err != nil {
		t.Fatal(err)
	}
	if want := "6 de mar. de 2024 às 15:04:05"; combined != want {
		t.Errorf("Format(PPpp) = %q; want %q", combined, want)
	}
	combinedDate, err := datefns.Parse(combined, "PPpp", "pt-BR", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if !combinedDate.Equal(date) {
		t.Errorf("Parse(PPpp) = %v; want %v", combinedDate, date)
	}

	pattern := "EEEE, d 'de' MMMM 'de' yyyy 'às' HH:mm:ss"
	formatted, err := datefns.Format(date, pattern, "pt-BR")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := datefns.Parse(formatted, pattern, "pt-BR", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Equal(date) {
		t.Errorf("Parse quoted pattern = %v; want %v", parsed, date)
	}
}

func TestLocalizedParseErrors(t *testing.T) {
	reference := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	if _, err := datefns.Format(reference, "YYYY-MM-dd", "en"); !errors.Is(err, datefns.ErrInvalidPattern) {
		t.Errorf("unsupported token error = %v; want ErrInvalidPattern", err)
	}
	if _, err := datefns.Parse("31/02/2024", "dd/MM/yyyy", "fr", reference); !errors.Is(err, datefns.ErrParse) {
		t.Errorf("invalid date error = %v; want ErrParse", err)
	}
	if _, err := datefns.Parse("6 février 2024", "d MMMM yyyy", "xx", reference); !errors.Is(err, datefns.ErrUnsupportedLocale) {
		t.Errorf("unknown locale error = %v; want ErrUnsupportedLocale", err)
	}
	if _, err := datefns.Parse("99 PM", "h a", "en", reference); !errors.Is(err, datefns.ErrParse) {
		t.Errorf("invalid 12-hour clock error = %v; want ErrParse", err)
	}
	if parsed, err := datefns.Parse("01/02/75", "MM/dd/yy", "en", reference); err != nil || parsed.Year() != 1975 {
		t.Errorf("two-digit year parse = %v, %v; want year 1975", parsed, err)
	}
}

func TestParsePreservesReferenceDefaults(t *testing.T) {
	location := time.FixedZone("reference", 2*60*60)
	reference := time.Date(2020, time.January, 1, 8, 9, 10, 123, location)
	parsed, err := datefns.Parse("MARCH 6, 2024", "MMMM d, yyyy", "en", reference)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2024, time.March, 6, 8, 9, 10, 123, location)
	if !parsed.Equal(want) || parsed.Location() != location {
		t.Errorf("Parse with reference defaults = %v (%v); want %v (%v)", parsed, parsed.Location(), want, location)
	}
}
