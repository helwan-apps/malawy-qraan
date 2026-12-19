package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"malawy-qraan/internal/adhan"
	"malawy-qraan/internal/config"
	"malawy-qraan/internal/geo"
	"malawy-qraan/internal/hijri"
	"malawy-qraan/internal/prayer"
	"malawy-qraan/internal/quran"
	"malawy-qraan/internal/radio"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx    context.Context
	mu     sync.Mutex
	cfg    config.Config
	st     config.State
	q      *quran.Store
	player *radio.Player
}

func NewApp() *App { return &App{q: quran.New(), player: &radio.Player{}} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.cfg = config.Load()
	a.st = config.LoadState()
	_ = a.q.Load()
	go adhan.Run(ctx, func(key, name string) { wr.EventsEmit(ctx, "adhan", name) })
}

func (a *App) shutdown(ctx context.Context) { a.player.Stop() }

func (a *App) config() config.Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}

// ---------- Quran ----------

func (a *App) QuranReady() bool { return a.q.Ready() }

func (a *App) DownloadQuran() error {
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	return a.q.Download(ctx)
}

func (a *App) Surahs() []quran.Surah     { return a.q.Surahs }
func (a *App) GetSurah(n int) []quran.Ayah { return a.q.Surah(n) }
func (a *App) GetPage(p int) []quran.Ayah  { return a.q.Page(p) }
func (a *App) JuzStarts() []quran.Ayah     { return a.q.JuzStarts() }
func (a *App) Search(q string) []quran.Ayah { return a.q.Search(q, 150) }

func (a *App) Bookmarks() []config.Bookmark {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]config.Bookmark(nil), a.st.Bookmarks...)
}

// ToggleBookmark returns true when the bookmark was added.
func (a *App) ToggleBookmark(surah, ayah int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, b := range a.st.Bookmarks {
		if b.Surah == surah && b.Ayah == ayah {
			a.st.Bookmarks = append(a.st.Bookmarks[:i], a.st.Bookmarks[i+1:]...)
			_ = a.st.Save()
			return false
		}
	}
	a.st.Bookmarks = append(a.st.Bookmarks, config.Bookmark{Surah: surah, Ayah: ayah, At: config.Now()})
	_ = a.st.Save()
	return true
}

func (a *App) LastRead() config.Bookmark {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.st.Last.Surah == 0 {
		return config.Bookmark{Surah: 1, Ayah: 1}
	}
	return a.st.Last
}

func (a *App) SetLastRead(surah, ayah int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.st.Last = config.Bookmark{Surah: surah, Ayah: ayah, At: config.Now()}
	_ = a.st.Save()
}

// ---------- Prayer times ----------

type PrayerItem struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Time string `json:"time"`
	Unix int64  `json:"unix"`
}

type PrayerDay struct {
	City     string       `json:"city"`
	Hijri    string       `json:"hijri"`
	Greg     string       `json:"greg"`
	Items    []PrayerItem `json:"items"`
	NextKey  string       `json:"nextKey"`
	NextName string       `json:"nextName"`
	NextUnix int64        `json:"nextUnix"`
	Qibla    float64      `json:"qibla"`
}

func clock12(t time.Time) string {
	suffix := "ص"
	if t.Hour() >= 12 {
		suffix = "م"
	}
	return t.Format("3:04") + " " + suffix
}

func gregText(t time.Time) string {
	return fmt.Sprintf("%s %d %s %d", hijri.Weekdays[t.Weekday()], t.Day(), hijri.GregMonths[t.Month()], t.Year())
}

func hijriText(h hijri.Date) string {
	return fmt.Sprintf("%d %s %d هـ", h.Day, hijri.MonthNames[h.Month], h.Year)
}

func (a *App) Prayer() PrayerDay {
	cfg := a.config()
	now := time.Now().In(cfg.Location())
	p := cfg.PrayerParams()
	t := prayer.Compute(now, p)

	// the Hijri day starts at Maghrib
	hd := hijri.To(now, cfg.HijriOffset)
	if !t.Maghrib.IsZero() && now.After(t.Maghrib) {
		hd = hijri.To(now.AddDate(0, 0, 1), cfg.HijriOffset)
	}

	day := PrayerDay{City: cfg.City, Hijri: hijriText(hd), Greg: gregText(now), Qibla: prayer.Qibla(cfg.Lat, cfg.Lon)}
	for _, it := range t.All() {
		if it.At.IsZero() {
			day.Items = append(day.Items, PrayerItem{it.Key, it.Name, "—", 0})
			continue
		}
		day.Items = append(day.Items, PrayerItem{it.Key, it.Name, clock12(it.At), it.At.Unix()})
	}
	next, ok := prayer.Next(t, now)
	if !ok {
		next = prayer.Compute(now.AddDate(0, 0, 1), p).Prayers()[0]
	}
	day.NextKey, day.NextName, day.NextUnix = next.Key, next.Name, next.At.Unix()
	return day
}

