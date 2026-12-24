package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"malawy-qraan/internal/config"
	"malawy-qraan/internal/radio"
)

// Recording uses whichever of pw-record, parecord or arecord is installed.
// Comparison is by ear (reference then you), plus duration and the loudness profile.
// It does NOT judge tajweed or pronunciation.

type recorder struct {
	cmd  *exec.Cmd
	path string
}

func recDir() string {
	d := filepath.Join(config.Dir(), "recordings")
	_ = os.MkdirAll(d, 0o755)
	return d
}

func recorderCommand(path string) (*exec.Cmd, error) {
	if p, err := exec.LookPath("pw-record"); err == nil {
		return exec.Command(p, "--rate", "16000", "--channels", "1", "--format", "s16", path), nil
	}
	if p, err := exec.LookPath("parecord"); err == nil {
		return exec.Command(p, "--rate=16000", "--channels=1", "--format=s16le", "--file-format=wav", path), nil
	}
	if p, err := exec.LookPath("arecord"); err == nil {
		return exec.Command(p, "-q", "-f", "S16_LE", "-r", "16000", "-c", "1", "-t", "wav", path), nil
	}
	return nil, fmt.Errorf("لم أجد أداة تسجيل. ثبّت pipewire أو libpulse أو alsa-utils (مثلًا: sudo pacman -S pipewire)")
}

// RecStart starts recording the user's recitation of surah:ayah.
func (a *App) RecStart(surah, ayah int) error {
	a.hmu.Lock()
	defer a.hmu.Unlock()
	if a.rec != nil {
		return fmt.Errorf("التسجيل شغّال بالفعل")
	}
	path := filepath.Join(recDir(), fmt.Sprintf("%03d-%03d-%d.wav", surah, ayah, time.Now().Unix()))
	cmd, err := recorderCommand(path)
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	a.rec = &recorder{cmd: cmd, path: path}
	return nil
}

type RecInfo struct {
	Path    string    `json:"path"`
	Name    string    `json:"name"`
	Seconds float64   `json:"seconds"`
	Env     []float64 `json:"env"`
}

// RecStop ends the recording and returns its length and loudness profile.
func (a *App) RecStop() (RecInfo, error) {
	a.hmu.Lock()
	r := a.rec
	a.rec = nil
	a.hmu.Unlock()
	if r == nil {
		return RecInfo{}, fmt.Errorf("لا يوجد تسجيل شغّال")
	}
	_ = r.cmd.Process.Signal(syscall.SIGINT) // lets the tool finish the WAV header
	done := make(chan struct{})
	go func() { _ = r.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(4 * time.Second):
		_ = r.cmd.Process.Kill()
		<-done
	}
	return readWavInfo(r.path)
}

func (a *App) IsRecording() bool {
	a.hmu.Lock()
	defer a.hmu.Unlock()
	return a.rec != nil
}

// wavSamples returns 16-bit mono samples from a WAV file (the data chunk is located by scanning).
func wavSamples(b []byte) ([]int16, error) {
	i := bytes.Index(b, []byte("data"))
	if i < 0 || i+8 > len(b) {
		return nil, fmt.Errorf("ملف صوت غير صالح")
	}
	body := b[i+8:]
	if size := int(binary.LittleEndian.Uint32(b[i+4 : i+8])); size > 0 && size < len(body) {
		body = body[:size]
	}
	n := len(body) / 2
	out := make([]int16, n)
	for k := 0; k < n; k++ {
		out[k] = int16(binary.LittleEndian.Uint16(body[2*k:]))
	}
	return out, nil
}

// envelope reduces samples to `buckets` loudness values in 0..1.
func envelope(s []int16, buckets int) []float64 {
	env := make([]float64, buckets)
	if len(s) == 0 {
		return env
	}
	peak := 0.0
	for k := 0; k < buckets; k++ {
		lo, hi := k*len(s)/buckets, (k+1)*len(s)/buckets
		sum := 0.0
		for _, v := range s[lo:hi] {
			sum += float64(v) * float64(v)
		}
		if hi > lo {
			env[k] = math.Sqrt(sum / float64(hi-lo))
		}
		peak = math.Max(peak, env[k])
	}
	if peak > 0 {
		for k := range env {
			env[k] = math.Round(env[k]/peak*1000) / 1000
		}
	}
	return env
}

func readWavInfo(path string) (RecInfo, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return RecInfo{}, err
	}
	s, err := wavSamples(b)
	if err != nil {
		return RecInfo{}, err
	}
	return RecInfo{Path: path, Name: filepath.Base(path), Seconds: math.Round(float64(len(s))/16000*10) / 10, Env: envelope(s, 120)}, nil
}

