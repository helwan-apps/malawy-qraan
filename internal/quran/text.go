package quran

import (
	"sort"
	"strings"
	"unicode"
)

// ---------- normalisation (spelling / hamza tolerant) ----------

func foldRune(r rune, loose bool) (rune, bool) {
	switch {
	case r >= 0x064B && r <= 0x065F, r == 0x0670, r == 0x0640, r >= 0x06D6 && r <= 0x06ED,
		r >= 0x0610 && r <= 0x061A, r >= 0x08D3 && r <= 0x08FF, r == 0x200C, r == 0x200D, r == 0xFEFF:
		return 0, false
	case r == 0x0671, r == 0x0623, r == 0x0625, r == 0x0622:
		r = 'ا'
	case r == 0x0649, r == 0x0626, r == 0x06CC:
		r = 'ي'
	case r == 0x0629:
		r = 'ه'
	case r == 0x0624:
		r = 'و'
	case r == 0x06A9:
		r = 'ك'
	case r == 0xA0:
		r = ' '
	}
	if loose && (r == 'ا' || r == 0x0621) {
		return 0, false
	}
	return r, true
}

// normalizeMap returns the folded runes and, for each, its rune index in the input.
func normalizeMap(in string, loose bool) ([]rune, []int) {
	var out []rune
	var idx []int
	space := true
	i := 0
	for _, r := range in {
		if f, ok := foldRune(r, loose); ok {
			if unicode.IsSpace(f) {
				if !space {
					out = append(out, ' ')
					idx = append(idx, i)
					space = true
				}
			} else {
				out = append(out, f)
				idx = append(idx, i)
				space = false
			}
		}
		i++
	}
	if n := len(out); n > 0 && out[n-1] == ' ' {
		out, idx = out[:n-1], idx[:n-1]
	}
	return out, idx
}

// Normalize strips tashkeel and Quranic marks and unifies letter variants.
func Normalize(in string) string { o, _ := normalizeMap(in, false); return string(o) }

// NormalizeLoose also drops alef and hamza, so Uthmani and Imla'i spellings match
// (e.g. الرحمن / الرحمان, إسماعيل / اسماعيل).
func NormalizeLoose(in string) string { o, _ := normalizeMap(in, true); return string(o) }

