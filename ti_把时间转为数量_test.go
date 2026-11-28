package timezh_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yylego/timezh"
)

func Test_ti把时间转为数量_Get拆分日期(t *testing.T) {
	v年份, v月份, v几号 := timezh.TI.Get拆分日期(time.Date(2026, 11, 4, 15, 4, 5, 0, timezh.TZ.CST))
	require.Equal(t, []int{2026, 11, 4}, []int{v年份, v月份, v几号})
}

func Test_ti把时间转为数量_Get拆分时刻(t *testing.T) {
	v几时, v几分, v秒数 := timezh.TI.Get拆分时刻(time.Date(2026, 11, 4, 15, 4, 5, 0, timezh.TZ.CST))
	require.Equal(t, []int{15, 4, 5}, []int{v几时, v几分, v秒数})
}

func Test_ti把时间转为数量_Get拆分时间(t *testing.T) {
	v年份, v月份, v几号, v几时, v几分, v秒数 := timezh.TI.Get拆分时间(time.Date(2026, 11, 4, 15, 4, 5, 0, timezh.TZ.CST))
	require.Equal(t, []int{2026, 11, 4, 15, 4, 5}, []int{v年份, v月份, v几号, v几时, v几分, v秒数})
}

func Test_ti把时间转为数量_Get年份月份(t *testing.T) {
	v年份, v月份 := timezh.TI.Get年份月份(time.Date(2026, 11, 4, 15, 4, 5, 0, timezh.TZ.CST))
	require.Equal(t, []int{2026, 11}, []int{v年份, v月份})
}

func Test_ti把时间转为数量_Get年份周数(t *testing.T) {
	v年份, v周数 := timezh.TI.Get年份周数(time.Date(2026, 11, 4, 15, 4, 5, 0, timezh.TZ.CST))
	require.Equal(t, []int{2026, 45}, []int{v年份, v周数})

	// Around Jan 1 the week can belong to the next ISO count of years, and to the one before
	// 年头年尾，周数可能算到下一年或上一年
	v年份, v周数 = timezh.TI.Get年份周数(time.Date(2024, 12, 30, 9, 0, 0, 0, timezh.TZ.CST))
	require.Equal(t, []int{2025, 1}, []int{v年份, v周数})
	v年份, v周数 = timezh.TI.Get年份周数(time.Date(2027, 1, 1, 9, 0, 0, 0, timezh.TZ.CST))
	require.Equal(t, []int{2026, 53}, []int{v年份, v周数})
}

func Test_ti把时间转为数量_Get相差天数(t *testing.T) {
	require.Equal(t, 0, timezh.TI.Get相差天数(time.Date(2026, 11, 4, 0, 0, 0, 0, timezh.TZ.CST), time.Date(2026, 11, 4, 23, 59, 0, 0, timezh.TZ.CST)))
	require.Equal(t, 30, timezh.TI.Get相差天数(time.Date(2026, 11, 1, 0, 0, 0, 0, timezh.TZ.CST), time.Date(2026, 12, 1, 0, 0, 0, 0, timezh.TZ.CST)))
	require.Equal(t, -30, timezh.TI.Get相差天数(time.Date(2026, 12, 1, 0, 0, 0, 0, timezh.TZ.CST), time.Date(2026, 11, 1, 0, 0, 0, 0, timezh.TZ.CST)))

	// Calendar dates count, not elapsed hours: 23:59 to 00:01 crosses one date
	// 按日历日期算，不按经过的小时：23:59 到次日 00:01 跨过一个日期
	require.Equal(t, 1, timezh.TI.Get相差天数(time.Date(2026, 11, 4, 23, 59, 0, 0, timezh.TZ.CST), time.Date(2026, 11, 5, 0, 1, 0, 0, timezh.TZ.CST)))

	// A daylight saving switch makes a date 23 hours long; hours / 24 would give 1 here
	// 夏令时切换那天只有 23 小时，用小时数除以 24 会得到 1
	newYork, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	require.Equal(t, 2, timezh.TI.Get相差天数(time.Date(2026, 3, 7, 12, 0, 0, 0, newYork), time.Date(2026, 3, 9, 12, 0, 0, 0, newYork)))

	// The second time is read in the location of the first: 2026-11-05 01:00 CST remains 2026-11-04 in UTC
	// 第二个时间按第一个时间的时区读日期：CST 的 11-05 01:00 在 UTC 里还是 11-04
	require.Equal(t, 0, timezh.TI.Get相差天数(time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC), time.Date(2026, 11, 5, 1, 0, 0, 0, timezh.TZ.CST)))

	// Spans past the ~292 years that time.Duration holds count to the exact date
	// 超过 time.Duration 能表示的约 292 年，仍能精确计算
	require.Equal(t, 365242, timezh.TI.Get相差天数(time.Date(1000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)))
}

func Test_ti把时间转为数量_Get年份(t *testing.T) {
	require.Equal(t, 2026, timezh.TI.Get年份(time.Date(2026, 11, 4, 15, 4, 5, 0, timezh.TZ.CST)))
}
