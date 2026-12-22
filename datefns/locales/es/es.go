package es

import "github.com/junglerider/utils/datefns/internal/locale"

func init() {
	if err := locale.Register(locale.Locale{
		Code:          "es-ES",
		Aliases:       []string{"es"},
		Months:        [12]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
		MonthsShort:   [12]string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"},
		Weekdays:      [7]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"},
		WeekdaysShort: [7]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"},
		AM:            "a. m.",
		PM:            "p. m.",
		DateFormats:   [4]string{"dd/MM/yyyy", "d MMM y", "d 'de' MMMM 'de' y", "EEEE, d 'de' MMMM 'de' y"},
		TimeFormats:   [4]string{"H:mm", "H:mm:ss", "H:mm:ss", "H:mm:ss"},
		DateTimeJoin:  " a las ",
	}); err != nil {
		panic(err)
	}
}
