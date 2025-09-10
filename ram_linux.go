//go:build linux
// +build linux

package dynchan

import (
	"golang.org/x/sys/unix"
)

func detectSystemRAM() uint64 {
	var info unix.Sysinfo_t
	if err := unix.Sysinfo(&info); err == nil {
		return uint64(info.Totalram) * uint64(info.Unit)
	}
	return 4 * 1024 * 1024 * 1024 // fallback 4GB
}
