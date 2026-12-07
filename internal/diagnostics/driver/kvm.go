package driver

import (
	"context"
	"fmt"
	"os"
	"runtime"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type kvmInspector interface {
	Inspect(context.Context) (KVMInfo, error)
}

type KVMInfo struct {
	Architecture      string
	CPUVirtualization bool
	DeviceExists      bool
	DeviceAccessible  bool
	Details           string
}

type KVMChecker struct {
	inspector kvmInspector
	goos      string
}

func NewKVMChecker() *KVMChecker {
	return &KVMChecker{
		inspector: newKVMInspector(),
		goos:      runtime.GOOS,
	}
}

func (c *KVMChecker) ID() string {
	return "DRIVER-004"
}

func (c *KVMChecker) Component() string {
	return "driver"
}

func (c *KVMChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"KVM driver",
		"Inspected CPU virtualization support and KVM device availability.",
		c.Component(),
		model.SeverityInfo,
		model.StatusSkip,
	)

	if c.goos != "linux" {
		diagnostic.Evidence = []model.Evidence{
			{
				Description: "Platform",
				Value:       c.goos,
				Source:      "runtime.GOOS",
			},
			{
				Description: "KVM availability",
				Value:       "KVM is only available on Linux hosts",
				Source:      "Platform compatibility",
			},
		}

		return diagnostic, nil
	}

	inspector := c.inspector
	if inspector == nil {
		inspector = newKVMInspector()
	}

	info, err := inspector.Inspect(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Check Linux virtualization support and KVM device permissions."
		diagnostic.Evidence = []model.Evidence{
			{
				Description: "KVM inspection",
				Value:       err.Error(),
				Source:      "KVM inspector",
			},
		}

		return diagnostic, nil
	}

	diagnostic.Evidence = []model.Evidence{
		{
			Description: "Architecture",
			Value:       info.Architecture,
			Source:      "runtime.GOARCH",
		},
		{
			Description: "CPU virtualization",
			Value:       boolDescription(info.CPUVirtualization),
			Source:      "CPU flags",
		},
		{
			Description: "KVM device",
			Value:       boolDescription(info.DeviceExists),
			Source:      "/dev/kvm",
		},
		{
			Description: "KVM device access",
			Value:       boolDescription(info.DeviceAccessible),
			Source:      "/dev/kvm",
		},
	}

	if info.Details != "" {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Additional details",
			Value:       info.Details,
			Source:      "KVM inspector",
		})
	}

	switch {
	case !info.CPUVirtualization:
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Enable hardware virtualization in firmware settings or check whether the host exposes virtualization extensions."

	case !info.DeviceExists:
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Check whether the Linux kernel KVM modules are available and loaded."

	case !info.DeviceAccessible:
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Check permissions for /dev/kvm and whether the current user belongs to the appropriate group."

	default:
		diagnostic.Status = model.StatusPass
	}

	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf("validating KVM diagnostic: %w", err)
	}

	return diagnostic, nil
}

func boolDescription(value bool) string {
	if value {
		return "Available"
	}

	return "Unavailable"
}

// Keep os imported for platform-specific inspector implementations.
var _ = os.ErrNotExist
