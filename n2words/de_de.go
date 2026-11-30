package n2words

import (
	"fmt"
	"math/big"
	"strings"
)

var germanScales = [...]string{
	"tausend",
	"Million",
	"Milliarde",
	"Billion",
	"Billiarde",
	"Trillion",
	"Trilliarde",
	"Quadrillion",
	"Quadrilliarde",
}

var germanPluralScales = [...]string{
	"tausend",
	"Millionen",
	"Milliarden",
	"Billionen",
	"Billiarden",
	"Trillionen",
	"Trilliarden",
	"Quadrillionen",
	"Quadrilliarden",
}

var germanOrdinalScaleStems = [...]string{
	"tausend",
	"million",
	"milliard",
	"billion",
	"billiard",
	"trillion",
	"trilliard",
	"quadrillion",
	"quadrilliard",
}

var germanOnes = [...]string{"", "eins", "zwei", "drei", "vier", "fünf", "sechs", "sieben", "acht", "neun"}
var germanTeens = [...]string{"zehn", "elf", "zwölf", "dreizehn", "vierzehn", "fünfzehn", "sechzehn", "siebzehn", "achtzehn", "neunzehn"}
var germanTens = [...]string{"", "", "zwanzig", "dreißig", "vierzig", "fünfzig", "sechzig", "siebzig", "achtzig", "neunzig"}
var germanOrdinalOnes = [...]string{"", "erste", "zweite", "dritte", "vierte", "fünfte", "sechste", "siebte", "achte", "neunte"}
var germanOrdinalTeens = [...]string{"zehnte", "elfte", "zwölfte", "dreizehnte", "vierzehnte", "fünfzehnte", "sechzehnte", "siebzehnte", "achtzehnte", "neunzehnte"}
var germanOrdinalTens = [...]string{"", "", "zwanzigste", "dreißigste", "vierzigste", "fünfzigste", "sechzigste", "siebzigste", "achtzigste", "neunzigste"}

var germanBackend = languageBackend{
	code:                "de-DE",
	cardinalMaxExponent: 30,
	ordinalMaxExponent:  30,
	currencyMaxExponent: 30,
	defaultCurrency:     "EUR",
	cardinal:            germanCardinal,
	ordinal:             germanOrdinal,
	currency:            germanCurrency,
}

func init() {
	registerBackend(germanBackend)
}

func germanBuildSegment(n uint32, loneOne string) string {
	var result strings.Builder
	hundreds := n / 100
	if hundreds > 0 {
		if hundreds == 1 {
			result.WriteString("ein")
		} else {
			result.WriteString(germanOnes[hundreds])
		}
		result.WriteString("hundert")
	}

	ones, tens := n%10, (n/10)%10
	switch {
	case tens == 1:
		result.WriteString(germanTeens[ones])
	case tens >= 2 && ones > 0:
		if ones == 1 {
			result.WriteString("ein")
		} else {
			result.WriteString(germanOnes[ones])
		}
		result.WriteString("und")
		result.WriteString(germanTens[tens])
	case tens >= 2:
		result.WriteString(germanTens[tens])
	case ones == 1:
		result.WriteString(loneOne)
	case ones > 0:
		result.WriteString(germanOnes[ones])
	}
	return result.String()
}

func germanSegment(n uint32) string {
	return germanBuildSegment(n, "eins")
}

func germanThousandSegment(n uint32) string {
	return germanBuildSegment(n, "ein")
}

type germanPart struct {
	word    string
	isScale bool
}

func germanJoinParts(parts []germanPart) string {
	var result strings.Builder
	for i, part := range parts {
		if i > 0 && (part.isScale || parts[i-1].isScale) {
			result.WriteByte(' ')
		}
		result.WriteString(part.word)
	}
	return result.String()
}

func germanPushLargeScale(parts *[]germanPart, segment uint32, scaleIndex int) {
	if segment == 1 {
		*parts = append(*parts,
			germanPart{word: "eine"},
			germanPart{word: germanScales[scaleIndex-1], isScale: true},
		)
		return
	}
	*parts = append(*parts,
		germanPart{word: germanSegment(segment)},
		germanPart{word: germanPluralScales[scaleIndex-1], isScale: true},
	)
}

func germanIntegerWords(value *big.Int) string {
	if value.Sign() == 0 {
		return "null"
	}
	if value.IsUint64() {
		n := value.Uint64()
		if n < 1000 {
			return germanSegment(uint32(n))
		}
		if n < 1_000_000 {
			return germanThousandSegment(uint32(n/1000)) + "tausend" + germanSegment(uint32(n%1000))
		}
	}

	groups := splitGroups(value)
	parts := make([]germanPart, 0, len(groups)*2)
	for i := len(groups) - 1; i >= 0; i-- {
		segment := groups[i]
		if segment == 0 {
			continue
		}
		switch i {
		case 0:
			parts = append(parts, germanPart{word: germanSegment(segment)})
		case 1:
			parts = append(parts, germanPart{word: germanThousandSegment(segment) + germanScales[0]})
		default:
			germanPushLargeScale(&parts, segment, i)
		}
	}
	return germanJoinParts(parts)
}

