// Package quran holds the Uthmani text, loads it from disk and searches it.
// The text is never typed by hand: it is downloaded once from alquran.cloud
// (edition quran-uthmani) and verified (114 surahs, 6236 ayahs).
package quran

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"malawy-qraan/internal/config"
)

const SourceURL = "https://api.alquran.cloud/v1/quran/quran-uthmani"

type Surah struct {
	Number      int    `json:"number"`
	Name        string `json:"name"`
	EnglishName string `json:"englishName"`
	Type        string `json:"type"`
	Count       int    `json:"count"`
}

type Ayah struct {
	Surah int    `json:"surah"`
	N     int    `json:"n"`
	Text  string `json:"text"`
	Juz   int    `json:"juz"`
	Page  int    `json:"page"`
	Sajda bool   `json:"sajda"`
	Q     int    `json:"q"` // rub' al-hizb, 1..240
}

// Corpus is one text of the Quran with its search indexes (Hafs, Warsh, Qalun...).
type Corpus struct {
	mu     sync.RWMutex
	ID     string
	Surahs []Surah
	Ayahs  [][]Ayah
	HafsOf [][][]int // other riwayat: the Hafs verse numbers each verse covers (nil for Hafs)
	norm   [][]string
	loose  [][]string
	keys   [][][]string
	dup    map[string][]int
	off    []int
	weight []float64
}

// Store holds the main (Hafs) corpus, plus tafsir editions, other riwayat and tajweed data.
type Store struct {
	*Corpus
	emu sync.Mutex
	ed  map[string][][]string
	cps map[string]*Corpus
	tj  map[int]map[int][][3]int
}

func New() *Store {
	return &Store{Corpus: &Corpus{ID: "hafs"}, ed: map[string][][]string{}, cps: map[string]*Corpus{}}
}

type diskQuran struct {
	Surahs []Surah  `json:"surahs"`
	Ayahs  [][]Ayah `json:"ayahs"`
}

func dataPath() string { return filepath.Join(config.Dir(), "quran.json") }

func (s *Corpus) Ready() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.Surahs) == 114 && len(s.Ayahs) == 114
}

func (s *Store) Load() error {
	b, err := os.ReadFile(dataPath())
	if err != nil {
		return err
	}
	var d diskQuran
	if err := json.Unmarshal(b, &d); err != nil {
		return err
	}
	if len(d.Surahs) != 114 || len(d.Ayahs) != 114 {
		return errors.New("quran.json is incomplete")
	}
	if len(d.Ayahs[0]) == 0 || d.Ayahs[0][0].Q == 0 {
		return errors.New("نسخة المصحف قديمة (بدون الأحزاب): أعد تحميل المصحف")
	}
	c := &Corpus{ID: "hafs", Surahs: d.Surahs, Ayahs: d.Ayahs}
	c.index()
	s.emu.Lock()
	s.Corpus = c
	s.cps = map[string]*Corpus{}
	s.emu.Unlock()
	return nil
}

func (s *Corpus) index() {
	s.norm = make([][]string, len(s.Ayahs))
	s.loose = make([][]string, len(s.Ayahs))
	s.keys = make([][][]string, len(s.Ayahs))
	s.off = make([]int, len(s.Ayahs)+1)
	s.dup = map[string][]int{}
	gi := 0
	total := 0.0
	var pageWords [606]float64
	for i, list := range s.Ayahs {
		s.off[i] = gi
		s.norm[i] = make([]string, len(list))
		s.loose[i] = make([]string, len(list))
		s.keys[i] = make([][]string, len(list))
		for j, a := range list {
			n := Normalize(a.Text)
			s.norm[i][j] = n
			s.loose[i][j] = NormalizeLoose(a.Text)
			s.keys[i][j] = strings.Fields(n)
			s.dup[n] = append(s.dup[n], gi)
			w := float64(len(s.keys[i][j]))
			total += w
			if a.Page >= 0 && a.Page < len(pageWords) {
				pageWords[a.Page] += w
			}
			gi++
		}
	}
	s.off[len(s.Ayahs)] = gi
	// Ayah weight = its share of a mushaf page, so one page adds up to about 1.
	// Texts without page numbers (other riwayat) use an average page of total/604 words.
	hasPages := pageWords[0] == 0
	perPage := total / 604.0
	if perPage <= 0 {
		perPage = 1
	}
	s.weight = make([]float64, gi)
	gi = 0
	for i, list := range s.Ayahs {
		for j, a := range list {
			pw := perPage
			if hasPages && a.Page >= 0 && a.Page < len(pageWords) && pageWords[a.Page] > 0 {
				pw = pageWords[a.Page]
			}
			s.weight[gi] = float64(len(s.keys[i][j])) / pw
			gi++
		}
	}
}

