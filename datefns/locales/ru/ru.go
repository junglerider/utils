package ru

import "github.com/junglerider/utils/datefns/internal/locale"

func init() {
	if err := locale.Register(locale.Locale{
		Code:          "ru-RU",
		Aliases:       []string{"ru"},
		Months:        [12]string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"},
		MonthsShort:   [12]string{"янв.", "февр.", "март", "апр.", "май", "июнь", "июль", "авг.", "сент.", "окт.", "нояб.", "дек."},
		Weekdays:      [7]string{"воскресенье", "понедельник", "вторник", "среда", "четверг", "пятница", "суббота"},
		WeekdaysShort: [7]string{"вс", "пн", "вт", "ср", "чт", "пт", "сб"},
		AM:            "ДП",
		PM:            "ПП",
		DateFormats:   [4]string{"dd.MM.yyyy", "d MMM y 'г.'", "d MMMM y 'г.'", "EEEE, d MMMM y 'г.'"},
		TimeFormats:   [4]string{"HH:mm", "HH:mm:ss", "HH:mm:ss", "HH:mm:ss"},
		DateTimeJoin:  " в ",
	}); err != nil {
		panic(err)
	}
}
