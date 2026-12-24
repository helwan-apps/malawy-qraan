package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"malawy-qraan/internal/quran"
)

// ---------- plan engine ----------

func (a *App) planSeq(p *hifzPlan) []quran.SeqAyah {
	var order []int
	switch p.Order {
	case "reverse":
		for s := 114; s >= 1; s-- {
			order = append(order, s)
		}
	case "juz30_mushaf":
		for s := 114; s >= 78; s-- {
			order = append(order, s)
		}
		for s := 1; s <= 77; s++ {
			order = append(order, s)
		}
	case "custom":
		order = p.Surahs
	default:
		for s := 1; s <= 114; s++ {
			order = append(order, s)
		}
	}
	return a.corpFor(p.Riwaya).Sequence(order)
}

func isDayOff(p *hifzPlan, t time.Time) bool {
	for _, d := range p.DaysOff {
		if d == int(t.Weekday()) {
			return true
		}
	}
	return false
}

// activeDays counts the study days from `from` to `to` inclusive (at least 1).
func activeDays(p *hifzPlan, from, to time.Time) int {
	n := 0
	for d, i := from, 0; !d.After(to) && i < 4000; d, i = d.AddDate(0, 0, 1), i+1 {
		if !isDayOff(p, d) {
			n++
		}
	}
	return max(1, n)
}

func remainingPages(seq []quran.SeqAyah, from int) float64 {
	sum := 0.0
	for i := max(0, from); i < len(seq); i++ {
		sum += seq[i].Weight
	}
	return sum
}

// planBase is the full amount for the day (in the plan's unit). With a target date it adapts,
// so missed days are spread over the days that remain.
func (a *App) planBase(p *hifzPlan, seq []quran.SeqAyah, startPtr int, day time.Time) float64 {
	if p.Target == "" {
		return p.Amount
	}
	left := float64(activeDays(p, day, parseDay(p.Target, day.Location())))
	switch p.Unit {
	case "ayah":
		return math.Ceil(float64(len(seq)-startPtr) / left)
	case "line":
		return remainingPages(seq, startPtr) * 15 / left
	}
	return remainingPages(seq, startPtr) / left
}

// takeChunk returns the end index (exclusive) of the next chunk worth `amount` of the unit.
func takeChunk(seq []quran.SeqAyah, ptr int, unit string, amount float64) int {
	if ptr >= len(seq) {
		return ptr
	}
	if unit == "ayah" {
		return min(len(seq), ptr+max(1, int(math.Round(amount))))
	}
	quota := amount
	if unit == "line" {
		quota = amount / 15
	}
	sum, end := 0.0, ptr
	for end < len(seq) {
		w := seq[end].Weight
		if end > ptr && sum+w/2 > quota {
			break
		}
		sum += w
		end++
		if sum >= quota {
			break
		}
	}
	return end
}

func credit(p *hifzPlan) float64 {
	switch p.Unit {
	case "ayah":
		return float64(p.DoneAyahs)
	case "line":
		return p.DonePages * 15
	}
	return p.DonePages
}

// leftover is what is still due today in the plan's unit (below ~0.03 page it counts as done).
func leftover(p *hifzPlan, base float64) float64 {
	rem := base - credit(p)
	floor := 0.03
	switch p.Unit {
	case "ayah":
		floor = 0.5
	case "line":
		floor = 0.45
	}
	if rem < floor {
		return 0
	}
	return rem
}

type RangeView struct {
	Riwaya string `json:"riwaya"`
	Surah int    `json:"surah"`
	From  int    `json:"from"`
	To    int    `json:"to"`
	Label string `json:"label"`
}

func (a *App) rangesOf(riw string, items []quran.SeqAyah) []RangeView {
	var out []RangeView
	for _, it := range items {
		if k := len(out) - 1; k >= 0 && out[k].Surah == it.Surah && out[k].To == it.N-1 {
			out[k].To = it.N
			continue
		}
		out = append(out, RangeView{Riwaya: normRivOr(riw), Surah: it.Surah, From: it.N, To: it.N})
	}
	for i := range out {
		out[i].Label = a.rangeLabel(riw, out[i].Surah, out[i].From, out[i].To)
	}
	return out
}

func sumWeights(items []quran.SeqAyah) float64 {
	s := 0.0
	for _, it := range items {
		s += it.Weight
	}
	return s
}

func joinLabels(r []RangeView) string {
	var parts []string
	for _, x := range r {
		parts = append(parts, x.Label)
	}
	return strings.Join(parts, " ، ")
}

