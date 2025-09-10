//go:build linux || darwin || windows

package dynchan

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/unix"
)

// detectSystemRAM returns total system memory in bytes.
func detectSystemRAM() uint64 {
	switch runtime.GOOS {
	case "linux":
		var info unix.Sysinfo_t
		if err := unix.Sysinfo(&info); err == nil {
			return uint64(info.Totalram) * uint64(info.Unit)
		}
	case "darwin":
		// macOS: sysctl hw.memsize
		val, err := unix.SysctlUint64("hw.memsize")
		if err == nil {
			return val
		}
	case "windows":
		// Windows: GlobalMemoryStatusEx
		var memStatusEx struct {
			Length               uint32
			MemoryLoad           uint32
			TotalPhys            uint64
			AvailPhys            uint64
			TotalPageFile        uint64
			AvailPageFile        uint64
			TotalVirtual         uint64
			AvailVirtual         uint64
			AvailExtendedVirtual uint64
		}
		memStatusEx.Length = uint32(unsafe.Sizeof(memStatusEx))
		if err := unix.GlobalMemoryStatusEx((*unix.MemoryStatusEx)(unsafe.Pointer(&memStatusEx))); err == nil {
			return memStatusEx.TotalPhys
		}
	}
	// fallback: assume 4GB
	return 4 * 1024 * 1024 * 1024
}
