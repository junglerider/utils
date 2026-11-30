package n2words

import (
	"fmt"
	"math/big"
	"strings"
)

var italianITBackend = languageBackend{
	code:                "it-IT",
	cardinalMaxExponent: 66,
	ordinalMaxExponent:  66,
	currencyMaxExponent: 66,
	defaultCurrency:     "EUR",
	cardinal:            italianITCardinal,
	ordinal:             italianITOrdinal,
	currency:            italianITCurrency,
}

func init() {
	registerBackend(italianITBackend)
}

var (
	itOnes = [...]string{
		"zero", "uno", "due", "tre", "quattro", "cinque", "sei", "sette", "otto", "nove",
	}
	itTeens = [...]string{
		"dieci", "undici", "dodici", "tredici", "quattordici",
		"quindici", "sedici", "diciassette", "diciotto", "diciannove",
	}
	itTens = [...]string{
		"", "", "venti", "trenta", "quaranta", "cinquanta",
		"sessanta", "settanta", "ottanta", "novanta",
	}
	itHundreds = [...]string{
		"", "cento", "duecento", "trecento", "quattrocento",
		"cinquecento", "seicento", "settecento", "ottocento", "novecento",
	}
	itScalePrefixes = [...]string{
		"m", "b", "tr", "quadr", "quint", "sest", "sett", "ott", "nov", "dec",
	}
	itOrdinalSmall = [...]string{
		"", "primo", "secondo", "terzo", "quarto", "quinto",
		"sesto", "settimo", "ottavo", "nono", "decimo",
	}
)

func italianITCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	var result strings.Builder
	if number.negative {
		result.WriteString("meno ")
	}
	result.WriteString(itIntegerWords(number.integer))
	if number.hasFraction {
		result.WriteString(" virgola ")
		result.WriteString(itDecimalWords(number.fraction))
	}
	return result.String(), nil
}

func itIntegerWords(number *big.Int) string {
	if number.Sign() == 0 {
		return "zero"
	}
	if number.IsUint64() && number.Uint64() < 1_000_000 {
		value := uint32(number.Uint64()) // #nosec G115 -- number is below 1,000,000
		if value < 1000 {
			return itBuildSegment(value, false)
		}
		thousands, remainder := value/1000, value%1000
		result := itBuildThousands(thousands)
		if remainder == 3 {
			result += "tré"
		} else if remainder > 0 {
			result += itBuildSegment(remainder, false)
		}
		return result
	}

	groups := splitGroups(number)
	parts := make([]string, 0, len(groups))
	for index := len(groups) - 1; index >= 0; index-- {
		group := groups[index]
		if group == 0 {
			continue
		}
		switch index {
		case 0:
			parts = append(parts, itBuildSegment(group, false))
		case 1:
			parts = append(parts, itBuildThousands(group))
		default:
			scale := itScaleWord(index, group > 1)
			if group == 1 {
				parts = append(parts, "un "+scale)
			} else {
				parts = append(parts, itBuildSegment(group, false)+" "+scale)
			}
		}
	}
	if groups[0] != 0 && len(parts) > 1 {
		return strings.Join(parts[:len(parts)-1], " ") + " e " + parts[len(parts)-1]
	}
	return strings.Join(parts, " ")
}

func itBuildSegment(number uint32, accentStandaloneThree bool) string {
	if number == 0 {
		return ""
	}
	if number < 100 {
		return itBuildBelowHundred(number, accentStandaloneThree)
	}

	hundreds := number / 100
	remainder := number % 100
	prefix := itHundreds[hundreds]
	if remainder == 8 || remainder >= 80 && remainder < 90 {
		prefix = strings.TrimSuffix(prefix, "o")
	}
	if remainder == 0 {
		return prefix
	}
	return prefix + itBuildBelowHundred(remainder, remainder == 3)
}

func itBuildBelowHundred(number uint32, accentThree bool) string {
	if number < 10 {
		if number == 3 && accentThree {
			return "tré"
		}
		return itOnes[number]
	}
	if number < 20 {
		return itTeens[number-10]
	}
	tens, ones := number/10, number%10
	if ones == 0 {
		return itTens[tens]
	}
	stem := strings.TrimSuffix(itTens[tens], "i")
	switch ones {
	case 1:
		return stem + "uno"
	case 3:
		return itTens[tens] + "tré"
	case 8:
		return stem + "otto"
	default:
		return stem + itOnes[ones]
	}
}

func itBuildThousands(number uint32) string {
	if number == 1 {
		return "mille"
	}
	prefix := itBuildSegment(number, false)
	prefix = strings.ReplaceAll(prefix, "é", "e")
	return prefix + "mila"
}

