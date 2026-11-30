package engine

import (
	"fmt"
	"math/big"
	"strings"
)

const defaultEnglishCurrency = "USD"

var (
	ones  = [...]string{"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}
	teens = [...]string{"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	tens  = [...]string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}

	scaleWords = [...]string{
		"thousand",
		"million",
		"billion",
		"trillion",
		"quadrillion",
		"quintillion",
		"sextillion",
		"septillion",
		"octillion",
		"nonillion",
		"decillion",
		"undecillion",
		"duodecillion",
		"tredecillion",
		"quattuordecillion",
		"quindecillion",
		"sexdecillion",
		"septendecillion",
		"octodecillion",
		"novemdecillion",
		"vigintillion",
	}

	ordinalOnes  = [...]string{"", "first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth"}
	ordinalTeens = [...]string{"tenth", "eleventh", "twelfth", "thirteenth", "fourteenth", "fifteenth", "sixteenth", "seventeenth", "eighteenth", "nineteenth"}
	ordinalTens  = [...]string{"", "", "twentieth", "thirtieth", "fortieth", "fiftieth", "sixtieth", "seventieth", "eightieth", "ninetieth"}
)

type currencyVocabulary struct {
	majorSingular string
	majorPlural   string
	minorSingular string
	minorPlural   string
	minorDigits   int
}

func (v currencyVocabulary) majorWord(amount *big.Int) string {
	if amount.Cmp(big.NewInt(1)) == 0 || v.majorPlural == "" {
		return v.majorSingular
	}
	return v.majorPlural
}

func (v currencyVocabulary) minorWord(amount uint64) string {
	if amount == 1 || v.minorPlural == "" {
		return v.minorSingular
	}
	return v.minorPlural
}

var englishCurrencies = map[string]currencyVocabulary{
	"USD": {"dollar", "dollars", "cent", "cents", 2},
	"CAD": {"dollar", "dollars", "cent", "cents", 2},
	"AUD": {"dollar", "dollars", "cent", "cents", 2},
	"NZD": {"dollar", "dollars", "cent", "cents", 2},
	"SGD": {"dollar", "dollars", "cent", "cents", 2},
	"GBP": {"pound", "pounds", "penny", "pence", 2},
	"EUR": {"euro", "", "cent", "cents", 2},
	"BDT": {"taka", "", "paisa", "paise", 2},
	"GHS": {"cedi", "cedis", "pesewa", "pesewas", 2},
	"INR": {"rupee", "rupees", "paisa", "paise", 2},
	"KES": {"shilling", "shillings", "cent", "cents", 2},
	"MYR": {"ringgit", "", "sen", "", 2},
	"NGN": {"naira", "", "kobo", "", 2},
	"PHP": {"peso", "pesos", "centavo", "centavos", 2},
	"PKR": {"rupee", "rupees", "paisa", "paise", 2},
	"ZAR": {"rand", "", "cent", "cents", 2},
	"TND": {"dinar", "dinars", "millime", "millimes", 3},
	"KWD": {"dinar", "dinars", "fils", "", 3},
	"BHD": {"dinar", "dinars", "fils", "", 3},
	"JOD": {"dinar", "dinars", "fils", "", 3},
	"IQD": {"dinar", "dinars", "fils", "", 3},
	"OMR": {"rial", "rials", "baisa", "baisas", 3},
	"LYD": {"dinar", "dinars", "dirham", "dirhams", 3},
	"MAD": {"dirham", "dirhams", "centime", "centimes", 2},
}

var englishUSBackend = Backend{
	Code:                EnglishUS,
	CardinalMaxExponent: 66,
	OrdinalMaxExponent:  66,
	CurrencyMaxExponent: 66,
	DefaultCurrency:     defaultEnglishCurrency,
	Cardinal:            englishUSCardinal,
	Ordinal:             englishUSOrdinal,
	Currency:            englishUSCurrency,
}

func englishUSCardinal(number DecimalNumber, options Options) (string, error) {
	if err := RejectUnknownOptions(options, "and", "hundred_pairing"); err != nil {
		return "", err
	}
	useAnd, err := BoolOption(options, "and", false)
	if err != nil {
		return "", err
	}
	hundredPairing, err := BoolOption(options, "hundred_pairing", false)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	if number.Negative {
		result.WriteString("minus ")
	}
	result.WriteString(integerToWords(number.Integer, hundredPairing, useAnd))
	if number.HasFraction {
		result.WriteString(" point ")
		result.WriteString(decimalPartToWords(number.Fraction, useAnd))
	}
	return result.String(), nil
}

func englishUSOrdinal(number DecimalNumber, options Options) (string, error) {
	if err := RejectUnknownOptions(options); err != nil {
		return "", err
	}
	return integerToOrdinal(number.Integer), nil
}

func englishUSCurrency(number DecimalNumber, options Options) (string, error) {
	if err := RejectUnknownOptions(options, "and", "currency"); err != nil {
		return "", err
	}
	useAnd, err := BoolOption(options, "and", true)
	if err != nil {
		return "", err
	}
	code := CurrencyOption(options, defaultEnglishCurrency)
	vocabulary, ok := englishCurrencies[code]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedCurrency, code)
	}

	minor := uint64(0)
	if number.HasFraction {
		digits := number.Fraction
		if len(digits) > vocabulary.minorDigits {
			digits = digits[:vocabulary.minorDigits]
		}
		digits += strings.Repeat("0", vocabulary.minorDigits-len(digits))
		for i := 0; i < len(digits); i++ {
			minor = minor*10 + uint64(digits[i]-'0')
		}
	}

	var result strings.Builder
	if number.Negative {
		result.WriteString("minus ")
	}
	if number.Integer.Sign() != 0 || minor == 0 {
		result.WriteString(integerToWords(number.Integer, false, false))
		result.WriteByte(' ')
		result.WriteString(vocabulary.majorWord(number.Integer))
	}
	if minor > 0 {
		if number.Integer.Sign() > 0 {
			if useAnd {
				result.WriteString(" and ")
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteString(integerToWordsUint(minor))
		result.WriteByte(' ')
		result.WriteString(vocabulary.minorWord(minor))
	}
	return result.String(), nil
}

func buildSegment(n uint32, useAnd bool) (string, bool) {
	if n == 0 {
		return "", false
	}
	onesDigit := n % 10
	tensDigit := (n / 10) % 10
	hundreds := n / 100

	var tail string
	switch {
	case tensDigit == 1:
		tail = teens[onesDigit]
	case tensDigit >= 2 && onesDigit > 0:
		tail = tens[tensDigit] + "-" + ones[onesDigit]
	case tensDigit >= 2:
		tail = tens[tensDigit]
	case onesDigit > 0:
		tail = ones[onesDigit]
	}
	if hundreds == 0 {
		return tail, false
	}
	if tail == "" {
		return ones[hundreds] + " hundred", true
	}
	if useAnd {
		return ones[hundreds] + " hundred and " + tail, true
	}
	return ones[hundreds] + " hundred " + tail, true
}

func integerToWords(value *big.Int, hundredPairing, useAnd bool) string {
	if value.Sign() == 0 {
		return "zero"
	}
	if value.IsInt64() {
		n := value.Int64()
		if n >= 0 && n < 1000 {
			word, _ := buildSegment(uint32(n), useAnd)
			return word
		}
		if hundredPairing && n >= 1100 && n <= 9999 {
			high, _ := buildSegment(uint32(n/100), useAnd)
			result := high + " hundred"
			if low := uint32(n % 100); low > 0 {
				if useAnd {
					result += " and"
				}
				word, _ := buildSegment(low, useAnd)
				result += " " + word
			}
			return result
		}
		if n >= 0 && n < 1_000_000 {
			thousands, _ := buildSegment(uint32(n/1000), useAnd)
			result := thousands + " thousand"
			if remainder := uint32(n % 1000); remainder > 0 {
				word, hasHundred := buildSegment(remainder, useAnd)
				if useAnd && !hasHundred {
					result += " and"
				}
				result += " " + word
			}
			return result
		}
	}
	return buildLargeNumberWords(value, useAnd)
}

func buildLargeNumberWords(value *big.Int, useAnd bool) string {
	groups := SplitGroups(value)
	firstNonZero := -1
	if useAnd {
		for i, group := range groups {
			if group != 0 {
				firstNonZero = i
				break
			}
		}
	}

	var result strings.Builder
	previousWasScale := false
	for i := len(groups) - 1; i >= 0; i-- {
		group := groups[i]
		if group == 0 {
			continue
		}
		word, hasHundred := buildSegment(group, useAnd)
		if useAnd && result.Len() > 0 && i == firstNonZero && previousWasScale && !hasHundred {
			result.WriteString(" and")
		}
		if result.Len() > 0 {
			result.WriteByte(' ')
		}
		result.WriteString(word)
		if i > 0 {
			result.WriteByte(' ')
			result.WriteString(scaleWords[i-1])
			previousWasScale = true
		} else {
			previousWasScale = false
		}
	}
	return result.String()
}

func decimalPartToWords(value string, useAnd bool) string {
	var result strings.Builder
	zeros := 0
	for zeros < len(value) && value[zeros] == '0' {
		if result.Len() > 0 {
			result.WriteByte(' ')
		}
		result.WriteString("zero")
		zeros++
	}
	if zeros < len(value) {
		if result.Len() > 0 {
			result.WriteByte(' ')
		}
		result.WriteString(integerToWords(IntegerFromDigits(value[zeros:]), false, useAnd))
	}
	return result.String()
}

func buildOrdinalSegment(n uint32) string {
	onesDigit := n % 10
	tensDigit := (n / 10) % 10
	hundreds := n / 100

	var tail string
	switch {
	case tensDigit == 1:
		tail = ordinalTeens[onesDigit]
	case tensDigit >= 2 && onesDigit > 0:
		tail = tens[tensDigit] + "-" + ordinalOnes[onesDigit]
	case tensDigit >= 2:
		tail = ordinalTens[tensDigit]
	case onesDigit > 0:
		tail = ordinalOnes[onesDigit]
	}
	if hundreds == 0 {
		return tail
	}
	if tail == "" {
		return ones[hundreds] + " hundredth"
	}
	return ones[hundreds] + " hundred " + tail
}

func integerToOrdinal(value *big.Int) string {
	groups := SplitGroups(value)
	lowestNonZero := 0
	for i, group := range groups {
		if group != 0 {
			lowestNonZero = i
			break
		}
	}

	var result strings.Builder
	for i := len(groups) - 1; i >= 0; i-- {
		group := groups[i]
		if group == 0 {
			continue
		}
		if result.Len() > 0 {
			result.WriteByte(' ')
		}
		if i == lowestNonZero {
			if i == 0 {
				result.WriteString(buildOrdinalSegment(group))
			} else {
				word, _ := buildSegment(group, false)
				result.WriteString(word)
				result.WriteByte(' ')
				result.WriteString(scaleWords[i-1])
				result.WriteString("th")
			}
			continue
		}
		word, _ := buildSegment(group, false)
		result.WriteString(word)
		if i > 0 {
			result.WriteByte(' ')
			result.WriteString(scaleWords[i-1])
		}
	}
	return result.String()
}
