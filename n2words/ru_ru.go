package n2words

import (
	"fmt"
	"math/big"
	"strings"
)

var russianOnesMasculine = [...]string{"", "один", "два", "три", "четыре", "пять", "шесть", "семь", "восемь", "девять"}
var russianOnesFeminine = [...]string{"", "одна", "две", "три", "четыре", "пять", "шесть", "семь", "восемь", "девять"}
var russianTeens = [...]string{"десять", "одиннадцать", "двенадцать", "тринадцать", "четырнадцать", "пятнадцать", "шестнадцать", "семнадцать", "восемнадцать", "девятнадцать"}
var russianTens = [...]string{"", "", "двадцать", "тридцать", "сорок", "пятьдесят", "шестьдесят", "семьдесят", "восемьдесят", "девяносто"}
var russianHundreds = [...]string{"", "сто", "двести", "триста", "четыреста", "пятьсот", "шестьсот", "семьсот", "восемьсот", "девятьсот"}
var russianScales = [...][3]string{
	{"тысяча", "тысячи", "тысяч"},
	{"миллион", "миллиона", "миллионов"},
	{"миллиард", "миллиарда", "миллиардов"},
	{"триллион", "триллиона", "триллионов"},
	{"квадриллион", "квадриллиона", "квадриллионов"},
	{"квинтиллион", "квинтиллиона", "квинтиллионов"},
	{"секстиллион", "секстиллиона", "секстиллионов"},
	{"септиллион", "септиллиона", "септиллионов"},
	{"октиллион", "октиллиона", "октиллионов"},
	{"нониллион", "нониллиона", "нониллионов"},
}
var russianOrdinalOnes = [...]string{"", "первый", "второй", "третий", "четвёртый", "пятый", "шестой", "седьмой", "восьмой", "девятый"}
var russianOrdinalTeens = [...]string{"десятый", "одиннадцатый", "двенадцатый", "тринадцатый", "четырнадцатый", "пятнадцатый", "шестнадцатый", "семнадцатый", "восемнадцатый", "девятнадцатый"}
var russianOrdinalTens = [...]string{"", "", "двадцатый", "тридцатый", "сороковой", "пятидесятый", "шестидесятый", "семидесятый", "восьмидесятый", "девяностый"}
var russianOrdinalHundreds = [...]string{"", "сотый", "двухсотый", "трёхсотый", "четырёхсотый", "пятисотый", "шестисотый", "семисотый", "восьмисотый", "девятисотый"}
var russianOrdinalScales = [...]string{"тысячный", "миллионный", "миллиардный", "триллионный", "квадриллионный", "квинтиллионный", "секстиллионный", "септиллионный", "октиллионный", "нониллионный"}
var russianThousandPrefixes = [...]string{"", "", "двух", "трёх", "четырёх", "пяти", "шести", "семи", "восьми", "девяти"}

var russianBackend = languageBackend{
	code:                "ru-RU",
	cardinalMaxExponent: 33,
	ordinalMaxExponent:  33,
	currencyMaxExponent: 33,
	defaultCurrency:     russianDefaultCurrency,
	cardinal:            russianCardinal,
	ordinal:             russianOrdinal,
	currency:            russianCurrency,
}

const russianDefaultCurrency = "RUB"

func init() { registerBackend(russianBackend) }

func russianPluralIndex(n uint32) int {
	lastTwo := n % 100
	if lastTwo >= 11 && lastTwo <= 19 {
		return 2
	}
	switch n % 10 {
	case 1:
		return 0
	case 2, 3, 4:
		return 1
	default:
		return 2
	}
}

func russianPluralIndexBig(n *big.Int) int {
	return russianPluralIndex(uint32(new(big.Int).Mod(n, big.NewInt(100)).Uint64())) // #nosec G115 -- modulo 100 fits in uint32
}

func russianSegment(n uint32, feminine bool) string {
	if n == 0 {
		return ""
	}
	ones := &russianOnesMasculine
	if feminine {
		ones = &russianOnesFeminine
	}
	parts := make([]string, 0, 3)
	if h := n / 100; h > 0 {
		parts = append(parts, russianHundreds[h])
	}
	tens, unit := (n/10)%10, n%10
	switch {
	case tens == 1:
		parts = append(parts, russianTeens[unit])
	case tens > 1:
		parts = append(parts, russianTens[tens])
		if unit > 0 {
			parts = append(parts, ones[unit])
		}
	case unit > 0:
		parts = append(parts, ones[unit])
	}
	return strings.Join(parts, " ")
}

func russianIntegerWords(n *big.Int, feminine bool) string {
	if n.Sign() == 0 {
		return "ноль"
	}
	groups := splitGroups(n)
	var parts []string
	for i := len(groups) - 1; i >= 0; i-- {
		group := groups[i]
		if group == 0 {
			continue
		}
		groupFeminine := feminine && i == 0 || i == 1
		word := russianSegment(group, groupFeminine)
		if i > 0 {
			forms := russianScales[i-1]
			word += " " + forms[russianPluralIndex(group)]
		}
		parts = append(parts, word)
	}
	return strings.Join(parts, " ")
}