// resetDone clears today's progress counters when the day has changed.
func resetDone(p *hifzPlan, today string) {
	if p.DoneDate != today {
		p.DoneDate, p.DoneAyahs, p.DonePages = today, 0, 0
	}
}

func (d *hifzData) activePlan() *hifzPlan {
	for i := range d.Plans {
		if d.Plans[i].ID == d.Active {
			return &d.Plans[i]
		}
	}
	return nil
}

// ---------- today ----------

type PlanToday struct {
	Has       bool        `json:"has"`
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Date      string      `json:"date"`
	DayOff    bool        `json:"dayOff"`
	Done      bool        `json:"done"`
	Finished  bool        `json:"finished"`
	Chunk     []RangeView `json:"chunk"`
	Ayahs     int         `json:"ayahs"`
	Pages     float64     `json:"pages"`
	Lines     float64     `json:"lines"`
	Progress  int         `json:"progress"`
	Remaining float64     `json:"remaining"` // pages
	Finish    string      `json:"finish"`
	Target    string      `json:"target"`
	Recent    []UnitView  `json:"recent"` // memorised in the last 7 days: close review
}

// todayChunk computes today's remaining chunk; the caller holds a.hmu.
func (a *App) todayChunk(p *hifzPlan, seq []quran.SeqAyah, now time.Time) (end int, dayOff bool) {
	resetDone(p, now.Format(dayKey))
	if isDayOff(p, now) {
		return p.Pointer, true
	}
	if p.Pointer >= len(seq) {
		return p.Pointer, false
	}
	base := a.planBase(p, seq, max(0, p.Pointer-p.DoneAyahs), now)
	rem := leftover(p, base)
	if rem <= 0 {
		return p.Pointer, false
	}
	return takeChunk(seq, p.Pointer, p.Unit, rem), false
}

func (a *App) PlanToday() PlanToday {
	now := a.nowLoc()
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	p := d.activePlan()
	if p == nil {
		return PlanToday{}
	}
	seq := a.planSeq(p)
	end, off := a.todayChunk(p, seq, now)
	chunk := seq[min(p.Pointer, len(seq)):min(end, len(seq))]
	res := PlanToday{
		Has: true, ID: p.ID, Name: p.Name, Date: now.Format(dayKey), DayOff: off, Target: p.Target,
		Finished: p.Pointer >= len(seq), Chunk: a.rangesOf(p.Riwaya, chunk), Ayahs: len(chunk),
		Remaining: math.Round(remainingPages(seq, p.Pointer)*10) / 10,
	}
	res.Pages = math.Round(sumWeights(chunk)*100) / 100
	res.Lines = math.Round(res.Pages*15*10) / 10
	res.Done = !off && !res.Finished && len(chunk) == 0 && p.DoneAyahs > 0
	if len(seq) > 0 {
		res.Progress = p.Pointer * 100 / len(seq)
	}
	_, res.Finish = a.simulate(p, seq, now, 0)
	for _, u := range d.Units {
		if v := a.unitView(d, u, now); daysBetween(now, parseDay(u.Added, now.Location())) <= 7 {
			res.Recent = append(res.Recent, v)
		}
	}
	return res
}

// PlanComplete records that the user memorised the next `count` ayahs of today's chunk
// (0 = all of it). The passages enter the review system, due tomorrow.
func (a *App) PlanComplete(count int) (PlanToday, error) {
	err := func() error {
		now := a.nowLoc()
		a.hmu.Lock()
		defer a.hmu.Unlock()
		d := a.hdata()
		p := d.activePlan()
		if p == nil {
			return fmt.Errorf("لا توجد خطة نشطة")
		}
		seq := a.planSeq(p)
		end, _ := a.todayChunk(p, seq, now)
		n := end - p.Pointer
		if n <= 0 {
			return fmt.Errorf("لا يوجد ورد متبقٍ اليوم")
		}
		if count > 0 && count < n {
			n = count
		}
		take := seq[p.Pointer : p.Pointer+n]
		for _, r := range a.rangesOf(p.Riwaya, take) {
			d.Units = append(d.Units, a.newUnit(d, p.Riwaya, r.Surah, r.From, r.To, now, 1))
		}
		p.Pointer += n
		p.DoneAyahs += n
		p.DonePages += sumWeights(take)
		d.logDay(now.Format(dayKey), func(l *dayLog) { l.New += n })
		a.saveHifz()
		return nil
	}()
	if err != nil {
		return PlanToday{}, err
	}
	return a.PlanToday(), nil
}