func itScaleWord(index int, plural bool) string {
	prefix := itScalePrefixes[(index-2)/2]
	switch {
	case index%2 == 0 && plural:
		return prefix + "ilioni"
	case index%2 == 0:
		return prefix + "ilione"
	case plural:
		return prefix + "iliardi"
	default:
		return prefix + "iliardo"
	}
}

func itDecimalWords(value string) string {
	leadingZeros := len(value) - len(strings.TrimLeft(value, "0"))
	parts := make([]string, 0, leadingZeros+1)
	for range leadingZeros {
		parts = append(parts, "zero")
	}
	if leadingZeros < len(value) {
		parts = append(parts, itIntegerWords(integerFromDigits(value[leadingZeros:])))
	}
	return strings.Join(parts, " ")
}

func italianITOrdinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	if number.integer.IsUint64() && number.integer.Uint64() <= 10 {
		return itOrdinalSmall[number.integer.Uint64()], nil
	}
	million := big.NewInt(1_000_000)
	if new(big.Int).Mod(new(big.Int).Set(number.integer), million).Sign() == 0 &&
		number.integer.Cmp(million) >= 0 {
		return itScaleOrdinal(number.integer), nil
	}
	return itCardinalToOrdinal(itIntegerWords(number.integer)), nil
}

func itCardinalToOrdinal(cardinal string) string {
	switch {
	case strings.HasSuffix(cardinal, "tré"):
		return strings.TrimSuffix(cardinal, "tré") + "treesimo"
	case strings.HasSuffix(cardinal, "sei"):
		return cardinal + "esimo"
	case strings.HasSuffix(cardinal, "mila"):
		return strings.TrimSuffix(cardinal, "mila") + "millesimo"
	case strings.HasSuffix(cardinal, "mille"):
		return strings.TrimSuffix(cardinal, "mille") + "millesimo"
	case strings.HasSuffix(cardinal, "e"), strings.HasSuffix(cardinal, "o"), strings.HasSuffix(cardinal, "a"), strings.HasSuffix(cardinal, "i"):
		return cardinal[:len(cardinal)-1] + "esimo"
	default:
		return cardinal + "esimo"
	}
}

func itScaleOrdinal(number *big.Int) string {
	groups := splitGroups(number)
	lowestScale := -1
	for index := 2; index < len(groups); index++ {
		if groups[index] != 0 {
			lowestScale = index
			break
		}
	}

	parts := make([]string, 0, len(groups))
	for index := len(groups) - 1; index > lowestScale; index-- {
		group := groups[index]
		if group == 0 {
			continue
		}
		scale := itScaleWord(index, group > 1)
		if group == 1 {
			parts = append(parts, "un "+scale)
		} else {
			parts = append(parts, itBuildSegment(group, false)+" "+scale)
		}
	}

	group := groups[lowestScale]
	scale := itScaleWord(lowestScale, false)
	scale = strings.TrimSuffix(scale, "e")
	scale = strings.TrimSuffix(scale, "o") + "esimo"
	if group > 1 {
		parts = append(parts, strings.ReplaceAll(itBuildSegment(group, false), "é", "e")+scale)
	} else {
		parts = append(parts, scale)
	}
	return strings.Join(parts, " ")
}

func italianITCurrency(number decimalNumber, options Options) (string, error) {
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
	minor := europeanCurrencyMinorUnits(number, 2)

	var result strings.Builder
	if number.negative {
		result.WriteString("meno ")
	}
	if number.integer.Sign() != 0 || minor == 0 {
		major := itIntegerWords(number.integer)
		if number.integer.Cmp(big.NewInt(1)) == 0 {
			major = "un"
		}
		result.WriteString(major)
		if itIsRoundMillion(number.integer) {
			result.WriteString(" di euro")
		} else {
			result.WriteString(" euro")
		}
	}
	if minor > 0 {
		if number.integer.Sign() > 0 {
			if useAnd {
				result.WriteString(" e ")
			} else {
				result.WriteByte(' ')
			}
		}
		if minor == 1 {
			result.WriteString("un centesimo")
		} else {
			result.WriteString(itIntegerWords(new(big.Int).SetUint64(minor)))
			result.WriteString(" centesimi")
		}
	}
	return result.String(), nil
}

func itIsRoundMillion(number *big.Int) bool {
	million := big.NewInt(1_000_000)
	return number.Cmp(million) >= 0 &&
		new(big.Int).Mod(new(big.Int).Set(number), million).Sign() == 0
}
