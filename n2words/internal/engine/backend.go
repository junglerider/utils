package engine

import (
	"fmt"
	"math/big"
	"strings"
)

// Backend contains the forms and supported ranges for one language variant.
type Backend struct {
	Code                string
	CardinalMaxExponent int
	OrdinalMaxExponent  int
	CurrencyMaxExponent int
	DefaultCurrency     string
	Cardinal            func(DecimalNumber, Options) (string, error)
	Ordinal             func(DecimalNumber, Options) (string, error)
	Currency            func(DecimalNumber, Options) (string, error)
}

var languageBackends = map[string]Backend{}

var languageAliases = map[string]string{
	"de": "de-DE",
	"en": "en-US",
	"es": "es-ES",
	"fr": "fr-FR",
	"it": "it-IT",
	"ja": "ja-JP",
	"ru": "ru-RU",
}

func init() {
	RegisterBackend(englishUSBackend)
}

// RegisterBackend adds a language implementation to the engine.
func RegisterBackend(backend Backend) {
	languageBackends[strings.ToLower(backend.Code)] = backend
}

func lookupBackend(language string) (Backend, bool, error) {
	code := strings.ReplaceAll(strings.TrimSpace(language), "_", "-")
	bare := strings.ToLower(code)
	if canonical, ok := languageAliases[bare]; ok {
		backend, exists := languageBackends[strings.ToLower(canonical)]
		if exists {
			return backend, bare == "en", nil
		}
	}
	backend, ok := languageBackends[bare]
	if !ok {
		return Backend{}, false, fmt.Errorf("%w: %q", ErrUnsupportedLanguage, language)
	}
	return backend, false, nil
}

func checkNumberRange(number DecimalNumber, exponent int, includeFraction bool) error {
	if err := checkIntegerExponent(number.Integer, exponent); err != nil {
		return err
	}
	if includeFraction && number.HasFraction {
		return checkFractionExponent(number.Fraction, exponent)
	}
	return nil
}

func checkIntegerExponent(value *big.Int, exponent int) error {
	if len(value.String()) > exponent {
		return ErrOutOfRange
	}
	return nil
}

func checkFractionExponent(value string, exponent int) error {
	if len(strings.TrimLeft(value, "0")) > exponent {
		return ErrOutOfRange
	}
	return nil
}

// BoolOption parses an optional true/false option, applying defaultValue when absent.
func BoolOption(options Options, name string, defaultValue bool) (bool, error) {
	value, ok := options[name]
	if !ok {
		return defaultValue, nil
	}
	switch strings.ToLower(value) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("%w: %s must be true or false, got %q", ErrInvalidOption, name, value)
	}
}

// RejectUnknownOptions reports the first option not present in allowed.
func RejectUnknownOptions(options Options, allowed ...string) error {
	for key := range options {
		for _, name := range allowed {
			if key == name {
				goto next
			}
		}
		return fmt.Errorf("%w: unknown option %q", ErrInvalidOption, key)
	next:
	}
	return nil
}

// CurrencyOption returns the requested currency or defaultCurrency.
func CurrencyOption(options Options, defaultCurrency string) string {
	code := strings.TrimSpace(options["currency"])
	if code == "" {
		return defaultCurrency
	}
	return strings.ToUpper(code)
}

// EuropeanCurrencyMinorUnits returns the truncated fractional amount in the
// given number of minor-unit digits.
func EuropeanCurrencyMinorUnits(number DecimalNumber, digits int) uint64 {
	if !number.HasFraction {
		return 0
	}
	fraction := number.Fraction
	if len(fraction) > digits {
		fraction = fraction[:digits]
	}
	fraction += strings.Repeat("0", digits-len(fraction))
	var minor uint64
	for i := 0; i < len(fraction); i++ {
		minor = minor*10 + uint64(fraction[i]-'0')
	}
	return minor
}

// CurrencyMinor returns the truncated fractional amount in the given number
// of minor-unit digits.
func CurrencyMinor(number DecimalNumber, digits int) uint64 {
	if digits == 0 || !number.HasFraction {
		return 0
	}
	fraction := number.Fraction
	if len(fraction) > digits {
		fraction = fraction[:digits]
	}
	fraction += strings.Repeat("0", digits-len(fraction))
	var minor uint64
	for i := 0; i < len(fraction); i++ {
		minor = minor*10 + uint64(fraction[i]-'0')
	}
	return minor
}