func germanDecimalWords(fraction string) string {
	zeros := len(fraction) - len(strings.TrimLeft(fraction, "0"))
	parts := make([]string, 0, zeros+1)
	for i := 0; i < zeros; i++ {
		parts = append(parts, "null")
	}
	if zeros < len(fraction) {
		parts = append(parts, germanIntegerWords(integerFromDigits(fraction[zeros:])))
	}
	return strings.Join(parts, " ")
}

func germanCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	var result strings.Builder
	if number.negative {
		result.WriteString("minus ")
	}
	result.WriteString(germanIntegerWords(number.integer))
	if number.hasFraction {
		result.WriteString(" komma ")
		result.WriteString(germanDecimalWords(number.fraction))
	}
	return result.String(), nil
}

func germanOrdinalSegment(n uint32) string {
	var result strings.Builder
	hundreds := n / 100
	if hundreds > 0 {
		if hundreds == 1 {
			result.WriteString("ein")
		} else {
			result.WriteString(germanOnes[hundreds])
		}
		result.WriteString("hundert")
	}
	ones, tens := n%10, (n/10)%10
	switch {
	case tens == 1:
		result.WriteString(germanOrdinalTeens[ones])
	case tens >= 2 && ones > 0:
		if ones == 1 {
			result.WriteString("ein")
		} else {
			result.WriteString(germanOnes[ones])
		}
		result.WriteString("und")
		result.WriteString(germanOrdinalTens[tens])
	case tens >= 2:
		result.WriteString(germanOrdinalTens[tens])
	case ones > 0:
		result.WriteString(germanOrdinalOnes[ones])
	case n > 0:
		result.WriteString("ste")
	}
	return result.String()
}

func germanOrdinalWords(value *big.Int) string {
	if value.IsUint64() {
		n := value.Uint64()
		if n < 1000 {
			return germanOrdinalSegment(uint32(n))
		}
		if n < 1_000_000 {
			result := germanThousandSegment(uint32(n/1000)) + "tausend"
			if remainder := uint32(n % 1000); remainder == 0 {
				return result + "ste"
			} else {
				return result + germanOrdinalSegment(remainder)
			}
		}
	}

	groups := splitGroups(value)
	lowest := 0
	for i, group := range groups {
		if group != 0 {
			lowest = i
			break
		}
	}
	parts := make([]germanPart, 0, len(groups)*2)
	for i := len(groups) - 1; i >= 0; i-- {
		segment := groups[i]
		if segment == 0 {
			continue
		}
		isLowest := i == lowest
		switch {
		case i == 0:
			parts = append(parts, germanPart{word: germanOrdinalSegment(segment)})
		case i == 1:
			word := germanThousandSegment(segment) + "tausend"
			if isLowest {
				word += "ste"
			}
			parts = append(parts, germanPart{word: word})
		case isLowest:
			word := ""
			if segment != 1 || len(parts) != 0 {
				word = germanThousandSegment(segment)
			}
			word += germanOrdinalScaleStems[i-1] + "ste"
			parts = append(parts, germanPart{word: word})
		default:
			germanPushLargeScale(&parts, segment, i)
		}
	}
	return germanJoinParts(parts)
}

func germanOrdinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	return germanOrdinalWords(number.integer), nil
}

func germanCountBeforeNoun(value *big.Int) string {
	if value.Sign() == 0 {
		return "null"
	}
	if value.IsUint64() {
		n := value.Uint64()
		if n < 1000 {
			return germanThousandSegment(uint32(n))
		}
		if n < 1_000_000 {
			return germanThousandSegment(uint32(n/1000)) + "tausend" + germanThousandSegment(uint32(n%1000))
		}
	}
	words := germanIntegerWords(value)
	if new(big.Int).Mod(value, big.NewInt(100)).Cmp(big.NewInt(1)) == 0 {
		return strings.TrimSuffix(words, "s")
	}
	return words
}

func germanCurrency(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "and", "currency"); err != nil {
		return "", err
	}
	useAnd, err := boolOption(options, "and", true)
	if err != nil {
		return "", err
	}
	code := currencyOption(options, "EUR")
	if code != "EUR" {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedCurrency, code)
	}

	minor := uint64(0)
	if number.hasFraction {
		digits := number.fraction
		if len(digits) > 2 {
			digits = digits[:2]
		}
		digits += strings.Repeat("0", 2-len(digits))
		minor = uint64(digits[0]-'0')*10 + uint64(digits[1]-'0')
	}
	var result strings.Builder
	if number.negative {
		result.WriteString("minus ")
	}
	if number.integer.Sign() != 0 || minor == 0 {
		result.WriteString(germanCountBeforeNoun(number.integer))
		result.WriteString(" Euro")
	}
	if minor > 0 {
		if number.integer.Sign() != 0 {
			if useAnd {
				result.WriteString(" und ")
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteString(germanCountBeforeNoun(new(big.Int).SetUint64(minor)))
		result.WriteString(" Cent")
	}
	return result.String(), nil
}
