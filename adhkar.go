package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"malawy-qraan/internal/config"
)

// Adhkar come from the Hisn al-Muslim dataset in the Islamic-Pro-azkar-API project
// (structured JSON of the adhkar of Sheikh Sa'eed Al-Qahtani). The text is downloaded, never typed here.

const adhkarBase = "https://raw.githubusercontent.com/YousefAsalya/Islamic-Pro-azkar-API/main/"

func adhkarPath(lang string) string { return filepath.Join(config.Dir(), "adhkar-"+lang+".json") }

func okLang(l string) string {
	if l == "en" {
		return "en"
	}
	return "ar"
}

type rawDhikr struct {
	ID    json.RawMessage `json:"id"`
	Text  string          `json:"text"`
	Count json.RawMessage `json:"count"`
	Audio string          `json:"audio"`
}
type rawAdhkarCat struct {
	ID       json.RawMessage `json:"id"`
	Category string          `json:"category"`
	Array    []rawDhikr      `json:"array"`
}

func flexInt(raw json.RawMessage, def int) int {
	var n int
	if json.Unmarshal(raw, &n) == nil {
		return n
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		if v, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
			return v
		}
	}
	var f float64
	if json.Unmarshal(raw, &f) == nil {
		return int(f)
	}
	return def
}

func (a *App) loadAdhkar(lang string) []rawAdhkarCat {
	b, err := os.ReadFile(adhkarPath(okLang(lang)))
	if err != nil {
		return nil
	}
	var cats []rawAdhkarCat
	if json.Unmarshal(b, &cats) != nil {
		return nil
	}
	return cats
}

func (a *App) AdhkarInstalled(lang string) bool { return len(a.loadAdhkar(lang)) > 0 }

func (a *App) AdhkarDownload(lang string) error {
	lang = okLang(lang)
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Get(adhkarBase + "data/" + lang + ".json")
	if err != nil {
		return fmt.Errorf("تعذّر الاتصال بالمصدر: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("المصدر رجّع الحالة %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return err
	}
	var cats []rawAdhkarCat
	if err := json.Unmarshal(b, &cats); err != nil {
		return fmt.Errorf("صيغة غير متوقعة: %w", err)
	}
	n := 0
	for _, c := range cats {
		n += len(c.Array)
	}
	if len(cats) < 20 || n < 100 {
		return fmt.Errorf("بيانات الأذكار ناقصة (%d تصنيفًا، %d ذكرًا)", len(cats), n)
	}
	tmp := adhkarPath(lang) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, adhkarPath(lang))
}

type AdhkarCat struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type AdhkarItem struct {
	ID    int    `json:"id"`
	Text  string `json:"text"`
	Count int    `json:"count"`
	Audio string `json:"audio"`
}

func (a *App) AdhkarCategories(lang string) []AdhkarCat {
	var out []AdhkarCat
	for i, c := range a.loadAdhkar(lang) {
		out = append(out, AdhkarCat{flexInt(c.ID, i+1), c.Category, len(c.Array)})
	}
	return out
}

func (a *App) AdhkarItems(lang string, id int) []AdhkarItem {
	for i, c := range a.loadAdhkar(lang) {
		if flexInt(c.ID, i+1) != id {
			continue
		}
		var out []AdhkarItem
		for k, d := range c.Array {
			audio := ""
			if d.Audio != "" {
				audio = adhkarBase + strings.TrimPrefix(d.Audio, "/")
			}
			out = append(out, AdhkarItem{flexInt(d.ID, k+1), d.Text, max(1, flexInt(d.Count, 1)), audio})
		}
		return out
	}
	return nil
}

// AdhkarDone returns which of today's morning / evening adhkar were completed.
func (a *App) AdhkarDone() map[string]bool {
	today := a.todayStr()
	a.mu.Lock()
	defer a.mu.Unlock()
	out := map[string]bool{}
	for k, v := range a.st.Adhkar[today] {
		out[k] = v
	}
	return out
}

func (a *App) MarkAdhkar(kind string, done bool) {
	today := a.todayStr()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.st.Adhkar == nil {
		a.st.Adhkar = map[string]map[string]bool{}
	}
	if a.st.Adhkar[today] == nil {
		a.st.Adhkar[today] = map[string]bool{}
	}
	a.st.Adhkar[today][kind] = done
	_ = a.st.Save()
}
