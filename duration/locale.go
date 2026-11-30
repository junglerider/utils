package duration

import (
	"fmt"
	"strings"
)

const (
	millisecond = 1.0
	second      = 1000 * millisecond
	minute      = 60 * second
	hour        = 60 * minute
	day         = 24 * hour
	week        = 7 * day
	year        = 365.25 * day
	month       = year / 12
	microsecond = millisecond / 1000
	nanosecond  = millisecond / 1000000
)

// Unit associates one or more names with a duration in milliseconds.
type Unit struct {
	// Names lists the names associated with this unit.
	Names []string
	// Milliseconds is the unit's value in milliseconds.
	Milliseconds float64
}

// Locale describes unit names and number separators for a Parser. Units are
// considered in order when inferring an omitted unit. Decimal must be nonzero;
// Group and Placeholder list characters removable between ASCII digits.
type Locale struct {
	// Units is the ordered list used for matching and unit inference.
	Units []Unit
	// Decimal is the decimal separator.
	Decimal rune
	// Group lists digit-grouping characters.
	Group string
	// Placeholder lists additional characters ignored between digits.
	Placeholder string
}

// LocaleFor returns a fresh configuration for a bundled locale. Codes are
// case-insensitive: de, en, es, fr, it, ja, pt, ru, and zh are supported.
// The caller may edit the result before calling NewParser.
func LocaleFor(code string) (Locale, error) {
	english := []Unit{
		{[]string{"y", "yr", "year"}, year},
		{[]string{"mth", "mo", "month"}, month},
		{[]string{"w", "wk", "week"}, week},
		{[]string{"d", "day"}, day},
		{[]string{"h", "hr", "hour"}, hour},
		{[]string{"m", "min", "minute"}, minute},
		{[]string{"s", "sec", "second"}, second},
		{[]string{"ms", "millisec", "millisecond"}, millisecond},
		{[]string{"µs", "us", "microsec", "microsecond"}, microsecond},
		{[]string{"ns", "nanosec", "nanosecond"}, nanosecond},
	}
	locale := Locale{Decimal: '.', Group: ",", Placeholder: " _"}
	var local []Unit
	switch strings.ToLower(code) {
	case "en":
	case "de":
		locale.Decimal, locale.Group = ',', "."
		local = []Unit{
			{[]string{"j", "jahr"}, year}, {[]string{"monat"}, month},
			{[]string{"woche"}, week}, {[]string{"t", "tag"}, day},
			{[]string{"stunde"}, hour}, {[]string{"minute"}, minute},
			{[]string{"sekunde"}, second}, {[]string{"millisekunde"}, millisecond},
			{[]string{"mikrosekunde"}, microsecond}, {[]string{"nanosekunde"}, nanosecond},
		}
	case "es":
		locale.Decimal, locale.Group = ',', "."
		local = []Unit{
			{[]string{"a", "año"}, year}, {[]string{"mes"}, month},
			{[]string{"semana"}, week}, {[]string{"día"}, day},
			{[]string{"hora"}, hour}, {[]string{"minuto"}, minute},
			{[]string{"segundo"}, second}, {[]string{"milisegundo"}, millisecond},
			{[]string{"microsegundo"}, microsecond}, {[]string{"nanosegundo"}, nanosecond},
		}
	case "fr":
		locale.Decimal, locale.Group = ',', "\u00a0"
		local = []Unit{
			{[]string{"a", "an", "année"}, year}, {[]string{"mois"}, month},
			{[]string{"sem", "semaine"}, week}, {[]string{"j", "jour"}, day},
			{[]string{"heure"}, hour}, {[]string{"minute"}, minute},
			{[]string{"seconde"}, second}, {[]string{"milliseconde"}, millisecond},
			{[]string{"microseconde"}, microsecond}, {[]string{"nanoseconde"}, nanosecond},
		}
	case "it":
		locale.Decimal, locale.Group = ',', "."
		local = []Unit{
			{[]string{"a", "anno", "anni"}, year}, {[]string{"mese", "mesi"}, month},
			{[]string{"sett", "settimana", "settimane"}, week}, {[]string{"g", "giorno", "giorni"}, day},
			{[]string{"h", "ora", "ore"}, hour}, {[]string{"min", "minuto", "minuti"}, minute},
			{[]string{"s", "sec", "secondo", "secondi"}, second},
			{[]string{"ms", "millisecondo", "millisecondi"}, millisecond},
			{[]string{"microsecondo", "microsecondi"}, microsecond},
			{[]string{"nanosecondo", "nanosecondi"}, nanosecond},
		}
	case "ja":
		local = []Unit{
			{[]string{"年間", "年"}, year}, {[]string{"ヶ月", "月"}, month},
			{[]string{"週間", "週"}, week}, {[]string{"日"}, day},
			{[]string{"時", "時間"}, hour}, {[]string{"分間", "分"}, minute},
			{[]string{"秒間", "秒"}, second}, {[]string{"ミリ秒"}, millisecond},
			{[]string{"マイクロ秒"}, microsecond}, {[]string{"ナノ秒"}, nanosecond},
		}
	case "pt":
		locale.Decimal, locale.Group = ',', "."
		local = []Unit{
			{[]string{"a", "ano"}, year}, {[]string{"mes", "meses", "mês"}, month},
			{[]string{"sem", "semana"}, week}, {[]string{"dia"}, day},
			{[]string{"hora"}, hour}, {[]string{"minuto"}, minute},
			{[]string{"seg", "segundo"}, second}, {[]string{"milissegundo"}, millisecond},
			{[]string{"microssegundo"}, microsecond}, {[]string{"nanossegundo"}, nanosecond},
		}
	case "ru":
		locale.Decimal, locale.Group = ',', "\u00a0"
		local = []Unit{
			{[]string{"г", "год"}, year}, {[]string{"мес", "месяц"}, month},
			{[]string{"нед", "неделя"}, week}, {[]string{"д", "день"}, day},
			{[]string{"ч", "час"}, hour}, {[]string{"мин", "минута"}, minute},
			{[]string{"сек", "секунда"}, second}, {[]string{"мс", "миллисекунда"}, millisecond},
			{[]string{"мкс", "микросекунда"}, microsecond}, {[]string{"нс", "наносекунда"}, nanosecond},
		}
	case "zh":
		local = []Unit{
			{[]string{"年"}, year}, {[]string{"月"}, month},
			{[]string{"星期", "周"}, week}, {[]string{"日", "天"}, day},
			{[]string{"时", "小时"}, hour}, {[]string{"分", "分钟"}, minute},
			{[]string{"秒钟", "秒"}, second}, {[]string{"毫秒"}, millisecond},
			{[]string{"微秒"}, microsecond}, {[]string{"纳秒"}, nanosecond},
		}
	default:
		return Locale{}, fmt.Errorf("duration: unknown locale %q", code)
	}

	locale.Units = append(locale.Units, local...)
	overrides := make(map[string]bool)
	for _, unit := range local {
		for _, name := range unit.Names {
			overrides[name] = true
		}
	}
	for _, unit := range english {
		var names []string
		for _, name := range unit.Names {
			if !overrides[name] {
				names = append(names, name)
			}
		}
		if len(names) != 0 {
			locale.Units = append(locale.Units, Unit{Names: names, Milliseconds: unit.Milliseconds})
		}
	}
	return locale, nil
}
