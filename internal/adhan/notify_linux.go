//go:build !windows && !darwin

package adhan

import "os/exec"

func sysNotify(title, body string) {
	_ = exec.Command("notify-send", "-a", "ملاوي قرآن", title, body).Start()
}
