// Package radio plays streams and recitations through mpv.
package radio

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"malawy-qraan/internal/config"
)

type Reciter struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Riwaya string `json:"riwaya"` // hafs | warsh
}

// IDs are folder names on everyayah.com. Verify them if a reciter does not play.
// Per-ayah files are numbered on Hafs verses, also for the Warsh reciters.
var Reciters = []Reciter{
	{"Alafasy_128kbps", "مشاري العفاسي", "hafs"},
	{"Husary_128kbps", "محمود خليل الحصري", "hafs"},
	{"Abdul_Basit_Murattal_192kbps", "عبد الباسط عبد الصمد (مرتّل)", "hafs"},
	{"Minshawy_Murattal_128kbps", "محمد صديق المنشاوي (مرتّل)", "hafs"},
	{"Abdurrahmaan_As-Sudais_192kbps", "عبد الرحمن السديس", "hafs"},
	{"Maher_AlMuaiqly_64kbps", "ماهر المعيقلي", "hafs"},
	{"Ghamadi_40kbps", "سعد الغامدي", "hafs"},
	{"Abu_Bakr_Ash-Shaatree_128kbps", "أبو بكر الشاطري", "hafs"},
	{"warsh/warsh_ibrahim_aldosary_128kbps", "إبراهيم الدوسري (ورش)", "warsh"},
	{"warsh/warsh_yassin_al_jazaery_64kbps", "ياسين الجزائري (ورش)", "warsh"},
	{"warsh/warsh_Abdul_Basit_128kbps", "عبد الباسط عبد الصمد (ورش)", "warsh"},
}

// RiwayaOf returns the riwaya a reciter reads, defaulting to hafs.
func RiwayaOf(id string) string {
	for _, r := range Reciters {
		if r.ID == id {
			return r.Riwaya
		}
	}
	return "hafs"
}

// DefaultFor returns the first reciter of a riwaya.
func DefaultFor(riwaya string) string {
	for _, r := range Reciters {
		if r.Riwaya == riwaya {
			return r.ID
		}
	}
	return Reciters[0].ID
}

func AyahURL(reciter string, surah, ayah int) string {
	return fmt.Sprintf("https://everyayah.com/data/%s/%03d%03d.mp3", reciter, surah, ayah)
}

// CacheFile is where a downloaded ayah recitation is kept for offline listening.
func CacheFile(reciter string, surah, ayah int) string {
	return filepath.Join(config.Dir(), "audio", filepath.FromSlash(reciter), fmt.Sprintf("%03d%03d.mp3", surah, ayah))
}

// Source returns the local file if the ayah was downloaded, otherwise its URL.
func Source(reciter string, surah, ayah int) string {
	if f := CacheFile(reciter, surah, ayah); fileOK(f) {
		return f
	}
	return AyahURL(reciter, surah, ayah)
}

func fileOK(f string) bool {
	st, err := os.Stat(f)
	return err == nil && st.Size() > 1024
}

type Player struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	title   string
	Args    []string     // extra mpv flags, e.g. --volume=80
	OnIndex func(idx int) // called with the playlist position when it changes, and -1 when playback ends
}

func (p *Player) Play(title string, sources ...string) error {
	if len(sources) == 0 {
		return fmt.Errorf("لا يوجد مصدر صوت")
	}
	p.Stop()
	args := append([]string{"--no-video", "--no-terminal", "--force-window=no", "--really-quiet"}, p.Args...)
	sock := ""
	if p.OnIndex != nil && runtime.GOOS != "windows" {
		sock = filepath.Join(os.TempDir(), fmt.Sprintf("malawy-mpv-%d.sock", time.Now().UnixNano()))
		args = append(args, "--input-ipc-server="+sock)
	}
	args = append(args, sources...)
	cmd := exec.Command("mpv", args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("تعذّر تشغيل mpv (هل هو مثبّت؟): %w", err)
	}
	p.mu.Lock()
	p.cmd, p.title = cmd, title
	p.mu.Unlock()
	if sock != "" {
		go p.watch(cmd, sock)
	}
	go func() {
		_ = cmd.Wait()
		p.mu.Lock()
		current := p.cmd == cmd
		if current {
			p.cmd, p.title = nil, ""
		}
		p.mu.Unlock()
		if current && p.OnIndex != nil {
			p.OnIndex(-1)
		}
	}()
	return nil
}

// watch follows mpv's playlist position through its JSON IPC socket.
func (p *Player) watch(cmd *exec.Cmd, sock string) {
	defer os.Remove(sock)
	var conn net.Conn
	for i := 0; i < 50; i++ {
		if c, err := net.Dial("unix", sock); err == nil {
			conn = c
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if conn == nil {
		return
	}
	defer conn.Close()
	_, _ = conn.Write([]byte(`{"command":["observe_property",1,"playlist-pos"]}` + "\n"))
	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		var ev struct {
			Event string          `json:"event"`
			Name  string          `json:"name"`
			Data  json.RawMessage `json:"data"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.Event != "property-change" || ev.Name != "playlist-pos" {
			continue
		}
		var n int
		if json.Unmarshal(ev.Data, &n) != nil {
			continue
		}
		p.mu.Lock()
		current := p.cmd == cmd
		p.mu.Unlock()
		if current && p.OnIndex != nil {
			p.OnIndex(n)
		}
	}
}

func (p *Player) Stop() {
	p.mu.Lock()
	cmd := p.cmd
	p.cmd, p.title = nil, ""
	p.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		if p.OnIndex != nil {
			p.OnIndex(-1)
		}
	}
}

func (p *Player) Title() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.title
}
