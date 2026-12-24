package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"malawy-qraan/internal/adhan"
	"malawy-qraan/internal/config"
)

const appVersion = "2.1.0"

// DiagItem is one line of the self-check.
type DiagItem struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
	Fix    string `json:"fix"`
}

func lookup(name string) (string, bool) {
	p, err := exec.LookPath(name)
	return p, err == nil
}

// Diagnostics checks what the app needs on this machine and says how to fix what is missing.
func (a *App) Diagnostics() []DiagItem {
	var out []DiagItem
	add := func(name string, ok bool, detail, fix string) { out = append(out, DiagItem{name, ok, detail, fix}) }

	p, ok := lookup("mpv")
	add("mpv — تشغيل الصوت (التلاوة والأذان والراديو)", ok, p, "sudo pacman -S mpv")
	if runtime.GOOS == "linux" {
		p, ok = lookup("notify-send")
		add("notify-send — إشعارات سطح المكتب", ok, p, "sudo pacman -S libnotify")
	}
	rec := ""
	for _, t := range []string{"pw-record", "parecord", "arecord"} {
		if p, ok := lookup(t); ok {
			rec = p
			break
		}
	}
	add("أداة التسجيل الصوتي", rec != "", rec, "sudo pacman -S pipewire")
	p, ok = lookup("ffmpeg")
	add("ffmpeg — مقارنة شكل الصوت (اختياري)", ok, p, "sudo pacman -S ffmpeg")

	add("نص المصحف", a.q.Ready(), "", "من تبويب المصحف اضغط «تحميل المصحف»")
	fileInfo := func(name, label, fix string) {
		st, err := os.Stat(filepath.Join(config.Dir(), name))
		detail := ""
		if err == nil {
			detail = fmt.Sprintf("%d KB", st.Size()/1024)
		}
		add(label, err == nil, detail, fix)
	}
	fileInfo("tajweed.json", "بيانات التجويد (اختياري)", "فعّل «تلوين أحكام التجويد» من زر «تنسيق»")
	fileInfo("adhkar-ar.json", "الأذكار (اختياري)", "من تبويب الأذكار اضغط «تحميل الأذكار»")

	cfg := a.config()
	add("ملف الأذان", cfg.AdhanSource != "" && usable(cfg.AdhanSource), cfg.AdhanSource, "من الإعدادات اضغط «اختيار ملف» في قسم الأذان")
	add("أيقونة الصينية والأذان التلقائي", adhan.Running(), "", "شغّل: malawy-qraan --daemon")
	_, tzErr := time.LoadLocation(cfg.Timezone)
	add("المنطقة الزمنية", cfg.Timezone != "" && tzErr == nil, cfg.Timezone, "اختر مدينتك من الإعدادات")
	add("الموقع", cfg.Lat != 0 || cfg.Lon != 0, fmt.Sprintf("%s (%.3f, %.3f)", cfg.City, cfg.Lat, cfg.Lon), "اختر مدينتك أو أدخل الإحداثيات في الإعدادات")

	if runtime.GOOS == "linux" {
		if b, err := exec.Command("fc-list", ":", "family").Output(); err == nil {
			s := strings.ToLower(string(b))
			good := strings.Contains(s, "amiri") || strings.Contains(s, "scheherazade") || strings.Contains(s, "kfgqpc") || strings.Contains(s, "naskh")
			add("خط عربي للمصحف", good, "", "ثبّت خطًا قرآنيًا: ttf-amiri (AUR) أو ttf-scheherazade-new أو noto-fonts")
		}
	}
	return out
}

// NetworkCheck tests the servers the app downloads from.
func (a *App) NetworkCheck() []DiagItem {
	hosts := []struct{ name, url string }{
		{"alquran.cloud — نص المصحف والتفسير", "https://api.alquran.cloud/v1/surah/1"},
		{"everyayah.com — التلاوة", "https://everyayah.com/data/Alafasy_128kbps/001001.mp3"},
		{"quran-json — ورش وقالون", "https://quran-json.risanb.com/text/warsh/chapters/1.json"},
		{"GitHub — الأذكار والتجويد", "https://raw.githubusercontent.com/YousefAsalya/Islamic-Pro-azkar-API/main/data/ar.json"},
	}
	out := make([]DiagItem, len(hosts))
	var wg sync.WaitGroup
	for i, h := range hosts {
		wg.Add(1)
		go func(i int, name, url string) {
			defer wg.Done()
			start := time.Now()
			resp, err := (&http.Client{Timeout: 8 * time.Second}).Get(url)
			if err != nil {
				out[i] = DiagItem{name, false, "لا اتصال", "تأكد من الإنترنت أو الجدار الناري"}
				return
			}
			resp.Body.Close()
			out[i] = DiagItem{name, resp.StatusCode == 200, fmt.Sprintf("HTTP %d · %d ms", resp.StatusCode, time.Since(start).Milliseconds()), "المصدر لا يردّ كما ينبغي الآن؛ أعد المحاولة لاحقًا"}
		}(i, h.name, h.url)
	}
	wg.Wait()
	return out
}

func logPath() string { return filepath.Join(config.Dir(), "malawy-qraan.log") }

// LogTail returns the last n lines of the log file.
func (a *App) LogTail(n int) string {
	b, err := os.ReadFile(logPath())
	if err != nil {
		return "(لا يوجد سجل بعد)"
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// DiagnosticsReport is a text you can paste when asking for help.
func (a *App) DiagnosticsReport() string {
	var b strings.Builder
	fmt.Fprintf(&b, "malawy-qraan %s\nOS: %s/%s · Go %s\nconfig: %s\n\n", appVersion, runtime.GOOS, runtime.GOARCH, runtime.Version(), config.Dir())
	for _, d := range a.Diagnostics() {
		mark := "OK  "
		if !d.OK {
			mark = "FAIL"
		}
		fmt.Fprintf(&b, "[%s] %s %s\n", mark, d.Name, d.Detail)
	}
	b.WriteString("\n--- last log lines ---\n")
	b.WriteString(a.LogTail(40))
	return b.String()
}
