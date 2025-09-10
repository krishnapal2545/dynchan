//go:build !linux && !darwin && !windows
// +build !linux,!darwin,!windows

package dynchan

func detectSystemRAM() uint64 {
	return 4 * 1024 * 1024 * 1024
}
