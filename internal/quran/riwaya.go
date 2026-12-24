package quran

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"malawy-qraan/internal/config"
)

// Riwayat. Hafs is the main text (alquran.cloud). Warsh and Qalun are downloaded from the
// quran-json project (KFGQPC editions via Quranpedia, CC BY-SA 4.0 with attribution).
// Their verses are numbered differently from Hafs; each one records the Hafs verse numbers it
// covers (number_in_hafs), which lets tafsir, translations and per-ayah audio (all numbered
// on Hafs) work for them too.
type Riwaya struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Script string `json:"script"`
}

var Riwayat = []Riwaya{
	{"hafs", "حفص عن عاصم", ""},
	{"warsh", "ورش عن نافع", "warsh"},
	{"qalun", "قالون عن نافع", "qalun"},
}

const riwayaBase = "https://quran-json.risanb.com/text/"

type RAyah struct {
	N    int    `json:"n"`
	Text string `json:"text"`
}

// RVerse is a verse as stored on disk: its text and the Hafs verse numbers it covers.
type RVerse struct {
	T string `json:"t"`
	H []int  `json:"h,omitempty"`
}

func findRiwaya(id string) (Riwaya, bool) {
	for _, r := range Riwayat {
		if r.ID == id {
			return r, true
		}
	}
	return Riwaya{}, false
}

func riwayaPath(id string) string { return filepath.Join(config.Dir(), "riwaya2-"+id+".json") }

func (s *Store) RiwayaInstalled(id string) bool {
	if id == "" || id == "hafs" {
		return s.Ready()
	}
	if _, ok := findRiwaya(id); !ok {
		return false
	}
	_, err := os.Stat(riwayaPath(id))
	return err == nil
}

// parseHafsNumbers accepts a number or a list of numbers.
func parseHafsNumbers(raw json.RawMessage) []int {
	if len(raw) == 0 {
		return nil
	}
	var one int
	if json.Unmarshal(raw, &one) == nil {
		return []int{one}
	}
	var many []int
	if json.Unmarshal(raw, &many) == nil {
		return many
	}
	return nil
}

func fetchChapter(ctx context.Context, c *http.Client, url string) ([]RVerse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("الحالة %d", resp.StatusCode)
	}
	var ch struct {
		Verses []struct {
			Text string          `json:"text"`
			NIH  json.RawMessage `json:"number_in_hafs"`
		} `json:"verses"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ch); err != nil {
		return nil, err
	}
	out := make([]RVerse, 0, len(ch.Verses))
	for _, v := range ch.Verses {
		out = append(out, RVerse{T: v.Text, H: parseHafsNumbers(v.NIH)})
	}
	return out, nil
}

func (s *Store) DownloadRiwaya(ctx context.Context, id string) error {
	r, ok := findRiwaya(id)
	if !ok || r.Script == "" {
		return errors.New("رواية غير معروفة")
	}
	client := &http.Client{Timeout: 60 * time.Second}
	chapters := make([][]RVerse, 114)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	sem := make(chan struct{}, 8)
	for n := 1; n <= 114; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			vs, err := fetchChapter(ctx, client, fmt.Sprintf("%s%s/chapters/%d.json", riwayaBase, r.Script, n))
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = fmt.Errorf("السورة %d: %w", n, err)
				}
				return
			}
			chapters[n-1] = vs
		}(n)
	}
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}
	total := 0
	for i, c := range chapters {
		if len(c) == 0 {
			return fmt.Errorf("السورة %d فارغة", i+1)
		}
		if i+1 != 1 && i+1 != 9 {
			c[0].T = stripBasmala(c[0].T)
		}
		total += len(c)
	}
	if total < 6100 || total > 6300 {
		return fmt.Errorf("عدد الآيات %d غير متوقع", total)
	}
	b, err := json.Marshal(chapters)
	if err != nil {
		return err
	}
	tmp := riwayaPath(id) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, riwayaPath(id)); err != nil {
		return err
	}
	s.emu.Lock()
	delete(s.cps, id)
	s.emu.Unlock()
	return nil
}

// For returns the corpus of a riwaya ("" or "hafs" = the main text), or nil if it is not installed.
func (s *Store) For(id string) *Corpus {
	if id == "" || id == "hafs" {
		return s.Corpus
	}
	s.emu.Lock()
	defer s.emu.Unlock()
	if c, ok := s.cps[id]; ok {
		return c
	}
	c := s.buildRiwaya(id)
	if c != nil {
		s.cps[id] = c
	}
	return c
}

func (s *Store) buildRiwaya(id string) *Corpus {
	if _, ok := findRiwaya(id); !ok {
		return nil
	}
	b, err := os.ReadFile(riwayaPath(id))
	if err != nil {
		return nil
	}
	var chapters [][]RVerse
	if json.Unmarshal(b, &chapters) != nil || len(chapters) != 114 {
		return nil
	}
	base := s.Corpus
	c := &Corpus{ID: id}
	for i, verses := range chapters {
		var sur Surah
		if i < len(base.Surahs) {
			sur = base.Surahs[i]
		} else {
			sur = Surah{Number: i + 1}
		}
		sur.Count = len(verses)
		c.Surahs = append(c.Surahs, sur)
		list := make([]Ayah, 0, len(verses))
		hmap := make([][]int, 0, len(verses))
		for j, v := range verses {
			a := Ayah{Surah: i + 1, N: j + 1, Text: v.T}
			if len(v.H) > 0 && i < len(base.Ayahs) && v.H[0] >= 1 && v.H[0] <= len(base.Ayahs[i]) {
				ha := base.Ayahs[i][v.H[0]-1]
				a.Juz, a.Q = ha.Juz, ha.Q // juz and hizb divisions are shared; page numbers are not
			}
			list = append(list, a)
			hmap = append(hmap, v.H)
		}
		c.Ayahs = append(c.Ayahs, list)
		c.HafsOf = append(c.HafsOf, hmap)
	}
	c.index()
	return c
}

// RiwayaHasMap reports whether a riwaya's verses are mapped to Hafs numbers.
func (s *Store) RiwayaHasMap(id string) bool {
	c := s.For(id)
	if c == nil || c.HafsOf == nil {
		return id == "" || id == "hafs"
	}
	for _, l := range c.HafsOf {
		for _, h := range l {
			if len(h) > 0 {
				return true
			}
		}
	}
	return false
}

// RiwayaSurah returns a surah in the given riwaya, on that riwaya's own verse numbering.
func (s *Store) RiwayaSurah(id string, n int) []RAyah {
	c := s.For(id)
	if c == nil {
		return nil
	}
	var out []RAyah
	for _, a := range c.Surah(n) {
		out = append(out, RAyah{a.N, a.Text})
	}
	return out
}
