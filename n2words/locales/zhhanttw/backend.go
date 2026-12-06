package zhhanttw

import engine "junglerider/utils/n2words/internal/engine"

type decimalNumber = engine.DecimalNumber
type languageBackend = engine.Backend
type Options = engine.Options

var (
	registerBackend            = engine.RegisterBackend
	boolOption                 = engine.BoolOption
	rejectUnknownOptions       = engine.RejectUnknownOptions
	currencyOption             = engine.CurrencyOption
	errUnsupportedCurrency     = engine.ErrUnsupportedCurrency
)