// ---------- Hijri calendar ----------

type HijriInfo struct {
	Day       int    `json:"day"`
	Month     int    `json:"month"`
	Year      int    `json:"year"`
	MonthName string `json:"monthName"`
	Text      string `json:"text"`
	Greg      string `json:"greg"`
	Event     string `json:"event"`
}

func (a *App) info(t time.Time) HijriInfo {
	h := hijri.To(t, a.config().HijriOffset)
	return HijriInfo{h.Day, h.Month, h.Year, hijri.MonthNames[h.Month], hijriText(h), gregText(t), hijri.Event(h.Month, h.Day)}
}

func (a *App) HijriToday() HijriInfo { return a.info(time.Now().In(a.config().Location())) }

func (a *App) GregToHijri(y, m, d int) (HijriInfo, error) {
	if m < 1 || m > 12 || d < 1 || d > 31 {
		return HijriInfo{}, fmt.Errorf("تاريخ غير صحيح")
	}
	return a.info(time.Date(y, time.Month(m), d, 12, 0, 0, 0, a.config().Location())), nil
}

func (a *App) HijriToGreg(y, m, d int) (HijriInfo, error) {
	t, ok := hijri.From(y, m, d, a.config().HijriOffset, a.config().Location())
	if !ok {
		return HijriInfo{}, fmt.Errorf("تاريخ هجري غير صحيح")
	}
	return a.info(t), nil
}

type GridDay struct {
	H     int    `json:"h"`
	G     string `json:"g"`
	Event string `json:"event"`
	Today bool   `json:"today"`
}

type MonthGrid struct {
	Year         int       `json:"year"`
	Month        int       `json:"month"`
	MonthName    string    `json:"monthName"`
	StartWeekday int       `json:"startWeekday"` // 0 = Sunday
	GregRange    string    `json:"gregRange"`
	Days         []GridDay `json:"days"`
}

func (a *App) HijriMonth(y, m int) (MonthGrid, error) {
	for m > 12 {
		m -= 12
		y++
	}
	for m < 1 {
		m += 12
		y--
	}
	cfg := a.config()
	loc := cfg.Location()
	off := cfg.HijriOffset
	first, n := hijri.Month(y, m, off, loc)
	if n == 0 {
		return MonthGrid{}, fmt.Errorf("شهر غير صحيح")
	}
	g := MonthGrid{Year: y, Month: m, MonthName: hijri.MonthNames[m], StartWeekday: int(first.Weekday())}
	today := time.Now().In(loc)
	for i := 0; i < n; i++ {
		d := first.AddDate(0, 0, i)
		g.Days = append(g.Days, GridDay{
			H: i + 1, G: fmt.Sprintf("%d/%d", d.Day(), int(d.Month())),
			Event: hijri.Event(m, i+1),
			Today: d.Year() == today.Year() && d.YearDay() == today.YearDay(),
		})
	}
	last := first.AddDate(0, 0, n-1)
	g.GregRange = fmt.Sprintf("%s – %s %d", hijri.GregMonths[first.Month()], hijri.GregMonths[last.Month()], last.Year())
	return g, nil
}

// ---------- Radio & recitation ----------

func (a *App) Stations() []config.Station { return a.config().Stations }
func (a *App) Reciters() []radio.Reciter  { return radio.Reciters }
func (a *App) NowPlaying() string         { return a.player.Title() }
func (a *App) StopAudio()                 { a.player.Stop() }

func (a *App) PlayStation(id string) error {
	for _, s := range a.config().Stations {
		if s.ID == id {
			return a.player.Play(s.Name, s.URL)
		}
	}
	return fmt.Errorf("محطة غير موجودة")
}

func (a *App) PlayURL(name, url string) error {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return fmt.Errorf("الرابط لازم يبدأ بـ http أو https")
	}
	return a.player.Play(name, url)
}

