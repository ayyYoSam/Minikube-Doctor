//go:build linux

package driver

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
)

type linuxKVMInspector struct{}

func newKVMInspector() kvmInspector {
	return linuxKVMInspector{}
}

func (linuxKVMInspector) Inspect(ctx context.Context) (KVMInfo, error) {
	if err := ctx.Err(); err != nil {
		return KVMInfo{}, err
	}

	info := KVMInfo{
		Architecture: runtime.GOARCH,
	}

	cpuInfo, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return info, fmt.Errorf("reading /proc/cpuinfo: %w", err)
	}

	info.CPUVirtualization = detectVirtualizationFlags(cpuInfo)

	if err := ctx.Err(); err != nil {
		return KVMInfo{}, err
	}

	stat, err := os.Stat("/dev/kvm")
	if err != nil {
		if os.IsNotExist(err) {
			info.Details = "KVM device does not exist"
			return info, nil
		}

		return info, fmt.Errorf("inspecting /dev/kvm: %w", err)
	}

	if stat.Mode()&os.ModeDevice == 0 {
		info.Details = "/dev/kvm exists but is not a device file"
		return info, nil
	}

	info.DeviceExists = true

	if err := ctx.Err(); err != nil {
		return KVMInfo{}, err
	}

	device, err := os.OpenFile("/dev/kvm", os.O_RDWR, 0)
	if err != nil {
		info.Details = fmt.Sprintf("KVM device cannot be opened: %v", err)
		return info, nil
	}

	if err := device.Close(); err != nil {
		info.Details = fmt.Sprintf("KVM device close failed: %v", err)
		return info, nil
	}

	info.DeviceAccessible = true

	return info, nil
}

func detectVirtualizationFlags(cpuInfo []byte) bool {
	for _, line := range strings.Split(string(cpuInfo), "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}

		if strings.TrimSpace(key) != "flags" {
			continue
		}

		for _, flag := range strings.Fields(value) {
			if flag == "vmx" || flag == "svm" {
				return true
			}
		}
	}

	return false
}