// SetPlanProgress moves the plan to continue from the given ayah (what comes before counts as done).
func (a *App) SetPlanProgress(id string, surah, ayah int) error {
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	for i := range d.Plans {
		p := &d.Plans[i]
		if p.ID != id {
			continue
		}
		for k, it := range a.planSeq(p) {
			if it.Surah == surah && it.N == ayah {
				p.Pointer, p.DoneAyahs, p.DonePages = k, 0, 0
				a.saveHifz()
				return nil
			}
		}
		return fmt.Errorf("هذه الآية ليست ضمن الخطة")
	}
	return fmt.Errorf("الخطة غير موجودة")
}

// ---------- schedule (day / week / month views are built from these rows) ----------

type ScheduleDay struct {
	Date    string  `json:"date"`
	Weekday int     `json:"weekday"`
	DayOff  bool    `json:"dayOff"`
	Label   string  `json:"label"`
	Ayahs   int     `json:"ayahs"`
	Pages   float64 `json:"pages"`
	Due     int     `json:"due"` // reviews expected that day
}

// simulate walks the plan forward: rows for the first `rows` days, and the date it will finish.
func (a *App) simulate(p *hifzPlan, seq []quran.SeqAyah, now time.Time, rows int) ([]ScheduleDay, string) {
	q := *p // work on a copy
	resetDone(&q, now.Format(dayKey))
	ptr := q.Pointer
	var out []ScheduleDay
	finish := ""
	for i := 0; i < 3000 && ptr < len(seq); i++ {
		day := now.AddDate(0, 0, i)
		row := ScheduleDay{Date: day.Format(dayKey), Weekday: int(day.Weekday())}
		if isDayOff(&q, day) {
			row.DayOff = true
		} else {
			startPtr := ptr
			if i == 0 {
				startPtr = max(0, ptr-q.DoneAyahs)
			}
			base := a.planBase(&q, seq, startPtr, day)
			rem := base
			if i == 0 {
				rem = leftover(&q, base)
			}
			if rem > 0 {
				end := takeChunk(seq, ptr, q.Unit, rem)
				chunk := seq[ptr:end]
				if i < rows {
					row.Label = joinLabels(a.rangesOf(q.Riwaya, chunk))
					row.Ayahs, row.Pages = len(chunk), math.Round(sumWeights(chunk)*100)/100
				}
				ptr = end
			}
		}
		if i < rows {
			out = append(out, row)
		}
		if ptr >= len(seq) {
			finish = row.Date
		}
	}
	return out, finish
}

type PlanSchedule struct {
	Days   []ScheduleDay `json:"days"`
	Finish string        `json:"finish"`
}

func (a *App) PlanSchedule(days int) PlanSchedule {
	days = min(90, max(1, days))
	now := a.nowLoc()
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	p := d.activePlan()
	if p == nil {
		return PlanSchedule{}
	}
	seq := a.planSeq(p)
	rows, finish := a.simulate(p, seq, now, days)
	// reviews: units already due, plus the first review of passages the plan will add
	due := map[string]int{}
	today := now.Format(dayKey)
	for _, u := range d.Units {
		k := u.Due
		if k < today {
			k = today
		}
		due[k]++
	}
	for _, r := range rows {
		if r.Ayahs > 0 {
			due[parseDay(r.Date, now.Location()).AddDate(0, 0, 1).Format(dayKey)]++
		}
	}
	for i := range rows {
		rows[i].Due = due[rows[i].Date]
	}
	return PlanSchedule{Days: rows, Finish: finish}
}

// ---------- managing plans ----------

type PlanInput struct {
	ID     string  `json:"id"`
	Riwaya string  `json:"riwaya"`
	Name   string  `json:"name"`
	Order  string  `json:"order"`
	Surahs []int   `json:"surahs"`
	Unit   string  `json:"unit"`
	Amount float64 `json:"amount"`
	DaysOff []int  `json:"daysOff"`
	Start  string  `json:"start"`
	Target string  `json:"target"`
}

type PlanView struct {
	PlanInput
	Pointer  int  `json:"pointer"`
	Total    int  `json:"total"`
	Progress int  `json:"progress"`
	Active   bool `json:"active"`
}