// PlayRecitation plays from (surah, fromAyah) to the end of the surah; toAyah = 0 means to the end.
func (a *App) PlayRecitation(surah, fromAyah, toAyah int) error {
	info, ok := a.q.Info(surah)
	if !ok {
		return fmt.Errorf("القرآن غير محمّل بعد")
	}
	if toAyah <= 0 || toAyah > info.Count {
		toAyah = info.Count
	}
	if fromAyah < 1 || fromAyah > toAyah {
		fromAyah = 1
	}
	rec := a.config().Reciter
	var urls []string
	for i := fromAyah; i <= toAyah; i++ {
		urls = append(urls, radio.AyahURL(rec, surah, i))
	}
	return a.player.Play(fmt.Sprintf("%s — من الآية %d", info.Name, fromAyah), urls...)
}

// ---------- Settings ----------

func (a *App) GetConfig() config.Config { return a.config() }

func (a *App) SaveConfig(c config.Config) error {
	if c.Adjust == nil {
		c.Adjust = map[string]int{}
	}
	if c.FontSize < 18 || c.FontSize > 72 {
		c.FontSize = 30
	}
	a.mu.Lock()
	a.cfg = c
	a.mu.Unlock()
	return c.Save()
}

func (a *App) TestAdhan(kind string) {
	key := "dhuhr"
	if kind == "fajr" {
		key = "fajr"
	}
	adhan.Fire(a.config(), key, "التجربة")
}

type AdhanStatus struct {
	Ready bool `json:"ready"`
	Fajr  bool `json:"fajr"`
}

func usable(src string) bool {
	if src == "" {
		return false
	}
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return true
	}
	_, err := os.Stat(src)
	return err == nil
}

func (a *App) AdhanStatus() AdhanStatus {
	c := a.config()
	return AdhanStatus{Ready: usable(c.AdhanSource), Fajr: usable(c.AdhanFajrSource)}
}

func (a *App) setAdhan(kind, path string) error {
	a.mu.Lock()
	if kind == "fajr" {
		a.cfg.AdhanFajrSource = path
	} else {
		a.cfg.AdhanSource = path
	}
	c := a.cfg
	a.mu.Unlock()
	return c.Save()
}

// ChooseAdhan opens a file dialog, copies the chosen audio into the config folder and uses it.
// kind is "main" or "fajr". It returns "" if the dialog was cancelled.
func (a *App) ChooseAdhan(kind string) (string, error) {
	src, err := wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{
		Title:   "اختر ملف الأذان",
		Filters: []wr.FileFilter{{DisplayName: "ملفات صوتية", Pattern: "*.mp3;*.ogg;*.opus;*.wav;*.flac;*.m4a;*.aac"}},
	})
	if err != nil || src == "" {
		return "", err
	}
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	dst, err := saveAudio(in, "adhan-"+kind, filepath.Ext(src))
	if err != nil {
		return "", err
	}
	return dst, a.setAdhan(kind, dst)
}

// DownloadAdhan fetches an audio file from a URL you provide and stores it locally.
func (a *App) DownloadAdhan(kind, url string) (string, error) {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "", fmt.Errorf("الرابط لازم يبدأ بـ http أو https")
	}
	resp, err := (&http.Client{Timeout: 90 * time.Second}).Get(url)
	if err != nil {
		return "", fmt.Errorf("تعذّر التحميل: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("الرابط رجّع الحالة %d", resp.StatusCode)
	}
	ext := filepath.Ext(strings.Split(url, "?")[0])
	dst, err := saveAudio(io.LimitReader(resp.Body, 25<<20), "adhan-"+kind, ext)
	if err != nil {
		return "", err
	}
	return dst, a.setAdhan(kind, dst)
}

func saveAudio(r io.Reader, name, ext string) (string, error) {
	switch strings.ToLower(ext) {
	case ".mp3", ".ogg", ".opus", ".wav", ".flac", ".m4a", ".aac":
	default:
		ext = ".mp3"
	}
	dst := filepath.Join(config.Dir(), name+strings.ToLower(ext))
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if n, err := io.Copy(f, r); err != nil || n == 0 {
		return "", fmt.Errorf("الملف فارغ أو تعذّرت الكتابة")
	}
	return dst, nil
}

func (a *App) StopAdhan() { adhan.StopAdhan() }

// ---------- Locations ----------

func (a *App) Cities() []geo.City          { return geo.Cities }
func (a *App) Methods() []prayer.Method    { return prayer.Methods }
func (a *App) SystemTimezone() string      { return time.Local.String() }
