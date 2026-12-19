// Package radio plays streams and recitations through mpv.
package radio

import (
	"fmt"
	"os/exec"
	"sync"
)

type Reciter struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// IDs are folder names on everyayah.com. Verify them if a reciter does not play.
var Reciters = []Reciter{
	{"Alafasy_128kbps", "مشاري العفاسي"},
	{"Husary_128kbps", "محمود خليل الحصري"},
	{"Abdul_Basit_Murattal_192kbps", "عبد الباسط عبد الصمد (مرتّل)"},
	{"Minshawy_Murattal_128kbps", "محمد صديق المنشاوي (مرتّل)"},
	{"Abdurrahmaan_As-Sudais_192kbps", "عبد الرحمن السديس"},
	{"Maher_AlMuaiqly_64kbps", "ماهر المعيقلي"},
	{"Ghamadi_40kbps", "سعد الغامدي"},
	{"Abu_Bakr_Ash-Shaatree_128kbps", "أبو بكر الشاطري"},
}

func AyahURL(reciter string, surah, ayah int) string {
	return fmt.Sprintf("https://everyayah.com/data/%s/%03d%03d.mp3", reciter, surah, ayah)
}

type Player struct {
	mu    sync.Mutex
	cmd   *exec.Cmd
	title string
	Args  []string // extra mpv flags, e.g. --volume=80
}

func (p *Player) Play(title string, sources ...string) error {
	if len(sources) == 0 {
		return fmt.Errorf("لا يوجد مصدر صوت")
	}
	p.Stop()
	args := append([]string{"--no-video", "--no-terminal", "--force-window=no", "--really-quiet"}, p.Args...)
	args = append(args, sources...)
	cmd := exec.Command("mpv", args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("تعذّر تشغيل mpv (هل هو مثبّت؟): %w", err)
	}
	p.mu.Lock()
	p.cmd, p.title = cmd, title
	p.mu.Unlock()
	go func() {
		_ = cmd.Wait()
		p.mu.Lock()
		if p.cmd == cmd {
			p.cmd, p.title = nil, ""
		}
		p.mu.Unlock()
	}()
	return nil
}

func (p *Player) Stop() {
	p.mu.Lock()
	cmd := p.cmd
	p.cmd, p.title = nil, ""
	p.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (p *Player) Title() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.title
}
