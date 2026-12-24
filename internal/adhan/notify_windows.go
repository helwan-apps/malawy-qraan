//go:build windows

package adhan

import (
	"os/exec"
	"strings"
)

func q(s string) string { return strings.ReplaceAll(s, "'", "''") }

func sysNotify(title, body string) {
	script := "Add-Type -AssemblyName System.Windows.Forms; Add-Type -AssemblyName System.Drawing; " +
		"$n = New-Object System.Windows.Forms.NotifyIcon; $n.Icon = [System.Drawing.SystemIcons]::Information; $n.Visible = $true; " +
		"$n.ShowBalloonTip(10000, '" + q(title) + "', '" + q(body) + "', 'Info'); Start-Sleep -Seconds 11; $n.Dispose()"
	_ = exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script).Start()
}
