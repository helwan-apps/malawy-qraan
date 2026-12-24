// Package config stores settings and reading state as JSON under ~/.config/malawy-qraan.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"malawy-qraan/internal/hijri"
	"malawy-qraan/internal/prayer"
)

type Station struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Config struct {
	Country      string         `json:"country"`
	City         string         `json:"city"`
	Timezone     string         `json:"timezone"` // IANA name, e.g. Africa/Cairo
	Method       string         `json:"method"`   // see prayer.Methods
	Lat          float64        `json:"lat"`
	Lon          float64        `json:"lon"`
	FajrAngle    float64        `json:"fajrAngle"`
	IshaAngle    float64        `json:"ishaAngle"`
	Hanafi       bool           `json:"hanafi"`
	Adjust       map[string]int `json:"adjust"`
	HijriOffset  int            `json:"hijriOffset"`
	HijriMethod  string         `json:"hijriMethod"` // umalqura | tabular
	AdhanEnabled bool           `json:"adhanEnabled"`
	AdhanSource  string         `json:"adhanSource"` // local file or URL, empty = notification only
	AdhanFajrSource string      `json:"adhanFajrSource"` // optional separate Fajr adhan
	AdhanVolume  int            `json:"adhanVolume"`  // 1-100
	PreReminderMin  int         `json:"preReminderMin"` // 0 = off
	FridayKahf      bool        `json:"fridayKahf"`
	FastingReminder bool        `json:"fastingReminder"`
	DailyAyah       bool        `json:"dailyAyah"`
	Notify       bool           `json:"notify"`
	Reciter      string         `json:"reciter"`
	FontSize     int            `json:"fontSize"`
	Theme        string         `json:"theme"` // night | paper
	Stations     []Station      `json:"stations"`
	Riwaya       string         `json:"riwaya"`     // hafs | warsh | qalun
	RiwayaReciters map[string]string `json:"riwayaReciters"` // reciter chosen per riwaya (Hafs uses Reciter)
	Tajweed      bool           `json:"tajweed"`    // colour the tajweed rules
	Lang         string         `json:"lang"`       // user interface language: ar | en
	SetupDone    bool           `json:"setupDone"`  // the first-run guide was completed or skipped
	SyncDir      string         `json:"syncDir"`    // folder kept in sync across devices (Syncthing, Nextcloud, ...)
	AdhkarReminders  bool       `json:"adhkarReminders"`
	RamadanReminders bool       `json:"ramadanReminders"`
	ImsakMinutes int            `json:"imsakMinutes"` // imsak = fajr minus this
	Fonts        map[string]string `json:"fonts"`   // riwaya id -> font file copied into the config folder
	LineHeight   float64        `json:"lineHeight"` // reading comfort
	PageWidth    int            `json:"pageWidth"`
	Warm         bool           `json:"warm"`       // warm (blue-light) filter
	ColorWaqf    bool           `json:"colorWaqf"`
}

type Note struct {
	Text string `json:"text"`
	At   int64  `json:"at"`
}

type Bookmark struct {
	Riwaya string `json:"riwaya,omitempty"` // empty = Hafs
	Surah int   `json:"surah"`
	Ayah  int   `json:"ayah"`
	At    int64 `json:"at"`
}

type State struct {
	Bookmarks []Bookmark       `json:"bookmarks"`
	Last      Bookmark         `json:"last"`
	Goal      int              `json:"goal"`    // pages per day
	Read      []int            `json:"read"`    // pages read in the current khatma
	Khatmas   int              `json:"khatmas"` // completed khatmas
	Daily     map[string][]int `json:"daily"`   // date -> pages marked that day
	Tasbih    map[string]int   `json:"tasbih"`
	Notes     map[string]Note  `json:"notes"` // "surah:ayah" (or "riwaya:surah:ayah") -> note
	Adhkar    map[string]map[string]bool `json:"adhkar"` // date -> {morning, evening}
	Fast      Fasting          `json:"fast"`
}

