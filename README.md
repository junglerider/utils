# Go utilities

Utilities for Go applications, implemented with zero external dependencies, just the Go standard library. Most of these functions have been adapted from popular Node NPM packages, such as `lodash` and `parse-duration`.

 `github.com/junglerider/utils` requires Go 1.27 or later.

## [duration](duration/README.md) - parse duration string

| Function or method | Description |
| --- | --- |
| `Parse(s string) (Value, error)` | Parse duration string with English units; an initial bare number is in milliseconds. |
| `LocaleFor(code string) (Locale, error)` | Get a fresh built-in locale configuration. |
| `NewParser(locale Locale) (*Parser, error)` | Create a parser with a copied locale and unit configuration. |
| `(*Parser).Parse(s string) (Value, error)` | Parse with the parser's locale and milliseconds as the default unit. |
| `(*Parser).ParseWithUnit(s, unit string) (Value, error)` | Parse with `unit` as the default for an initial bare number. |
| `(Value).Milliseconds() float64` | Return the value in milliseconds. |
| `(Value).In(unit string) (float64, error)` | Return the value in a named locale unit. |
| `(Value).AsDuration() (time.Duration, error)` | Convert to Go nanoseconds with checked rounding. |
| `Format(value time.Duration, options FormatOptions) (string, error)` | Format a Go duration without losing nanosecond precision. |
| `FormatMs(milliseconds float64, options FormatOptions) (string, error)` | Format as one rounded unit or a multi-unit breakdown. |
| `(Value).Format(options FormatOptions) (string, error)` | Format a parsed value as one rounded unit or a breakdown. |

## [datefns](datefns/README.md) - date-fns-inspired date helpers

| Function or type | Description |
| --- | --- |
| `StartOfDay`, `EndOfDay`, `StartOfWeek`, `EndOfWeek` | Get calendar-day or calendar-week boundaries. |
| `StartOfMonth`, `EndOfMonth` | Get calendar-month boundaries. |
| `AddDays`, `AddMonths` | Add calendar days or clamped calendar months. |
| `DifferenceInCalendarDays`, `DifferenceInCalendarMonths`, `DifferenceInCalendarYears` | Calculate calendar-unit differences. |
| `Interval` | Validate inclusive intervals, test containment/overlap, and lazily iterate calendar days. |
| `BusinessCalendar` | Add or count business days while skipping weekends and configured holidays. |
| `RelativeTime` | Format an English relative-time phrase. |
| `Format`, `Parse` | Localized date-fns-style formatting and parsing with explicit locale imports. |

## [geolib](geolib/README.md) - distance calculation and geo utilities

Examples:

| Function | Description |
| --- | --- |
| `GetDistance(from, to Point) float64` | Calculate spherical distance in meters, rounded to the nearest meter. |
| `GetPreciseDistance(from, to Point) (float64, error)` | Calculate WGS-84 Vincenty distance in meters. |
| `GetBounds(points []Point) (Bounds, error)` | Calculate minimum and maximum latitudes and longitudes. |
| `FindNearest(origin Point, points []Point) (Point, bool)` | Find the nearest point, or return false for an empty slice. |
| `GetPathLength(points []Point) float64` | Calculate the length of a path in meters. |
| `ConvertDistance(meters float64, unit string) (float64, error)` | Convert meters to a specified distance unit. |
| `ConvertArea(squareMeters float64, unit string) (float64, error)` | Convert square meters to a specified area unit. |
| ... | ... |

## [nanoid](nanoid/README.md) - compact random IDs

| Function | Description |
| --- | --- |
| `New() (string, error)` | Generate a 21-character URL-safe ID. |
| `Generate(alphabet string, size int) (string, error)` | Generate an ID with a custom ASCII alphabet and size. |

## [n2words](n2words/README.md) - numbers to words

| Function or type | Description |
| --- | --- |
| `Cardinal(value, language string, options ...CardinalOptions)` | Spell an exact decimal string as a cardinal number. |
| `Ordinal(value, language string)` | Spell a positive integer as an ordinal. |
| `Currency(value, language string, options ...CurrencyOptions)` | Spell an exact decimal string as a currency amount. |
| `Convert(value, language string, form Form, options Options)` | Select the form and language-specific options dynamically. |

English is built in. Other locales are opt-in through explicit blank imports from `github.com/junglerider/utils/n2words/locales/<locale>`.

## [slugify](slugify/README.md) - transliterate text into slugs

| Function or type | Description |
| --- | --- |
| `Slugify`, `WithReplacement`, `WithOptions` | Convert text using default or custom options. |
| `DefaultOptions`, `Options` | Configure separators, removal, casing, strictness, locale, and trimming. |
| `Extend` | Add or override process-wide character mappings. |

## [strcase](strcase/README.md) - lodash style word joining

| Function | Description |
| --- | --- |
| `CamelCase(s string) string` | Convert words to camel case. |
| `SnakeCase(s string) string` | Convert words to snake case (underscores). |
| `KebabCase(s string) string` | Convert words to kebab case (hyphens). |
| `LowerCase(s string) string` | Convert words to lowercase with spaces. |
| `StartCase(s string) string` | Convert to words with spaces, uppercasing each first symbol and preserving the remaining case. |
| `UpperCase(s string) string` | Convert to uppercase words with spaces. |
| `Words(s string) []string` | Extract words without changing their case, accents, or contractions. |

## [strpad](strpad/README.md) - lodash style string padding

| Function | Description |
| --- | --- |
| `Pad(s string, length int, chars string) string` | Pad both sides of a string; an odd extra symbol goes on the right. |
| `PadStart(s string, length int, chars string) string` | Pad the left side of a string. |
| `PadEnd(s string, length int, chars string) string` | Pad the right side of a string. |
| `DefaultTruncateOptions() TruncateOptions` | Returns a length of 30, omission `"..."`, and no separator. |
| `Truncate(s string, options TruncateOptions) string` | Shorten text and append the configured omission. |

## [sliceutil](sliceutil/README.md) - lodash style generic slice utilities

| Function or type | Description |
| --- | --- |
| `Map`, `Filter`, `FlatMap` | Transform, select, or transform and concatenate slice values. |
| `Reduce`, `ReduceRight` | Accumulate values from the left or right with an initial value. |
| `CountBy`, `GroupBy`, `KeyBy` | Count, group, or index values by a derived key. |
| `Partition` | Split values into matching and nonmatching slices. |
| `Uniq`, `UniqBy`, `UniqWith` | Return the first value for each distinct value or key. |
| `Union`, `UnionBy`, `UnionWith` | Return distinct values across inputs. |
| `Difference`, `DifferenceBy`, `DifferenceWith` | Return first-input values absent from the other inputs, retaining duplicates. |
| `Intersection`, `IntersectionBy`, `IntersectionWith` | Return distinct first-input values present in all inputs. |
| `Xor`, `XorBy`, `XorWith` | Return distinct values present in exactly one input. |
| `Pair[A, B]` | Hold corresponding `First` and `Second` values. |
| `Zip`, `ZipWith` | Pair or combine corresponding values, stopping at the shorter input. |
| `Unzip`, `UnzipWith` | Split pairs into slices, optionally applying a function to each. |
| `ZipObject` | Build a map from keys and values, stopping at the shorter input; the last value for a key wins. |
| `PullAt` | Return selected slice values and a copy with their positions removed. |

## [sequtil](sequtil/README.md) - generic sequence utilities

Generic implementation of all functions in `sliceutil`, but for sequences iter.Seq[A] and iter.Seq2[A, B].
