//go:build !windows && !linux && !darwin

package host

import (
	"context"
	"errors"
)

type unsupportedVirtualizationProvider struct{}

func newVirtualizationProvider() VirtualizationProvider {
	return unsupportedVirtualizationProvider{}
}

func (unsupportedVirtualizationProvider) Virtualization(context.Context) (VirtualizationInfo, error) {
	return VirtualizationInfo{}, errors.New("virtualization diagnostics are not supported on this operating system")
}
