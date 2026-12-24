package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"malawy-qraan/internal/config"
	"malawy-qraan/internal/quran"
)

// ---------- data ----------

type hifzUnit struct {
	ID       string  `json:"id"`
	Riwaya   string  `json:"riwaya,omitempty"` // empty = Hafs
	Surah    int     `json:"surah"`
	From     int     `json:"from"`
	To       int     `json:"to"`
	Added    string  `json:"added"`
	Due      string  `json:"due"`
	Interval int     `json:"interval"`
	Ease     float64 `json:"ease"`
	Reps     int     `json:"reps"`
	Lapses   int     `json:"lapses"`
	Last     string  `json:"last"`
}

type dayLog struct {
	New     int `json:"new"`     // ayahs newly memorised
	Reviews int `json:"reviews"` // unit reviews
	Good    int `json:"good"`    // reviews graded good/easy
	Again   int `json:"again"`
	Recall  int `json:"recall"`
	Quizzes int `json:"quizzes"`
	QuizOK  int `json:"quizOk"`
}

type hifzPlan struct {
	ID        string  `json:"id"`
	Riwaya    string  `json:"riwaya,omitempty"`
	Name      string  `json:"name"`
	Order     string  `json:"order"` // mushaf | reverse | juz30_mushaf | custom
	Surahs    []int   `json:"surahs"`
	Unit      string  `json:"unit"` // page | line | ayah
	Amount    float64 `json:"amount"`
	DaysOff   []int   `json:"daysOff"` // 0 = Sunday
	Start     string  `json:"start"`
	Target    string  `json:"target"` // optional: the plan adapts its daily amount to finish by this date
	Pointer   int     `json:"pointer"`
	DoneDate  string  `json:"doneDate"`
	DoneAyahs int     `json:"doneAyahs"`
	DonePages float64 `json:"donePages"`
}

type hifzData struct {
	Units  []hifzUnit         `json:"units"`
	Weak   map[string]float64 `json:"weak"` // "surah:ayah" -> how much that ayah needs review
	Log    map[string]dayLog  `json:"log"`
	Plans  []hifzPlan         `json:"plans"`
	Active string             `json:"active"`
	Seq    int                `json:"seq"`
}

func hifzPath() string { return filepath.Join(config.Dir(), "hifz.json") }

// hdata returns the memorisation data; the caller must hold a.hmu.
func (a *App) hdata() *hifzData {
	if a.hd == nil {
		d := &hifzData{}
		if b, err := os.ReadFile(hifzPath()); err == nil {
			_ = json.Unmarshal(b, d)
		}
		if d.Weak == nil {
			d.Weak = map[string]float64{}
		}
		if d.Log == nil {
			d.Log = map[string]dayLog{}
		}
		a.hd = d
	}
	return a.hd
}

// saveHifz writes the data; the caller must hold a.hmu.
func (a *App) saveHifz() {
	b, err := json.MarshalIndent(a.hd, "", " ")
	if err != nil {
		return
	}
	tmp := hifzPath() + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, hifzPath())
	}
}

func (a *App) nowLoc() time.Time   { return time.Now().In(a.config().Location()) }
func (a *App) todayStr() string    { return a.nowLoc().Format(dayKey) }
func parseDay(s string, loc *time.Location) time.Time {
	t, err := time.ParseInLocation(dayKey, s, loc)
	if err != nil {
		return time.Now().In(loc)
	}
	return t
}

func daysBetween(a, b time.Time) int { return int(math.Round(a.Sub(b).Hours() / 24)) }

func (d *hifzData) logDay(date string, f func(l *dayLog)) {
	l := d.Log[date]
	f(&l)
	d.Log[date] = l
}

func weakKey(riw string, s, n int) string { return noteKey(riw, s, n) }

func (d *hifzData) weakUp(riw string, s, n int, delta float64) {
	k := weakKey(riw, s, n)
	d.Weak[k] = math.Min(5, d.Weak[k]+delta)
}

func (d *hifzData) weakDown(riw string, s, n int, mult float64) {
	k := weakKey(riw, s, n)
	if v, ok := d.Weak[k]; ok {
		v *= mult
		if v < 0.15 {
			delete(d.Weak, k)
		} else {
			d.Weak[k] = v
		}
	}
}

// ---------- spaced repetition ----------

