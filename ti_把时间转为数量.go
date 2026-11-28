package timezh

import "time"

// TI is the time-to-numeric component
// Provides methods to extract numeric components from time objects
//
// TI 是全局时间转数量转换器
// 提供从时间对象提取数字组件的方法
var TI = &ti把时间转为数量{}

// ti把时间转为数量 extracts numeric components from time objects
// Converts time objects into date-element, month, date, time-value, minute, second values
//
// ti把时间转为数量 从时间对象提取数字组件
// 将时间对象转换为年、月、日、时、分、秒数值
type ti把时间转为数量 struct{}

// Get拆分日期 extracts date-element, month, and date from time object
// t: the time object to extract from
// Returns date-element, month (1-12), and date (1-31)
//
// Get拆分日期 从时间对象提取年、月、日
// t: 要提取的时间对象
// 返回年份、月份（1-12）、日期（1-31）
func (ti *ti把时间转为数量) Get拆分日期(t time.Time) (v年份, v月份, v几号 int) {
	v年份 = t.Year()
	v月份 = int(t.Month())
	v几号 = t.Day()
	return
}

// Get拆分时刻 extracts time-value, minute, and second from time object
// t: the time object to extract from
// Returns time-value (0-23), minute (0-59), and second (0-59)
//
// Get拆分时刻 从时间对象提取时、分、秒
// t: 要提取的时间对象
// 返回小时（0-23）、分钟（0-59）、秒数（0-59）
func (ti *ti把时间转为数量) Get拆分时刻(t time.Time) (v几时, v几分, v秒数 int) {
	v几时 = t.Hour()
	v几分 = t.Minute()
	v秒数 = t.Second()
	return
}

// Get拆分时间 extracts complete date/time components from time object
// t: the time object to extract from
// Returns date-element, month (1-12), date (1-31), time-value (0-23), minute (0-59), second (0-59)
//
// Get拆分时间 从时间对象提取所有日期/时间组件
// t: 要提取的时间对象
// 返回年份、月份（1-12）、日期（1-31）、小时（0-23）、分钟（0-59）、秒数（0-59）
func (ti *ti把时间转为数量) Get拆分时间(t time.Time) (v年份, v月份, v几号, v几时, v几分, v秒数 int) {
	v年份 = t.Year()
	v月份 = int(t.Month())
	v几号 = t.Day()
	v几时 = t.Hour()
	v几分 = t.Minute()
	v秒数 = t.Second()
	return
}

// Get年份月份 extracts date-element and month from time object
// t: the time object to extract from
// Returns date-element and month (1-12)
//
// Get年份月份 从时间对象提取年份和月份
// t: 要提取的时间对象
// 返回年份和月份（1-12）
func (ti *ti把时间转为数量) Get年份月份(t time.Time) (v年份, v月份 int) {
	v年份 = t.Year()
	v月份 = int(t.Month())
	return
}

// Get年份周数 gives the ISO 8601 week of t: the week runs from Mon to Sun, week 1 holds the first Thu of Jan
// The ISO count of years comes back with the week since around Jan 1 it is not always t.Year(): 2024-12-30 is week 1 of 2025
//
// Get年份周数 返回 t 的 ISO 8601 周数：一周从周一算到周日，包含当年第一个周四的那一周是第 1 周
// 年份跟周数一起返回，因为年头年尾它可能跟 t.Year() 不同：2024-12-30 是 2025 年第 1 周
func (ti *ti把时间转为数量) Get年份周数(t time.Time) (v年份, v周数 int) {
	return t.ISOWeek()
}

// Get相差天数 counts the dates from a to b, negative when b comes first
// b is read in a's location; dates count, not elapsed hours, so daylight saving days and 23:59 to 00:01 come out right
//
// Get相差天数 计算从 a 到 b 相差几个日历日，b 更早时为负数
// b 按 a 的时区读日期；比的是日期而不是经过的小时数，所以夏令时那天、23:59 到次日 00:01 都算得对
func (ti *ti把时间转为数量) Get相差天数(a, b time.Time) int {
	return int(epochDays(b.In(a.Location())) - epochDays(a))
}

// epochDays counts days since 1970-01-01 to t's date, read in t's own location
// epochDays 计算 t 所在时区的日期距 1970-01-01 有几天
func epochDays(t time.Time) int64 {
	return dateUTC(t).Unix() / 86400
}

// dateUTC places t's date in UTC without converting the instant.
// dateUTC 把 t 所在时区的年月日放到 UTC，不转换原时刻。
func dateUTC(t time.Time) time.Time {
	v年份, v月份, v几号 := t.Date()
	return time.Date(v年份, v月份, v几号, 0, 0, 0, 0, time.UTC)
}

// Get年份 extracts date-element from time object
// t: the time object to extract from
// Returns date-element
//
// Get年份 从时间对象提取年份
// t: 要提取的时间对象
// 返回年份
func (ti *ti把时间转为数量) Get年份(t time.Time) (v年份 int) {
	v年份 = t.Year()
	return
}
