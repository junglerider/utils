// Package engine implements exact number parsing, form selection, and backend dispatch.
//
// It supports cardinal, ordinal, and currency forms for a set of language
// variants. Numeric strings are parsed exactly, including values beyond the
// range of machine integers.
package engine

import (
	"errors"
	"fmt"
	"strings"
)

// EnglishUS is the BCP 47 code for American English.
const EnglishUS = "en-US"

var (
	// ErrInvalidNumber indicates that a cardinal or currency input is malformed.
	ErrInvalidNumber = errors.New("n2words: invalid number")
	// ErrInvalidOrdinal indicates that an ordinal is not a positive integer.
	ErrInvalidOrdinal = errors.New("n2words: invalid ordinal")
	// ErrOutOfRange indicates that a value exceeds a form's supported range.
	ErrOutOfRange = errors.New("n2words: number out of range")
	// ErrUnsupportedLanguage indicates that a language variant is not implemented.
	ErrUnsupportedLanguage = errors.New("n2words: unsupported language")
	// ErrUnsupportedCurrency indicates that the language has no vocabulary
	// for the requested ISO 4217 code.
	ErrUnsupportedCurrency = errors.New("n2words: unsupported currency")
	// ErrInvalidOptions indicates that more than one options value was supplied.
	ErrInvalidOptions = errors.New("n2words: invalid options")
	// ErrInvalidOption indicates that an option is unknown or has an invalid value.
	ErrInvalidOption = errors.New("n2words: invalid option")
	// ErrUnsupportedForm indicates that a language does not provide a form.
	ErrUnsupportedForm = errors.New("n2words: unsupported form")
)

// Options contains dynamic form options. Option names use snake_case, and
// values are strings such as "true", "false", "feminine", or "USD".
type Options map[string]string

// Form identifies a number-to-words conversion form.
type Form string

const (
	// CardinalForm spells a number in its ordinary counting form.
	CardinalForm Form = "cardinal"
	// OrdinalForm spells a number as a rank or position.
	OrdinalForm Form = "ordinal"
	// CurrencyForm spells an amount with currency unit names.
	CurrencyForm Form = "currency"
)

// CardinalOptions controls American English cardinal spelling.
type CardinalOptions struct {
	// HundredPairing spells 1,100 through 9,999 as a number of hundreds.
	HundredPairing bool
	// And inserts "and" after hundreds and before a final small segment.
	And bool
}

// CurrencyOptions controls currency spelling.
type CurrencyOptions struct {
	// Currency is an ISO 4217 code. The empty string uses the locale default.
	Currency string
	// And controls the word between major and minor units. A nil value uses
	// the default (true); a non-nil pointer explicitly enables or disables it.
	And *bool
}

// Cardinal spells a decimal number using the requested language variant.
// Language codes are case-insensitive; "_" may be used instead of "-".
func Cardinal(value, language string, options ...CardinalOptions) (string, error) {
	if len(options) > 1 {
		return "", fmt.Errorf("%w: Cardinal accepts at most one options value", ErrInvalidOptions)
	}
	opts := make(Options)
	if len(options) == 1 {
		if options[0].HundredPairing {
			opts["hundred_pairing"] = "true"
		}
		if options[0].And {
			opts["and"] = "true"
		}
	}
	return Convert(value, language, CardinalForm, opts)
}

// Ordinal spells a positive integer using the requested language variant.
func Ordinal(value, language string) (string, error) {
	return Convert(value, language, OrdinalForm, nil)
}

// Currency spells an amount in the requested language variant and currency.
// A currency omitted from options uses the locale's default currency.
func Currency(value, language string, options ...CurrencyOptions) (string, error) {
	if len(options) > 1 {
		return "", fmt.Errorf("%w: Currency accepts at most one options value", ErrInvalidOptions)
	}
	opts := make(Options)
	if len(options) == 1 {
		if options[0].Currency != "" {
			opts["currency"] = options[0].Currency
		}
		if options[0].And != nil {
			opts["and"] = fmt.Sprintf("%t", *options[0].And)
		}
	}
	return Convert(value, language, CurrencyForm, opts)
}

// CardinalWithOptions spells a number with language-specific options.
func CardinalWithOptions(value, language string, options Options) (string, error) {
	return Convert(value, language, CardinalForm, options)
}

// OrdinalWithOptions spells a positive integer with language-specific options.
func OrdinalWithOptions(value, language string, options Options) (string, error) {
	return Convert(value, language, OrdinalForm, options)
}

// CurrencyWithOptions spells an amount with language-specific options.
func CurrencyWithOptions(value, language string, options Options) (string, error) {
	return Convert(value, language, CurrencyForm, options)
}

// Convert spells value using a language variant, form, and dynamic options.
// Language codes are case-insensitive; underscores are accepted in place of
// hyphens. Portuguese and Chinese require explicit regional/script variants.
func Convert(value, language string, form Form, options Options) (string, error) {
	backend, bareEnglish, err := lookupBackend(language)
	if err != nil {
		return "", err
	}
	if options == nil {
		options = Options{}
	}
	switch form {
	case CardinalForm:
		number, err := parseDecimal(value)
		if err != nil {
			return "", err
		}
		if err := checkNumberRange(number, backend.CardinalMaxExponent, true); err != nil {
			return "", err
		}
		return backend.Cardinal(number, options)
	case OrdinalForm:
		trimmed := strings.TrimSpace(value)
		if trimmed == "" || strings.HasPrefix(trimmed, "-") {
			return "", fmt.Errorf("%w: ordinals must be positive integers", ErrInvalidOrdinal)
		}
		if strings.Contains(trimmed, ".") && !strings.ContainsAny(trimmed, "eE") {
			return "", fmt.Errorf("%w: ordinals must be whole numbers", ErrInvalidOrdinal)
		}
		number, err := parseDecimal(trimmed)
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrInvalidOrdinal, err)
		}
		if number.Negative || number.Integer.Sign() == 0 || hasNonZeroDigit(number.Fraction) {
			return "", fmt.Errorf("%w: ordinals must be positive integers", ErrInvalidOrdinal)
		}
		if err := checkNumberRange(number, backend.OrdinalMaxExponent, false); err != nil {
			return "", err
		}
		return backend.Ordinal(number, options)
	case CurrencyForm:
		if bareEnglish && options["currency"] == "" {
			return "", fmt.Errorf("%w: currency is required for language tag %q", ErrInvalidOption, language)
		}
		number, err := parseDecimal(value)
		if err != nil {
			return "", err
		}
		if err := checkNumberRange(number, backend.CurrencyMaxExponent, false); err != nil {
			return "", err
		}
		return backend.Currency(number, options)
	default:
		return "", fmt.Errorf("%w: %q", ErrUnsupportedForm, form)
	}
}

func hasNonZeroDigit(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] != '0' {
			return true
		}
	}
	return false
}
