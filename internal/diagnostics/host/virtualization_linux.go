package host

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
)

type linuxVirtualizationProvider struct{}

func newVirtualizationProvider() VirtualizationProvider {
	return linuxVirtualizationProvider{}
}

func (linuxVirtualizationProvider) Virtualization(ctx context.Context) (VirtualizationInfo, error) {
	if err := ctx.Err(); err != nil {
		return VirtualizationInfo{}, err
	}

	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return VirtualizationInfo{}, fmt.Errorf("reading CPU information: %w", err)
	}

	cpuInfo := strings.ToLower(string(data))
	supported := strings.Contains(cpuInfo, " vmx ") ||
		strings.Contains(cpuInfo, " svm ")

	_, err = os.Stat("/dev/kvm")
	available := err == nil

	if err != nil && !os.IsNotExist(err) && !os.IsPermission(err) {
		return VirtualizationInfo{}, fmt.Errorf("checking KVM device: %w", err)
	}

	return VirtualizationInfo{
		Supported: supported,
		Available: available,
		Provider:  "Linux",
		Details: fmt.Sprintf(
			"Architecture: %s; /dev/kvm available: %t",
			runtime.GOARCH,
			available,
		),
	}, nil
}
