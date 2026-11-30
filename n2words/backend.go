package n2words

import (
	"fmt"
	"math/big"
	"strings"
)

type languageBackend struct {
	code                string
	cardinalMaxExponent int
	ordinalMaxExponent  int
	currencyMaxExponent int
	defaultCurrency     string
	cardinal            func(decimalNumber, Options) (string, error)
	ordinal             func(decimalNumber, Options) (string, error)
	currency            func(decimalNumber, Options) (string, error)
}

var languageBackends = map[string]languageBackend{}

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
	registerBackend(englishUSBackend)
}

func registerBackend(backend languageBackend) {
	languageBackends[strings.ToLower(backend.code)] = backend
}

func lookupBackend(language string) (languageBackend, bool, error) {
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
		return languageBackend{}, false, fmt.Errorf("%w: %q", ErrUnsupportedLanguage, language)
	}
	return backend, false, nil
}

func checkNumberRange(number decimalNumber, exponent int, includeFraction bool) error {
	if err := checkIntegerExponent(number.integer, exponent); err != nil {
		return err
	}
	if includeFraction && number.hasFraction {
		return checkFractionExponent(number.fraction, exponent)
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

func boolOption(options Options, name string, defaultValue bool) (bool, error) {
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

func rejectUnknownOptions(options Options, allowed ...string) error {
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

func currencyOption(options Options, defaultCurrency string) string {
	code := strings.TrimSpace(options["currency"])
	if code == "" {
		return defaultCurrency
	}
	return strings.ToUpper(code)
}
