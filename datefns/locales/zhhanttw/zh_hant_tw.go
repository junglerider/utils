package zhhanttw

import "github.com/junglerider/utils/datefns/internal/locale"

func init() {
	if err := locale.Register(locale.Locale{
		Code:          "zh-Hant-TW",
		Months:        [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
		MonthsShort:   [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
		Weekdays:      [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"},
		WeekdaysShort: [7]string{"週日", "週一", "週二", "週三", "週四", "週五", "週六"},
		AM:            "上午",
		PM:            "下午",
		DateFormats:   [4]string{"yyyy/M/d", "y年M月d日", "y年M月d日", "y年M月d日EEEE"},
		TimeFormats:   [4]string{"a h:mm", "a h:mm:ss", "a h:mm:ss", "a h:mm:ss"},
		DateTimeJoin:  " ",
	}); err != nil {
		panic(err)
	}
}
