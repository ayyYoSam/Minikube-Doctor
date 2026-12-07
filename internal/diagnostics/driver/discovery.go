package driver

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type executableLookup func(string) (string, error)
type pathStat func(string) (os.FileInfo, error)

type DiscoveryChecker struct {
	lookPath executableLookup
	stat     pathStat
	goos     string
}

type driverDefinition struct {
	name        string
	description string
	executables []string
	platforms   []string
	resource    string
}

var supportedDrivers = []driverDefinition{
	{
		name:        "Docker",
		description: "Container runtime and Minikube driver",
		executables: []string{"docker"},
		platforms:   []string{"windows", "linux", "darwin"},
	},
	{
		name:        "Podman",
		description: "Container runtime and Minikube driver",
		executables: []string{"podman"},
		platforms:   []string{"windows", "linux", "darwin"},
	},
	{
		name:        "KVM",
		description: "Linux kernel-based virtualization",
		platforms:   []string{"linux"},
		resource:    "/dev/kvm",
	},
	{
		name:        "Hyper-V",
		description: "Windows native hypervisor",
		executables: []string{"powershell.exe"},
		platforms:   []string{"windows"},
	},
	{
		name:        "VirtualBox",
		description: "Cross-platform hosted hypervisor",
		executables: []string{"VBoxManage"},
		platforms:   []string{"windows", "linux", "darwin"},
	},
}

func NewDiscoveryChecker() *DiscoveryChecker {
	return &DiscoveryChecker{
		lookPath: exec.LookPath,
		stat:     os.Stat,
		goos:     runtime.GOOS,
	}
}

func (c *DiscoveryChecker) ID() string {
	return "DRIVER-001"
}

func (c *DiscoveryChecker) Component() string {
	return "driver"
}

func (c *DiscoveryChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookup := c.lookPath
	if lookup == nil {
		lookup = exec.LookPath
	}

	stat := c.stat
	if stat == nil {
		stat = os.Stat
	}

	goos := c.goos
	if goos == "" {
		goos = runtime.GOOS
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Driver discovery",
		"Discovered driver tools and virtualization resources available on the host.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	for _, definition := range supportedDrivers {
		if err := ctx.Err(); err != nil {
			return model.Diagnostic{}, err
		}

		evidence := model.Evidence{
			Description: definition.name,
			Source:      definition.description,
		}

		if !supportsPlatform(definition.platforms, goos) {
			evidence.Value = "Not applicable on " + goos
			diagnostic.Evidence = append(diagnostic.Evidence, evidence)
			continue
		}

		switch {
		case definition.resource != "":
			info, err := stat(definition.resource)
			if err != nil {
				evidence.Value = "Not detected: " + definition.resource
			} else if info.Mode()&os.ModeDevice == 0 {
				evidence.Value = "Path exists but is not a device: " + definition.resource
			} else {
				evidence.Value = "Detected: " + definition.resource
			}

		default:
			found := false

			for _, executable := range definition.executables {
				path, err := lookup(executable)
				if err == nil {
					evidence.Value = "Detected: " + path
					found = true
					break
				}
			}

			if !found {
				evidence.Value = fmt.Sprintf(
					"Not detected: %s executable not found in PATH",
					definition.name,
				)
			} else if definition.name == "Hyper-V" {
				evidence.Value = "PowerShell available; Hyper-V state not yet inspected"
			}
		}

		diagnostic.Evidence = append(diagnostic.Evidence, evidence)
	}

	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf("validating driver discovery: %w", err)
	}

	return diagnostic, nil
}

func supportsPlatform(platforms []string, goos string) bool {
	for _, platform := range platforms {
		if strings.EqualFold(platform, goos) {
			return true
		}
	}

	return false
}
