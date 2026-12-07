package host

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/sys/unix"
)

type darwinVirtualizationProvider struct{}

func newVirtualizationProvider() VirtualizationProvider {
	return darwinVirtualizationProvider{}
}

func (darwinVirtualizationProvider) Virtualization(ctx context.Context) (VirtualizationInfo, error) {
	if err := ctx.Err(); err != nil {
		return VirtualizationInfo{}, err
	}

	value, err := unix.Sysctl("machdep.cpu.features")
	if err != nil {
		return VirtualizationInfo{}, fmt.Errorf("reading CPU features: %w", err)
	}

	features := value

	if features == "" {
		return VirtualizationInfo{
			Provider: "macOS sysctl",
			Details:  "CPU virtualization features were not exposed by sysctl.",
		}, nil
	}

	supported := containsCPUFeature(features, "VMX")

	return VirtualizationInfo{
		Supported: supported,
		Available: supported,
		Provider:  "macOS sysctl",
		Details:   fmt.Sprintf("CPU features: %s", features),
	}, nil
}

func containsCPUFeature(features, target string) bool {
	for _, feature := range strings.Fields(features) {
		if strings.EqualFold(feature, target) {
			return true
		}
	}

	return false
}