func (a *App) planView(d *hifzData, p *hifzPlan) PlanView {
	total := len(a.planSeq(p))
	pv := PlanView{
		PlanInput: PlanInput{ID: p.ID, Riwaya: normRivOr(p.Riwaya), Name: p.Name, Order: p.Order, Surahs: p.Surahs, Unit: p.Unit, Amount: p.Amount, DaysOff: p.DaysOff, Start: p.Start, Target: p.Target},
		Pointer:   p.Pointer, Total: total, Active: p.ID == d.Active,
	}
	if total > 0 {
		pv.Progress = p.Pointer * 100 / total
	}
	return pv
}

func (a *App) Plans() []PlanView {
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	out := []PlanView{}
	for i := range d.Plans {
		out = append(out, a.planView(d, &d.Plans[i]))
	}
	return out
}

func (a *App) SavePlan(in PlanInput) (PlanView, error) {
	now := a.nowLoc()
	in.Riwaya = normRiw(in.Riwaya)
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		in.Name = "خطتي"
	}
	switch in.Order {
	case "mushaf", "reverse", "juz30_mushaf", "custom":
	default:
		in.Order = "mushaf"
	}
	switch in.Unit {
	case "page", "line", "ayah":
	default:
		in.Unit = "page"
	}
	if in.Amount <= 0 || in.Amount > 604 {
		return PlanView{}, fmt.Errorf("الكمية اليومية غير صحيحة")
	}
	if in.Order == "custom" {
		seen := map[int]bool{}
		var clean []int
		for _, s := range in.Surahs {
			if s >= 1 && s <= 114 && !seen[s] {
				seen[s] = true
				clean = append(clean, s)
			}
		}
		if len(clean) == 0 {
			return PlanView{}, fmt.Errorf("اختر سورة واحدة على الأقل")
		}
		in.Surahs = clean
	} else {
		in.Surahs = nil
	}
	var off []int
	for _, d := range in.DaysOff {
		if d >= 0 && d <= 6 {
			off = append(off, d)
		}
	}
	if len(off) >= 7 {
		return PlanView{}, fmt.Errorf("لا يمكن أن تكون كل الأيام إجازة")
	}
	in.DaysOff = off
	if in.Start == "" {
		in.Start = now.Format(dayKey)
	}
	if in.Target != "" {
		t, err := time.ParseInLocation(dayKey, in.Target, now.Location())
		if err != nil || t.Before(now.Truncate(24*time.Hour).AddDate(0, 0, -1)) {
			return PlanView{}, fmt.Errorf("تاريخ الانتهاء غير صحيح أو قديم")
		}
	}
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	var p *hifzPlan
	for i := range d.Plans {
		if d.Plans[i].ID == in.ID && in.ID != "" {
			p = &d.Plans[i]
		}
	}
	if p == nil {
		d.Seq++
		d.Plans = append(d.Plans, hifzPlan{ID: fmt.Sprintf("p%d", d.Seq)})
		p = &d.Plans[len(d.Plans)-1]
		if d.Active == "" {
			d.Active = p.ID
		}
	} else if p.Order != in.Order || p.Riwaya != in.Riwaya || fmt.Sprint(p.Surahs) != fmt.Sprint(in.Surahs) {
		p.Pointer, p.DoneAyahs, p.DonePages = 0, 0, 0 // a different order: progress no longer applies
	}
	p.Name, p.Riwaya, p.Order, p.Surahs, p.Unit, p.Amount = in.Name, in.Riwaya, in.Order, in.Surahs, in.Unit, in.Amount
	p.DaysOff, p.Start, p.Target = in.DaysOff, in.Start, in.Target
	a.saveHifz()
	return a.planView(d, p), nil
}

func (a *App) DeletePlan(id string) {
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	for i := range d.Plans {
		if d.Plans[i].ID == id {
			d.Plans = append(d.Plans[:i], d.Plans[i+1:]...)
			break
		}
	}
	if d.Active == id {
		d.Active = ""
		if len(d.Plans) > 0 {
			d.Active = d.Plans[0].ID
		}
	}
	a.saveHifz()
}

func (a *App) SetActivePlan(id string) {
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	for _, p := range d.Plans {
		if p.ID == id {
			d.Active = id
		}
	}
	a.saveHifz()
}

// ---------- statistics ----------

type JuzStat struct {
	Juz   int `json:"juz"`
	Mem   int `json:"mem"`
	Total int `json:"total"`
}

type SurahStat struct {
	Surah int    `json:"surah"`
	Name  string `json:"name"`
	Mem   int    `json:"mem"`
	Total int    `json:"total"`
}

