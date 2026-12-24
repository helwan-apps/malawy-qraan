//go:build !windows && !darwin

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const autostartName = "malawy-qraan-tray.desktop"

func userAutostart() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "autostart", autostartName)
}

func autostartEnabled() bool {
	if b, err := os.ReadFile(userAutostart()); err == nil {
		return !strings.Contains(string(b), "Hidden=true")
	}
	_, err := os.Stat("/etc/xdg/autostart/" + autostartName)
	return err == nil
}

func setAutostart(on bool) error {
	p := userAutostart()
	if p == "" {
		return fmt.Errorf("مجلد الإعدادات غير معروف")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	entry := "[Desktop Entry]\nType=Application\nName=ملاوي قرآن (الأذان)\nExec=" + exe + " --daemon\nTerminal=false\nNoDisplay=true\n"
	if !on {
		entry += "Hidden=true\n"
	}
	return os.WriteFile(p, []byte(entry), 0o644)
}
