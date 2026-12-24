package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"malawy-qraan/internal/config"
	"malawy-qraan/internal/quran"
	"malawy-qraan/internal/radio"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// ---------- search, similar ayahs, repeated ayahs, navigation ----------

// Search modes: phrase | word | all. riw is hafs, warsh or qalun.
func (a *App) Search(q, mode, riw string) []quran.Hit { return a.corpFor(riw).SearchV2(q, mode, 200) }

func (a *App) SimilarAyahs(riw string, surah, ayah int) []quran.SimilarHit {
	return a.corpFor(riw).Similar(surah, ayah, 12)
}

func (a *App) Occurrences(riw string, surah, ayah int) []quran.Occ {
	return a.corpFor(riw).Occurrences(surah, ayah)
}

func (a *App) JuzStartsOf(riw string) []quran.Ayah    { return a.corpFor(riw).JuzStarts() }
func (a *App) QuarterStarts(riw string) []quran.Ayah { return a.corpFor(riw).QuarterStarts() }

// AyahExtra returns the tafsir or translation of a verse. Those texts are numbered on Hafs,
// so for Warsh and Qalun the Hafs verses the verse covers are joined.
func (a *App) AyahExtra(riw, id string, surah, ayah int) string {
	var parts []string
	for _, h := range a.corpFor(riw).HafsNumbers(surah, ayah) {
		if t := a.q.EditionText(id, surah, h); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

// ---------- bookmarks ----------

func normRiw(r string) string {
	if r == "hafs" {
		return ""
	}
	return r
}

// ToggleBookmark returns true when the bookmark was added.
func (a *App) ToggleBookmark(riw string, surah, ayah int) bool {
	riw = normRiw(riw)
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, b := range a.st.Bookmarks {
		if b.Riwaya == riw && b.Surah == surah && b.Ayah == ayah {
			a.st.Bookmarks = append(a.st.Bookmarks[:i], a.st.Bookmarks[i+1:]...)
			_ = a.st.Save()
			return false
		}
	}
	a.st.Bookmarks = append(a.st.Bookmarks, config.Bookmark{Riwaya: riw, Surah: surah, Ayah: ayah, At: config.Now()})
	_ = a.st.Save()
	return true
}

// ---------- riwayat ----------

type RiwayaInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	Font      bool   `json:"font"`
	Mapped    bool   `json:"mapped"` // verses are mapped to Hafs numbers (tafsir and audio work)
	Reciter   bool   `json:"reciter"`
}

func (a *App) Riwayat() []RiwayaInfo {
	cfg := a.config()
	var out []RiwayaInfo
	for _, r := range quran.Riwayat {
		_, hasFont := cfg.Fonts[r.ID]
		inst := a.q.RiwayaInstalled(r.ID)
		out = append(out, RiwayaInfo{r.ID, r.Name, inst, hasFont, inst && a.q.RiwayaHasMap(r.ID), radio.RiwayaOf(radio.DefaultFor(r.ID)) == r.ID})
	}
	return out
}

func (a *App) DownloadRiwaya(id string) error {
	ctx, cancel := context.WithTimeout(a.ctx, 4*time.Minute)
	defer cancel()
	return a.q.DownloadRiwaya(ctx, id)
}

func (a *App) RiwayaSurah(id string, n int) []quran.RAyah { return a.q.RiwayaSurah(id, n) }

// CorpusSurah returns a surah of any riwaya with juz and hizb marks (Hafs also has pages).
func (a *App) CorpusSurah(riw string, n int) []quran.Ayah { return a.corpFor(riw).Surah(n) }

// ChooseFont lets the user pick a font file (e.g. KFGQPC Warsh/Qalun) used for a riwaya.
func (a *App) ChooseFont(id string) (string, error) {
	src, err := wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{
		Title:   "اختر ملف الخط",
		Filters: []wr.FileFilter{{DisplayName: "خطوط", Pattern: "*.ttf;*.otf;*.woff;*.woff2"}},
	})
	if err != nil || src == "" {
		return "", err
	}
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	dst := filepath.Join(config.Dir(), "font-"+id+strings.ToLower(filepath.Ext(src)))
	out, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, io.LimitReader(in, 16<<20)); err != nil {
		return "", err
	}
	a.mu.Lock()
	if a.cfg.Fonts == nil {
		a.cfg.Fonts = map[string]string{}
	}
	a.cfg.Fonts[id] = dst
	c := a.cfg
	a.mu.Unlock()
	return dst, c.Save()
}

