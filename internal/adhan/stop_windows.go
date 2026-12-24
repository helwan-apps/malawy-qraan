//go:build windows

package adhan

// stopOther: on Windows only the adhan started by this process can be stopped.
func stopOther() {}
