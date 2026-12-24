package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"malawy-qraan/internal/config"
	"malawy-qraan/internal/radio"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Offline listening: recitations are downloaded once to the config folder and played from there.

type AudioCacheInfo struct {
	Files    int      `json:"files"`
	Bytes    int64    `json:"bytes"`
	Reciters []string `json:"reciters"`
}

func audioRoot() string { return filepath.Join(config.Dir(), "audio") }

func (a *App) AudioCacheInfo() AudioCacheInfo {
	info := AudioCacheInfo{}
	seen := map[string]bool{}
	_ = filepath.WalkDir(audioRoot(), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".mp3") {
			return nil
		}
		if st, e := d.Info(); e == nil {
			info.Files++
			info.Bytes += st.Size()
		}
		if rel, e := filepath.Rel(audioRoot(), filepath.Dir(p)); e == nil && !seen[rel] {
			seen[rel] = true
			info.Reciters = append(info.Reciters, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(info.Reciters)
	return info
}

// ClearAudioCache removes the downloaded recitations of one reciter ("" = all).
func (a *App) ClearAudioCache(reciter string) error {
	if strings.Contains(reciter, "..") {
		return fmt.Errorf("مسار غير مسموح")
	}
	return os.RemoveAll(filepath.Join(audioRoot(), filepath.FromSlash(reciter)))
}

func (a *App) CancelAudioDownload() {
	a.ajmu.Lock()
	defer a.ajmu.Unlock()
	if a.acancel != nil {
		a.acancel()
	}
}

func fetchTo(ctx context.Context, c *http.Client, url, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("الحالة %d", resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(resp.Body, 40<<20))
	f.Close()
	if err != nil || n < 1024 {
		_ = os.Remove(tmp)
		return fmt.Errorf("ملف صوت غير صالح")
	}
	return os.Rename(tmp, dst)
}

// DownloadAudio downloads the recitation of surahs fromSurah..toSurah for the reciter of the riwaya.
// Progress arrives as "audioprogress" events: {done, total, failed, finished}.
func (a *App) DownloadAudio(riw string, fromSurah, toSurah int) error {
	rec, err := a.reciterFor(riw)
	if err != nil {
		return err
	}
	c := a.corpFor(riw)
	fromSurah, toSurah = max(1, fromSurah), min(114, toSurah)
	if toSurah < fromSurah {
		return fmt.Errorf("نطاق السور غير صحيح")
	}
	type job struct{ s, h int }
	var jobs []job
	seen := map[job]bool{}
	for s := fromSurah; s <= toSurah; s++ {
		for n := 1; n <= len(c.Surah(s)); n++ {
			for _, h := range c.HafsNumbers(s, n) {
				if j := (job{s, h}); !seen[j] {
					seen[j] = true
					jobs = append(jobs, j)
				}
			}
		}
	}
	if len(jobs) == 0 {
		return fmt.Errorf("لا توجد آيات (حمّل المصحف أو الرواية أولًا)")
	}
	a.ajmu.Lock()
	if a.abusy {
		a.ajmu.Unlock()
		return fmt.Errorf("هناك تحميل آخر شغّال، انتظر حتى ينتهي أو ألغِه")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.abusy, a.acancel = true, cancel
	a.ajmu.Unlock()

	go func() {
		defer func() {
			a.ajmu.Lock()
			a.abusy, a.acancel = false, nil
			a.ajmu.Unlock()
			cancel()
		}()
		client := &http.Client{Timeout: 60 * time.Second}
		var done, failed int64
		total := len(jobs)
		emit := func(finished bool) {
			wr.EventsEmit(a.ctx, "audioprogress", map[string]any{
				"done": atomic.LoadInt64(&done), "total": total, "failed": atomic.LoadInt64(&failed), "finished": finished, "cancelled": ctx.Err() != nil,
			})
		}
		ch := make(chan job)
		var wg sync.WaitGroup
		for w := 0; w < 4; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := range ch {
					dst := radio.CacheFile(rec, j.s, j.h)
					if st, e := os.Stat(dst); e == nil && st.Size() > 1024 {
						atomic.AddInt64(&done, 1)
						continue
					}
					e := fetchTo(ctx, client, radio.AyahURL(rec, j.s, j.h), dst)
					if e != nil && ctx.Err() == nil {
						e = fetchTo(ctx, client, radio.AyahURL(rec, j.s, j.h), dst) // one retry
					}
					if e != nil {
						atomic.AddInt64(&failed, 1)
					} else {
						atomic.AddInt64(&done, 1)
					}
					if n := atomic.LoadInt64(&done) + atomic.LoadInt64(&failed); n%10 == 0 {
						emit(false)
					}
				}
			}()
		}
		for _, j := range jobs {
			if ctx.Err() != nil {
				break
			}
			ch <- j
		}
		close(ch)
		wg.Wait()
		emit(true)
	}()
	return nil
}
