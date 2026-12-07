package host

import (
	"context"
	"fmt"

	"golang.org/x/sys/windows"
)

type windowsDiskProvider struct{}

func newDiskProvider() DiskProvider {
	return windowsDiskProvider{}
}

func (windowsDiskProvider) Disk(ctx context.Context, path string) (DiskInfo, error) {
	if err := ctx.Err(); err != nil {
		return DiskInfo{}, err
	}

	directory, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return DiskInfo{}, fmt.Errorf("converting disk path: %w", err)
	}

	var available uint64
	var total uint64

	if err := windows.GetDiskFreeSpaceEx(
		directory,
		&available,
		&total,
		nil,
	); err != nil {
		return DiskInfo{}, fmt.Errorf("querying disk space: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return DiskInfo{}, err
	}

	return DiskInfo{
		TotalBytes:     total,
		AvailableBytes: available,
	}, nil
}
