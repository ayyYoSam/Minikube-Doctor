package host

import (
	"context"
	"fmt"
	"syscall"
	"unsafe"
)

type windowsMemoryProvider struct{}

type memoryStatusEx struct {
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

var globalMemoryStatusEx = syscall.NewLazyDLL("kernel32.dll").
	NewProc("GlobalMemoryStatusEx")

func memoryProvider() (MemoryProvider, error) {
	return windowsMemoryProvider{}, nil
}

func (windowsMemoryProvider) Memory(ctx context.Context) (MemoryInfo, error) {
	if err := ctx.Err(); err != nil {
		return MemoryInfo{}, err
	}

	status := memoryStatusEx{
		Length: uint32(unsafe.Sizeof(memoryStatusEx{})),
	}

	result, _, callErr := globalMemoryStatusEx.Call(
		uintptr(unsafe.Pointer(&status)),
	)

	if result == 0 {
		return MemoryInfo{}, fmt.Errorf(
			"querying Windows memory status: %w",
			callErr,
		)
	}

	if err := ctx.Err(); err != nil {
		return MemoryInfo{}, err
	}

	return validateMemoryInfo(MemoryInfo{
		TotalBytes:     status.TotalPhys,
		AvailableBytes: status.AvailPhys,
	})
}
