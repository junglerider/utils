package es

import engine "github.com/junglerider/utils/n2words/internal/engine"

type decimalNumber = engine.DecimalNumber
type languageBackend = engine.Backend
type Options = engine.Options

var (
	registerBackend            = engine.RegisterBackend
	integerFromDigits          = engine.IntegerFromDigits
	boolOption                 = engine.BoolOption
	rejectUnknownOptions       = engine.RejectUnknownOptions
	currencyOption             = engine.CurrencyOption
	europeanCurrencyMinorUnits = engine.EuropeanCurrencyMinorUnits
	errUnsupportedCurrency     = engine.ErrUnsupportedCurrency
	errInvalidOption           = engine.ErrInvalidOption
)
