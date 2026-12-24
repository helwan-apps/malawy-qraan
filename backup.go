package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"malawy-qraan/internal/config"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Backup: a zip with your settings, reading state, notes and memorisation data.
// Sync: a folder shared by a tool you already use (Syncthing, Nextcloud, Dropbox...) holds one
// merged file; every device merges into it. Deletions made on one device may come back
// from another, because merged data has no tombstones.

var backupNames = []string{"config.json", "state.json", "hifz.json"}

func (a *App) reloadAll() {
	a.mu.Lock()
	a.cfg = config.Load()
	a.st = config.LoadState()
	a.mu.Unlock()
	a.hmu.Lock()
	a.hd = nil
	a.hdata()
	a.hmu.Unlock()
}

// ExportBackup saves a zip backup (opens a save dialog).
func (a *App) ExportBackup() (string, error) {
	path, err := wr.SaveFileDialog(a.ctx, wr.SaveDialogOptions{
		Title:           "حفظ نسخة احتياطية",
		DefaultFilename: "malawy-qraan-backup-" + time.Now().Format("20060102") + ".zip",
		Filters:         []wr.FileFilter{{DisplayName: "ZIP", Pattern: "*.zip"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	n := 0
	for _, name := range backupNames {
		b, err := os.ReadFile(filepath.Join(config.Dir(), name))
		if err != nil {
			continue
		}
		w, err := zw.Create(name)
		if err != nil {
			return "", err
		}
		if _, err := w.Write(b); err != nil {
			return "", err
		}
		n++
	}
	if n == 0 {
		return "", fmt.Errorf("لا توجد بيانات لحفظها بعد")
	}
	return path, zw.Close()
}

// ImportBackup restores a zip made by ExportBackup. Existing files are kept as *.bak.
func (a *App) ImportBackup() (string, error) {
	path, err := wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{
		Title:   "اختر النسخة الاحتياطية",
		Filters: []wr.FileFilter{{DisplayName: "ZIP", Pattern: "*.zip"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", fmt.Errorf("ملف النسخة غير صالح: %w", err)
	}
	defer zr.Close()
	restored := 0
	for _, zf := range zr.File {
		ok := false
		for _, name := range backupNames {
			ok = ok || zf.Name == name
		}
		if !ok {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			return "", err
		}
		b, err := io.ReadAll(io.LimitReader(rc, 64<<20))
		rc.Close()
		if err != nil {
			return "", err
		}
		if !json.Valid(b) {
			return "", fmt.Errorf("الملف %s تالف", zf.Name)
		}
		dst := filepath.Join(config.Dir(), zf.Name)
		if old, err := os.ReadFile(dst); err == nil {
			_ = os.WriteFile(dst+".bak", old, 0o644)
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return "", err
		}
		restored++
	}
	if restored == 0 {
		return "", fmt.Errorf("لم أجد بيانات البرنامج داخل هذا الملف")
	}
	a.reloadAll()
	return fmt.Sprintf("تم استرجاع %d ملفات", restored), nil
}

// ---------- merge ----------

func mergeState(l, r config.State) config.State {
	out := l
	type bk struct {
		riw string
		s   int
		a   int
	}
	seen := map[bk]bool{}
	var marks []config.Bookmark
	for _, b := range append(append([]config.Bookmark{}, l.Bookmarks...), r.Bookmarks...) {
		if k := (bk{b.Riwaya, b.Surah, b.Ayah}); !seen[k] {
			seen[k] = true
			marks = append(marks, b)
		}
	}
	out.Bookmarks = marks
	if r.Last.At > l.Last.At {
		out.Last = r.Last
	}
	if out.Goal == 0 {
		out.Goal = r.Goal
	}
	read := map[int]bool{}
	for _, p := range l.Read {
		read[p] = true
	}
	for _, p := range r.Read {
		read[p] = true
	}
	out.Read = sortedKeys(read)
	out.Khatmas = max(l.Khatmas, r.Khatmas)
	out.Daily = map[string][]int{}
	for k, v := range l.Daily {
		out.Daily[k] = v
	}
	for k, v := range r.Daily {
		set := map[int]bool{}
		for _, p := range out.Daily[k] {
			set[p] = true
		}
		for _, p := range v {
			set[p] = true
		}
		out.Daily[k] = sortedKeys(set)
	}
	out.Tasbih = map[string]int{}
	for k, v := range l.Tasbih {
		out.Tasbih[k] = v
	}
	for k, v := range r.Tasbih {
		out.Tasbih[k] = max(out.Tasbih[k], v)
	}
	out.Notes = map[string]config.Note{}
	for k, v := range l.Notes {
		out.Notes[k] = v
	}
	for k, v := range r.Notes {
		if cur, ok := out.Notes[k]; !ok || v.At > cur.At {
			out.Notes[k] = v
		}
	}
	out.Adhkar = map[string]map[string]bool{}
	for _, src := range []map[string]map[string]bool{l.Adhkar, r.Adhkar} {
		for d, m := range src {
			if out.Adhkar[d] == nil {
				out.Adhkar[d] = map[string]bool{}
			}
			for k, v := range m {
				out.Adhkar[d][k] = out.Adhkar[d][k] || v
			}
		}
	}
	out.Fast.Log = map[string]string{}
	for k, v := range r.Fast.Log {
		out.Fast.Log[k] = v
	}
	for k, v := range l.Fast.Log { // this device wins on a conflict
		out.Fast.Log[k] = v
	}
	return out
}

func mergeHifz(l, r *hifzData) *hifzData {
	out := &hifzData{Weak: map[string]float64{}, Log: map[string]dayLog{}, Active: l.Active, Seq: max(l.Seq, r.Seq)}
	ukey := func(u hifzUnit) string { return fmt.Sprintf("%s|%d|%d|%d", u.Riwaya, u.Surah, u.From, u.To) }
	idx := map[string]int{}
	for _, u := range l.Units {
		idx[ukey(u)] = len(out.Units)
		out.Units = append(out.Units, u)
	}
	for _, u := range r.Units {
		k := ukey(u)
		if i, ok := idx[k]; ok {
			cur := &out.Units[i]
			if u.Last > cur.Last || (u.Last == cur.Last && u.Reps > cur.Reps) {
				id := cur.ID
				*cur = u
				cur.ID = id
			}
			continue
		}
		out.Seq++
		u.ID = fmt.Sprintf("u%d", out.Seq)
		idx[k] = len(out.Units)
		out.Units = append(out.Units, u)
	}
	for k, v := range l.Weak {
		out.Weak[k] = v
	}
	for k, v := range r.Weak {
		if v > out.Weak[k] {
			out.Weak[k] = v
		}
	}
	for _, src := range []map[string]dayLog{l.Log, r.Log} {
		for k, v := range src {
			c := out.Log[k]
			c.New, c.Reviews, c.Good, c.Again = max(c.New, v.New), max(c.Reviews, v.Reviews), max(c.Good, v.Good), max(c.Again, v.Again)
			c.Recall, c.Quizzes, c.QuizOK = max(c.Recall, v.Recall), max(c.Quizzes, v.Quizzes), max(c.QuizOK, v.QuizOK)
			out.Log[k] = c
		}
	}
	pkey := func(p hifzPlan) string { return p.Riwaya + "|" + p.Order + "|" + p.Name }
	pidx := map[string]int{}
	for _, p := range l.Plans {
		pidx[pkey(p)] = len(out.Plans)
		out.Plans = append(out.Plans, p)
	}
	for _, p := range r.Plans {
		if i, ok := pidx[pkey(p)]; ok {
			if cur := &out.Plans[i]; p.Pointer > cur.Pointer {
				cur.Pointer, cur.DoneDate, cur.DoneAyahs, cur.DonePages = p.Pointer, p.DoneDate, p.DoneAyahs, p.DonePages
			}
			continue
		}
		out.Seq++
		p.ID = fmt.Sprintf("p%d", out.Seq)
		pidx[pkey(p)] = len(out.Plans)
		out.Plans = append(out.Plans, p)
	}
	if out.Active == "" && len(out.Plans) > 0 {
		out.Active = out.Plans[0].ID
	}
	return out
}

// ---------- sync folder ----------

type syncFile struct {
	Version int          `json:"version"`
	Updated int64        `json:"updated"`
	State   config.State `json:"state"`
	Hifz    hifzData     `json:"hifz"`
}

func (a *App) SyncDir() string { return a.config().SyncDir }

// ChooseSyncDir picks the shared folder (or clears it when the dialog is cancelled with clear = true).
func (a *App) ChooseSyncDir() (string, error) {
	dir, err := wr.OpenDirectoryDialog(a.ctx, wr.OpenDialogOptions{Title: "اختر مجلد المزامنة"})
	if err != nil || dir == "" {
		return "", err
	}
	a.mu.Lock()
	a.cfg.SyncDir = dir
	c := a.cfg
	a.mu.Unlock()
	return dir, c.Save()
}

func (a *App) ClearSyncDir() error {
	a.mu.Lock()
	a.cfg.SyncDir = ""
	c := a.cfg
	a.mu.Unlock()
	return c.Save()
}

// SyncNow merges this device's data with the file in the sync folder and writes the result back.
func (a *App) SyncNow() (string, error) {
	dir := a.config().SyncDir
	if dir == "" {
		return "", fmt.Errorf("اختر مجلد المزامنة أولًا")
	}
	path := filepath.Join(dir, "malawy-qraan-sync.json")
	var remote syncFile
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &remote); err != nil {
			return "", fmt.Errorf("ملف المزامنة تالف: %w", err)
		}
	}
	a.mu.Lock()
	a.st = mergeState(a.st, remote.State)
	_ = a.st.Save()
	st := a.st
	a.mu.Unlock()
	a.hmu.Lock()
	a.hd = mergeHifz(a.hdata(), &remote.Hifz)
	a.saveHifz()
	hd := *a.hd
	a.hmu.Unlock()
	out, err := json.Marshal(syncFile{Version: 1, Updated: time.Now().Unix(), State: st, Hifz: hd})
	if err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, 0o644); err != nil {
		return "", fmt.Errorf("تعذّرت الكتابة في مجلد المزامنة: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	return "تمت المزامنة " + time.Now().Format("15:04"), nil
}

// ---------- autostart ----------

func (a *App) Autostart() bool            { return autostartEnabled() }
func (a *App) SetAutostart(on bool) error { return setAutostart(on) }
