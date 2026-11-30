package de

import engine "junglerider/utils/n2words/internal/engine"

type decimalNumber = engine.DecimalNumber
type languageBackend = engine.Backend
type Options = engine.Options

var (
	registerBackend             = engine.RegisterBackend
	splitGroups                 = engine.SplitGroups
	integerFromDigits           = engine.IntegerFromDigits
	boolOption                  = engine.BoolOption
	rejectUnknownOptions        = engine.RejectUnknownOptions
	currencyOption              = engine.CurrencyOption
	europeanCurrencyMinorUnits  = engine.EuropeanCurrencyMinorUnits
	currencyMinor               = engine.CurrencyMinor
	errUnsupportedCurrency      = engine.ErrUnsupportedCurrency
	errInvalidOption            = engine.ErrInvalidOption
)
