//go:build windows

package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type windowsHyperVInspector struct {
	lookPath func(string) (string, error)
	run      hyperVCommandRunner
}

func newHyperVInspector() hyperVInspector {
	return windowsHyperVInspector{
		lookPath: exec.LookPath,
		run:      runHyperVCommand,
	}
}

func (w windowsHyperVInspector) Inspect(ctx context.Context) (HyperVInfo, error) {
	if err := ctx.Err(); err != nil {
		return HyperVInfo{}, err
	}

	lookup := w.lookPath
	if lookup == nil {
		lookup = exec.LookPath
	}

	runner := w.run
	if runner == nil {
		runner = runHyperVCommand
	}

	powershell, err := lookup("powershell.exe")
	if err != nil {
		return HyperVInfo{}, fmt.Errorf("locating PowerShell: %w", err)
	}

	const script = `
$ErrorActionPreference = 'Stop'

$computer = Get-CimInstance -ClassName Win32_ComputerSystem
$processor = Get-CimInstance -ClassName Win32_Processor | Select-Object -First 1
$service = Get-Service -Name vmms -ErrorAction SilentlyContinue

$result = [PSCustomObject]@{
    HypervisorPresent = [bool]$computer.HypervisorPresent
    VirtualizationFirmwareEnabled = [bool]$processor.VirtualizationFirmwareEnabled
    VMMSServicePresent = ($null -ne $service)
    VMMSServiceStatus = if ($null -ne $service) {
        $service.Status.ToString()
    } else {
        'NotFound'
    }
}

$result | ConvertTo-Json -Compress
`

	commandCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	output, err := runner(
		commandCtx,
		powershell,
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		script,
	)
	if err != nil {
		if ctx.Err() != nil {
			return HyperVInfo{}, ctx.Err()
		}

		return HyperVInfo{}, fmt.Errorf(
			"executing PowerShell inspection: %s: %w",
			strings.TrimSpace(string(output)),
			err,
		)
	}

	var info HyperVInfo
	if err := json.Unmarshal(output, &info); err != nil {
		return HyperVInfo{}, fmt.Errorf("decoding PowerShell output: %w", err)
	}

	return info, nil
}

func runHyperVCommand(
	ctx context.Context,
	executable string,
	args ...string,
) ([]byte, error) {
	return exec.CommandContext(ctx, executable, args...).CombinedOutput()
}
