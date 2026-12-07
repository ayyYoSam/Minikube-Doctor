package host

import (
	"context"
	"errors"
	"fmt"
)

type MemoryInfo struct {
	TotalBytes     uint64
	AvailableBytes uint64
}

func (m MemoryInfo) Validate() error {
	if m.TotalBytes == 0 {
		return errors.New("total memory must be greater than zero")
	}

	if m.AvailableBytes > m.TotalBytes {
		return errors.New("available memory cannot exceed total memory")
	}

	return nil
}

type MemoryProvider interface {
	Memory(ctx context.Context) (MemoryInfo, error)
}

var ErrMemoryUnavailable = errors.New("physical memory information unavailable")

func validateMemoryInfo(info MemoryInfo) (MemoryInfo, error) {
	if err := info.Validate(); err != nil {
		return MemoryInfo{}, fmt.Errorf("invalid memory information: %w", err)
	}

	return info, nil
}