// HafsNumbers returns the Hafs verse numbers that verse (surah, n) of this text covers.
func (s *Corpus) HafsNumbers(surah, n int) []int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.HafsOf == nil {
		return []int{n}
	}
	if surah < 1 || surah > len(s.HafsOf) || n < 1 || n > len(s.HafsOf[surah-1]) {
		return nil
	}
	return s.HafsOf[surah-1][n-1]
}

type apiAyah struct {
	Text          string          `json:"text"`
	NumberInSurah int             `json:"numberInSurah"`
	Juz           int             `json:"juz"`
	Page          int             `json:"page"`
	HizbQuarter   int             `json:"hizbQuarter"`
	Sajda         json.RawMessage `json:"sajda"`
}
type apiSurah struct {
	Number         int       `json:"number"`
	Name           string    `json:"name"`
	EnglishName    string    `json:"englishName"`
	RevelationType string    `json:"revelationType"`
	Ayahs          []apiAyah `json:"ayahs"`
}
type apiResp struct {
	Code int `json:"code"`
	Data struct {
		Surahs []apiSurah `json:"surahs"`
	} `json:"data"`
}

// Download fetches the text, verifies it, saves it and loads it.
func (s *Store) Download(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, SourceURL, nil)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 90 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("تعذّر الاتصال بالمصدر: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("المصدر رجّع الحالة %d", resp.StatusCode)
	}
	var r apiResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return err
	}
	if len(r.Data.Surahs) != 114 {
		return fmt.Errorf("عدد السور %d بدل 114", len(r.Data.Surahs))
	}
	out := diskQuran{}
	total := 0
	for i, sr := range r.Data.Surahs {
		out.Surahs = append(out.Surahs, Surah{sr.Number, sr.Name, sr.EnglishName, sr.RevelationType, len(sr.Ayahs)})
		list := make([]Ayah, 0, len(sr.Ayahs))
		for _, a := range sr.Ayahs {
			text := a.Text
			// the API prepends the basmala to ayah 1 of most surahs; the UI shows it separately
			if a.NumberInSurah == 1 && sr.Number != 1 && sr.Number != 9 {
				text = stripBasmala(text)
			}
			sj := len(a.Sajda) > 0 && string(a.Sajda) != "false"
			list = append(list, Ayah{sr.Number, a.NumberInSurah, text, a.Juz, a.Page, sj, a.HizbQuarter})
		}
		total += len(list)
		out.Ayahs = append(out.Ayahs, list)
		_ = i
	}
	if total != 6236 {
		return fmt.Errorf("عدد الآيات %d بدل 6236", total)
	}
	b, err := json.Marshal(&out)
	if err != nil {
		return err
	}
	tmp := dataPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, dataPath()); err != nil {
		return err
	}
	return s.Load()
}

func stripBasmala(text string) string {
	words := strings.Fields(text)
	if len(words) > 4 && Normalize(strings.Join(words[:4], " ")) == "بسم الله الرحمن الرحيم" {
		return strings.Join(words[4:], " ")
	}
	return text
}

func (s *Corpus) Surah(n int) []Ayah {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if n < 1 || n > len(s.Ayahs) {
		return nil
	}
	return s.Ayahs[n-1]
}

func (s *Corpus) Page(p int) []Ayah {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Ayah
	for _, list := range s.Ayahs {
		for _, a := range list {
			if a.Page == p {
				out = append(out, a)
			}
		}
	}
	return out
}

