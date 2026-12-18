// Vietnamese ICT (UTC+7) lunar calendar and floating holiday matcher for data_tbl_feast.
package models

import (
	"math"
	"time"
)

type lunarHolidaySpec struct {
	month int
	day   int
}

var lunarFeastSpecs = map[int]lunarHolidaySpec{
	2:  {month: 12, day: 23},
	4:  {month: 1, day: 1},
	6:  {month: 1, day: 15},
	11: {month: 3, day: 10},
	15: {month: 4, day: 15},
	21: {month: 5, day: 5},
	23: {month: 7, day: 7},
	24: {month: 7, day: 15},
	26: {month: 8, day: 15},
	27: {month: 9, day: 9},
	30: {month: 10, day: 15},
}

func isDynamicFeastMatch(feastID int, now time.Time) (bool, bool) {
	nowICT := now.In(GameTimezone)
	switch feastID {
	case 3:
		tomorrow := nowICT.AddDate(0, 0, 1)
		ld, lm, _, leap := SolarToLunarICT(tomorrow.Day(), int(tomorrow.Month()), tomorrow.Year())
		return true, !leap && lm == 1 && ld == 1
	case 14:
		matched := nowICT.Month() == time.May && nowICT.Weekday() == time.Sunday && nowICT.Day() >= 8 && nowICT.Day() <= 14
		return true, matched
	case 22:
		matched := nowICT.Month() == time.June && nowICT.Weekday() == time.Sunday && nowICT.Day() >= 15 && nowICT.Day() <= 21
		return true, matched
	case 32:
		matched := nowICT.Month() == time.November && nowICT.Weekday() == time.Thursday && nowICT.Day() >= 22 && nowICT.Day() <= 28
		return true, matched
	}
	spec, ok := lunarFeastSpecs[feastID]
	if !ok {
		return false, false
	}
	ld, lm, _, leap := SolarToLunarICT(nowICT.Day(), int(nowICT.Month()), nowICT.Year())
	return true, !leap && lm == spec.month && ld == spec.day
}

func SolarToLunarICT(dd, mm, yy int) (int, int, int, bool) {
	const tz = 7.0
	dayNumber := jdFromDate(dd, mm, yy)
	k := int(math.Floor((float64(dayNumber) - 2415021.076998695) / 29.530588853))
	monthStart := getNewMoonDay(k+1, tz)
	if monthStart > dayNumber {
		monthStart = getNewMoonDay(k, tz)
	}
	a11 := getLunarMonth11(yy, tz)
	b11 := a11
	lunarYear := yy
	if a11 >= monthStart {
		lunarYear = yy
		a11 = getLunarMonth11(yy-1, tz)
	} else {
		lunarYear = yy + 1
		b11 = getLunarMonth11(yy+1, tz)
	}
	lunarDay := dayNumber - monthStart + 1
	diff := int(math.Floor(float64(monthStart-a11) / 29.0))
	lunarLeap := false
	lunarMonth := diff + 11
	if b11-a11 > 365 {
		leapMonthDiff := getLeapMonthOffset(a11, tz)
		if diff >= leapMonthDiff {
			lunarMonth = diff + 10
			if diff == leapMonthDiff {
				lunarLeap = true
			}
		}
	}
	if lunarMonth > 12 {
		lunarMonth -= 12
	}
	if lunarMonth >= 11 && diff < 4 {
		lunarYear--
	}
	return lunarDay, lunarMonth, lunarYear, lunarLeap
}

func jdFromDate(dd, mm, yy int) int {
	a := (14 - mm) / 12
	y := yy + 4800 - a
	m := mm + 12*a - 3
	jd := dd + (153*m+2)/5 + 365*y + y/4 - y/100 + y/400 - 32045
	if jd < 2299161 {
		jd = dd + (153*m+2)/5 + 365*y + y/4 - 32083
	}
	return jd
}

