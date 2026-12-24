//go:build darwin

package main

import (
	"os"
	"path/filepath"
)

func plistPath() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Library", "LaunchAgents", "org.malawy.qraan.plist")
}

func autostartEnabled() bool { _, err := os.Stat(plistPath()); return err == nil }

func setAutostart(on bool) error {
	if !on {
		return os.Remove(plistPath())
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>org.malawy.qraan</string>
<key>ProgramArguments</key><array><string>` + exe + `</string><string>--daemon</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`
	if err := os.MkdirAll(filepath.Dir(plistPath()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(plistPath(), []byte(plist), 0o644)
}
