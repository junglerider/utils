package n2words

import (
	"fmt"
	"math/big"
	"strings"
)

var spanishESBackend = languageBackend{
	code:                "es-ES",
	cardinalMaxExponent: 30,
	ordinalMaxExponent:  9,
	currencyMaxExponent: 30,
	defaultCurrency:     "EUR",
	cardinal:            spanishESCardinal,
	ordinal:             spanishESOrdinal,
	currency:            spanishESCurrency,
}

func init() {
	registerBackend(spanishESBackend)
}

var (
	esOnesMasc         = [...]string{"", "uno", "dos", "tres", "cuatro", "cinco", "seis", "siete", "ocho", "nueve"}
	esOnesFem          = [...]string{"", "una", "dos", "tres", "cuatro", "cinco", "seis", "siete", "ocho", "nueve"}
	esOnesMascApoc     = [...]string{"", "un", "dos", "tres", "cuatro", "cinco", "seis", "siete", "ocho", "nueve"}
	esTeens            = [...]string{"diez", "once", "doce", "trece", "catorce", "quince", "dieciséis", "diecisiete", "dieciocho", "diecinueve"}
	esTwentiesMasc     = [...]string{"veinte", "veintiuno", "veintidós", "veintitrés", "veinticuatro", "veinticinco", "veintiséis", "veintisiete", "veintiocho", "veintinueve"}
	esTwentiesFem      = [...]string{"veinte", "veintiuna", "veintidós", "veintitrés", "veinticuatro", "veinticinco", "veintiséis", "veintisiete", "veintiocho", "veintinueve"}
	esTwentiesApoc     = [...]string{"veinte", "veintiún", "veintidós", "veintitrés", "veinticuatro", "veinticinco", "veintiséis", "veintisiete", "veintiocho", "veintinueve"}
	esTens             = [...]string{"", "", "", "treinta", "cuarenta", "cincuenta", "sesenta", "setenta", "ochenta", "noventa"}
	esHundredsMasc     = [...]string{"", "ciento", "doscientos", "trescientos", "cuatrocientos", "quinientos", "seiscientos", "setecientos", "ochocientos", "novecientos"}
	esHundredsFem      = [...]string{"", "ciento", "doscientas", "trescientas", "cuatrocientas", "quinientas", "seiscientas", "setecientas", "ochocientas", "novecientas"}
	esScales           = [...]string{"millón", "billón", "trillón", "cuatrillón"}
	esScalesPlural     = [...]string{"millones", "billones", "trillones", "cuatrillones"}
	esOrdinalOnesM     = [...]string{"", "primero", "segundo", "tercero", "cuarto", "quinto", "sexto", "séptimo", "octavo", "noveno"}
	esOrdinalOnesF     = [...]string{"", "primera", "segunda", "tercera", "cuarta", "quinta", "sexta", "séptima", "octava", "novena"}
	esOrdinalTeensM    = [...]string{"décimo", "undécimo", "duodécimo", "decimotercero", "decimocuarto", "decimoquinto", "decimosexto", "decimoséptimo", "decimoctavo", "decimonoveno"}
	esOrdinalTeensF    = [...]string{"décima", "undécima", "duodécima", "decimotercera", "decimocuarta", "decimoquinta", "decimosexta", "decimoséptima", "decimoctava", "decimonovena"}
	esOrdinalTwentiesM = [...]string{"vigésimo", "vigesimoprimero", "vigesimosegundo", "vigesimotercero", "vigesimocuarto", "vigesimoquinto", "vigesimosexto", "vigesimoséptimo", "vigesimoctavo", "vigesimonoveno"}
	esOrdinalTwentiesF = [...]string{"vigésima", "vigesimoprimera", "vigesimosegunda", "vigesimotercera", "vigesimocuarta", "vigesimoquinta", "vigesimosexta", "vigesimoséptima", "vigesimoctava", "vigesimonovena"}
	esOrdinalTensM     = [...]string{"", "décimo", "vigésimo", "trigésimo", "cuadragésimo", "quincuagésimo", "sexagésimo", "septuagésimo", "octogésimo", "nonagésimo"}
	esOrdinalTensF     = [...]string{"", "décima", "vigésima", "trigésima", "cuadragésima", "quincuagésima", "sexagésima", "septuagésima", "octogésima", "nonagésima"}
	esOrdinalHundredsM = [...]string{"", "centésimo", "ducentésimo", "tricentésimo", "cuadringentésimo", "quingentésimo", "sexcentésimo", "septingentésimo", "octingentésimo", "noningentésimo"}
	esOrdinalHundredsF = [...]string{"", "centésima", "ducentésima", "tricentésima", "cuadringentésima", "quingentésima", "sexcentésima", "septingentésima", "octingentésima", "noningentésima"}
	esFusedOnes        = [...]string{"", "un", "dos", "tres", "cuatro", "cinco", "seis", "siete", "ocho", "nueve"}
	esFusedTeens       = [...]string{"diez", "once", "doce", "trece", "catorce", "quince", "dieciseis", "diecisiete", "dieciocho", "diecinueve"}
	esFusedTwenties    = [...]string{"veinte", "veintiun", "veintidos", "veintitres", "veinticuatro", "veinticinco", "veintiseis", "veintisiete", "veintiocho", "veintinueve"}
)

func spanishESCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "gender"); err != nil {
		return "", err
	}
	feminine, err := spanishGenderOption(options)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	if number.negative {
		result.WriteString("menos ")
	}
	result.WriteString(esIntegerWords(number.integer, feminine, false))
	if number.hasFraction {
		result.WriteString(" punto ")
		result.WriteString(esDecimalWords(number.fraction, feminine))
	}
	return result.String(), nil
}

func spanishGenderOption(options Options) (bool, error) {
	value, ok := options["gender"]
	if !ok {
		return false, nil
	}
	switch strings.ToLower(value) {
	case "masculine":
		return false, nil
	case "feminine":
		return true, nil
	default:
		return false, fmt.Errorf("%w: gender must be masculine or feminine, got %q", ErrInvalidOption, value)
	}
}

func esBuildSegment(n uint32, feminine, apocopate bool) string {
	if n == 0 {
		return ""
	}
	if n == 100 {
		return "cien"
	}
	ones := int(n % 10)
	tens := int((n / 10) % 10)
	hundreds := int(n / 100)
	mascOnes := esOnesMasc[:]
	if apocopate {
		mascOnes = esOnesMascApoc[:]
	}
	mascTwenties := esTwentiesMasc[:]
	if apocopate {
		mascTwenties = esTwentiesApoc[:]
	}
	onesWords := mascOnes
	if feminine {
		onesWords = esOnesFem[:]
	}
	var parts []string
	if hundreds > 0 {
		if feminine {
			parts = append(parts, esHundredsFem[hundreds])
		} else {
			parts = append(parts, esHundredsMasc[hundreds])
		}
	}
	tensOnes := int(n % 100)
	switch {
	case tensOnes == 0:
	case tensOnes < 10:
		parts = append(parts, onesWords[tensOnes])
	case tensOnes < 20:
		parts = append(parts, esTeens[ones])
	case tensOnes < 30:
		twenties := mascTwenties
		if feminine {
			twenties = esTwentiesFem[:]
		}
		parts = append(parts, twenties[ones])
	case ones == 0:
		parts = append(parts, esTens[tens])
	default:
		parts = append(parts, esTens[tens]+" y "+onesWords[ones])
	}
	return strings.Join(parts, " ")
}

func esBelowMillion(n uint32, feminine, apocopate bool) string {
	if n < 1000 {
		return esBuildSegment(n, feminine, apocopate)
	}
	thousands, remainder := n/1000, n%1000
	var result string
	if thousands == 1 {
		result = "mil"
	} else {
		result = esBuildSegment(thousands, false, true) + " mil"
	}
	if remainder > 0 {
		result += " " + esBuildSegment(remainder, feminine, apocopate)
	}
	return result
}

func esIntegerWords(n *big.Int, feminine, beforeNoun bool) string {
	if n.Sign() == 0 {
		return "cero"
	}
	if n.IsUint64() && n.Uint64() < 1_000_000 {
		return esBelowMillion(uint32(n.Uint64()), feminine, beforeNoun) // #nosec G115 -- n is below 1,000,000
	}
	groups := make([]uint32, 0, (len(n.String())+5)/6)
	q := new(big.Int).Set(n)
	base := big.NewInt(1_000_000)
	rem := new(big.Int)
	for q.Sign() > 0 {
		q.QuoRem(q, base, rem)
		groups = append(groups, uint32(rem.Uint64())) // #nosec G115 -- rem is less than 1,000,000
	}
	var parts []string
	for i := len(groups) - 1; i >= 1; i-- {
		group := groups[i]
		if group == 0 {
			continue
		}
		scale := i - 1
		word := esScales[scale]
		if group != 1 {
			word = esScalesPlural[scale]
		}
		parts = append(parts, esBelowMillion(group, false, true)+" "+word)
	}
	if groups[0] > 0 {
		parts = append(parts, esBelowMillion(groups[0], feminine, beforeNoun))
	}
	return strings.Join(parts, " ")
}

func esDecimalWords(value string, feminine bool) string {
	zeros := len(value) - len(strings.TrimLeft(value, "0"))
	parts := make([]string, 0, zeros+1)
	for i := 0; i < zeros; i++ {
		parts = append(parts, "cero")
	}
	if zeros < len(value) {
		parts = append(parts, esIntegerWords(integerFromDigits(value[zeros:]), feminine, false))
	}
	return strings.Join(parts, " ")
}

func spanishESOrdinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "gender"); err != nil {
		return "", err
	}
	feminine, err := spanishGenderOption(options)
	if err != nil {
		return "", err
	}
	return esIntegerOrdinal(number.integer.Uint64(), feminine), nil
}

