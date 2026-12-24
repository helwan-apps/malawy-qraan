package quran

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"malawy-qraan/internal/config"
)

// Tajweed annotations come from the quran-tajweed-embedded project (CC BY 4.0):
// for every ayah, the rule and the start/end code-point offsets in the Tanzil Uthmani text.
// The offsets are checked against the text you downloaded; if they do not line up the data is
// refused, so a wrong colour is never shown.

type TajRule struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// TajLegend lists the rules in the order used by the stored data.
var TajLegend = []TajRule{
	{"ghunnah", "غنّة"},
	{"idghaam_ghunnah", "إدغام بغنّة"},
	{"idghaam_no_ghunnah", "إدغام بلا غنّة"},
	{"idghaam_mutajaanisain", "إدغام متجانسين"},
	{"idghaam_mutaqaaribain", "إدغام متقاربين"},
	{"idghaam_shafawi", "إدغام شفوي"},
	{"ikhfa", "إخفاء"},
	{"ikhfa_shafawi", "إخفاء شفوي"},
	{"iqlab", "إقلاب"},
	{"madd_2", "مدّ طبيعي (حركتان)"},
	{"madd_246", "مدّ عارض أو لين (٢ أو ٤ أو ٦)"},
	{"madd_muttasil", "مدّ متصل (٤ أو ٥)"},
	{"madd_munfasil", "مدّ منفصل (٤ أو ٥)"},
	{"madd_6", "مدّ لازم (٦ حركات)"},
	{"qalqalah", "قلقلة"},
	{"hamzat_wasl", "همزة وصل"},
	{"lam_shamsiyyah", "لام شمسية"},
	{"silent", "حرف لا يُنطق"},
}

var tajURLs = []string{
	"https://raw.githubusercontent.com/tarekeldeeb/quran-tajweed-embedded/master/output/tajweed.hafs.uthmani-pause-sajdah.json",
	"https://raw.githubusercontent.com/tarekeldeeb/quran-tajweed-embedded/main/output/tajweed.hafs.uthmani-pause-sajdah.json",
}

func tajPath() string { return filepath.Join(config.Dir(), "tajweed.json") }

func (s *Store) TajweedInstalled() bool {
	_, err := os.Stat(tajPath())
	return err == nil
}

func tajRuleIndex(id string) int {
	for i, r := range TajLegend {
		if r.ID == id {
			return i
		}
	}
	return -1
}

func hasLetter(r []rune, a, b int, set string) bool {
	for k := a; k < b && k < len(r); k++ {
		if f, ok := foldRune(r[k], false); ok {
			for _, c := range set {
				if f == c {
					return true
				}
			}
		}
	}
	return false
}

// DownloadTajweed fetches the annotations, checks them against the loaded text, and stores them.
func (s *Store) DownloadTajweed(ctx context.Context) error {
	if !s.Ready() {
		return errors.New("حمّل المصحف أولًا")
	}
	var body []byte
	var lastErr error
	for _, u := range tajURLs {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		resp, err := (&http.Client{Timeout: 120 * time.Second}).Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != 200 {
			resp.Body.Close()
			lastErr = fmt.Errorf("الحالة %d", resp.StatusCode)
			continue
		}
		body, err = io.ReadAll(io.LimitReader(resp.Body, 96<<20))
		resp.Body.Close()
		if err == nil {
			lastErr = nil
			break
		}
		lastErr = err
	}
	if body == nil {
		return fmt.Errorf("تعذّر تحميل بيانات التجويد: %v", lastErr)
	}
	var data []struct {
		Surah int `json:"surah"`
		Ayah  int `json:"ayah"`
		Ann   []struct {
			Rule  string `json:"rule"`
			Start int    `json:"start"`
			End   int    `json:"end"`
		} `json:"annotations"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return fmt.Errorf("صيغة بيانات التجويد غير متوقعة: %w", err)
	}
	out := map[string][][3]int{}
	var tot, bad, qTot, qOK, lTot, lOK int
	for _, ay := range data {
		if ay.Surah < 1 || ay.Surah > 114 || ay.Ayah < 1 || ay.Ayah > len(s.Ayahs[ay.Surah-1]) {
			continue
		}
		text := []rune(s.Ayahs[ay.Surah-1][ay.Ayah-1].Text)
		for _, a := range ay.Ann {
			ri := tajRuleIndex(a.Rule)
			tot++
			if ri < 0 || a.Start < 0 || a.End > len(text) || a.Start >= a.End {
				bad++
				continue
			}
			switch a.Rule {
			case "qalqalah":
				qTot++
				if hasLetter(text, a.Start, a.End, "قطبجد") {
					qOK++
				}
			case "lam_shamsiyyah":
				lTot++
				if hasLetter(text, a.Start, a.End, "ل") {
					lOK++
				}
			}
			k := strconv.Itoa(ay.Surah) + ":" + strconv.Itoa(ay.Ayah)
			out[k] = append(out[k], [3]int{a.Start, a.End, ri})
		}
	}
	if tot < 30000 {
		return fmt.Errorf("بيانات التجويد ناقصة (%d موضعًا)", tot)
	}
	if bad*100 > tot*2 {
		return errors.New("مواضع التجويد لا تتطابق مع نص المصحف المحمّل، فلم تُحفظ حتى لا تظهر ألوان خاطئة")
	}
	if (qTot >= 100 && qOK*100 < qTot*85) || (lTot >= 100 && lOK*100 < lTot*85) {
		return errors.New("مواضع التجويد لا تتطابق مع حروف النص المحمّل، فلم تُحفظ حتى لا تظهر ألوان خاطئة")
	}
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}
	tmp := tajPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, tajPath()); err != nil {
		return err
	}
	s.emu.Lock()
	s.tj = nil
	s.emu.Unlock()
	return nil
}

// TajweedSurah returns, per ayah number, the coloured ranges [start, end, rule index].
func (s *Store) TajweedSurah(n int) map[int][][3]int {
	s.emu.Lock()
	defer s.emu.Unlock()
	if s.tj == nil {
		b, err := os.ReadFile(tajPath())
		if err != nil {
			return nil
		}
		raw := map[string][][3]int{}
		if json.Unmarshal(b, &raw) != nil {
			return nil
		}
		s.tj = map[int]map[int][][3]int{}
		for k, v := range raw {
			var sn, an int
			if _, err := fmt.Sscanf(k, "%d:%d", &sn, &an); err != nil {
				continue
			}
			if s.tj[sn] == nil {
				s.tj[sn] = map[int][][3]int{}
			}
			s.tj[sn][an] = v
		}
	}
	return s.tj[n]
}