type DayStat struct {
	Date    string `json:"date"`
	New     int    `json:"new"`
	Reviews int    `json:"reviews"`
}

type StatsView struct {
	MemAyahs     int         `json:"memAyahs"`
	TotalAyahs   int         `json:"totalAyahs"`
	Percent      float64     `json:"percent"`
	MemPages     float64     `json:"memPages"`
	Units        int         `json:"units"`
	DueNow       int         `json:"dueNow"`
	Weak         int         `json:"weak"`
	Juz          []JuzStat   `json:"juz"`
	Surahs       []SurahStat `json:"surahs"`
	Days         []DayStat   `json:"days"` // last 30 days
	Retention    int         `json:"retention"`
	Streak       int         `json:"streak"`
	ActiveDays   int         `json:"activeDays"`
	Reviews30    int         `json:"reviews30"`
	New30        int         `json:"new30"`
	QuizAcc      int         `json:"quizAcc"`
	PlanFinish   string      `json:"planFinish"`
	PlanProgress int         `json:"planProgress"`
}

func (a *App) HifzStats(riw string) StatsView {
	riw = normRiw(riw)
	c := a.corpFor(riw)
	now := a.nowLoc()
	a.hmu.Lock()
	defer a.hmu.Unlock()
	d := a.hdata()
	totalAyahs := c.Total()
	st := StatsView{TotalAyahs: totalAyahs, Weak: len(d.Weak)}
	mem := make([]bool, totalAyahs+1)
	for _, u := range d.Units {
		if u.Riwaya != riw {
			continue
		}
		st.Units++
		off := c.Offset(u.Surah)
		for n := u.From; n <= u.To; n++ {
			if gi := off + n - 1; gi >= 0 && gi < totalAyahs {
				mem[gi] = true
			}
		}
		if daysBetween(now, parseDay(u.Due, now.Location())) >= 0 {
			st.DueNow++
		}
	}
	juz := make([]JuzStat, 30)
	for i := range juz {
		juz[i].Juz = i + 1
	}
	for s := 1; s <= 114; s++ {
		list := c.Surah(s)
		ss := SurahStat{Surah: s, Name: a.q.SurahName(s), Total: len(list)}
		off := c.Offset(s)
		for j, ay := range list {
			if ay.Juz >= 1 && ay.Juz <= 30 {
				juz[ay.Juz-1].Total++
			}
			if mem[off+j] {
				st.MemAyahs++
				ss.Mem++
				st.MemPages += c.RangeWeight(s, ay.N, ay.N)
				if ay.Juz >= 1 && ay.Juz <= 30 {
					juz[ay.Juz-1].Mem++
				}
			}
		}
		if ss.Mem > 0 {
			st.Surahs = append(st.Surahs, ss)
		}
	}
	st.Juz = juz
	if totalAyahs > 0 {
		st.Percent = math.Round(float64(st.MemAyahs)*1000/float64(totalAyahs)) / 10
	}
	st.MemPages = math.Round(st.MemPages*10) / 10
	var good, total, qok, qall int
	for i := 29; i >= 0; i-- {
		k := now.AddDate(0, 0, -i).Format(dayKey)
		l := d.Log[k]
		st.Days = append(st.Days, DayStat{k, l.New, l.Reviews})
		st.New30 += l.New
		st.Reviews30 += l.Reviews
		good += l.Good
		total += l.Reviews
		qok += l.QuizOK
		qall += l.Quizzes
		if l.New+l.Reviews+l.Recall+l.Quizzes > 0 {
			st.ActiveDays++
		}
	}
	if total > 0 {
		st.Retention = good * 100 / total
	}
	if qall > 0 {
		st.QuizAcc = qok * 100 / qall
	}
	active := func(k string) bool {
		l := d.Log[k]
		return l.New+l.Reviews+l.Recall+l.Quizzes > 0
	}
	day := now
	if !active(day.Format(dayKey)) {
		day = day.AddDate(0, 0, -1)
	}
	for active(day.Format(dayKey)) {
		st.Streak++
		day = day.AddDate(0, 0, -1)
	}
	sort.Slice(st.Surahs, func(i, j int) bool { return st.Surahs[i].Surah < st.Surahs[j].Surah })
	if p := d.activePlan(); p != nil && p.Riwaya == riw {
		seq := a.planSeq(p)
		_, st.PlanFinish = a.simulate(p, seq, now, 0)
		if len(seq) > 0 {
			st.PlanProgress = p.Pointer * 100 / len(seq)
		}
	}
	return st
}
