//go:build linux || darwin

package host

import (
	"context"
	"fmt"

	"golang.org/x/sys/unix"
)

type unixDiskProvider struct{}

func newDiskProvider() DiskProvider {
	return unixDiskProvider{}
}

func (unixDiskProvider) Disk(ctx context.Context, path string) (DiskInfo, error) {
	if err := ctx.Err(); err != nil {
		return DiskInfo{}, err
	}

	var stat unix.Statfs_t

	if err := unix.Statfs(path, &stat); err != nil {
		return DiskInfo{}, fmt.Errorf("querying filesystem statistics: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return DiskInfo{}, err
	}

	blockSize := uint64(stat.Bsize)

	return DiskInfo{
		TotalBytes:     uint64(stat.Blocks) * blockSize,
		AvailableBytes: uint64(stat.Bavail) * blockSize,
	}, nil
}
