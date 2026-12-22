# datefns

A Go adaptation of the [date-fns](https://github.com/date-fns/date-fns) NPM. It provides a small, standard-library-only set of date-fns-inspired helpers for `time.Time`. It is not a complete port of date-fns. Localized parsing and formatting support the focused token subset documented below.

| Function or type | Description |
| --- | --- |
| `StartOfDay`, `EndOfDay` | Return the first or final nanosecond of a calendar day. |
| `StartOfWeek`, `EndOfWeek` | Return week boundaries for a selected weekday start. |
| `StartOfMonth`, `EndOfMonth` | Return month boundaries. |
| `AddDays`, `AddMonths` | Add calendar days or months; month addition clamps to the target month's last day. |
| `DifferenceInCalendarDays`, `DifferenceInCalendarMonths`, `DifferenceInCalendarYears` | Compare calendar dates without requiring elapsed full units. |
| `Interval` | Represent an inclusive interval with validation, containment, overlap, and lazy day iteration. |
| `BusinessCalendar` | Calculate weekdays while excluding configured holidays. |
| `RelativeTime` | Produce an English relative-time phrase with a past/future suffix. |
| `Format`, `Parse` | Format and parse dates using supported date-fns-style tokens and opt-in locales. |

## Calendar operations

Functions preserve the input location. `AddDays` preserves local clock time across daylight-saving transitions. `AddMonths` also preserves local clock time, and clamps dates such as January 31 to the final day of the target month. Calendar differences compare year/month/day fields; in particular, `DifferenceInCalendarDays` is not elapsed hours divided by 24.

`StartOfWeek` and `EndOfWeek` require a `time.Weekday` from Sunday through Saturday. Invalid values return `ErrInvalidWeekStart`.

```go
import (
    "log"

    "github.com/github.com/junglerider/utils/geolib"
)

march := time.Date(2024, time.March, 31, 9, 0, 0, 0, time.UTC)
february := datefns.AddMonths(march, -1) // February 29, 09:00 UTC
weekStart, err := datefns.StartOfWeek(march, time.Monday)
if err != nil {
	log.Fatal(err)
}
_, _ = february, weekStart
```

## Intervals

Intervals include both endpoints. Construct one with `NewInterval`; a reversed interval returns `ErrInvalidInterval`. The exported fields can also be used to build a value directly, and operations validate it.

`EachDay` returns a lazy `iter.Seq[time.Time]` of local midnights from the calendar date containing `Start` through the calendar date containing `End`, inclusive. It uses `Start`'s location and stops immediately if the consumer stops iteration.

```go
interval, err := datefns.NewInterval(
	time.Date(2024, time.March, 1, 9, 0, 0, 0, time.UTC),
	time.Date(2024, time.March, 3, 17, 0, 0, 0, time.UTC),
)
if err != nil {
	log.Fatal(err)
}
days, err := interval.EachDay()
if err != nil {
	log.Fatal(err)
}
for day := range days {
	fmt.Println(day.Format(time.DateOnly))
}
```

## Business days

The zero value of `BusinessCalendar` uses Monday through Friday as business days and has no holidays. `NewBusinessCalendar` copies the supplied holiday dates; holiday matching uses year, month, and day, ignoring time and location. `AddBusinessDays` preserves the input's local clock time. The difference operation counts the left date and excludes the right date, so the result is signed.

```go
holiday := time.Date(2024, time.December, 25, 0, 0, 0, 0, time.UTC)
calendar := datefns.NewBusinessCalendar(holiday)
next := calendar.AddBusinessDays(time.Date(2024, time.December, 24, 9, 0, 0, 0, time.UTC), 1)
_ = next // 2024-12-26 09:00 UTC
```

## Relative time

`RelativeTime(date, base)` returns English strings such as `"3 days ago"` or `"in 2 months"`. It uses fixed durations to estimate months (30 days) and years (365 days), so it is a compact humanizer rather than a locale-aware calendar distance formatter.

```go
base := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
datefns.RelativeTime(base.Add(-3*24*time.Hour), base) // "3 days ago"
```

## Localized parsing and formatting

English (`en` or `en-US`) is built in and is selected by an empty language string. Other locales are opt-in: blank-import the desired locale package; there is no all-locales package.

| Language tag | Import path |
| --- | --- |
| `de` or `de-DE` | `github.com/junglerider/utils/datefns/locales/de` |
| `en` or `en-US` | Built in; no import needed |
| `es` or `es-ES` | `github.com/junglerider/utils/datefns/locales/es` |
| `fr` or `fr-FR` | `github.com/junglerider/utils/datefns/locales/fr` |
| `it` or `it-IT` | `github.com/junglerider/utils/datefns/locales/it` |
| `ja` or `ja-JP` | `github.com/junglerider/utils/datefns/locales/ja` |
| `pt-BR` | `github.com/junglerider/utils/datefns/locales/ptbr` |
| `pt-PT` | `github.com/junglerider/utils/datefns/locales/ptpt` |
| `ru` or `ru-RU` | `github.com/junglerider/utils/datefns/locales/ru` |
| `zh-Hans-CN` | `github.com/junglerider/utils/datefns/locales/zhhanscn` |
| `zh-Hant-TW` | `github.com/junglerider/utils/datefns/locales/zhhanttw` |

Language tags are case-insensitive and accept `_` in place of `-`. Bare `pt` and `zh` are not aliases because they do not identify a unique variant.

```go
import (
	"time"

	"github.com/junglerider/utils/datefns"
	_ "github.com/junglerider/utils/datefns/locales/fr"
)

date := time.Date(2024, time.March, 6, 15, 4, 5, 0, time.UTC)
text, err := datefns.Format(date, "PPPP", "fr-FR")
if err != nil {
	log.Fatal(err)
}
_ = text // "mercredi 6 mars 2024"

reference := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
parsed, err := datefns.Parse(text, "PPPP", "fr-FR", reference)
if err != nil {
	log.Fatal(err)
}
_ = parsed // 2024-03-06 00:00:00 UTC
```

Supported tokens:

| Token | Meaning |
| --- | --- |
| `y`, `yy`, `yyyy` | Year; `yy` uses the reference year's 100-year window. |
| `M`, `MM`, `MMM`, `MMMM` | Numeric, abbreviated, or full month. |
| `d`, `dd` | Day of month. |
| `E`, `EEE`, `EEEE` | Abbreviated or full weekday; parsing validates it against the date. |
| `H`, `HH`, `h`, `hh` | 24-hour or 12-hour clock hour. |
| `m`, `mm`, `s`, `ss` | Minute and second. |
| `a` | Localized AM/PM marker. |
| `P` through `PPPP` | Locale-specific date styles, from short to full. |
| `p` through `pppp` | Locale-specific time styles. |
| `PPpp` | Locale-specific date and time with a localized connector. |
| `'text'` | A quoted literal; `''` emits one apostrophe. |

`Parse` uses `reference` for fields not present in the pattern, including the location. It rejects invalid calendar dates, mismatched weekdays, unsupported tokens, and unknown or unimported locales. This is intentionally a limited date-fns-style token set: ordinal-day tokens, time-zone tokens, and fractional seconds are not implemented.

Examples are independent snippets inside a function and assume imports of `fmt`, `log`, `time`, and `github.com/junglerider/utils/datefns`.
