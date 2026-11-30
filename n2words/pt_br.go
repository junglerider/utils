package n2words

import (
	"fmt"
	"math/big"
	"strings"
)

var portugueseBROnes = [...]string{"", "um", "dois", "três", "quatro", "cinco", "seis", "sete", "oito", "nove"}
var portugueseBRTeens = [...]string{"dez", "onze", "doze", "treze", "quatorze", "quinze", "dezesseis", "dezessete", "dezoito", "dezenove"}
var portugueseBRTens = [...]string{"", "", "vinte", "trinta", "quarenta", "cinquenta", "sessenta", "setenta", "oitenta", "noventa"}
var portugueseBRHundreds = [...]string{"", "cento", "duzentos", "trezentos", "quatrocentos", "quinhentos", "seiscentos", "setecentos", "oitocentos", "novecentos"}
var portugueseBROrdinalOnes = [...]string{"", "primeiro", "segundo", "terceiro", "quarto", "quinto", "sexto", "sétimo", "oitavo", "nono"}
var portugueseBROrdinalTeens = [...]string{"décimo", "décimo primeiro", "décimo segundo", "décimo terceiro", "décimo quarto", "décimo quinto", "décimo sexto", "décimo sétimo", "décimo oitavo", "décimo nono"}
var portugueseBROrdinalTens = [...]string{"", "", "vigésimo", "trigésimo", "quadragésimo", "quinquagésimo", "sexagésimo", "septuagésimo", "octogésimo", "nonagésimo"}
var portugueseBROrdinalHundreds = [...]string{"", "centésimo", "ducentésimo", "tricentésimo", "quadringentésimo", "quingentésimo", "sexcentésimo", "septingentésimo", "octingentésimo", "nongentésimo"}
var portugueseBRScaleSingular = [...]string{"", "mil", "milhão", "bilhão", "trilhão", "quatrilhão", "quintilhão", "sextilhão", "setilhão"}
var portugueseBRScalePlural = [...]string{"", "mil", "milhões", "bilhões", "trilhões", "quatrilhões", "quintilhões", "sextilhões", "setilhões"}
var portugueseBROrdinalScales = [...]string{"", "milésimo", "milionésimo", "bilionésimo", "trilionésimo", "quatrilionésimo", "quintilionésimo", "sextilionésimo"}

const portugueseBRDefaultCurrency = "BRL"

var portugueseBRBackend = languageBackend{
	code:                "pt-BR",
	cardinalMaxExponent: 27,
	ordinalMaxExponent:  24,
	currencyMaxExponent: 27,
	defaultCurrency:     portugueseBRDefaultCurrency,
	cardinal:            portugueseBRCardinal,
	ordinal:             portugueseBROrdinal,
	currency:            portugueseBRCurrency,
}

func init() { registerBackend(portugueseBRBackend) }

type portugueseSegment struct {
	word              string
	exactHundred      bool
	startsWithHundred bool
}

func (s portugueseSegment) takesE() bool {
	return !s.startsWithHundred || s.exactHundred
}

func buildPortugueseBRSegment(n uint32) portugueseSegment {
	if n == 0 {
		return portugueseSegment{}
	}
	if n == 100 {
		return portugueseSegment{word: "cem", exactHundred: true, startsWithHundred: true}
	}
	ones, tens, hundreds := n%10, (n/10)%10, n/100
	hundredWord := ""
	if hundreds > 0 {
		hundredWord = portugueseBRHundreds[hundreds]
	}
	var tensOnes string
	switch {
	case tens == 1:
		tensOnes = portugueseBRTeens[ones]
	case tens >= 2:
		if ones > 0 {
			tensOnes = portugueseBRTens[tens] + " e " + portugueseBROnes[ones]
		} else {
			tensOnes = portugueseBRTens[tens]
		}
	case ones > 0:
		tensOnes = portugueseBROnes[ones]
	}
	word := hundredWord
	if tensOnes != "" {
		if word != "" {
			word += " e "
		}
		word += tensOnes
	}
	return portugueseSegment{
		word:              word,
		exactHundred:      hundreds > 0 && tens == 0 && ones == 0,
		startsWithHundred: n >= 100,
	}
}

func portugueseBRGroup(n uint32) string {
	if n < 1000 {
		return buildPortugueseBRSegment(n).word
	}
	thousands, remainder := n/1000, n%1000
	result := "mil"
	if thousands > 1 {
		result = buildPortugueseBRSegment(thousands).word + " mil"
	}
	if remainder > 0 {
		segment := buildPortugueseBRSegment(remainder)
		join := " "
		if segment.takesE() {
			join = " e "
		}
		result += join + segment.word
	}
	return result
}

func portugueseBRIntegerWords(n *big.Int) string {
	if n.Sign() == 0 {
		return "zero"
	}
	if n.IsUint64() && n.Uint64() < 1_000_000 {
		return portugueseBRGroup(uint32(n.Uint64())) // #nosec G115 -- n is below 1,000,000
	}
	groups := splitGroups(n)
	first := 0
	for i, g := range groups {
		if g != 0 {
			first = i
			break
		}
	}
	var result strings.Builder
	previousWasScale := false
	for i := len(groups) - 1; i >= 0; i-- {
		group := groups[i]
		if group == 0 {
			continue
		}
		segment := buildPortugueseBRSegment(group)
		if result.Len() > 0 && i == first && previousWasScale && segment.takesE() {
			result.WriteString(" e")
		}
		if result.Len() > 0 {
			result.WriteByte(' ')
		}
		switch {
		case i == 0:
			result.WriteString(segment.word)
			previousWasScale = false
		case i == 1:
			if group != 1 {
				result.WriteString(segment.word + " ")
			}
			result.WriteString("mil")
			previousWasScale = true
		case group == 1:
			result.WriteString("um " + portugueseBRScaleSingular[i])
			previousWasScale = true
		default:
			result.WriteString(segment.word + " " + portugueseBRScalePlural[i])
			previousWasScale = true
		}
	}
	return result.String()
}

