# strpad

`github.com/junglerider/utils/strpad` pads and truncates strings using Lodash-style Unicode symbol boundaries.

| Function | Description |
| --- | --- |
| `Pad(s string, length int, chars string) string` | Pad both sides; an odd extra symbol goes on the right. |
| `PadStart(s string, length int, chars string) string` | Pad the left side. |
| `PadEnd(s string, length int, chars string) string` | Pad the right side. |
| `DefaultTruncateOptions() TruncateOptions` | Return a length of 30, omission `"..."`, and no separator. |
| `Truncate(s string, options TruncateOptions) string` | Shorten text and append the configured omission. |

Lengths count Lodash-style symbols, not bytes. Invalid UTF-8 bytes are replaced with U+FFFD. Padding characters are required explicitly and repeat as needed; an empty padding string or a target length no greater than the input adds no padding.

The examples are independent snippets inside a function and assume `import "github.com/junglerider/utils/strpad"`.

## Pad

Pads both sides, putting an odd extra symbol on the right.

```go
strpad.Pad("abc", 8, "_-") // "_-abc_-_"
```

## PadStart

Pads the left side to the requested length.

```go
strpad.PadStart("abc", 6, " ") // "   abc"
```

## PadEnd

Pads the right side to the requested length.

```go
strpad.PadEnd("abc", 6, "_") // "abc___"
```

## DefaultTruncateOptions

Returns Lodash's default length of 30, omission `"..."`, and no separator. The zero value of `TruncateOptions` is not these defaults.

```go
options := strpad.DefaultTruncateOptions()
_ = options // Length: 30, Omission: "...", Separator: ""
```

## Truncate

Shortens text to the configured symbol length, including the omission. `Separator` selects a literal boundary; `SeparatorRegexp`, when non-nil, takes precedence and uses Go regular expression syntax. If the omission is at least as long as the requested length, it is returned whole and may exceed that length.

```go
options := strpad.DefaultTruncateOptions()
options.Length = 12
options.Separator = " "
strpad.Truncate("hello world again", options) // "hello..."
```
