package diagnostics

import (
	"github.com/ayyYoSam/minikube-doctor/internal/diagnostics/driver"
	"github.com/ayyYoSam/minikube-doctor/internal/diagnostics/host"
	logdiagnostics "github.com/ayyYoSam/minikube-doctor/internal/diagnostics/logs"
	"github.com/ayyYoSam/minikube-doctor/internal/engine"
)

// NewDefaultRegistry creates the registry with all built-in diagnostic checkers.
func NewDefaultRegistry() (*engine.Registry, error) {
	registry := engine.NewRegistry()

	checkers := []engine.Checker{
		// Host diagnostics
		host.New(),
		host.NewMemoryChecker(),
		host.NewDependencyChecker(),
		host.NewDiskChecker(),
		host.NewVirtualizationChecker(),

		// Driver diagnostics
		driver.NewDiscoveryChecker(),
		driver.NewDockerChecker(),
		driver.NewPodmanChecker(),
		driver.NewKVMChecker(),
		driver.NewHyperVChecker(),

		// Logs diagnostics
		logdiagnostics.NewAuditChecker(),
		logdiagnostics.NewIntegrityChecker(),
		logdiagnostics.NewPostmortemChecker(),
	}

	if err := registry.RegisterAll(checkers...); err != nil {
		return nil, err
	}

	return registry, nil
}
