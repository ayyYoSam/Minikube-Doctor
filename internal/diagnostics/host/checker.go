package host

import (
	"context"
	"runtime"
	"strconv"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

const component = "host"

// Checker executes host environment diagnostics.
type Checker struct{}

// New creates a host diagnostic checker.
func New() *Checker {
	return &Checker{}
}

// ID returns the unique checker identifier.
func (c *Checker) ID() string {
	return "HOST-001"
}

// Component identifies the diagnostic component.
func (c *Checker) Component() string {
	return component
}

// Check collects basic host operating system information.
func (c *Checker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Host environment",
		"Identifies the operating system and architecture running Minikube Doctor.",
		component,
		model.SeverityInfo,
		model.StatusPass,
	)

	diagnostic.Evidence = []model.Evidence{
		{
			Description: "Operating system",
			Value:       runtime.GOOS,
			Source:      "Go runtime",
		},
		{
			Description: "System architecture",
			Value:       runtime.GOARCH,
			Source:      "Go runtime",
		},
		{
			Description: "Logical CPU count",
			Value:       formatInteger(runtime.NumCPU()),
			Source:      "Go runtime",
		},
	}

	return diagnostic, nil
}

func formatInteger(value int) string {
	return strconv.Itoa(value)
}
