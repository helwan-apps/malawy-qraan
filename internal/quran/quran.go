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
}

type Store struct {
	mu     sync.RWMutex
	Surahs []Surah  `json:"surahs"`
	Ayahs  [][]Ayah `json:"ayahs"`
	norm   [][]string
}

func New() *Store { return &Store{} }

func dataPath() string { return filepath.Join(config.Dir(), "quran.json") }

func (s *Store) Ready() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.Surahs) == 114
}

func (s *Store) Load() error {
	b, err := os.ReadFile(dataPath())
	if err != nil {
		return err
	}
	var d Store
	if err := json.Unmarshal(b, &d); err != nil {
		return err
	}
	if len(d.Surahs) != 114 || len(d.Ayahs) != 114 {
		return errors.New("quran.json is incomplete")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Surahs, s.Ayahs = d.Surahs, d.Ayahs
	s.norm = make([][]string, 114)
	for i, list := range s.Ayahs {
		s.norm[i] = make([]string, len(list))
		for j, a := range list {
			s.norm[i][j] = Normalize(a.Text)
		}
	}
	return nil
}

// Normalize strips tashkeel/Quranic marks and unifies letter variants for search.
func Normalize(in string) string {
	var b strings.Builder
	for _, r := range in {
		switch {
		case r >= 0x064B && r <= 0x065F, r == 0x0670, r == 0x0640, r >= 0x06D6 && r <= 0x06ED:
			continue
		case r == 'ٱ' || r == 'أ' || r == 'إ' || r == 'آ':
			b.WriteRune('ا')
		case r == 'ى' || r == 'ئ':
			b.WriteRune('ي')
		case r == 'ة':
			b.WriteRune('ه')
		case r == 'ؤ':
			b.WriteRune('و')
		default:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

type apiAyah struct {
	Text          string          `json:"text"`
	NumberInSurah int             `json:"numberInSurah"`
	Juz           int             `json:"juz"`
	Page          int             `json:"page"`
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
	out := Store{}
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
			list = append(list, Ayah{sr.Number, a.NumberInSurah, text, a.Juz, a.Page, sj})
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

func (s *Store) Surah(n int) []Ayah {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if n < 1 || n > len(s.Ayahs) {
		return nil
	}
	return s.Ayahs[n-1]
}

func (s *Store) Page(p int) []Ayah {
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
func (s *Store) JuzStarts() []Ayah {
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

func (s *Store) Search(q string, limit int) []Ayah {
	nq := Normalize(q)
	if nq == "" {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Ayah
	for i, list := range s.norm {
		for j, t := range list {
			if strings.Contains(t, nq) {
				out = append(out, s.Ayahs[i][j])
				if len(out) >= limit {
					return out
				}
			}
		}
	}
	return out
}

func (s *Store) Info(n int) (Surah, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if n < 1 || n > len(s.Surahs) {
		return Surah{}, false
	}
	return s.Surahs[n-1], true
}