// JuzStarts returns the first ayah of each of the 30 juz.
func (s *Corpus) JuzStarts() []Ayah {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Ayah
	seen := 0
	for _, list := range s.Ayahs {
		for _, a := range list {
			if a.Juz > seen {
				seen = a.Juz
				out = append(out, a)
			}
		}
	}
	return out
}

func (s *Corpus) Info(n int) (Surah, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if n < 1 || n > len(s.Surahs) {
		return Surah{}, false
	}
	return s.Surahs[n-1], true
}

// ---------- tafsir and translations (downloaded on demand) ----------

type Edition struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

var Editions = []Edition{
	{"ar.muyassar", "التفسير الميسر", "tafsir"},
	{"ar.jalalayn", "تفسير الجلالين", "tafsir"},
	{"en.sahih", "English — Saheeh International", "translation"},
	{"fr.hamidullah", "Français — Hamidullah", "translation"},
	{"tr.diyanet", "Türkçe — Diyanet", "translation"},
	{"ur.jalandhry", "اردو — جالندھری", "translation"},
	{"id.indonesian", "Indonesia — Bahasa Indonesia", "translation"},
	{"es.cortes", "Español — Cortés", "translation"},
	{"de.aburida", "Deutsch — Abu Rida", "translation"},
	{"ru.kuliev", "Русский — Кулиев", "translation"},
}

func validEdition(id string) bool {
	for _, e := range Editions {
		if e.ID == id {
			return true
		}
	}
	return false
}

func editionPath(id string) string { return filepath.Join(config.Dir(), "edition-"+id+".json") }

func (s *Store) EditionInstalled(id string) bool {
	if !validEdition(id) {
		return false
	}
	_, err := os.Stat(editionPath(id))
	return err == nil
}

func (s *Store) DownloadEdition(ctx context.Context, id string) error {
	if !validEdition(id) {
		return errors.New("نسخة غير معروفة")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.alquran.cloud/v1/quran/"+id, nil)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 90 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("تعذّر الاتصال بالمصدر: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("المصدر رجّع الحالة %d", resp.StatusCode)
	}
	var r apiResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return err
	}
	if len(r.Data.Surahs) != 114 {
		return fmt.Errorf("عدد السور %d بدل 114", len(r.Data.Surahs))
	}
	out := make([][]string, 114)
	total := 0
	for i, sr := range r.Data.Surahs {
		for _, a := range sr.Ayahs {
			out[i] = append(out[i], a.Text)
		}
		total += len(sr.Ayahs)
	}
	if total != 6236 {
		return fmt.Errorf("عدد الآيات %d بدل 6236", total)
	}
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}
	tmp := editionPath(id) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, editionPath(id)); err != nil {
		return err
	}
	s.emu.Lock()
	delete(s.ed, id)
	s.emu.Unlock()
	return nil
}

func (s *Store) EditionText(id string, surah, ayah int) string {
	if !validEdition(id) {
		return ""
	}
	s.emu.Lock()
	defer s.emu.Unlock()
	if s.ed == nil {
		s.ed = map[string][][]string{}
	}
	t, ok := s.ed[id]
	if !ok {
		b, err := os.ReadFile(editionPath(id))
		if err != nil || json.Unmarshal(b, &t) != nil {
			return ""
		}
		s.ed[id] = t
	}
	if surah < 1 || surah > len(t) || ayah < 1 || ayah > len(t[surah-1]) {
		return ""
	}
	return t[surah-1][ayah-1]
}

// AyahAt returns the i-th ayah of the whole Quran (0-based).
func (s *Corpus) AyahAt(i int) (Ayah, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, list := range s.Ayahs {
		if i < len(list) {
			return list[i], true
		}
		i -= len(list)
	}
	return Ayah{}, false
}

func (s *Corpus) SurahName(n int) string {
	if info, ok := s.Info(n); ok {
		return strings.TrimPrefix(info.Name, "سورة ")
	}
	return ""
}
