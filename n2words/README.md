# n2words

A Go adaptation of [forzagreen/n2words](https://github.com/forzagreen/n2words) NPM.`github.com/junglerider/utils/n2words` spells exact decimal strings as words. It supports cardinal, ordinal, and currency forms using only the Go standard library. English (USA) is built in; each other locale must be imported explicitly.

The implementation is based on [n2words](https://github.com/forzagreen/n2words) and its [Rust port](https://github.com/forzagreen/n2words-rs). The upstream projects are MIT licensed; their language rules and test cases are the reference for this port.

The examples below are independent snippets inside a function and assume imports of `errors`, `log`, and `github.com/junglerider/utils/n2words` where used. Locale examples additionally need the corresponding locale package imported as shown above.

## Locales

Import a locale package for its backend to register. A blank import is enough when the application only uses the shared `n2words` API:

```go
import (
	"github.com/junglerider/utils/n2words"
	_ "github.com/junglerider/utils/n2words/locales/de"
)
```

Without the locale package import, requests for that locale return `n2words.ErrUnsupportedLanguage`. There is no all-locales package.

| Input language tag | Locale used | Import path |
| --- | --- | --- |
| `de` or `de-DE` | German (Germany) | `github.com/junglerider/utils/n2words/locales/de` |
| `en` or `en-US` | English (USA), built in | Not needed |
| `es` or `es-ES` | Spanish (Spain) | `github.com/junglerider/utils/n2words/locales/es` |
| `fr` or `fr-FR` | French (France) | `github.com/junglerider/utils/n2words/locales/fr` |
| `it` or `it-IT` | Italian (Italy) | `github.com/junglerider/utils/n2words/locales/it` |
| `ja` or `ja-JP` | Japanese (Japan) | `github.com/junglerider/utils/n2words/locales/ja` |
| `ru` or `ru-RU` | Russian (Russia) | `github.com/junglerider/utils/n2words/locales/ru` |
| `pt-BR` | Portuguese (Brazil) | `github.com/junglerider/utils/n2words/locales/ptbr` |
| `pt-PT` | Portuguese (Portugal) | `github.com/junglerider/utils/n2words/locales/ptpt` |
| `zh-Hans-CN` | Simplified Chinese | `github.com/junglerider/utils/n2words/locales/zhhanscn` |
| `zh-Hant-TW` | Traditional Chinese | `github.com/junglerider/utils/n2words/locales/zhhanttw` |

Language tags are case-insensitive and accept `_` in place of `-`. Portuguese and Chinese require an explicit variant because their scripts or numbering systems differ; bare `pt` and `zh` are rejected.

| Locale | Default currency | Largest cardinal/currency | Largest ordinal |
| --- | --- | ---: | ---: |
| `de-DE` | EUR | `10^30 - 1` | `10^30 - 1` |
| `en-US` | USD | `10^66 - 1` | `10^66 - 1` |
| `es-ES` | EUR | `10^30 - 1` | `10^9 - 1` |
| `fr-FR` | EUR | `10^30 - 1` | `10^30 - 1` |
| `it-IT` | EUR | `10^66 - 1` | `10^66 - 1` |
| `ja-JP` | JPY | `10^72 - 1` | `10^72 - 1` |
| `ru-RU` | RUB | `10^33 - 1` | `10^33 - 1` |
| `pt-BR` | BRL | `10^27 - 1` | `10^24 - 1` |
| `pt-PT` | EUR | `10^30 - 1` | `10^21 - 1` |
| `zh-Hans-CN` | CNY | `10^16 - 1` | `10^16 - 1` |
| `zh-Hant-TW` | TWD | `10^16 - 1` | `10^16 - 1` |

## Cardinal

`Cardinal` accepts a decimal string, preserving arbitrary precision and fractional digits. Language tags are case-insensitive; `en_US` is also accepted.

```go
words, err := n2words.Cardinal("1234", "en-US")
if err != nil { log.Fatal(err) }
_ = words // "one thousand two hundred thirty-four"

words, err = n2words.Cardinal("-3.007", "en-US")
if err != nil { log.Fatal(err) }
_ = words // "minus three point zero zero seven"
```

`CardinalOptions` provides typed American English `HundredPairing` and `And` options. Use `CardinalWithOptions` or `Convert` with `Options` for language-specific options:

```go
words, err := n2words.Cardinal("1500", "en-US",
	n2words.CardinalOptions{HundredPairing: true})
if err != nil { log.Fatal(err) }
_ = words // "fifteen hundred"
```

## Ordinal

`Ordinal` accepts positive whole numbers. Zero, negative numbers, and fractional values return `ErrInvalidOrdinal`.

```go
words, err := n2words.Ordinal("1234", "en-US")
if err != nil { log.Fatal(err) }
_ = words // "one thousand two hundred thirty-fourth"
```

## Currency

`Currency` uses the selected locale's default currency. `CurrencyOptions` can select another currency in that language's vocabulary; `And` defaults to true when nil. Dynamic options use snake_case names and string values, for example `Options{"currency": "EUR", "and": "false"}`. Currency-specific fractional precision is retained, and digits beyond that precision are truncated.

```go
words, err := n2words.Currency("42.50", "en-US")
if err != nil { log.Fatal(err) }
_ = words // "forty-two dollars and fifty cents"

noAnd := false
words, err = n2words.Currency("1.500", "en-US",
	n2words.CurrencyOptions{Currency: "TND", And: &noAnd})
if err != nil { log.Fatal(err) }
_ = words // "one dinar five hundred millimes"
```

## Errors and range

Each locale and form has its own supported ceiling. For example, en-US accepts values below `10^66`; Japanese below `10^72`; and the ordinal ceilings for Spanish and Portuguese are lower than their cardinal ceilings. Use `errors.Is` with `ErrInvalidNumber`, `ErrInvalidOrdinal`, `ErrOutOfRange`, `ErrUnsupportedLanguage`, `ErrUnsupportedCurrency`, or `ErrInvalidOption` to classify failures.

```go
words, err := n2words.Cardinal("1e66", "en-US")
if errors.Is(err, n2words.ErrOutOfRange) {
	// handle an amount beyond the words currently implemented
}
_ = words
```
