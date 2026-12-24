package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"time"

	"malawy-qraan/internal/hijri"
	"malawy-qraan/internal/prayer"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// ---------- imsakiya ----------

type ImsakRow struct {
	Day     int    `json:"day"`
	Date    string `json:"date"`
	Weekday int    `json:"weekday"`
	Imsak   string `json:"imsak"`
	Fajr    string `json:"fajr"`
	Sunrise string `json:"sunrise"`
	Dhuhr   string `json:"dhuhr"`
	Asr     string `json:"asr"`
	Maghrib string `json:"maghrib"`
	Isha    string `json:"isha"`
}

type Imsakiya struct {
	Year  int        `json:"year"`
	Start string     `json:"start"`
	Days  int        `json:"days"`
	Rows  []ImsakRow `json:"rows"`
}

func timeStr(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return clock12(t)
}

// Imsakiya builds the timetable of Ramadan of the given Hijri year for the configured place.
func (a *App) Imsakiya(year int) (Imsakiya, error) {
	cfg := a.config()
	loc := cfg.Location()
	first, n := hijri.Month(year, 9, cfg.HijriOffset, loc)
	if n == 0 {
		return Imsakiya{}, fmt.Errorf("سنة هجرية غير صحيحة")
	}
	p := cfg.PrayerParams()
	out := Imsakiya{Year: year, Start: first.Format(dayKey), Days: n}
	for i := 0; i < n; i++ {
		d := first.AddDate(0, 0, i)
		t := prayer.Compute(d, p)
		imsak := time.Time{}
		if !t.Fajr.IsZero() {
			imsak = t.Fajr.Add(-time.Duration(cfg.ImsakMinutes) * time.Minute)
		}
		out.Rows = append(out.Rows, ImsakRow{
			Day: i + 1, Date: d.Format(dayKey), Weekday: int(d.Weekday()),
			Imsak: timeStr(imsak), Fajr: timeStr(t.Fajr), Sunrise: timeStr(t.Sunrise), Dhuhr: timeStr(t.Dhuhr),
			Asr: timeStr(t.Asr), Maghrib: timeStr(t.Maghrib), Isha: timeStr(t.Isha),
		})
	}
	return out, nil
}

// CurrentHijriYear returns the Hijri year of today (for the Ramadan tab).
func (a *App) CurrentHijriYear() int { return hijri.To(a.nowLoc(), a.config().HijriOffset).Year }

// ExportImsakiya saves the Ramadan timetable as CSV (opens a save dialog).
func (a *App) ExportImsakiya(year int) (string, error) {
	im, err := a.Imsakiya(year)
	if err != nil {
		return "", err
	}
	path, err := wr.SaveFileDialog(a.ctx, wr.SaveDialogOptions{
		Title: "حفظ إمساكية رمضان", DefaultFilename: fmt.Sprintf("imsakiya-%d.csv", year),
		Filters: []wr.FileFilter{{DisplayName: "CSV", Pattern: "*.csv"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, _ = f.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(f)
	_ = w.Write([]string{"اليوم", "التاريخ", "الإمساك", "الفجر", "الشروق", "الظهر", "العصر", "المغرب", "العشاء"})
	for _, r := range im.Rows {
		_ = w.Write([]string{fmt.Sprint(r.Day), r.Date, r.Imsak, r.Fajr, r.Sunrise, r.Dhuhr, r.Asr, r.Maghrib, r.Isha})
	}
	w.Flush()
	return path, w.Error()
}

// ---------- fasting tracker ----------

type FastDay struct {
	Date string `json:"date"`
	Kind string `json:"kind"`
}

type FastView struct {
	Owed          int       `json:"owed"`
	Today         string    `json:"today"` // "" | ramadan | qada | sunnah
	RamadanYear   int       `json:"ramadanYear"`
	RamadanFasted int       `json:"ramadanFasted"`
	RamadanDays   int       `json:"ramadanDays"`
	Recent        []FastDay `json:"recent"`
}

func (a *App) FastingStatus() FastView {
	cfg := a.config()
	now := a.nowLoc()
	today := now.Format(dayKey)
	year := hijri.To(now, cfg.HijriOffset).Year
	first, n := hijri.Month(year, 9, cfg.HijriOffset, cfg.Location())
	a.mu.Lock()
	defer a.mu.Unlock()
	f := a.st.Fast
	v := FastView{Owed: f.Owed, Today: f.Log[today], RamadanYear: year, RamadanDays: n}
	for i := 0; i < n; i++ {
		if f.Log[first.AddDate(0, 0, i).Format(dayKey)] == "ramadan" {
			v.RamadanFasted++
		}
	}
	var dates []string
	for d := range f.Log {
		dates = append(dates, d)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))
	for i, d := range dates {
		if i >= 30 {
			break
		}
		v.Recent = append(v.Recent, FastDay{d, f.Log[d]})
	}
	return v
}

// LogFast records what kind of fast the given day was ("" removes it). Logging a qada fast
// reduces the number owed; changing or removing it puts the day back.
func (a *App) LogFast(date, kind string) FastView {
	if date == "" {
		date = a.todayStr()
	}
	switch kind {
	case "", "ramadan", "qada", "sunnah":
	default:
		kind = ""
	}
	a.mu.Lock()
	if a.st.Fast.Log == nil {
		a.st.Fast.Log = map[string]string{}
	}
	prev := a.st.Fast.Log[date]
	if prev == "qada" && kind != "qada" {
		a.st.Fast.Owed++
	}
	if kind == "qada" && prev != "qada" && a.st.Fast.Owed > 0 {
		a.st.Fast.Owed--
	}
	if kind == "" {
		delete(a.st.Fast.Log, date)
	} else {
		a.st.Fast.Log[date] = kind
	}
	_ = a.st.Save()
	a.mu.Unlock()
	return a.FastingStatus()
}

// AddOwedFasts adds (or removes, if negative) days of fasting owed.
func (a *App) AddOwedFasts(n int) FastView {
	a.mu.Lock()
	a.st.Fast.Owed = max(0, a.st.Fast.Owed+n)
	_ = a.st.Save()
	a.mu.Unlock()
	return a.FastingStatus()
}

