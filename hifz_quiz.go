package main

import (
	"fmt"
	"math/rand"
	"strings"

	"malawy-qraan/internal/quran"
)

// QuizScope chooses which ayahs a quiz draws from.
//
//	units: the passages you added to the review system; surah / range: a surah or ayahs from..to; all: the whole Quran.
type QuizScope struct {
	Riwaya string `json:"riwaya"`
	Kind   string `json:"kind"`
	Surah  int    `json:"surah"`
	From   int    `json:"from"`
	To     int    `json:"to"`
}

type ayahRef struct{ Surah, N int }

func (a *App) scopeAyahs(sc QuizScope) ([]ayahRef, error) {
	riw := normRiw(sc.Riwaya)
	c := a.corpFor(riw)
	var out []ayahRef
	switch sc.Kind {
	case "units":
		a.hmu.Lock()
		d := a.hdata()
		seen := map[ayahRef]bool{}
		for _, u := range d.Units {
			if u.Riwaya != riw {
				continue
			}
			for n := u.From; n <= u.To; n++ {
				r := ayahRef{u.Surah, n}
				if !seen[r] {
					seen[r] = true
					out = append(out, r)
				}
			}
		}
		a.hmu.Unlock()
		if len(out) == 0 {
			return nil, fmt.Errorf("لا توجد مقاطع محفوظة بعد. أضف مقاطع من تبويب «الحفظ» أو اختر سورة.")
		}
	case "all":
		for s := 1; s <= 114; s++ {
			for n := 1; n <= len(c.Surah(s)); n++ {
				out = append(out, ayahRef{s, n})
			}
		}
	default: // surah / range
		info, ok := c.Info(sc.Surah)
		if !ok {
			return nil, fmt.Errorf("حمّل المصحف أولًا")
		}
		from, to := sc.From, sc.To
		if from < 1 {
			from = 1
		}
		if to < from || to > info.Count {
			to = info.Count
		}
		for n := from; n <= to; n++ {
			out = append(out, ayahRef{sc.Surah, n})
		}
	}
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out, nil
}

// ---------- complete the ayah ----------

type CompleteQ struct {
	Riwaya  string   `json:"riwaya"`
	Surah   int      `json:"surah"`
	N       int      `json:"n"`
	Prompt  string   `json:"prompt"`
	Options []string `json:"options"`
	Correct int      `json:"correct"`
	Full    string   `json:"full"`
}

func (a *App) QuizComplete(sc QuizScope, count int) ([]CompleteQ, error) {
	refs, err := a.scopeAyahs(sc)
	if err != nil {
		return nil, err
	}
	riw := normRiw(sc.Riwaya)
	c := a.corpFor(riw)
	count = min(20, max(1, count))
	var out []CompleteQ
	for _, r := range refs {
		if len(out) >= count {
			break
		}
		w := c.Words(r.Surah, r.N)
		if len(w) < 6 {
			continue
		}
		k := (len(w) + 1) / 2
		m := min(3, len(w)-k)
		if m < 2 {
			continue
		}
		answer := strings.Join(w[k:k+m], " ")
		opts := []string{answer}
		seen := map[string]bool{quran.Normalize(answer): true}
		add := func(x string) {
			if n := quran.Normalize(x); x != "" && !seen[n] && len(opts) < 4 {
				seen[n] = true
				opts = append(opts, x)
			}
		}
		// the strongest distractors come from similar ayahs: same start, different ending
		for _, h := range c.Similar(r.Surah, r.N, 8) {
			var hw []string
			for _, x := range h.Words {
				if quran.Normalize(x.Text) != "" {
					hw = append(hw, x.Text)
				}
			}
			if len(hw) >= k+m {
				add(strings.Join(hw[k:k+m], " "))
			}
		}
		for tries := 0; len(opts) < 4 && tries < 60; tries++ {
			o := refs[rand.Intn(len(refs))]
			ow := c.Words(o.Surah, o.N)
			if len(ow) >= k+m {
				add(strings.Join(ow[k:k+m], " "))
			}
		}
		if len(opts) < 3 {
			continue
		}
		rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
		correct := 0
		for i, o := range opts {
			if o == answer {
				correct = i
			}
		}
		out = append(out, CompleteQ{Riwaya: normRivOr(riw), Surah: r.Surah, N: r.N, Prompt: strings.Join(w[:k], " "), Options: opts, Correct: correct, Full: strings.Join(w, " ")})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("لا توجد آيات مناسبة في هذا النطاق (الآيات القصيرة جدًا لا تصلح للإكمال)")
	}
	return out, nil
}

