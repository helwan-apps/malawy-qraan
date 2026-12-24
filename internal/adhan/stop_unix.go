//go:build !windows

package adhan

import "os/exec"

// stopOther stops an adhan started by another process (the tray daemon).
func stopOther() { _ = exec.Command("pkill", "-f", "malawy-adhan-audio").Run() }
