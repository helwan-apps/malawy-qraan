//go:build !windows

package adhan

import (
	"os"
	"path/filepath"
	"syscall"

	"malawy-qraan/internal/config"
)

// Lock takes the single-scheduler lock; keep the file open for as long as you run.
func Lock() (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(config.Dir(), "adhan.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
