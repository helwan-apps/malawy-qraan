// Package hijri implements the tabular (Kuwaiti) Islamic calendar with a
// manual day offset, so it can be aligned with the local moon sighting.
package hijri

import (
	"sort"
	"time"
)

type Date struct{ Year, Month, Day int }

var MonthNames = [...]string{"", "محرم", "صفر", "ربيع الأول", "ربيع الآخر", "جمادى الأولى", "جمادى الآخرة", "رجب", "شعبان", "رمضان", "شوال", "ذو القعدة", "ذو الحجة"}
var Weekdays = [...]string{"الأحد", "الاثنين", "الثلاثاء", "الأربعاء", "الخميس", "الجمعة", "السبت"}
var GregMonths = [...]string{"", "يناير", "فبراير", "مارس", "أبريل", "مايو", "يونيو", "يوليو", "أغسطس", "سبتمبر", "أكتوبر", "نوفمبر", "ديسمبر"}

func jdn(y, m, d int) int {
	a := (14 - m) / 12
	yy := y + 4800 - a
	mm := m + 12*a - 3
	return d + (153*mm+2)/5 + 365*yy + yy/4 - yy/100 + yy/400 - 32045
}

func fromJDN(jd int) Date {
	l := jd - 1948440 + 10632
	n := (l - 1) / 10631
	l = l - 10631*n + 354
	j := ((10985-l)/5316)*((50*l)/17719) + (l/5670)*((43*l)/15238)
	l = l - ((30-j)/15)*((17719*j)/50) - (j/16)*((15238*j)/43) + 29
	m := (24 * l) / 709
	d := l - (709*m)/24
	y := 30*n + j - 30
	return Date{y, m, d}
}

var useUQ = true

// SetMethod chooses "umalqura" (the official Saudi table, default) or "tabular" (arithmetic).
func SetMethod(m string) { useUQ = m != "tabular" }

func fromUQ(jd int) (Date, bool) {
	if jd < int(uqStarts[0]) || jd >= int(uqStarts[len(uqStarts)-1]) {
		return Date{}, false
	}
	i := sort.Search(len(uqStarts), func(k int) bool { return int(uqStarts[k]) > jd }) - 1
	return Date{uqFirstYear + i/12, i%12 + 1, jd - int(uqStarts[i]) + 1}, true
}

// jdnToGreg converts a Julian Day Number to a Gregorian date.
func jdnToGreg(j int) (int, int, int) {
	a := j + 32044
	b := (4*a + 3) / 146097
	c := a - 146097*b/4
	d := (4*c + 3) / 1461
	e := c - 1461*d/4
	m := (5*e + 2) / 153
	return 100*b + d - 4800 + m/10, m + 3 - 12*(m/10), e - (153*m+2)/5 + 1
}

// To converts a Gregorian time to Hijri; offset shifts the result in days.
func To(t time.Time, offset int) Date {
	t = t.AddDate(0, 0, offset)
	jd := jdn(t.Year(), int(t.Month()), t.Day())
	if useUQ {
		if d, ok := fromUQ(jd); ok {
			return d
		}
	}
	return fromJDN(jd)
}

// From converts a Hijri date to Gregorian by searching around an estimate.
func From(y, m, d, offset int, loc *time.Location) (time.Time, bool) {
	if useUQ && y >= uqFirstYear && y < uqFirstYear+183 && m >= 1 && m <= 12 && d >= 1 && d <= 30 {
		i := (y-uqFirstYear)*12 + m - 1
		if i+1 < len(uqStarts) && d <= int(uqStarts[i+1]-uqStarts[i]) {
			gy, gm, gd := jdnToGreg(int(uqStarts[i]) + d - 1)
			return time.Date(gy, time.Month(gm), gd, 12, 0, 0, 0, loc).AddDate(0, 0, -offset), true
		}
		return time.Time{}, false
	}
	target := Date{y, m, d}
	gy := int(float64(y)*0.970229 + 621.5744)
	start := time.Date(gy-1, 1, 1, 12, 0, 0, 0, loc)
	for i := 0; i < 1100; i++ {
		c := start.AddDate(0, 0, i)
		if To(c, offset) == target {
			return c, true
		}
	}
	return time.Time{}, false
}

// Month returns the Gregorian date of the 1st and the number of days.
func Month(y, m, offset int, loc *time.Location) (time.Time, int) {
	first, ok := From(y, m, 1, offset, loc)
	if !ok {
		return time.Time{}, 0
	}
	n := 0
	for i := 0; i < 31; i++ {
		if d := To(first.AddDate(0, 0, i), offset); d.Month == m && d.Year == y {
			n++
		} else {
			break
		}
	}
	return first, n
}

var events = map[[2]int]string{
	{1, 1}: "رأس السنة الهجرية", {1, 10}: "يوم عاشوراء", {3, 12}: "المولد النبوي الشريف",
	{7, 27}: "الإسراء والمعراج", {8, 15}: "ليلة النصف من شعبان", {9, 1}: "أول أيام رمضان",
	{9, 27}: "ليلة القدر (يُرجّح)", {10, 1}: "عيد الفطر المبارك", {12, 9}: "يوم عرفة",
	{12, 10}: "عيد الأضحى المبارك",
}

// Event returns the occasion for a Hijri month/day, or "".
func Event(month, day int) string { return events[[2]int{month, day}] }

// FastingNote returns a reminder for a (sunnah) fast on the day with weekday wd and Hijri date h, or "".
func FastingNote(wd time.Weekday, h Date) string {
	switch {
	case h.Month == 9 && h.Day == 1:
		return "غدًا أول أيام رمضان"
	case h.Month == 9, h.Month == 10 && h.Day == 1, h.Month == 12 && h.Day >= 10:
		return "" // Ramadan itself, Eid and the days of tashreeq
	case h.Month == 12 && h.Day == 9:
		return "غدًا يوم عرفة، يُستحب صيامه لغير الحاج"
	case h.Month == 1 && h.Day == 9:
		return "غدًا تاسوعاء، يُستحب صيامه مع عاشوراء"
	case h.Month == 1 && h.Day == 10:
		return "غدًا يوم عاشوراء، يُستحب صيامه"
	case h.Day >= 13 && h.Day <= 15:
		return "غدًا من الأيام البيض، يُستحب صيامها"
	case wd == time.Monday:
		return "غدًا الاثنين، يُستحب صيامه"
	case wd == time.Thursday:
		return "غدًا الخميس، يُستحب صيامه"
	}
	return ""
}
