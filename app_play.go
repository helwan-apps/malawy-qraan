package main

import (
	"fmt"

	"malawy-qraan/internal/quran"
	"malawy-qraan/internal/radio"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// playItem is one verse of the text being read (in its own riwaya numbering).
type playItem struct{ Surah, Ayah int }

// corpFor returns the text of a riwaya, falling back to Hafs when it is not installed.
func (a *App) corpFor(riw string) *quran.Corpus {
	if c := a.q.For(riw); c != nil {
		return c
	}
	return a.q.Corpus
}

// reciterFor picks the reciter for a riwaya.
func (a *App) reciterFor(riw string) (string, error) {
	if riw == "" {
		riw = "hafs"
	}
	cfg := a.config()
	rec := cfg.Reciter
	if riw != "hafs" {
		if rec = cfg.RiwayaReciters[riw]; rec == "" {
			rec = radio.DefaultFor(riw)
		}
	} else if radio.RiwayaOf(rec) != "hafs" {
		rec = radio.DefaultFor("hafs")
	}
	if radio.RiwayaOf(rec) != riw {
		return "", fmt.Errorf("لا يوجد قارئ متاح لهذه الرواية حاليًا")
	}
	return rec, nil
}

// srcFor returns the local file or URL of one Hafs-numbered recitation.
func srcFor(rec string, surah, hafsAyah int) string { return radio.Source(rec, surah, hafsAyah) }

// playAyahs plays the verses in order (a verse that covers several Hafs verses plays them all)
// and tells the page which verse is sounding so it can be highlighted.
func (a *App) playAyahs(title, riw string, items []playItem) error {
	rec, err := a.reciterFor(riw)
	if err != nil {
		return err
	}
	c := a.corpFor(riw)
	var srcs []string
	var meta []playItem
	for _, it := range items {
		for _, h := range c.HafsNumbers(it.Surah, it.Ayah) {
			srcs = append(srcs, srcFor(rec, it.Surah, h))
			meta = append(meta, it)
		}
	}
	if len(srcs) == 0 {
		return fmt.Errorf("لا يوجد صوت لهذه الآيات في هذه الرواية")
	}
	a.pmu.Lock()
	a.playMeta, a.playRiw = meta, riw
	a.pmu.Unlock()
	return a.player.Play(title, srcs...)
}

// playPlain plays something that is not a list of ayahs (radio, a recording): no verse is highlighted.
func (a *App) playPlain(title string, srcs ...string) error {
	a.pmu.Lock()
	a.playMeta = nil
	a.pmu.Unlock()
	return a.player.Play(title, srcs...)
}

// SetReciter chooses the reciter; the choice is kept per riwaya.
func (a *App) SetReciter(id string) error {
	found := false
	for _, r := range radio.Reciters {
		found = found || r.ID == id
	}
	if !found {
		return fmt.Errorf("قارئ غير معروف")
	}
	riw := radio.RiwayaOf(id)
	a.mu.Lock()
	if riw == "hafs" {
		a.cfg.Reciter = id
	} else {
		if a.cfg.RiwayaReciters == nil {
			a.cfg.RiwayaReciters = map[string]string{}
		}
		a.cfg.RiwayaReciters[riw] = id
	}
	c := a.cfg
	a.mu.Unlock()
	return c.Save()
}

// CurrentReciter returns the reciter in use for a riwaya.
func (a *App) CurrentReciter(riw string) string {
	rec, _ := a.reciterFor(riw)
	return rec
}

// onPlayIndex is called by the player with the playlist position (or -1 when it stops).
func (a *App) onPlayIndex(i int) {
	a.pmu.Lock()
	ev := map[string]any{"surah": 0, "ayah": 0, "riwaya": a.playRiw}
	if i >= 0 && i < len(a.playMeta) {
		ev["surah"], ev["ayah"] = a.playMeta[i].Surah, a.playMeta[i].Ayah
	}
	a.pmu.Unlock()
	if a.ctx != nil {
		wr.EventsEmit(a.ctx, "playing", ev)
	}
}

// PlayRecitation plays from (surah, fromAyah) to toAyah; toAyah = 0 means to the end of the surah.
func (a *App) PlayRecitation(riw string, surah, fromAyah, toAyah int) error {
	info, ok := a.corpFor(riw).Info(surah)
	if !ok || info.Count == 0 {
		return fmt.Errorf("القرآن غير محمّل بعد")
	}
	if toAyah <= 0 || toAyah > info.Count {
		toAyah = info.Count
	}
	if fromAyah < 1 || fromAyah > toAyah {
		fromAyah = 1
	}
	var items []playItem
	for i := fromAyah; i <= toAyah; i++ {
		items = append(items, playItem{surah, i})
	}
	return a.playAyahs(fmt.Sprintf("%s — من الآية %d", info.Name, fromAyah), riw, items)
}

// PlayRepeat plays ayahs from..to `times` times in a row (to = 0 means to the end).
func (a *App) PlayRepeat(riw string, surah, from, to, times int) error {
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
	times = min(50, max(1, times))
	var items []playItem
	for t := 0; t < times && len(items) < 500; t++ {
		for i := from; i <= to; i++ {
			items = append(items, playItem{surah, i})
		}
	}
	return a.playAyahs(fmt.Sprintf("%s — تكرار الآية %d", info.Name, from), riw, items)
}