func esOrdinalSegment(n uint32, feminine bool) string {
	ones, tens, hundreds := int(n%10), int((n/10)%10), int(n/100)
	var parts []string
	if hundreds > 0 {
		if feminine {
			parts = append(parts, esOrdinalHundredsF[hundreds])
		} else {
			parts = append(parts, esOrdinalHundredsM[hundreds])
		}
	}
	switch tens {
	case 1:
		if feminine {
			parts = append(parts, esOrdinalTeensF[ones])
		} else {
			parts = append(parts, esOrdinalTeensM[ones])
		}
	case 2:
		if feminine {
			parts = append(parts, esOrdinalTwentiesF[ones])
		} else {
			parts = append(parts, esOrdinalTwentiesM[ones])
		}
	default:
		if tens > 0 {
			if feminine {
				parts = append(parts, esOrdinalTensF[tens])
			} else {
				parts = append(parts, esOrdinalTensM[tens])
			}
		}
		if ones > 0 {
			if feminine {
				parts = append(parts, esOrdinalOnesF[ones])
			} else {
				parts = append(parts, esOrdinalOnesM[ones])
			}
		}
	}
	return strings.Join(parts, " ")
}

func esFusedMultiplier(n uint32) string {
	if n == 100 {
		return "cien"
	}
	var result strings.Builder
	hundreds, tensOnes := int(n/100), int(n%100)
	if hundreds > 0 {
		result.WriteString(esHundredsMasc[hundreds])
	}
	switch {
	case tensOnes < 10:
		result.WriteString(esFusedOnes[tensOnes])
	case tensOnes < 20:
		result.WriteString(esFusedTeens[tensOnes-10])
	case tensOnes < 30:
		result.WriteString(esFusedTwenties[tensOnes-20])
	default:
		result.WriteString(esTens[tensOnes/10])
		if tensOnes%10 > 0 {
			result.WriteByte('i')
			result.WriteString(esFusedOnes[tensOnes%10])
		}
	}
	return result.String()
}

func esIntegerOrdinal(n uint64, feminine bool) string {
	if n < 1000 {
		return esOrdinalSegment(uint32(n), feminine)
	}
	thousandWord, millionWord := "milésimo", "millonésimo"
	if feminine {
		thousandWord, millionWord = "milésima", "millonésima"
	}
	if n < 1_000_000 {
		thousands, remainder := uint32(n/1000), uint32(n%1000)
		word := thousandWord
		if thousands != 1 {
			word = esFusedMultiplier(thousands) + thousandWord
		}
		if remainder > 0 {
			word += " " + esOrdinalSegment(remainder, feminine)
		}
		return word
	}
	millions, remainder := uint32(n/1_000_000), n%1_000_000 // #nosec G115 -- Spanish ordinals are limited to nine digits
	word := millionWord
	if millions != 1 {
		word = esFusedMultiplier(millions) + millionWord
	}
	if remainder > 0 {
		word += " " + esIntegerOrdinal(remainder, feminine)
	}
	return word
}

type esCurrencyWords struct {
	majorSingular, majorPlural string
	minorSingular, minorPlural string
	minorDigits                int
}

var spanishESCurrencies = map[string]esCurrencyWords{
	"EUR": {"euro", "euros", "céntimo", "céntimos", 2},
	"MXN": {"peso", "pesos", "centavo", "centavos", 2},
	"USD": {"dólar", "dólares", "centavo", "centavos", 2},
}

func spanishESCurrency(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "and", "currency"); err != nil {
		return "", err
	}
	useAnd, err := boolOption(options, "and", true)
	if err != nil {
		return "", err
	}
	code := currencyOption(options, "EUR")
	words, ok := spanishESCurrencies[code]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedCurrency, code)
	}
	minor := europeanCurrencyMinorUnits(number, words.minorDigits)
	var result strings.Builder
	if number.negative {
		result.WriteString("menos ")
	}
	if number.integer.Sign() != 0 || minor == 0 {
		if number.integer.Cmp(big.NewInt(1)) == 0 {
			result.WriteString("un ")
			result.WriteString(words.majorSingular)
		} else {
			result.WriteString(esIntegerWords(number.integer, false, true))
			if esIsRoundMillion(number.integer) {
				result.WriteString(" de ")
			} else {
				result.WriteByte(' ')
			}
			result.WriteString(words.majorPlural)
		}
	}
	if minor > 0 {
		if number.integer.Sign() != 0 {
			if useAnd {
				result.WriteString(" con ")
			} else {
				result.WriteByte(' ')
			}
		}
		if minor == 1 {
			result.WriteString("un ")
			result.WriteString(words.minorSingular)
		} else {
			result.WriteString(esIntegerWords(new(big.Int).SetUint64(minor), false, true))
			result.WriteByte(' ')
			result.WriteString(words.minorPlural)
		}
	}
	return result.String(), nil
}

func europeanCurrencyMinorUnits(number decimalNumber, digits int) uint64 {
	if !number.hasFraction {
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

func esIsRoundMillion(n *big.Int) bool {
	if n.Cmp(big.NewInt(1_000_000)) < 0 {
		return false
	}
	return new(big.Int).Mod(new(big.Int).Set(n), big.NewInt(1_000_000)).Sign() == 0
}
