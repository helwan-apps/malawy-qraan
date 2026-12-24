// Package adhan schedules the call to prayer and the reminders (pre-adhan, Friday Kahf,
// fasting, ayah of the day). Only one scheduler runs at a time (file lock), so the tray
// daemon and any other process never double-fire.
package adhan

import (
	"context"
	"fmt"
	"log"
	"time"

	"malawy-qraan/internal/config"
	"malawy-qraan/internal/hijri"
	"malawy-qraan/internal/prayer"
	"malawy-qraan/internal/quran"
	"malawy-qraan/internal/radio"
)

var player = &radio.Player{}

func notify(cfg config.Config, title, body string) {
	if cfg.Notify {
		sysNotify(title, body)
	}
}

// Fire notifies and plays the adhan (used by the scheduler and the test button).
func Fire(cfg config.Config, key, name string) {
	log.Printf("adhan: %s (%s) source=%q", name, key, cfg.AdhanSource)
	notify(cfg, "حان الآن موعد أذان "+name, "حيّ على الصلاة")
	src := cfg.AdhanSource
	if key == "fajr" && cfg.AdhanFajrSource != "" {
		src = cfg.AdhanFajrSource
	}
	if src != "" {
		player.Args = []string{fmt.Sprintf("--volume=%d", cfg.AdhanVolume), "--title=malawy-adhan-audio"}
		_ = player.Play("الأذان", src)
	}
}

// StopAdhan stops the adhan, including one started by the background daemon.
func StopAdhan() {
	player.Stop()
	stopOther()
}

// Running reports whether a daemon already holds the lock.
func Running() bool {
	f, err := Lock()
	if err != nil {
		return true
	}
	f.Close()
	return false
}

// Run blocks until ctx is cancelled. The caller must already hold Lock().
func Run(ctx context.Context, onFire func(key, name string)) {
	q := quran.New()
	_ = q.Load()
	fired := map[string]bool{}
	lastDay := ""
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		cfg := config.Load()
		now := time.Now().In(cfg.Location())
		if d := now.Format("2006-01-02"); d != lastDay {
			fired, lastDay = map[string]bool{}, d
		}
		once := func(k string) bool {
			if fired[k] {
				return false
			}
			fired[k] = true
			return true
		}
		due := func(at time.Time) bool {
			return !at.IsZero() && !now.Before(at) && now.Sub(at) < 2*time.Minute
		}
		times := prayer.Compute(now, cfg.PrayerParams())

		for _, it := range times.Prayers() {
			if cfg.AdhanEnabled && due(it.At) && once("adhan-"+it.Key) {
				Fire(cfg, it.Key, it.Name)
				if onFire != nil {
					onFire(it.Key, it.Name)
				}
			}
			if m := cfg.PreReminderMin; m > 0 && due(it.At.Add(-time.Duration(m)*time.Minute)) && once("pre-"+it.Key) {
				notify(cfg, fmt.Sprintf("باقي %d دقيقة على أذان %s", m, it.Name), "")
			}
		}

		if due(times.Sunrise) {
			if cfg.FridayKahf && now.Weekday() == time.Friday && once("kahf") {
				notify(cfg, "جمعة مباركة", "لا تنسَ قراءة سورة الكهف والإكثار من الصلاة على النبي ﷺ")
			}
			if cfg.DailyAyah && once("ayah") {
				if !q.Ready() {
					_ = q.Load()
				}
				if a, ok := q.AyahAt((now.YearDay()*997 + now.Year()*31) % 6236); ok {
					notify(cfg, fmt.Sprintf("آية اليوم — %s : %d", q.SurahName(a.Surah), a.N), a.Text)
				}
			}
		}
		today := now.Format("2006-01-02")
		if cfg.AdhkarReminders {
			done := config.LoadState().Adhkar[today]
			if due(times.Fajr.Add(20*time.Minute)) && !done["morning"] && once("adhkar-m") {
				notify(cfg, "أذكار الصباح", "حان وقت أذكار الصباح. افتح ملاوي قرآن ثم الأذكار.")
			}
			if due(times.Asr.Add(15*time.Minute)) && !done["evening"] && once("adhkar-e") {
				notify(cfg, "أذكار المساء", "حان وقت أذكار المساء. افتح ملاوي قرآن ثم الأذكار.")
			}
		}
		if cfg.RamadanReminders && hijri.To(now, cfg.HijriOffset).Month == 9 && cfg.ImsakMinutes > 0 && !times.Fajr.IsZero() {
			if due(times.Fajr.Add(-time.Duration(cfg.ImsakMinutes)*time.Minute)) && once("imsak") {
				notify(cfg, "وقت الإمساك", fmt.Sprintf("باقي %d دقائق على أذان الفجر", cfg.ImsakMinutes))
			}
		}
		if cfg.FastingReminder && due(times.Isha) && once("fast") {
			tom := now.AddDate(0, 0, 1)
			if note := hijri.FastingNote(tom.Weekday(), hijri.To(tom, cfg.HijriOffset)); note != "" {
				notify(cfg, "تذكير بالصيام", note)
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
