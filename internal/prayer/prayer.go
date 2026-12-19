// Package prayer computes prayer times from the sun's position.
// Defaults follow the Egyptian General Authority of Survey (Fajr 19.5, Isha 17.5).
package prayer

import (
	"math"
	"time"
)

type Params struct {
	Lat, Lon             float64
	FajrAngle, IshaAngle float64
	IshaMinutes          int // >0: Isha = Maghrib + N minutes (Umm al-Qura, Qatar, Gulf)
	Hanafi               bool
	Adjust               map[string]int // minutes per key
}

// Method is a named calculation convention used by a country or authority.
type Method struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Fajr     float64 `json:"fajr"`
	Isha     float64 `json:"isha"`
	IshaMins int     `json:"ishaMins"`
}

var Methods = []Method{
	{"egypt", "الهيئة المصرية العامة للمساحة", 19.5, 17.5, 0},
	{"mwl", "رابطة العالم الإسلامي", 18, 17, 0},
	{"makkah", "أم القرى (مكة المكرمة)", 18.5, 0, 90},
	{"gulf", "منطقة الخليج", 19.5, 0, 90},
	{"kuwait", "الكويت", 18, 17.5, 0},
	{"qatar", "قطر", 18, 0, 90},
	{"karachi", "جامعة العلوم الإسلامية بكراتشي", 18, 18, 0},
	{"isna", "أمريكا الشمالية (ISNA)", 15, 15, 0},
	{"singapore", "سنغافورة / ماليزيا / إندونيسيا", 20, 18, 0},
	{"turkey", "رئاسة الشؤون الدينية التركية", 18, 17, 0},
	{"tehran", "معهد الجيوفيزياء بطهران", 17.7, 14, 0},
	{"france", "اتحاد المنظمات الإسلامية بفرنسا", 12, 12, 0},
	{"custom", "مخصّص (زوايا يدوية)", 18, 17, 0},
}

func LookupMethod(id string) (Method, bool) {
	for _, m := range Methods {
		if m.ID == id {
			return m, true
		}
	}
	return Method{}, false
}

type Item struct {
	Key, Name string
	At        time.Time
}

type Times struct{ Fajr, Sunrise, Dhuhr, Asr, Maghrib, Isha time.Time }

// All returns the six times in order (sunrise included).
func (t Times) All() []Item {
	return []Item{
		{"fajr", "الفجر", t.Fajr}, {"sunrise", "الشروق", t.Sunrise}, {"dhuhr", "الظهر", t.Dhuhr},
		{"asr", "العصر", t.Asr}, {"maghrib", "المغرب", t.Maghrib}, {"isha", "العشاء", t.Isha},
	}
}

// Prayers returns the five obligatory prayers only.
func (t Times) Prayers() []Item {
	var out []Item
	for _, it := range t.All() {
		if it.Key != "sunrise" {
			out = append(out, it)
		}
	}
	return out
}

// Next returns the first prayer after now within the day.
func Next(t Times, now time.Time) (Item, bool) {
	for _, it := range t.Prayers() {
		if !it.At.IsZero() && it.At.After(now) {
			return it, true
		}
	}
	return Item{}, false
}

func rad(d float64) float64 { return d * math.Pi / 180 }
func deg(r float64) float64 { return r * 180 / math.Pi }
func fix(a, n float64) float64 {
	a = math.Mod(a, n)
	if a < 0 {
		a += n
	}
	return a
}

func julianDay(y, m, d int) int {
	a := (14 - m) / 12
	yy := y + 4800 - a
	mm := m + 12*a - 3
	return d + (153*mm+2)/5 + 365*yy + yy/4 - yy/100 + yy/400 - 32045
}

func sunPosition(d float64) (decl, eqt float64) {
	g := fix(357.529+0.98560028*d, 360)
	q := fix(280.459+0.98564736*d, 360)
	L := fix(q+1.915*math.Sin(rad(g))+0.020*math.Sin(rad(2*g)), 360)
	e := 23.439 - 0.00000036*d
	ra := fix(deg(math.Atan2(math.Cos(rad(e))*math.Sin(rad(L)), math.Cos(rad(L))))/15, 24)
	eqt = q/15 - ra
	if eqt > 12 {
		eqt -= 24
	} else if eqt < -12 {
		eqt += 24
	}
	decl = deg(math.Asin(math.Sin(rad(e)) * math.Sin(rad(L))))
	return
}

func hourAngle(angle, lat, decl float64) float64 {
	x := (-math.Sin(rad(angle)) - math.Sin(rad(decl))*math.Sin(rad(lat))) / (math.Cos(rad(decl)) * math.Cos(rad(lat)))
	if x < -1 || x > 1 {
		return math.NaN()
	}
	return deg(math.Acos(x)) / 15
}

// Compute returns the times for the calendar day of `day`, in its location.
// Near the poles, where the sun never reaches the Fajr/Isha angle (or never sets),
// it falls back to the "one seventh of the night" rule; if there is no sunrise or
// sunset at all, the affected times are left zero.
func Compute(day time.Time, p Params) Times {
	loc := day.Location()
	y, mo, d := day.Date()
	_, off := time.Date(y, mo, d, 12, 0, 0, 0, loc).Zone()
	tz := float64(off) / 3600
	jd := float64(julianDay(y, int(mo), d)) - 2451545.0
	decl, eqt := sunPosition(jd)
	noon := 12 + tz - p.Lon/15 - eqt

	shadow := 1.0
	if p.Hanafi {
		shadow = 2.0
	}
	alt := deg(math.Atan(1 / (shadow + math.Tan(rad(math.Abs(p.Lat-decl))))))

	sunrise := noon - hourAngle(0.833, p.Lat, decl)
	sunset := noon + hourAngle(0.833, p.Lat, decl)
	fajr := noon - hourAngle(p.FajrAngle, p.Lat, decl)
	isha := noon + hourAngle(p.IshaAngle, p.Lat, decl)
	if !math.IsNaN(sunrise) && !math.IsNaN(sunset) {
		night := 24 - (sunset - sunrise)
		if math.IsNaN(fajr) || sunrise-fajr > night/2 {
			fajr = sunrise - night/7
		}
		if p.IshaMinutes > 0 {
			isha = sunset + float64(p.IshaMinutes)/60
		} else if math.IsNaN(isha) || isha-sunset > night/2 {
			isha = sunset + night/7
		}
	}

	mk := func(key string, h float64) time.Time {
		if math.IsNaN(h) {
			return time.Time{}
		}
		h += float64(p.Adjust[key]) / 60
		return time.Date(y, mo, d, 0, int(math.Round(h*60)), 0, 0, loc)
	}
	return Times{
		Fajr:    mk("fajr", fajr),
		Sunrise: mk("sunrise", sunrise),
		Dhuhr:   mk("dhuhr", noon),
		Asr:     mk("asr", noon+hourAngle(-alt, p.Lat, decl)),
		Maghrib: mk("maghrib", sunset),
		Isha:    mk("isha", isha),
	}
}

// Qibla returns the bearing to the Kaaba in degrees from true north.
func Qibla(lat, lon float64) float64 {
	const klat, klon = 21.4225, 39.8262
	dl := rad(klon - lon)
	y := math.Sin(dl)
	x := math.Cos(rad(lat))*math.Tan(rad(klat)) - math.Sin(rad(lat))*math.Cos(dl)
	return fix(deg(math.Atan2(y, x)), 360)
}