// ---------- put the ayahs in order ----------

type OrderItem struct {
	N    int    `json:"n"`
	Text string `json:"text"`
}

type OrderQ struct {
	Riwaya string      `json:"riwaya"`
	Surah  int         `json:"surah"`
	From   int         `json:"from"`
	Items  []OrderItem `json:"items"` // shuffled; the right order is ascending N
}

func (a *App) QuizOrder(sc QuizScope, count, size int) ([]OrderQ, error) {
	refs, err := a.scopeAyahs(sc)
	if err != nil {
		return nil, err
	}
	riw := normRiw(sc.Riwaya)
	c := a.corpFor(riw)
	count, size = min(10, max(1, count)), min(8, max(3, size))
	inScope := map[ayahRef]bool{}
	for _, r := range refs {
		inScope[r] = true
	}
	var out []OrderQ
	for _, r := range refs {
		if len(out) >= count {
			break
		}
		ayahs := c.Surah(r.Surah)
		if r.N+size-1 > len(ayahs) {
			continue
		}
		ok := true
		for k := 0; k < size; k++ {
			if !inScope[ayahRef{r.Surah, r.N + k}] {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		items := make([]OrderItem, size)
		for k := 0; k < size; k++ {
			items[k] = OrderItem{r.N + k, ayahs[r.N+k-1].Text}
		}
		for tries := 0; tries < 8; tries++ {
			rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
			if items[0].N != r.N {
				break
			}
		}
		out = append(out, OrderQ{Riwaya: normRivOr(riw), Surah: r.Surah, From: r.N, Items: items})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("النطاق أقصر من %d آيات متتالية. وسّعه أو قلّل العدد.", size)
	}
	return out, nil
}

// ---------- similar words ----------

type SimilarQ struct {
	Riwaya  string   `json:"riwaya"`
	Surah   int      `json:"surah"`
	N       int      `json:"n"`
	Prompt  string   `json:"prompt"` // the ayah with one word replaced by _____
	Options []string `json:"options"`
	Correct int      `json:"correct"`
	Other   string   `json:"other"` // where the other wording is found
	Full    string   `json:"full"`
}

// QuizSimilar finds ayahs that are almost the same as another one except for one word,
// and asks which word belongs to this ayah.
func (a *App) QuizSimilar(sc QuizScope, count int) ([]SimilarQ, error) {
	refs, err := a.scopeAyahs(sc)
	if err != nil {
		return nil, err
	}
	riw := normRiw(sc.Riwaya)
	c := a.corpFor(riw)
	count = min(15, max(1, count))
	var out []SimilarQ
	for _, r := range refs {
		if len(out) >= count {
			break
		}
		for _, h := range c.Similar(r.Surah, r.N, 6) {
			if h.Score >= 100 {
				continue
			}
			var q *SimilarQ
			for _, b := range h.Blocks {
				// a block of exactly one differing word on each side
				ai, bi := -1, -1
				for k := b[0]; k < b[1]; k++ {
					if h.Target[k].Diff {
						if ai >= 0 {
							ai = -2
							break
						}
						ai = k
					}
				}
				for k := b[2]; k < b[3]; k++ {
					if h.Words[k].Diff {
						if bi >= 0 {
							bi = -2
							break
						}
						bi = k
					}
				}
				if ai < 0 || bi < 0 {
					continue
				}
				words := make([]string, len(h.Target))
				for k, w := range h.Target {
					words[k] = w.Text
				}
				correctWord, otherWord := words[ai], h.Words[bi].Text
				words[ai] = "_____"
				opts := []string{correctWord, otherWord}
				if rand.Intn(2) == 0 {
					opts[0], opts[1] = opts[1], opts[0]
				}
				correct := 0
				if opts[1] == correctWord {
					correct = 1
				}
				q = &SimilarQ{Riwaya: normRivOr(riw), Surah: r.Surah, N: r.N, Prompt: strings.Join(words, " "), Options: opts, Correct: correct,
					Other: a.rangeLabel(riw, h.Surah, h.N, h.N), Full: c.Surah(r.Surah)[r.N-1].Text}
				break
			}
			if q != nil {
				out = append(out, *q)
				break
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("لم أجد آيات متشابهة باختلاف كلمة واحدة في هذا النطاق. جرّب «القرآن كله» أو سورة أطول.")
	}
	return out, nil
}
