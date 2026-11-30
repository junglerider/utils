package n2words

import (
	"fmt"
	"math/big"
	"strings"
)

var frenchFRBackend = languageBackend{
	code:                "fr-FR",
	cardinalMaxExponent: 30,
	ordinalMaxExponent:  30,
	currencyMaxExponent: 30,
	defaultCurrency:     "EUR",
	cardinal:            frenchFRCardinal,
	ordinal:             frenchFROrdinal,
	currency:            frenchFRCurrency,
}

func init() {
	registerBackend(frenchFRBackend)
}

var (
	frOnes           = [...]string{"", "un", "deux", "trois", "quatre", "cinq", "six", "sept", "huit", "neuf"}
	frTeens          = [...]string{"dix", "onze", "douze", "treize", "quatorze", "quinze", "seize", "dix-sept", "dix-huit", "dix-neuf"}
	frTens           = [...]string{"", "", "vingt", "trente", "quarante", "cinquante", "soixante"}
	frScales         = [...]string{"", "mille", "million", "milliard", "billion", "billiard", "trillion", "trilliard", "quadrillion", "quadrilliard"}
	frOrdinalPlurals = [...]string{"cents", "vingts", "millions", "milliards", "billions", "billiards", "trillions", "trilliards", "quadrillions", "quadrilliards"}
)

type frSegment struct {
	word           string
	endsWithCents  bool
	endsWithVingts bool
}

func frBuildSegment(n uint32) frSegment {
	if n == 0 {
		return frSegment{}
	}
	tensOnes, hundreds := n%100, int(n/100)
	var parts []string
	var endsWithCents, endsWithVingts bool
	if hundreds > 0 {
		switch {
		case hundreds == 1:
			parts = append(parts, "cent")
		case tensOnes == 0:
			parts = append(parts, frOnes[hundreds]+" cents")
			endsWithCents = true
		default:
			parts = append(parts, frOnes[hundreds]+" cent")
		}
	}
	switch {
	case tensOnes == 0:
	case tensOnes < 10:
		parts = append(parts, frOnes[tensOnes])
	case tensOnes < 20:
		parts = append(parts, frTeens[tensOnes-10])
	case tensOnes < 70:
		t, o := int(tensOnes/10), tensOnes%10
		switch o {
		case 0:
			parts = append(parts, frTens[t])
		case 1:
			parts = append(parts, frTens[t]+" et un")
		default:
			parts = append(parts, frTens[t]+"-"+frOnes[o])
		}
	case tensOnes < 80:
		remainder := tensOnes - 60
		if remainder == 11 {
			parts = append(parts, "soixante et onze")
		} else {
			parts = append(parts, "soixante-"+frTeens[remainder-10])
		}
	case tensOnes == 80:
		parts = append(parts, "quatre-vingts")
		endsWithVingts = true
	default:
		remainder := tensOnes - 80
		if remainder < 10 {
			parts = append(parts, "quatre-vingt-"+frOnes[remainder])
		} else {
			parts = append(parts, "quatre-vingt-"+frTeens[remainder-10])
		}
	}
	return frSegment{
		word:           strings.Join(parts, " "),
		endsWithCents:  endsWithCents,
		endsWithVingts: endsWithVingts,
	}
}

func frStripPluralBeforeMille(segment frSegment) string {
	if segment.endsWithCents || segment.endsWithVingts {
		return strings.TrimSuffix(segment.word, "s")
	}
	return segment.word
}

func frScaleWord(index int, segment uint32) string {
	if index == 1 {
		return "mille"
	}
	if index < 2 || index >= len(frScales) {
		return ""
	}
	word := frScales[index]
	if segment > 1 {
		word += "s"
	}
	return word
}

func frHyphenate(value string, withHyphen bool) string {
	if withHyphen {
		return strings.ReplaceAll(value, " ", "-")
	}
	return value
}

func frIntegerWords(n *big.Int, withHyphen, hundredPairing bool) string {
	if n.Sign() == 0 {
		return "zéro"
	}
	if n.IsUint64() {
		small := n.Uint64()
		if small < 1000 {
			return frHyphenate(frBuildSegment(uint32(small)).word, withHyphen)
		}
		if hundredPairing && small >= 1100 && small <= 1999 {
			num := uint32(small)
			tensOnes := num % 100
			result := frTeens[num/100-10] + " cent"
			if tensOnes == 0 {
				result += "s"
			} else {
				result += " " + frBuildSegment(tensOnes).word
			}
			return frHyphenate(result, withHyphen)
		}
		if small < 1_000_000 {
			thousands, remainder := uint32(small/1000), uint32(small%1000)
			sep := " "
			if withHyphen {
				sep = "-"
			}
			var result string
			if thousands == 1 {
				result = "mille"
			} else {
				result = frStripPluralBeforeMille(frBuildSegment(thousands)) + sep + "mille"
			}
			if remainder > 0 {
				result += sep + frBuildSegment(remainder).word
			}
			return frHyphenate(result, withHyphen)
		}
	}
	groups := splitGroups(n)
	var parts []string
	for index := len(groups) - 1; index >= 0; index-- {
		segment := groups[index]
		if segment == 0 {
			continue
		}
		built := frBuildSegment(segment)
		switch index {
		case 0:
			parts = append(parts, built.word)
		case 1:
			if segment == 1 {
				parts = append(parts, "mille")
			} else {
				parts = append(parts, frStripPluralBeforeMille(built), frScaleWord(index, segment))
			}
		default:
			parts = append(parts, built.word, frScaleWord(index, segment))
		}
	}
	separator := " "
	if withHyphen {
		separator = "-"
	}
	return frHyphenate(strings.Join(parts, separator), withHyphen)
}

func frenchFRCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "with_hyphen_separator", "hundred_pairing"); err != nil {
		return "", err
	}
	withHyphen, err := boolOption(options, "with_hyphen_separator", false)
	if err != nil {
		return "", err
	}
	hundredPairing, err := boolOption(options, "hundred_pairing", false)
	if err != nil {
		return "", err
	}
	separator := " "
	if withHyphen {
		separator = "-"
	}
	var result strings.Builder
	if number.negative {
		result.WriteString("moins")
		result.WriteString(separator)
	}
	result.WriteString(frIntegerWords(number.integer, withHyphen, hundredPairing))
	if number.hasFraction {
		result.WriteString(separator)
		result.WriteString("virgule")
		result.WriteString(separator)
		result.WriteString(frDecimalWords(number.fraction, withHyphen))
	}
	return result.String(), nil
}

func frDecimalWords(value string, withHyphen bool) string {
	separator := " "
	if withHyphen {
		separator = "-"
	}
	zeros := len(value) - len(strings.TrimLeft(value, "0"))
	parts := make([]string, 0, zeros+1)
	for i := 0; i < zeros; i++ {
		parts = append(parts, "zéro")
	}
	if zeros < len(value) {
		parts = append(parts, frIntegerWords(integerFromDigits(value[zeros:]), withHyphen, false))
	}
	return strings.Join(parts, separator)
}

func frCardinalToOrdinal(cardinal string) string {
	switch {
	case strings.HasSuffix(cardinal, "cinq"):
		return cardinal + "u" + "ième"
	case strings.HasSuffix(cardinal, "neuf"):
		return cardinal[:len(cardinal)-1] + "v" + "ième"
	}
	for _, plural := range frOrdinalPlurals {
		if strings.HasSuffix(cardinal, plural) {
			return cardinal[:len(cardinal)-1] + "ième"
		}
	}
	if strings.HasSuffix(cardinal, "e") {
		return strings.TrimSuffix(cardinal, "e") + "ième"
	}
	return cardinal + "ième"
}

func frenchFROrdinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	if number.integer.Cmp(big.NewInt(1)) == 0 {
		return "premier", nil
	}
	cardinal := frIntegerWords(number.integer, false, false)
	if rest, ok := strings.CutPrefix(cardinal, "un "); ok && !strings.Contains(rest, " ") {
		return frCardinalToOrdinal(rest), nil
	}
	return frCardinalToOrdinal(cardinal), nil
}

type frCurrencyWords struct {
	majorSingular, majorPlural string
	minorSingular, minorPlural string
	minorDigits                int
}

var frenchFRCurrencies = map[string]frCurrencyWords{
	"EUR": {"euro", "euros", "centime", "centimes", 2},
	"TND": {"dinar", "dinars", "millime", "millimes", 3},
	"MAD": {"dirham", "dirhams", "centime", "centimes", 2},
}

func frenchFRCurrency(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "and", "currency"); err != nil {
		return "", err
	}
	useAnd, err := boolOption(options, "and", true)
	if err != nil {
		return "", err
	}
	code := currencyOption(options, "EUR")
	words, ok := frenchFRCurrencies[code]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedCurrency, code)
	}
	minor := europeanCurrencyMinorUnits(number, words.minorDigits)
	var result strings.Builder
	if number.negative {
		result.WriteString("moins ")
	}
	if number.integer.Sign() != 0 || minor == 0 {
		result.WriteString(frIntegerWords(number.integer, false, false))
		unit := words.majorPlural
		if number.integer.Cmp(big.NewInt(1)) <= 0 {
			unit = words.majorSingular
		}
		if frIsRoundMillion(number.integer) {
			if strings.ContainsRune("aeiouéèê", rune(unit[0])) {
				result.WriteString(" d'")
			} else {
				result.WriteString(" de ")
			}
		} else {
			result.WriteByte(' ')
		}
		result.WriteString(unit)
	}
	if minor > 0 {
		if number.integer.Sign() != 0 {
			if useAnd {
				result.WriteString(" et ")
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteString(frIntegerWords(new(big.Int).SetUint64(minor), false, false))
		result.WriteByte(' ')
		if minor == 1 {
			result.WriteString(words.minorSingular)
		} else {
			result.WriteString(words.minorPlural)
		}
	}
	return result.String(), nil
}

func frIsRoundMillion(n *big.Int) bool {
	if n.Cmp(big.NewInt(1_000_000)) < 0 {
		return false
	}
	return new(big.Int).Mod(new(big.Int).Set(n), big.NewInt(1_000_000)).Sign() == 0
}