func portugueseDecimalWords(digits string, toWords func(*big.Int) string) string {
	zeros := 0
	for zeros < len(digits) && digits[zeros] == '0' {
		zeros++
	}
	parts := make([]string, 0, zeros+1)
	for i := 0; i < zeros; i++ {
		parts = append(parts, "zero")
	}
	if zeros < len(digits) {
		parts = append(parts, toWords(integerFromDigits(digits[zeros:])))
	}
	return strings.Join(parts, " ")
}

func portugueseBRCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	var result strings.Builder
	if number.negative {
		result.WriteString("menos ")
	}
	result.WriteString(portugueseBRIntegerWords(number.integer))
	if number.hasFraction {
		result.WriteString(" vírgula ")
		result.WriteString(portugueseDecimalWords(number.fraction, portugueseBRIntegerWords))
	}
	return result.String(), nil
}

func portugueseBROrdinalSegment(n uint32) string {
	if n == 0 {
		return ""
	}
	ones, tens, hundreds := n%10, (n/10)%10, n/100
	var parts []string
	if hundreds > 0 {
		parts = append(parts, portugueseBROrdinalHundreds[hundreds])
	}
	switch {
	case tens == 1:
		parts = append(parts, portugueseBROrdinalTeens[ones])
	case tens >= 2:
		parts = append(parts, portugueseBROrdinalTens[tens])
		if ones > 0 {
			parts = append(parts, portugueseBROrdinalOnes[ones])
		}
	case ones > 0:
		parts = append(parts, portugueseBROrdinalOnes[ones])
	}
	return strings.Join(parts, " ")
}

func portugueseBROrdinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	n := number.integer
	groups := splitGroups(n)
	if len(groups) == 1 && groups[0] < 1000 {
		return portugueseBROrdinalSegment(groups[0]), nil
	}
	lowest := 0
	for i, group := range groups {
		if group != 0 {
			lowest = i
			break
		}
	}
	top := len(groups) - 1
	first := groups[top]
	if top == lowest {
		if first == 1 {
			return portugueseBROrdinalScales[top], nil
		}
		return portugueseBROrdinalSegment(first) + " " + portugueseBROrdinalScales[top], nil
	}
	result := portugueseBROrdinalScales[top]
	if first != 1 {
		result = portugueseBROrdinalSegment(first) + " " + result
	}
	for i := top - 1; i >= 0; i-- {
		group := groups[i]
		if group == 0 {
			continue
		}
		switch {
		case i == 0:
			result += " " + portugueseBROrdinalSegment(group)
		case group == 1:
			result += " " + portugueseBROrdinalScales[i]
		default:
			result += " " + portugueseBROrdinalSegment(group) + " " + portugueseBROrdinalScales[i]
		}
	}
	return result, nil
}

type portugueseCurrencyWords struct {
	majorOne, majorMany string
	minorOne, minorMany string
	digits              int
	hasMinor            bool
}

var portugueseBRCurrencies = map[string]portugueseCurrencyWords{
	"BRL": {"real", "reais", "centavo", "centavos", 2, true},
	"USD": {"dólar", "dólares", "centavo", "centavos", 2, true},
	"EUR": {"euro", "euros", "centavo", "centavos", 2, true},
	"GBP": {"libra", "libras", "pêni", "pence", 2, true},
	"JPY": {"iene", "ienes", "", "", 2, false},
}

func portugueseBRCurrency(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "and", "currency"); err != nil {
		return "", err
	}
	useAnd, err := boolOption(options, "and", true)
	if err != nil {
		return "", err
	}
	code := currencyOption(options, portugueseBRDefaultCurrency)
	vocab, ok := portugueseBRCurrencies[code]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedCurrency, code)
	}
	minor := currencyMinor(number, vocab.digits)
	if !vocab.hasMinor && minor != 0 {
		return "", fmt.Errorf("%w: %s has no minor unit", ErrInvalidOption, code)
	}
	var result strings.Builder
	if number.negative {
		result.WriteString("menos ")
	}
	if number.integer.Sign() != 0 || minor == 0 {
		if number.integer.Sign() == 0 {
			result.WriteString("zero ")
		} else {
			result.WriteString(portugueseBRIntegerWords(number.integer))
			result.WriteByte(' ')
			if isPortugueseRoundMillion(number.integer) {
				result.WriteString("de ")
			}
		}
		if number.integer.Cmp(big.NewInt(1)) == 0 {
			result.WriteString(vocab.majorOne)
		} else {
			result.WriteString(vocab.majorMany)
		}
	}
	if minor > 0 {
		if number.integer.Sign() != 0 {
			if useAnd {
				result.WriteString(" e ")
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteString(portugueseBRIntegerWords(new(big.Int).SetUint64(minor)))
		result.WriteByte(' ')
		if minor == 1 {
			result.WriteString(vocab.minorOne)
		} else {
			result.WriteString(vocab.minorMany)
		}
	}
	return result.String(), nil
}

func isPortugueseRoundMillion(n *big.Int) bool {
	return n.Cmp(big.NewInt(1_000_000)) >= 0 && new(big.Int).Mod(n, big.NewInt(1_000_000)).Sign() == 0
}

func currencyMinor(number decimalNumber, digits int) uint64 {
	if digits == 0 || !number.hasFraction {
		return 0
	}
	fraction := number.fraction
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
