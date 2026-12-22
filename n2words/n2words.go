// Package n2words spells numeric values as words.
//
// English (en-US) is built in. Other locale implementations are available in
// subpackages under n2words/locales and must be imported explicitly.
package n2words

import "github.com/junglerider/utils/n2words/internal/engine"

// EnglishUS is the BCP 47 code for American English.
const EnglishUS = engine.EnglishUS

// Options contains dynamic form options. Option names use snake_case, and
// values are strings such as "true", "false", "feminine", or "USD".
type Options = engine.Options

// Form identifies a number-to-words conversion form.
type Form = engine.Form

const (
	// CardinalForm spells a number in its ordinary counting form.
	CardinalForm = engine.CardinalForm
	// OrdinalForm spells a number as a rank or position.
	OrdinalForm = engine.OrdinalForm
	// CurrencyForm spells an amount with currency unit names.
	CurrencyForm = engine.CurrencyForm
)

// CardinalOptions controls American English cardinal spelling.
type CardinalOptions = engine.CardinalOptions

// CurrencyOptions controls currency spelling.
type CurrencyOptions = engine.CurrencyOptions

var (
	// ErrInvalidNumber indicates that a cardinal or currency input is malformed.
	ErrInvalidNumber = engine.ErrInvalidNumber
	// ErrInvalidOrdinal indicates that an ordinal is not a positive integer.
	ErrInvalidOrdinal = engine.ErrInvalidOrdinal
	// ErrOutOfRange indicates that a value exceeds a form's supported range.
	ErrOutOfRange = engine.ErrOutOfRange
	// ErrUnsupportedLanguage indicates that a language variant is not imported.
	ErrUnsupportedLanguage = engine.ErrUnsupportedLanguage
	// ErrUnsupportedCurrency indicates that the language has no vocabulary
	// for the requested ISO 4217 code.
	ErrUnsupportedCurrency = engine.ErrUnsupportedCurrency
	// ErrInvalidOptions indicates that more than one options value was supplied.
	ErrInvalidOptions = engine.ErrInvalidOptions
	// ErrInvalidOption indicates that an option is unknown or has an invalid value.
	ErrInvalidOption = engine.ErrInvalidOption
	// ErrUnsupportedForm indicates that a language does not provide a form.
	ErrUnsupportedForm = engine.ErrUnsupportedForm
)

// Cardinal spells a decimal number using the requested language variant.
// Language codes are case-insensitive; "_" may be used instead of "-".
func Cardinal(value, language string, options ...CardinalOptions) (string, error) {
	return engine.Cardinal(value, language, options...)
}

// Ordinal spells a positive integer using the requested language variant.
func Ordinal(value, language string) (string, error) {
	return engine.Ordinal(value, language)
}

// Currency spells an amount in the requested language variant and currency.
func Currency(value, language string, options ...CurrencyOptions) (string, error) {
	return engine.Currency(value, language, options...)
}

// CardinalWithOptions spells a number with language-specific options.
func CardinalWithOptions(value, language string, options Options) (string, error) {
	return engine.CardinalWithOptions(value, language, options)
}

// OrdinalWithOptions spells a positive integer with language-specific options.
func OrdinalWithOptions(value, language string, options Options) (string, error) {
	return engine.OrdinalWithOptions(value, language, options)
}

// CurrencyWithOptions spells an amount with language-specific options.
func CurrencyWithOptions(value, language string, options Options) (string, error) {
	return engine.CurrencyWithOptions(value, language, options)
}

// Convert spells value using a language variant, form, and dynamic options.
func Convert(value, language string, form Form, options Options) (string, error) {
	return engine.Convert(value, language, form, options)
}
