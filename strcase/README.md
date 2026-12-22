# strcase

`github.com/junglerider/utils/strcase` provides Lodash-style word splitting and case conversion.

| Function | Description |
| --- | --- |
| `CamelCase(s string) string` | Join words in camel case. |
| `SnakeCase(s string) string` | Join lowercase words with underscores. |
| `KebabCase(s string) string` | Join lowercase words with hyphens. |
| `LowerCase(s string) string` | Join lowercase words with spaces. |
| `StartCase(s string) string` | Join words with spaces, uppercasing each first symbol and preserving the remaining case. |
| `UpperCase(s string) string` | Join uppercase words with spaces. |
| `Words(s string) []string` | Extract words without changing their case, accents, or contractions. |

Case conversions deburr certain Latin letters and remove apostrophes and combining marks before splitting words. `Words` does not apply those transformations. For custom word patterns, use [`regexp.Regexp.FindAllString`](https://pkg.go.dev/regexp#Regexp.FindAllString). Invalid UTF-8 bytes are replaced with U+FFFD.

The examples are independent snippets inside a function and assume `import "github.com/junglerider/utils/strcase"`.

## CamelCase

Joins words in camel case, lowercasing the first word and capitalizing subsequent words.

```go
strcase.CamelCase("My_new-toy") // "myNewToy"
strcase.CamelCase("déjà vu")    // "dejaVu"
```

## SnakeCase

Joins lowercase words with underscores.

```go
strcase.SnakeCase("XMLHttpRequest") // "xml_http_request"
strcase.SnakeCase("fooBAR99baz")    // "foo_bar_99_baz"
```

## KebabCase

Joins lowercase words with hyphens.

```go
strcase.KebabCase("fooBAR99baz") // "foo-bar-99-baz"
```

## LowerCase

Joins lowercase words with spaces.

```go
strcase.LowerCase("fooBAR99baz") // "foo bar 99 baz"
```

## StartCase

Joins words with spaces, uppercasing the first symbol of each word without lowercasing the rest.

```go
strcase.StartCase("foo BAR") // "Foo BAR"
```

## UpperCase

Joins uppercase words with spaces.

```go
strcase.UpperCase("fooBAR99baz") // "FOO BAR 99 BAZ"
```

## Words

Splits text using Lodash-style default word boundaries, preserving case, accents, and contractions.

```go
strcase.Words("don't stop") // []string{"don't", "stop"}
```
