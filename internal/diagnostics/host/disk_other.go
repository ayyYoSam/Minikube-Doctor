//go:build !windows && !linux && !darwin

package host

import (
	"context"
	"errors"
)

type unsupportedDiskProvider struct{}

func newDiskProvider() DiskProvider {
	return unsupportedDiskProvider{}
}

func (unsupportedDiskProvider) Disk(context.Context, string) (DiskInfo, error) {
	return DiskInfo{}, errors.New("disk diagnostics are not supported on this operating system")
}
