// Package adhan schedules the call to prayer: desktop notification + audio.
// Only one scheduler runs at a time (file lock), so the GUI and the systemd
// daemon never double-fire.
package adhan

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"malawy-qraan/internal/config"
	"malawy-qraan/internal/prayer"
	"malawy-qraan/internal/radio"
)

var player = &radio.Player{}

// Fire notifies and plays the adhan (used by the scheduler and the test button).
func Fire(cfg config.Config, key, name string) {
	if cfg.Notify {
		_ = exec.Command("notify-send", "-a", "ملاوي قرآن", "حان الآن موعد أذان "+name, "حيّ على الصلاة").Start()
	}
	src := cfg.AdhanSource
	if key == "fajr" && cfg.AdhanFajrSource != "" {
		src = cfg.AdhanFajrSource
	}
	if src != "" {
		player.Args = []string{fmt.Sprintf("--volume=%d", cfg.AdhanVolume)}
		_ = player.Play("الأذان", src)
	}
}

func StopAdhan() { player.Stop() }

func acquireLock() (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(config.Dir(), "adhan.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// Run blocks until ctx is cancelled. It returns immediately if another scheduler holds the lock.
func Run(ctx context.Context, onFire func(key, name string)) {
	lock, err := acquireLock()
	if err != nil {
		return
	}
	defer lock.Close()

	fired := map[string]bool{}
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		cfg := config.Load()
		if cfg.AdhanEnabled {
			now := time.Now().In(cfg.Location())
			for _, it := range prayer.Compute(now, cfg.PrayerParams()).Prayers() {
				if it.At.IsZero() || now.Before(it.At) || now.Sub(it.At) > 2*time.Minute {
					continue
				}
				k := it.At.Format("2006-01-02") + it.Key
				if fired[k] {
					continue
				}
				fired[k] = true
				if len(fired) > 40 {
					fired = map[string]bool{k: true}
				}
				Fire(cfg, it.Key, it.Name)
				if onFire != nil {
					onFire(it.Key, it.Name)
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
