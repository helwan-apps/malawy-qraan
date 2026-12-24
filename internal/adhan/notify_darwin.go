//go:build darwin

package adhan

import (
	"os/exec"
	"strings"
)

func esc(s string) string { return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) }

func sysNotify(title, body string) {
	_ = exec.Command("osascript", "-e", `display notification "`+esc(body)+`" with title "`+esc(title)+`"`).Start()
}