// Recordings lists saved recordings of an ayah, newest first.
func (a *App) Recordings(surah, ayah int) []RecInfo {
	files, _ := filepath.Glob(filepath.Join(recDir(), fmt.Sprintf("%03d-%03d-*.wav", surah, ayah)))
	sort.Sort(sort.Reverse(sort.StringSlice(files)))
	var out []RecInfo
	for _, f := range files {
		if info, err := readWavInfo(f); err == nil {
			out = append(out, info)
		}
	}
	return out
}

func (a *App) DeleteRecording(path string) error {
	if filepath.Dir(path) != recDir() || !strings.HasSuffix(path, ".wav") {
		return fmt.Errorf("مسار غير مسموح")
	}
	return os.Remove(path)
}

func (a *App) PlayRecording(path string) error {
	if filepath.Dir(path) != recDir() {
		return fmt.Errorf("مسار غير مسموح")
	}
	return a.playPlain("تسجيلك", path)
}

// refSource finds the reference recitation (local file if downloaded, else URL) of a verse.
func (a *App) refSource(riw string, surah, ayah int) (string, error) {
	rec, err := a.reciterFor(riw)
	if err != nil {
		return "", err
	}
	hs := a.corpFor(riw).HafsNumbers(surah, ayah)
	if len(hs) == 0 {
		return "", fmt.Errorf("لا يوجد صوت مرجعي لهذه الآية")
	}
	return radio.Source(rec, surah, hs[0]), nil
}

// CompareListen plays the reference reciter's ayah, then your recording.
func (a *App) CompareListen(path, riw string, surah, ayah int) error {
	if filepath.Dir(path) != recDir() {
		return fmt.Errorf("مسار غير مسموح")
	}
	ref, err := a.refSource(riw, surah, ayah)
	if err != nil {
		return err
	}
	return a.playPlain("القارئ ثم أنت", ref, path)
}

type RefInfo struct {
	Seconds float64   `json:"seconds"`
	Env     []float64 `json:"env"`
}

// RefEnvelope decodes the reference ayah with ffmpeg (optional) to get its length and loudness profile.
func (a *App) RefEnvelope(riw string, surah, ayah int) (RefInfo, error) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		return RefInfo{}, fmt.Errorf("للمقارنة البصرية ثبّت ffmpeg (sudo pacman -S ffmpeg). المقارنة بالاستماع تعمل بدونه")
	}
	src, err := a.refSource(riw, surah, ayah)
	if err != nil {
		return RefInfo{}, err
	}
	cmd := exec.Command(ff, "-v", "error", "-i", "pipe:0", "-ac", "1", "-ar", "16000", "-f", "s16le", "pipe:1")
	if strings.HasPrefix(src, "http") {
		resp, err := (&http.Client{Timeout: 30 * time.Second}).Get(src)
		if err != nil {
			return RefInfo{}, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return RefInfo{}, fmt.Errorf("تعذّر تحميل تلاوة القارئ (الحالة %d)", resp.StatusCode)
		}
		cmd.Stdin = io.LimitReader(resp.Body, 8<<20)
	} else {
		f, err := os.Open(src)
		if err != nil {
			return RefInfo{}, err
		}
		defer f.Close()
		cmd.Stdin = f
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return RefInfo{}, fmt.Errorf("فشل فك الصوت: %w", err)
	}
	raw := out.Bytes()
	s := make([]int16, len(raw)/2)
	for k := range s {
		s[k] = int16(binary.LittleEndian.Uint16(raw[2*k:]))
	}
	return RefInfo{Seconds: math.Round(float64(len(s))/16000*10) / 10, Env: envelope(s, 120)}, nil
}

// EnvSimilarity compares two loudness profiles (after stretching them to the same length):
// 0..100. It reflects rhythm and pauses only.
func (a *App) EnvSimilarity(x, y []float64) int {
	n := min(len(x), len(y))
	if n < 10 {
		return 0
	}
	var mx, my float64
	for i := 0; i < n; i++ {
		mx += x[i]
		my += y[i]
	}
	mx, my = mx/float64(n), my/float64(n)
	var sxy, sxx, syy float64
	for i := 0; i < n; i++ {
		dx, dy := x[i]-mx, y[i]-my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx == 0 || syy == 0 {
		return 0
	}
	return max(0, int(math.Round(sxy/math.Sqrt(sxx*syy)*100)))
}