func indexRunes(h, n []rune, from int) int {
	if len(n) == 0 {
		return -1
	}
	for i := from; i+len(n) <= len(h); i++ {
		ok := true
		for k := range n {
			if h[i+k] != n[k] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

// ---------- search ----------

type Hit struct {
	Ayah  Ayah     `json:"ayah"`
	Spans [][2]int `json:"spans"` // rune ranges in Ayah.Text to highlight
	Loose bool     `json:"loose"` // matched only after ignoring alef/hamza
}

func spansFor(text string, needles []string, loose, whole bool) [][2]int {
	hay, idx := normalizeMap(text, loose)
	orig := []rune(text)
	var out [][2]int
	for _, nd := range needles {
		nr := []rune(nd)
		from := 0
		for {
			m := indexRunes(hay, nr, from)
			if m < 0 {
				break
			}
			end := m + len(nr)
			okL := !whole || m == 0 || hay[m-1] == ' '
			okR := !whole || end == len(hay) || hay[end] == ' '
			if okL && okR {
				st, en := idx[m], idx[end-1]+1
				for en < len(orig) {
					if _, keep := foldRune(orig[en], false); keep {
						break
					}
					en++
				}
				out = append(out, [2]int{st, en})
			}
			from = m + 1
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	return out
}

// SearchV2 modes: "phrase" (substring), "word" (whole words, in order), "all" (all words, any order).
func (s *Corpus) SearchV2(q, mode string, limit int) []Hit {
	nq, lq := Normalize(q), NormalizeLoose(q)
	if nq == "" {
		return nil
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Hit
	seen := map[[2]int]bool{}
	pass := func(hays [][]string, needle string, loose bool) {
		if needle == "" {
			return
		}
		words := strings.Fields(needle)
		for i := range hays {
			for j, t := range hays[i] {
				if len(out) >= limit {
					return
				}
				key := [2]int{i, j}
				if seen[key] {
					continue
				}
				ok, whole, needles := false, false, []string{needle}
				switch mode {
				case "word":
					ok, whole = strings.Contains(" "+t+" ", " "+needle+" "), true
				case "all":
					ok, needles = true, words
					for _, w := range words {
						if !strings.Contains(t, w) {
							ok = false
							break
						}
					}
				default:
					ok = strings.Contains(t, needle)
				}
				if !ok {
					continue
				}
				seen[key] = true
				a := s.Ayahs[i][j]
				out = append(out, Hit{Ayah: a, Spans: spansFor(a.Text, needles, loose, whole), Loose: loose})
			}
		}
	}
	pass(s.norm, nq, false)
	if len(out) < limit {
		pass(s.loose, lq, true)
	}
	return out
}

// ---------- word diff and similar ayahs ----------

type DiffWord struct {
	Text string `json:"t"`
	Diff bool   `json:"d"`
}

// Block is a stretch where two ayahs differ: word index ranges [AFrom,ATo) and [BFrom,BTo).
type Block [4]int

func sigIndexes(words []string) (idx []int, keys []string) {
	for i, w := range words {
		if k := Normalize(w); k != "" {
			idx = append(idx, i)
			keys = append(keys, k)
		}
	}
	return
}

// diffWords aligns two texts word by word (longest common subsequence).
func diffWords(aText, bText string) (score int, ad, bd []DiffWord, blocks []Block) {
	aw, bw := strings.Fields(aText), strings.Fields(bText)
	ai, ak := sigIndexes(aw)
	bi, bk := sigIndexes(bw)
	n, m := len(ak), len(bk)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if ak[i] == bk[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	amatch := make([]bool, len(aw))
	bmatch := make([]bool, len(bw))
	var pairs [][2]int
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case ak[i] == bk[j]:
			amatch[ai[i]], bmatch[bi[j]] = true, true
			pairs = append(pairs, [2]int{ai[i], bi[j]})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			i++
		default:
			j++
		}
	}
	if n+m > 0 {
		score = 2 * len(pairs) * 100 / (n + m)
	}
	isSig := func(ws []string, i int) bool { return Normalize(ws[i]) != "" }
	for i, w := range aw {
		ad = append(ad, DiffWord{w, isSig(aw, i) && !amatch[i]})
	}
	for i, w := range bw {
		bd = append(bd, DiffWord{w, isSig(bw, i) && !bmatch[i]})
	}
	pa, pb := 0, 0
	pairs = append(pairs, [2]int{len(aw), len(bw)})
	for _, p := range pairs {
		if p[0] > pa || p[1] > pb {
			hasA, hasB := false, false
			for k := pa; k < p[0]; k++ {
				hasA = hasA || ad[k].Diff
			}
			for k := pb; k < p[1]; k++ {
				hasB = hasB || bd[k].Diff
			}
			if hasA || hasB {
				blocks = append(blocks, Block{pa, p[0], pb, p[1]})
			}
		}
		pa, pb = p[0]+1, p[1]+1
	}
	return
}

type SimilarHit struct {
	Surah  int        `json:"surah"`
	N      int        `json:"n"`
	Score  int        `json:"score"`
	Words  []DiffWord `json:"words"`  // the other ayah, differing words flagged
	Target []DiffWord `json:"target"` // the selected ayah, differing words flagged
	Blocks []Block    `json:"blocks"`
}

// Similar finds ayahs that share most of their words with the given one.
// This is a text-similarity search, not a curated list of mutashabihat.
func (s *Corpus) Similar(surah, n, limit int) []SimilarHit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if surah < 1 || surah > len(s.Ayahs) || n < 1 || n > len(s.Ayahs[surah-1]) {
		return nil
	}
	t := s.Ayahs[surah-1][n-1]
	tk := s.keys[surah-1][n-1]
	if len(tk) < 3 {
		return nil
	}
	tset := map[string]int{}
	for _, w := range tk {
		tset[w]++
	}
	var out []SimilarHit
	for i, list := range s.Ayahs {
		for j := range list {
			if i == surah-1 && j == n-1 {
				continue
			}
			bk := s.keys[i][j]
			if len(bk) < 3 {
				continue
			}
			common := 0
			for _, w := range bk {
				if tset[w] > 0 {
					common++
				}
			}
			shorter := len(tk)
			if len(bk) < shorter {
				shorter = len(bk)
			}
			if common < 3 || common*100 < shorter*50 {
				continue
			}
			sc, td, bd, blocks := diffWords(t.Text, list[j].Text)
			if sc < 50 {
				continue
			}
			out = append(out, SimilarHit{Surah: i + 1, N: j + 1, Score: sc, Words: bd, Target: td, Blocks: blocks})
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Score > out[b].Score })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// ---------- identical ayahs in different places ----------

type Occ struct {
	Ayah Ayah  `json:"ayah"`
	Prev *Ayah `json:"prev"`
	Next *Ayah `json:"next"`
}

func (s *Corpus) byGlobal(gi int) (Ayah, bool) {
	if gi < 0 || len(s.off) < 115 || gi >= s.off[114] {
		return Ayah{}, false
	}
	i := sort.Search(114, func(k int) bool { return s.off[k+1] > gi })
	return s.Ayahs[i][gi-s.off[i]], true
}

// Occurrences lists every place where exactly the same ayah occurs, with its neighbours.
func (s *Corpus) Occurrences(surah, n int) []Occ {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if surah < 1 || surah > len(s.Ayahs) || n < 1 || n > len(s.Ayahs[surah-1]) {
		return nil
	}
	var out []Occ
	for _, gi := range s.dup[s.norm[surah-1][n-1]] {
		a, _ := s.byGlobal(gi)
		o := Occ{Ayah: a}
		if a.N > 1 {
			if p, ok := s.byGlobal(gi - 1); ok {
				o.Prev = &p
			}
		}
		if a.N < len(s.Ayahs[a.Surah-1]) {
			if nx, ok := s.byGlobal(gi + 1); ok {
				o.Next = &nx
			}
		}
		out = append(out, o)
	}
	return out
}

// ---------- helpers for memorisation tools ----------

type SeqAyah struct {
	Surah  int     `json:"surah"`
	N      int     `json:"n"`
	Weight float64 `json:"weight"` // fraction of a mushaf page
}

func (s *Corpus) Offset(surah int) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if surah < 1 || surah > 114 || len(s.off) < 115 {
		return 0
	}
	return s.off[surah-1]
}

// Sequence lists all ayahs of the given surahs, in that order.
func (s *Corpus) Sequence(order []int) []SeqAyah {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []SeqAyah
	for _, sn := range order {
		if sn < 1 || sn > len(s.Ayahs) {
			continue
		}
		for j, a := range s.Ayahs[sn-1] {
			out = append(out, SeqAyah{a.Surah, a.N, s.weight[s.off[sn-1]+j]})
		}
	}
	return out
}

func (s *Corpus) RangeWeight(surah, from, to int) float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if surah < 1 || surah > len(s.Ayahs) {
		return 0
	}
	sum := 0.0
	for n := from; n <= to && n <= len(s.Ayahs[surah-1]); n++ {
		if n >= 1 {
			sum += s.weight[s.off[surah-1]+n-1]
		}
	}
	return sum
}

// Words returns the ayah's words as written (with their marks).
func (s *Corpus) Words(surah, n int) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if surah < 1 || surah > len(s.Ayahs) || n < 1 || n > len(s.Ayahs[surah-1]) {
		return nil
	}
	var out []string
	for _, w := range strings.Fields(s.Ayahs[surah-1][n-1].Text) {
		if Normalize(w) != "" {
			out = append(out, w)
		}
	}
	return out
}

// QuarterStarts returns the first ayah of each of the 240 quarters (rub' al-hizb).
func (s *Corpus) QuarterStarts() []Ayah {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Ayah
	seen := 0
	for _, list := range s.Ayahs {
		for _, a := range list {
			if a.Q > seen {
				seen = a.Q
				out = append(out, a)
			}
		}
	}
	return out
}

// Total is the number of verses in this text.
func (s *Corpus) Total() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.off) == 0 {
		return 0
	}
	return s.off[len(s.off)-1]
}