// Fasting tracks the fasts owed (qada) and the days fasted.
type Fasting struct {
	Owed int               `json:"owed"`
	Log  map[string]string `json:"log"` // date -> ramadan | qada | sunnah
}

func Dir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	d := filepath.Join(base, "malawy-qraan")
	_ = os.MkdirAll(d, 0o755)
	return d
}

func Default() Config {
	return Config{
		Country: "مصر", City: "القاهرة", Timezone: "Africa/Cairo", Method: "egypt", Lat: 30.0444, Lon: 31.2357,
		FajrAngle: 19.5, IshaAngle: 17.5,
		Adjust:       map[string]int{},
		AdhanEnabled: true, Notify: true, AdhanVolume: 80,
		Riwaya: "hafs", HijriMethod: "umalqura", LineHeight: 2.4, PageWidth: 860, ColorWaqf: true,
		PreReminderMin: 10, FridayKahf: true, FastingReminder: true, DailyAyah: true,
		Lang: "ar", AdhkarReminders: true, RamadanReminders: true, ImsakMinutes: 10,
		Reciter: "Alafasy_128kbps", FontSize: 30, Theme: "night",
		Stations: []Station{
			{"cairo", "إذاعة القرآن الكريم من القاهرة", "https://stream.radiojar.com/8s5u5tpdtwzuv"},
			{"mix", "إذاعة متنوعة لكبار القراء", "https://backup.qurango.net/radio/mix"},
			{"alafasy", "مشاري العفاسي", "https://backup.qurango.net/radio/mishary_alafasi"},
		},
	}
}

func readJSON(name string, v any) error {
	b, err := os.ReadFile(filepath.Join(Dir(), name))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func writeJSON(name string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(Dir(), name+".tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(Dir(), name))
}

func Load() Config {
	c := Default()
	_ = readJSON("config.json", &c)
	if c.Adjust == nil {
		c.Adjust = map[string]int{}
	}
	if c.AdhanVolume <= 0 || c.AdhanVolume > 100 {
		c.AdhanVolume = 80
	}
	if c.Riwaya == "" {
		c.Riwaya = "hafs"
	}
	if c.Lang == "" {
		c.Lang = "ar"
	}
	if c.ImsakMinutes < 0 || c.ImsakMinutes > 60 {
		c.ImsakMinutes = 10
	}
	if c.HijriMethod == "" {
		c.HijriMethod = "umalqura"
	}
	hijri.SetMethod(c.HijriMethod)
	if c.LineHeight < 1.6 || c.LineHeight > 3.6 {
		c.LineHeight = 2.4
	}
	if c.PageWidth < 520 || c.PageWidth > 1400 {
		c.PageWidth = 860
	}
	if c.Fonts == nil {
		c.Fonts = map[string]string{}
	}
	return c
}

func (c Config) Save() error { return writeJSON("config.json", c) }

func (c Config) PrayerParams() prayer.Params {
	p := prayer.Params{Lat: c.Lat, Lon: c.Lon, FajrAngle: c.FajrAngle, IshaAngle: c.IshaAngle, Hanafi: c.Hanafi, Adjust: c.Adjust}
	if m, ok := prayer.LookupMethod(c.Method); ok && m.ID != "custom" {
		p.FajrAngle, p.IshaAngle, p.IshaMinutes = m.Fajr, m.Isha, m.IshaMins
	}
	return p
}

// Location returns the configured time zone, or the system one if it is unknown.
func (c Config) Location() *time.Location {
	if c.Timezone != "" {
		if l, err := time.LoadLocation(c.Timezone); err == nil {
			return l
		}
	}
	return time.Local
}

func LoadState() State {
	var s State
	_ = readJSON("state.json", &s)
	return s
}

func (s State) Save() error { return writeJSON("state.json", s) }

func Now() int64 { return time.Now().Unix() }