func (a *App) ClearFont(id string) error {
	a.mu.Lock()
	delete(a.cfg.Fonts, id)
	c := a.cfg
	a.mu.Unlock()
	return c.Save()
}

// FontData returns the chosen font as base64 so the page can register it, or "".
func (a *App) FontData(id string) string {
	path := a.config().Fonts[id]
	if path == "" {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) > 16<<20 {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

// ---------- personal notes on ayahs ----------

type NoteInfo struct {
	Riwaya string `json:"riwaya"`
	Surah int    `json:"surah"`
	Ayah  int    `json:"ayah"`
	Text  string `json:"text"`
	At    int64  `json:"at"`
}

func noteKey(riw string, s, n int) string {
	if riw = normRiw(riw); riw != "" {
		return fmt.Sprintf("%s:%d:%d", riw, s, n)
	}
	return fmt.Sprintf("%d:%d", s, n)
}

// parseNoteKey reads "surah:ayah" or "riwaya:surah:ayah".
func parseNoteKey(k string) (riw string, s, n int, ok bool) {
	if i := strings.IndexByte(k, ':'); i > 0 && (k[0] < '0' || k[0] > '9') {
		riw, k = k[:i], k[i+1:]
	}
	if _, err := fmt.Sscanf(k, "%d:%d", &s, &n); err != nil {
		return "", 0, 0, false
	}
	return riw, s, n, true
}

func (a *App) NotesList() []NoteInfo {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []NoteInfo
	for k, n := range a.st.Notes {
		if riw, s, v, ok := parseNoteKey(k); ok {
			out = append(out, NoteInfo{riw, s, v, n.Text, n.At})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Riwaya != out[j].Riwaya {
			return out[i].Riwaya < out[j].Riwaya
		}
		if out[i].Surah != out[j].Surah {
			return out[i].Surah < out[j].Surah
		}
		return out[i].Ayah < out[j].Ayah
	})
	return out
}

func (a *App) NoteKeys() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]string, 0, len(a.st.Notes))
	for k := range a.st.Notes {
		out = append(out, k)
	}
	return out
}

func (a *App) GetNote(riw string, surah, ayah int) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.st.Notes[noteKey(riw, surah, ayah)].Text
}

// SetNote saves a note; an empty text deletes it.
func (a *App) SetNote(riw string, surah, ayah int, text string) {
	text = strings.TrimSpace(text)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.st.Notes == nil {
		a.st.Notes = map[string]config.Note{}
	}
	if text == "" {
		delete(a.st.Notes, noteKey(riw, surah, ayah))
	} else {
		a.st.Notes[noteKey(riw, surah, ayah)] = config.Note{Text: text, At: config.Now()}
	}
	_ = a.st.Save()
}

// ---------- tajweed colours ----------

func (a *App) TajweedInstalled() bool      { return a.q.TajweedInstalled() }
func (a *App) TajweedLegend() []quran.TajRule { return quran.TajLegend }
func (a *App) TajweedSurah(n int) map[int][][3]int { return a.q.TajweedSurah(n) }

func (a *App) DownloadTajweed() error {
	ctx, cancel := context.WithTimeout(a.ctx, 4*time.Minute)
	defer cancel()
	return a.q.DownloadTajweed(ctx)
}