// srsUpdate grades a review: 2 = forgot, 3 = hard, 4 = good, 5 = easy.
func srsUpdate(u *hifzUnit, grade int, today time.Time) {
	if u.Ease == 0 {
		u.Ease = 2.5
	}
	switch {
	case grade < 3:
		u.Lapses++
		u.Reps = 0
		u.Interval = 1
		u.Ease = math.Max(1.3, u.Ease-0.2)
	case grade == 3:
		u.Reps++
		u.Interval = max(1, int(math.Round(float64(max(1, u.Interval))*1.2)))
		u.Ease = math.Max(1.3, u.Ease-0.15)
	case grade == 4:
		u.Reps++
		switch u.Reps {
		case 1:
			u.Interval = 1
		case 2:
			u.Interval = 3
		default:
			u.Interval = int(math.Round(float64(max(1, u.Interval)) * u.Ease))
		}
	default:
		u.Reps++
		if u.Reps == 1 {
			u.Interval = 3
		} else {
			u.Interval = int(math.Round(float64(max(1, u.Interval)) * u.Ease * 1.3))
		}
		u.Ease += 0.1
	}
	u.Interval = min(180, max(1, u.Interval))
	u.Last = today.Format(dayKey)
	u.Due = today.AddDate(0, 0, u.Interval).Format(dayKey)
}

// ---------- views ----------

type UnitView struct {
	ID       string  `json:"id"`
	Riwaya   string  `json:"riwaya"`
	Surah    int     `json:"surah"`
	From     int     `json:"from"`
	To       int     `json:"to"`
	Label    string  `json:"label"`
	Due      string  `json:"due"`
	Added    string  `json:"added"`
	Interval int     `json:"interval"`
	Ease     float64 `json:"ease"`
	Reps     int     `json:"reps"`
	Lapses   int     `json:"lapses"`
	Overdue  int     `json:"overdue"` // days past due (negative = not due yet)
	Pages    float64 `json:"pages"`
	Weak     float64 `json:"weak"`
}

var riwayaTag = map[string]string{"warsh": " (ورش)", "qalun": " (قالون)"}

func (a *App) rangeLabel(riw string, surah, from, to int) string {
	name := a.q.SurahName(surah)
	if from == to {
		return fmt.Sprintf("%s %d%s", name, from, riwayaTag[riw])
	}
	return fmt.Sprintf("%s %d–%d%s", name, from, to, riwayaTag[riw])
}

// unitView builds a view; the caller must hold a.hmu.
func (a *App) unitView(d *hifzData, u hifzUnit, today time.Time) UnitView {
	w := 0.0
	for n := u.From; n <= u.To && n < u.From+400; n++ {
		w = math.Max(w, d.Weak[weakKey(u.Riwaya, u.Surah, n)])
	}
	c := a.corpFor(u.Riwaya)
	return UnitView{
		ID: u.ID, Riwaya: normRivOr(u.Riwaya), Surah: u.Surah, From: u.From, To: u.To, Label: a.rangeLabel(u.Riwaya, u.Surah, u.From, u.To),
		Due: u.Due, Added: u.Added, Interval: u.Interval, Ease: math.Round(u.Ease*100) / 100, Reps: u.Reps, Lapses: u.Lapses,
		Overdue: daysBetween(today, parseDay(u.Due, today.Location())),
		Pages:   math.Round(c.RangeWeight(u.Surah, u.From, u.To)*100) / 100, Weak: math.Round(w*10) / 10,
	}
}

func (a *App) HifzUnits() []UnitView {
	today := a.nowLoc()
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	out := make([]UnitView, 0, len(d.Units))
	for _, u := range d.Units {
		out = append(out, a.unitView(d, u, today))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Surah != out[j].Surah {
			return out[i].Surah < out[j].Surah
		}
		return out[i].From < out[j].From
	})
	return out
}

func normRivOr(r string) string {
	if r == "" {
		return "hafs"
	}
	return r
}

