//go:build !windows && !linux && !darwin

package host

import "fmt"

func memoryProvider() (MemoryProvider, error) {
	return nil, fmt.Errorf(
		"%w: unsupported operating system",
		ErrMemoryUnavailable,
	)
}