func russianDecimalWords(digits string, feminine bool) string {
	zeros := 0
	for zeros < len(digits) && digits[zeros] == '0' {
		zeros++
	}
	parts := make([]string, 0, zeros+1)
	for i := 0; i < zeros; i++ {
		parts = append(parts, "ноль")
	}
	if zeros < len(digits) {
		parts = append(parts, russianIntegerWords(integerFromDigits(digits[zeros:]), feminine))
	}
	return strings.Join(parts, " ")
}

func russianCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "gender"); err != nil {
		return "", err
	}
	gender := strings.ToLower(strings.TrimSpace(options["gender"]))
	if gender == "" {
		gender = "masculine"
	}
	if gender != "masculine" && gender != "feminine" {
		return "", fmt.Errorf("%w: gender must be masculine or feminine, got %q", ErrInvalidOption, options["gender"])
	}
	feminine := gender == "feminine"
	var result strings.Builder
	if number.negative {
		result.WriteString("минус ")
	}
	result.WriteString(russianIntegerWords(number.integer, feminine))
	if number.hasFraction {
		result.WriteString(" запятая ")
		result.WriteString(russianDecimalWords(number.fraction, feminine))
	}
	return result.String(), nil
}

func russianOrdinalTensOnes(n uint32) string {
	ones, tens := n%10, n/10
	switch {
	case tens == 0:
		return russianOrdinalOnes[ones]
	case tens == 1:
		return russianOrdinalTeens[ones]
	case ones == 0:
		return russianOrdinalTens[tens]
	default:
		return russianTens[tens] + " " + russianOrdinalOnes[ones]
	}
}

func russianOrdinalSegment(n uint32) string {
	if n < 100 {
		return russianOrdinalTensOnes(n)
	}
	hundreds, remainder := n/100, n%100
	if remainder == 0 {
		return russianOrdinalHundreds[hundreds]
	}
	return russianHundreds[hundreds] + " " + russianOrdinalTensOnes(remainder)
}

func russianOrdinal(number decimalNumber, _ Options) (string, error) {
	n := number.integer
	groups := splitGroups(n)
	if len(groups) == 1 {
		return russianOrdinalSegment(groups[0]), nil
	}
	if len(groups) == 2 {
		thousands, remainder := groups[1], groups[0]
		if remainder == 0 {
			switch {
			case thousands == 1:
				return russianOrdinalScales[0], nil
			case thousands <= 9:
				return russianThousandPrefixes[thousands] + russianOrdinalScales[0], nil
			default:
				return russianSegment(thousands, true) + " " + russianOrdinalScales[0], nil
			}
		}
		return russianSegment(thousands, true) + " " + russianScales[0][russianPluralIndex(thousands)] + " " + russianOrdinalSegment(remainder), nil
	}
	lowest := 0
	for i, group := range groups {
		if group != 0 {
			lowest = i
			break
		}
	}
	var parts []string
	for i := len(groups) - 1; i >= 0; i-- {
		group := groups[i]
		if group == 0 {
			continue
		}
		gender := i == 1
		//nolint:staticcheck // i is compared with both 0 and lowest, so a tagged switch would obscure the logic.
		if i == 0 {
			parts = append(parts, russianOrdinalSegment(group))
		} else if i == lowest {
			if group == 1 {
				parts = append(parts, russianOrdinalScales[i-1])
			} else {
				parts = append(parts, russianSegment(group, gender)+" "+russianOrdinalScales[i-1])
			}
		} else {
			parts = append(parts, russianSegment(group, gender)+" "+russianScales[i-1][russianPluralIndex(group)])
		}
	}
	return strings.Join(parts, " "), nil
}

func russianCurrency(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "and", "currency"); err != nil {
		return "", err
	}
	code := currencyOption(options, russianDefaultCurrency)
	if code != "RUB" {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedCurrency, code)
	}
	useAnd, err := boolOption(options, "and", true)
	if err != nil {
		return "", err
	}
	minor := currencyMinor(number, 2)
	var result strings.Builder
	if number.negative {
		result.WriteString("минус ")
	}
	if number.integer.Sign() != 0 || minor == 0 {
		result.WriteString(russianIntegerWords(number.integer, false))
		result.WriteByte(' ')
		result.WriteString([]string{"рубль", "рубля", "рублей"}[russianPluralIndexBig(number.integer)])
	}
	if minor > 0 {
		if number.integer.Sign() != 0 {
			if useAnd {
				result.WriteString(" и ")
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteString(russianIntegerWords(new(big.Int).SetUint64(minor), true))
		result.WriteByte(' ')
		result.WriteString([]string{"копейка", "копейки", "копеек"}[russianPluralIndex(uint32(minor))]) // #nosec G115 -- minor has exactly two currency digits
	}
	return result.String(), nil
}
