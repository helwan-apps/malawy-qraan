package prayer

import (
	"math"
	"testing"
	"time"
)

func TestCairoDecember(t *testing.T) {
	loc := time.FixedZone("EET", 2*3600)
	tm := Compute(time.Date(2026, 12, 19, 12, 0, 0, 0, loc), Params{Lat: 30.0444, Lon: 31.2357, FajrAngle: 19.5, IshaAngle: 17.5})
	want := map[string]string{"fajr": "05:13", "sunrise": "06:46", "dhuhr": "11:52", "asr": "14:40", "maghrib": "16:58", "isha": "18:22"}
	for _, it := range tm.All() {
		w, _ := time.ParseInLocation("15:04", want[it.Key], loc)
		got := it.At.Hour()*60 + it.At.Minute()
		exp := w.Hour()*60 + w.Minute()
		if math.Abs(float64(got-exp)) > 2 {
			t.Errorf("%s = %s, want about %s", it.Key, it.At.Format("15:04"), want[it.Key])
		}
	}
}

func TestPolarFallbackNeverPanics(t *testing.T) {
	loc := time.FixedZone("CEST", 2*3600)
	tm := Compute(time.Date(2026, 6, 21, 12, 0, 0, 0, loc), Params{Lat: 69.65, Lon: 18.96, FajrAngle: 18, IshaAngle: 17}) // Tromso
	_ = tm.All()
}

func TestQiblaFromCairo(t *testing.T) {
	if q := Qibla(30.0444, 31.2357); q < 130 || q > 138 {
		t.Errorf("qibla from Cairo = %.1f", q)
	}
}
