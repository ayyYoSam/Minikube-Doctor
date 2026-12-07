package driver

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type HyperVInfo struct {
	HypervisorPresent             bool
	VirtualizationFirmwareEnabled bool
	VMMSServicePresent            bool
	VMMSServiceStatus             string
}

type hyperVInspector interface {
	Inspect(context.Context) (HyperVInfo, error)
}

type HyperVChecker struct {
	inspector hyperVInspector
	goos      string
}

func NewHyperVChecker() *HyperVChecker {
	return &HyperVChecker{
		inspector: newHyperVInspector(),
		goos:      runtime.GOOS,
	}
}

func (c *HyperVChecker) ID() string {
	return "DRIVER-005"
}

func (c *HyperVChecker) Component() string {
	return "driver"
}

func (c *HyperVChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Hyper-V driver",
		"Inspected Hyper-V availability and virtualization prerequisites.",
		c.Component(),
		model.SeverityInfo,
		model.StatusSkip,
	)

	if c.goos != "windows" {
		diagnostic.Evidence = []model.Evidence{
			{
				Description: "Platform",
				Value:       c.goos,
				Source:      "runtime.GOOS",
			},
			{
				Description: "Hyper-V availability",
				Value:       "Hyper-V is only supported on Windows hosts",
				Source:      "Platform compatibility",
			},
		}

		return diagnostic, nil
	}

	inspector := c.inspector
	if inspector == nil {
		inspector = newHyperVInspector()
	}

	info, err := inspector.Inspect(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Check PowerShell availability and permissions to inspect Windows virtualization."

		diagnostic.Evidence = []model.Evidence{
			{
				Description: "Hyper-V inspection",
				Value:       err.Error(),
				Source:      "Hyper-V inspector",
			},
		}

		return diagnostic, nil
	}

	diagnostic.Evidence = []model.Evidence{
		{
			Description: "Hardware virtualization",
			Value:       boolDescription(info.VirtualizationFirmwareEnabled),
			Source:      "Win32_Processor.VirtualizationFirmwareEnabled",
		},
		{
			Description: "Hypervisor",
			Value:       boolDescription(info.HypervisorPresent),
			Source:      "Win32_ComputerSystem.HypervisorPresent",
		},
		{
			Description: "VMMS service",
			Value:       boolDescription(info.VMMSServicePresent),
			Source:      "Windows Service Control Manager",
		},
		{
			Description: "VMMS service status",
			Value:       info.VMMSServiceStatus,
			Source:      "Get-Service vmms",
		},
	}

	switch {
	case !info.VirtualizationFirmwareEnabled:
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Enable hardware virtualization in BIOS or UEFI settings."

	case !info.HypervisorPresent:
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Check whether Hyper-V is enabled and whether the Windows hypervisor is configured to launch at boot."

	case !info.VMMSServicePresent:
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Check whether the Hyper-V feature and Virtual Machine Management service are installed."

	case info.VMMSServiceStatus != "Running":
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Check the Virtual Machine Management service (vmms) and its startup configuration."

	default:
		diagnostic.Status = model.StatusPass
	}

	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf("validating Hyper-V diagnostic: %w", err)
	}

	return diagnostic, nil
}

type hyperVCommandRunner func(context.Context, string, ...string) ([]byte, error)

var _ = exec.CommandContext
