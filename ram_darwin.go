//go:build darwin
// +build darwin

package dynchan

import "golang.org/x/sys/unix"

func detectSystemRAM() uint64 {
	val, err := unix.SysctlUint64("hw.memsize")
	if err == nil {
		return val
	}
	return 4 * 1024 * 1024 * 1024
}