func newMoonJulianDay(k int) float64 {
	t := float64(k) / 1236.85
	t2 := t * t
	t3 := t2 * t
	dr := math.Pi / 180.0
	jd1 := 2415020.75933 + 29.53058868*float64(k) + 0.0001178*t2 - 0.000000155*t3
	jd1 += 0.00033 * math.Sin((166.56+132.87*t-0.009173*t2)*dr)
	m := 359.2242 + 29.10535608*float64(k) - 0.0000333*t2 - 0.00000347*t3
	mpr := 306.0253 + 385.81691806*float64(k) + 0.0107306*t2 + 0.00001236*t3
	f := 21.2964 + 390.67050646*float64(k) - 0.0016528*t2 - 0.00000239*t3
	c1 := (0.1734 - 0.000393*t) * math.Sin(m*dr)
	c1 += 0.0021 * math.Sin(2*dr*m)
	c1 -= 0.4068 * math.Sin(mpr*dr)
	c1 += 0.0161 * math.Sin(dr*2*mpr)
	c1 -= 0.0004 * math.Sin(dr*3*mpr)
	c1 += 0.0104 * math.Sin(dr*2*f)
	c1 -= 0.0051 * math.Sin(dr*(m+mpr))
	c1 -= 0.0074 * math.Sin(dr*(m-mpr))
	c1 += 0.0004 * math.Sin(dr*(2*f+m))
	c1 -= 0.0004 * math.Sin(dr*(2*f-m))
	c1 -= 0.0006 * math.Sin(dr*(2*f+mpr))
	c1 += 0.0010 * math.Sin(dr*(2*f-mpr))
	c1 += 0.0005 * math.Sin(dr*(2*mpr+m))
	var deltaT float64
	if t < -11 {
		deltaT = 0.001 + 0.000839*t + 0.0002261*t2 - 0.00000845*t3 - 0.000000081*t*t3
	} else {
		deltaT = -0.000278 + 0.000265*t + 0.000262*t2
	}
	return jd1 + c1 - deltaT
}

func sunLongitudeDeg(jdn float64) float64 {
	t := (jdn - 2451545.0) / 36525.0
	t2 := t * t
	dr := math.Pi / 180.0
	m := 357.52910 + 35999.05030*t - 0.0001559*t2 - 0.00000048*t*t2
	l0 := 280.46645 + 36000.76983*t + 0.0003032*t2
	dl := (1.914600 - 0.004817*t - 0.000014*t2) * math.Sin(dr*m)
	dl += (0.019993 - 0.000101*t) * math.Sin(dr*2*m) + 0.000290*math.Sin(dr*3*m)
	l := l0 + dl
	l = l * dr
	l = l - math.Pi*2*(math.Floor(l/(math.Pi*2)))
	return l
}

func getSunLongitudeSector(dayNumber int, timeZone float64) int {
	return int(math.Floor(sunLongitudeDeg(float64(dayNumber)-0.5-timeZone/24.0) / math.Pi * 6.0))
}

func getNewMoonDay(k int, timeZone float64) int {
	return int(math.Floor(newMoonJulianDay(k) + 0.5 + timeZone/24.0))
}

func getLunarMonth11(yy int, timeZone float64) int {
	off := jdFromDate(31, 12, yy) - 2415021
	k := int(math.Floor(float64(off) / 29.530588853))
	nm := getNewMoonDay(k, timeZone)
	if getSunLongitudeSector(nm, timeZone) >= 9 {
		nm = getNewMoonDay(k-1, timeZone)
	}
	return nm
}

func getLeapMonthOffset(a11 int, timeZone float64) int {
	k := int(math.Floor((float64(a11)-2415021.076998695)/29.530588853 + 0.5))
	last := 0
	i := 1
	arc := getSunLongitudeSector(getNewMoonDay(k+i, timeZone), timeZone)
	for {
		last = arc
		i++
		arc = getSunLongitudeSector(getNewMoonDay(k+i, timeZone), timeZone)
		if arc == last || i >= 14 {
			break
		}
	}
	return i - 1
}
