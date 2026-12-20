package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"fyne.io/systray"

	"malawy-qraan/internal/adhan"
	"malawy-qraan/internal/config"
	"malawy-qraan/internal/prayer"
)

//go:embed packaging/tray.png
var trayIcon []byte

func spawnDetached(args ...string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}

// ensureDaemon starts the tray/adhan daemon if it is not running yet.
func ensureDaemon() {
	if !adhan.Running() {
		spawnDetached("--daemon")
	}
}

// runDaemon: tray icon + automatic adhan. Blocks until "Exit" or a signal.
func runDaemon() {
	lock, err := adhan.Lock()
	if err != nil {
		return // already running
	}
	defer lock.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go adhan.Run(ctx, nil)
	go func() { <-ctx.Done(); systray.Quit() }()
	systray.Run(func() { trayReady(ctx) }, stop)
}

func nextLabel(cfg config.Config) string {
	now := time.Now().In(cfg.Location())
	p := cfg.PrayerParams()
	it, ok := prayer.Next(prayer.Compute(now, p), now)
	if !ok {
		it = prayer.Compute(now.AddDate(0, 0, 1), p).Prayers()[0]
	}
	if it.At.IsZero() {
		return "ملاوي قرآن"
	}
	return fmt.Sprintf("الصلاة القادمة: %s %s", it.Name, clock12(it.At))
}

func trayReady(ctx context.Context) {
	systray.SetIcon(trayIcon)
	systray.SetTitle("ملاوي قرآن")
	systray.SetTooltip("ملاوي قرآن")

	next := systray.AddMenuItem("…", "")
	next.Disable()
	systray.AddSeparator()
	open := systray.AddMenuItem("فتح ملاوي قرآن", "")
	toggle := systray.AddMenuItem("", "")
	halt := systray.AddMenuItem("إيقاف صوت الأذان", "")
	test := systray.AddMenuItem("تجربة الأذان", "")
	systray.AddSeparator()
	quit := systray.AddMenuItem("خروج (يوقف الأذان التلقائي)", "")

	refresh := func() {
		cfg := config.Load()
		label := nextLabel(cfg)
		next.SetTitle(label)
		systray.SetTooltip(label)
		if cfg.AdhanEnabled {
			toggle.SetTitle("الأذان التلقائي: مفعّل ✓")
		} else {
			toggle.SetTitle("الأذان التلقائي: متوقف")
		}
	}
	refresh()

	go func() {
		tick := time.NewTicker(30 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				refresh()
			case <-open.ClickedCh:
				spawnDetached()
			case <-toggle.ClickedCh:
				cfg := config.Load()
				cfg.AdhanEnabled = !cfg.AdhanEnabled
				_ = cfg.Save()
				refresh()
			case <-halt.ClickedCh:
				adhan.StopAdhan()
			case <-test.ClickedCh:
				adhan.Fire(config.Load(), "dhuhr", "التجربة")
			case <-quit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}
