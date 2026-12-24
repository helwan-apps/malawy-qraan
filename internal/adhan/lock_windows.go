//go:build windows

package adhan

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"

	"malawy-qraan/internal/config"
)

// Lock takes the single-scheduler lock; keep the file open for as long as you run.
func Lock() (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(config.Dir(), "adhan.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	ol := new(windows.Overlapped)
	if err := windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, ol); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
