# duration

A Go adaptation of [parse-duration](https://github.com/jkroso/parse-duration) NPM. It parses human-readable durations such as "2h 30m 5s". The package also provides formatting functions for Go durations and millisecond values, with rounded or multi-unit output inspired by the [ms](https://github.com/vercel/ms) NPM package.

| Function or method | Description |
| --- | --- |
| `Parse(s string) (Value, error)` | Parse with English units; an initial bare number is in milliseconds. |
| `LocaleFor(code string) (Locale, error)` | Get a fresh built-in locale configuration. |
| `NewParser(locale Locale) (*Parser, error)` | Create a parser with a copied locale and unit configuration. |
| `(*Parser).Parse(s string) (Value, error)` | Parse with the parser's locale and milliseconds as the default unit. |
| `(*Parser).ParseWithUnit(s, unit string) (Value, error)` | Parse with `unit` as the default for an initial bare number. |
| `(Value).Milliseconds() float64` | Return the value in milliseconds. |
| `(Value).In(unit string) (float64, error)` | Return the value in a named locale unit. |
| `(Value).AsDuration() (time.Duration, error)` | Convert to Go nanoseconds with checked rounding. |
| `Format(value time.Duration, options FormatOptions) (string, error)` | Format a Go duration without losing nanosecond precision. |
| `FormatMs(milliseconds float64, options FormatOptions) (string, error)` | Format milliseconds as one rounded unit or a breakdown. |
| `(Value).Format(options FormatOptions) (string, error)` | Format a parsed value as one rounded unit or a breakdown. |

The parser accepts compound expressions, clock forms such as `1:30`, scientific notation, and unit aliases. It skips unrecognized text; a leading minus applies to the whole result, while an internal minus is ignored. Months and years are fixed averages: one year is 365.25 days and one month is one twelfth of a year.

Values retain floating-point milliseconds, including fractional milliseconds. `ErrInvalid` means no duration component was recognized; `ErrUnit` means an output or default unit is unknown. Unlike npm's output-format fallback, an unknown unit is an error. `ErrOverflow` reports a value that cannot be represented as `time.Duration`; `ErrFormat` is returned when `FormatMs` receives a non-finite value, and `ErrFormatOptions` when `DecPlaces` is negative.

Formatting uses a single rounded unit by default, with short suffixes. Set `Long` for full unit names. Set `DecPlaces` to round the displayed unit to a specified number of decimal places; trailing zeroes are trimmed, and zero preserves the default rounding behavior. Decimal halfway values round toward positive infinity, matching the default ms-style rounding. `Breakdown` emits each nonzero unit without rounding the total, so it remains exact when `DecPlaces` is also set.

The examples are independent snippets inside a function and assume imports of `log`, `time`, and `github.com/junglerider/utils/duration`.

## Parse

Parses using English units. An initial bare number is interpreted as milliseconds.

```go
import "github.com/github.com/junglerider/utils/duration"

value, err := duration.Parse("1h30")
if err != nil { log.Fatal(err) }
value.Milliseconds() // 5400000
```

## LocaleFor

Returns a fresh configuration for a built-in locale. Codes are case-insensitive; supported codes are `de`, `en`, `es`, `fr`, `it`, `ja`, `pt`, `ru`, and `zh`.

```go
locale, err := duration.LocaleFor("de")
if err != nil { log.Fatal(err) }
_ = locale.Decimal // ','
parser, err := duration.NewParser(locale)
if err != nil { log.Fatal(err) }
value, err := parser.Parse("1,5 Stunden")
if err != nil { log.Fatal(err) }
value.Milliseconds() // 1500
```

## NewParser

Creates a parser from a copied `Locale`, which specifies ordered units and numeric separators. Names must be distinct, unit values finite and positive, and `Decimal` nonzero. Unit order controls the inference of omitted units. The resulting parser is safe for concurrent use.

```go
locale := duration.Locale{
	Decimal: '.',
	Units: []duration.Unit{
		{Names: []string{"s"}, Milliseconds: 1000},
		{Names: []string{"tick"}, Milliseconds: 500},
		{Names: []string{"ms"}, Milliseconds: 1},
	},
}
parser, err := duration.NewParser(locale)
if err != nil { log.Fatal(err) }
value, err := parser.Parse("1s2")
if err != nil { log.Fatal(err) }
value.Milliseconds() // 2000
```

## Parser.Parse

Parses with the parser's locale and milliseconds as the default for an initial bare number. If a custom locale does not define `ms`, an initial bare number is not recognized.

```go
locale, err := duration.LocaleFor("de")
if err != nil { log.Fatal(err) }
parser, err := duration.NewParser(locale)
if err != nil { log.Fatal(err) }
value, err := parser.Parse("1,5 Sekunden")
if err != nil { log.Fatal(err) }
value.Milliseconds() // 1500
```

## Parser.ParseWithUnit

Parses using the named unit as the default for an initial bare number. An unknown unit returns `ErrUnit`.

```go
locale, err := duration.LocaleFor("en")
if err != nil { log.Fatal(err) }
parser, err := duration.NewParser(locale)
if err != nil { log.Fatal(err) }
value, err := parser.ParseWithUnit("2", "s")
if err != nil { log.Fatal(err) }
value.Milliseconds() // 2000
```

## Value.Milliseconds

Returns the parsed duration as floating-point milliseconds.

```go
value, err := duration.Parse("0.5ms")
if err != nil { log.Fatal(err) }
value.Milliseconds() // 0.5
```

## Value.In

Converts to a named unit of the locale used to parse the value. Unknown units return `ErrUnit`.

```go
value, err := duration.Parse("90s")
if err != nil { log.Fatal(err) }
minutes, err := value.In("m")
if err != nil { log.Fatal(err) }
_ = minutes // 1.5
```

## Value.AsDuration

Converts to `time.Duration`, rounding to the nearest nanosecond with halfway values away from zero. Non-finite or out-of-range values return `ErrOverflow`.

```go
value, err := duration.Parse("1h30")
if err != nil { log.Fatal(err) }
elapsed, err := value.AsDuration()
if err != nil { log.Fatal(err) }
_ = elapsed // 1h30m0s
```

## Format

Formats a Go `time.Duration` using the largest applicable unit by default. `Long` uses full names, and `Breakdown` emits all nonzero components. This formats the integer nanoseconds directly. Negative `DecPlaces` returns `ErrFormatOptions`.

```go
formatted, err := duration.Format(90*time.Minute, duration.FormatOptions{Breakdown: true})
if err != nil { log.Fatal(err) }
_ = formatted // "1h 30m"
```

## FormatMs

Formats a millisecond value using the largest applicable unit by default. `Long` uses full names, and `Breakdown` emits all nonzero components. `DecPlaces` rounds the displayed unit and trims trailing zeroes; breakdown output remains exact. Non-finite values return `ErrFormat`, and negative `DecPlaces` returns `ErrFormatOptions`.

```go
formatted, err := duration.FormatMs(2*60*60*1000+30*60*1000+5*1000, duration.FormatOptions{
	Breakdown: true,
})
if err != nil { log.Fatal(err) }
_ = formatted // "2h 30m 5s"
```

Parsed values can also be formatted directly:

```go
value, err := duration.Parse("2h30m5s")
if err != nil { log.Fatal(err) }
formatted, err := value.Format(duration.FormatOptions{Long: true, Breakdown: true})
if err != nil { log.Fatal(err) }
_ = formatted // "2 hours 30 minutes 5 seconds"
```
