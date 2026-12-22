package ja

import "github.com/junglerider/utils/datefns/internal/locale"

func init() {
	if err := locale.Register(locale.Locale{
		Code:          "ja-JP",
		Aliases:       []string{"ja"},
		Months:        [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
		MonthsShort:   [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
		Weekdays:      [7]string{"日曜日", "月曜日", "火曜日", "水曜日", "木曜日", "金曜日", "土曜日"},
		WeekdaysShort: [7]string{"日", "月", "火", "水", "木", "金", "土"},
		AM:            "午前",
		PM:            "午後",
		DateFormats:   [4]string{"y/MM/dd", "y年M月d日", "y年M月d日", "y年M月d日EEEE"},
		TimeFormats:   [4]string{"H:mm", "H:mm:ss", "H:mm:ss", "H:mm:ss"},
		DateTimeJoin:  " ",
	}); err != nil {
		panic(err)
	}
}
