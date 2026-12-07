package host

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type windowsVirtualizationProvider struct{}

func newVirtualizationProvider() VirtualizationProvider {
	return windowsVirtualizationProvider{}
}

func (windowsVirtualizationProvider) Virtualization(ctx context.Context) (VirtualizationInfo, error) {
	script := `(Get-CimInstance Win32_Processor |
		Select-Object -First 1 VirtualizationFirmwareEnabled,
		VMMonitorModeExtensions,
		SecondLevelAddressTranslationExtensions |
		ConvertTo-Json -Compress)`

	commandCtx, cancel := context.WithTimeout(ctx, 5_000_000_000)
	defer cancel()

	output, err := exec.CommandContext(
		commandCtx,
		"powershell.exe",
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		script,
	).CombinedOutput()

	if err != nil {
		return VirtualizationInfo{}, fmt.Errorf(
			"querying Windows virtualization capabilities: %w: %s",
			err,
			strings.TrimSpace(string(output)),
		)
	}

	return parseWindowsVirtualization(string(output))
}

func parseWindowsVirtualization(output string) (VirtualizationInfo, error) {
	var data struct {
		FirmwareEnabled bool `json:"VirtualizationFirmwareEnabled"`
		VMExtensions    bool `json:"VMMonitorModeExtensions"`
		SLAT            bool `json:"SecondLevelAddressTranslationExtensions"`
	}

	if err := json.Unmarshal([]byte(output), &data); err != nil {
		return VirtualizationInfo{}, fmt.Errorf("parsing virtualization information: %w", err)
	}

	return VirtualizationInfo{
		Supported: data.VMExtensions && data.SLAT,
		Available: data.FirmwareEnabled,
		Provider:  "Windows WMI",
		Details: fmt.Sprintf(
			"Firmware enabled: %t; VM extensions: %t; SLAT: %t",
			data.FirmwareEnabled,
			data.VMExtensions,
			data.SLAT,
		),
	}, nil
}