// AddUnit adds a memorised passage to the review system (it is due today).
func (a *App) AddUnit(riw string, surah, from, to int) (UnitView, error) {
	riw = normRiw(riw)
	info, ok := a.corpFor(riw).Info(surah)
	if !ok || info.Count == 0 {
		return UnitView{}, fmt.Errorf("حمّل المصحف أولًا")
	}
	if from < 1 || to < from || to > info.Count {
		return UnitView{}, fmt.Errorf("نطاق الآيات غير صحيح (السورة فيها %d آية)", info.Count)
	}
	today := a.nowLoc()
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	for _, u := range d.Units {
		if u.Riwaya == riw && u.Surah == surah && u.From == from && u.To == to {
			return UnitView{}, fmt.Errorf("هذا المقطع مضاف بالفعل")
		}
	}
	u := a.newUnit(d, riw, surah, from, to, today, 0)
	d.Units = append(d.Units, u)
	a.saveHifz()
	return a.unitView(d, u, today), nil
}

// newUnit makes a unit due `dueIn` days from today; the caller holds a.hmu.
func (a *App) newUnit(d *hifzData, riw string, surah, from, to int, today time.Time, dueIn int) hifzUnit {
	d.Seq++
	return hifzUnit{
		ID: fmt.Sprintf("u%d", d.Seq), Riwaya: normRiw(riw), Surah: surah, From: from, To: to, Ease: 2.5, Interval: max(1, dueIn),
		Added: today.Format(dayKey), Due: today.AddDate(0, 0, dueIn).Format(dayKey),
	}
}

func (a *App) RemoveUnit(id string) {
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	for i, u := range d.Units {
		if u.ID == id {
			d.Units = append(d.Units[:i], d.Units[i+1:]...)
			break
		}
	}
	a.saveHifz()
}

type WeakView struct {
	Riwaya string `json:"riwaya"`
	Surah int     `json:"surah"`
	N     int     `json:"n"`
	Score float64 `json:"score"`
	Label string  `json:"label"`
}

type ReviewInfo struct {
	Due      []UnitView `json:"due"`
	TotalDue int        `json:"totalDue"`
	Units    int        `json:"units"`
	Weak     []WeakView `json:"weak"`
}

