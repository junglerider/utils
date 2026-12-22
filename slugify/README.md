# slugify

A Go adaptation of NPM [simov/slugify](https://github.com/simov/slugify). It transliterates characters, removes unwanted symbols, and replaces runs of whitespace with a separator.

| Function or type | Description |
| --- | --- |
| `Slugify(s string) string` | Convert with default options. |
| `WithReplacement(s, replacement string) string` | Convert using a custom separator. |
| `DefaultOptions() Options` | Return the upstream defaults. |
| `WithOptions(s string, options Options) string` | Convert with explicit options. |
| `Extend(mappings map[rune]string)` | Add or override process-wide character mappings. |

```go
import "github.com/github.com/junglerider/utils/slugify"

slugify.Slugify("Crème brûlée & tea")          // "Creme-brulee-and-tea"
slugify.WithReplacement("some string", "_")     // "some_string"

options := slugify.DefaultOptions()
options.Locale = "de"
options.Lower = true
slugify.WithOptions("Äpfel & Öl", options)      // "aepfel-und-oel"

slugify.Extend(map[rune]string{'☢': "radioactive"})
slugify.Slugify("unicode ♥ is ☢")               // "unicode-love-is-radioactive"
```

Examples assume `import "github.com/junglerider/utils/slugify"`.

## Options

Start with `DefaultOptions()`: `Replacement` defaults to `"-"` and `Trim` defaults to true. Fields in an `Options` value are used as supplied, so its zero value uses an empty replacement and disables trimming.

| Field | Behavior |
| --- | --- |
| `Replacement` | Separator between whitespace runs; an empty string joins them. Mapped characters equal to the separator become whitespace. |
| `Remove` | Optional `*regexp.Regexp` applied to each transliterated input character; matches are removed. |
| `RemoveString` | Optional literal removed once per transliterated input character. `Remove` takes precedence. |
| `Lower` | Lowercase the result. |
| `Strict` | Remove everything except ASCII letters, digits, and whitespace before replacing whitespace. |
| `Locale` | Exact, case-sensitive locale code for character-map overrides. Unknown codes use the default map. |
| `Trim` | Trim whitespace before separator replacement. |

Without a custom removal option, ASCII letters, digits, whitespace, and `$*_+~.()'\"!-:@` are allowed. The locale override codes are `bg`, `da`, `de`, `es`, `fr`, `it`, `nb`, `nl`, `pt`, `sv`, `uk`, and `vi`. Overrides take precedence over `Extend` mappings. Extensions are shared across the process and are safe to update concurrently with conversions.

## Differences from JavaScript

The Go API uses typed functions and options rather than JavaScript overloads. `Remove` uses Go's regexp syntax and removes all matches; JavaScript-only regexp features and non-global regexp behavior are not reproduced. Keys passed to `Extend` are Go runes rather than JavaScript UTF-16 code units.

Unlike the npm package, input is **not NFC-normalized**. A decomposed character may therefore produce a different result, especially with locale overrides: with the German locale, `"Ä"` becomes `"AE"` but `"A\u0308"` becomes `"A"`. Normalize input before calling this package when equivalent composed and decomposed text must produce the same result. Invalid UTF-8 bytes are treated as U+FFFD. Lowercasing uses Go's Unicode rules, which can differ from JavaScript for some non-ASCII text retained through a custom removal option.