func (a *App) weakViews(d *hifzData, limit int) []WeakView {
	var out []WeakView
	for k, v := range d.Weak {
		if riw, s, n, ok := parseNoteKey(k); ok {
			out = append(out, WeakView{normRivOr(riw), s, n, math.Round(v*10) / 10, a.rangeLabel(riw, s, n, n)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// ReviewQueue returns today's due units, hardest and most overdue first, and the weakest ayahs.
func (a *App) ReviewQueue(limit int) ReviewInfo {
	if limit <= 0 {
		limit = 20
	}
	today := a.nowLoc()
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	var due []UnitView
	for _, u := range d.Units {
		v := a.unitView(d, u, today)
		if v.Overdue >= 0 {
			due = append(due, v)
		}
	}
	prio := func(v UnitView) float64 {
		return float64(v.Overdue) + 1.5*float64(v.Lapses) + 2*(2.5-v.Ease) + 1.5*v.Weak
	}
	sort.Slice(due, func(i, j int) bool { return prio(due[i]) > prio(due[j]) })
	info := ReviewInfo{TotalDue: len(due), Units: len(d.Units), Weak: a.weakViews(d, 12)}
	if len(due) > limit {
		due = due[:limit]
	}
	info.Due = due
	return info
}

// ReviewUnit grades a review: 2 = forgot, 3 = hard, 4 = good, 5 = easy.
func (a *App) ReviewUnit(id string, grade int) (UnitView, error) {
	today := a.nowLoc()
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	for i := range d.Units {
		u := &d.Units[i]
		if u.ID != id {
			continue
		}
		srsUpdate(u, grade, today)
		for n := u.From; n <= u.To && n < u.From+400; n++ {
			if grade < 3 {
				d.weakUp(u.Riwaya, u.Surah, n, 0.5)
			} else if grade >= 4 {
				d.weakDown(u.Riwaya, u.Surah, n, 0.8)
			}
		}
		d.logDay(today.Format(dayKey), func(l *dayLog) {
			l.Reviews++
			if grade >= 4 {
				l.Good++
			}
			if grade < 3 {
				l.Again++
			}
		})
		a.saveHifz()
		return a.unitView(d, *u, today), nil
	}
	return UnitView{}, fmt.Errorf("الوحدة غير موجودة")
}

func (a *App) WeakAyahs(limit int) []WeakView {
	a.hmu.Lock()
	defer a.hmu.Unlock()
	return a.weakViews(a.hdata(), limit)
}

// RecordQuiz updates the weak-ayah list after a quiz answer.
func (a *App) RecordQuiz(riw string, surah, ayah int, ok bool) {
	riw = normRiw(riw)
	today := a.todayStr()
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	if ok {
		d.weakDown(riw, surah, ayah, 0.75)
	} else {
		d.weakUp(riw, surah, ayah, 1)
	}
	d.logDay(today, func(l *dayLog) {
		l.Quizzes++
		if ok {
			l.QuizOK++
		}
	})
	a.saveHifz()
}

// ---------- recall: hide the text, write it from memory, compare ----------

type RecallWord struct {
	Text  string `json:"t"`
	OK    bool   `json:"ok"`
	Surah int    `json:"s"`
	N     int    `json:"n"`
}

type RecallResult struct {
	Words    []RecallWord `json:"words"`
	Extra    []string     `json:"extra"`
	Accuracy int          `json:"accuracy"`
	Suggest  int          `json:"suggest"` // suggested grade 2..5
}

// GradeRecall compares what the user typed with the passage, word by word.
// Spelling differences (hamza, alef, tashkeel) are ignored.
func (a *App) GradeRecall(riw string, surah, from, to int, typed string) (RecallResult, error) {
	riw = normRiw(riw)
	c := a.corpFor(riw)
	info, ok := c.Info(surah)
	if !ok || from < 1 || to < from || to > info.Count || to-from > 40 {
		return RecallResult{}, fmt.Errorf("نطاق غير صحيح (حتى ٤٠ آية)")
	}
	var exp []RecallWord
	var keys []string
	for n := from; n <= to; n++ {
		for _, w := range c.Words(surah, n) {
			exp = append(exp, RecallWord{Text: w, Surah: surah, N: n})
			keys = append(keys, quran.NormalizeLoose(w))
		}
	}
	tw := strings.Fields(quran.NormalizeLoose(typed))
	n, m := len(keys), len(tw)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			switch {
			case keys[i] == tw[j]:
				dp[i][j] = dp[i+1][j+1] + 1
			case dp[i+1][j] >= dp[i][j+1]:
				dp[i][j] = dp[i+1][j]
			default:
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	usedT := make([]bool, m)
	matched := 0
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case keys[i] == tw[j]:
			exp[i].OK, usedT[j] = true, true
			matched++
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			i++
		default:
			j++
		}
	}
	res := RecallResult{Words: exp}
	for j, u := range usedT {
		if !u {
			res.Extra = append(res.Extra, tw[j])
		}
	}
	if n > 0 {
		res.Accuracy = matched * 100 / n
	}
	switch {
	case res.Accuracy >= 99 && len(res.Extra) == 0:
		res.Suggest = 5
	case res.Accuracy >= 90:
		res.Suggest = 4
	case res.Accuracy >= 70:
		res.Suggest = 3
	default:
		res.Suggest = 2
	}
	today := a.todayStr()
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	bad := map[int]bool{}
	for _, w := range exp {
		if !w.OK {
			bad[w.N] = true
		}
	}
	for k := from; k <= to; k++ {
		if bad[k] {
			d.weakUp(riw, surah, k, 1)
		} else {
			d.weakDown(riw, surah, k, 0.7)
		}
	}
	d.logDay(today, func(l *dayLog) { l.Recall++ })
	a.saveHifz()
	return res, nil
}

// ---------- listening: repeat each ayah and/or the whole passage ----------

// PlayHifz plays ayahs from..to: each ayah `each` times in a row, and the whole passage `whole` times.
func (a *App) PlayHifz(riw string, surah, from, to, each, whole int) error {
	info, ok := a.corpFor(riw).Info(surah)
	if !ok || info.Count == 0 {
		return fmt.Errorf("القرآن غير محمّل بعد")
	}
	if to <= 0 || to > info.Count {
		to = info.Count
	}
	if from < 1 || from > to {
		from = 1
	}
	each, whole = min(50, max(1, each)), min(50, max(1, whole))
	var items []playItem
	for w := 0; w < whole; w++ {
		for i := from; i <= to; i++ {
			for e := 0; e < each; e++ {
				items = append(items, playItem{surah, i})
			}
		}
	}
	if len(items) > 800 {
		items = items[:800]
	}
	return a.playAyahs(fmt.Sprintf("%s — حفظ", a.rangeLabel(normRiw(riw), surah, from, to)), riw, items)
}
