package host

import (
	"context"
	"fmt"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type VirtualizationInfo struct {
	Supported bool
	Available bool
	Provider  string
	Details   string
}

type VirtualizationProvider interface {
	Virtualization(ctx context.Context) (VirtualizationInfo, error)
}

type VirtualizationChecker struct {
	provider VirtualizationProvider
}

func NewVirtualizationChecker() *VirtualizationChecker {
	return &VirtualizationChecker{}
}

func (c *VirtualizationChecker) ID() string {
	return "HOST-005"
}

func (c *VirtualizationChecker) Component() string {
	return "host"
}

func (c *VirtualizationChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	provider := c.provider
	if provider == nil {
		provider = newVirtualizationProvider()
	}

	info, err := provider.Virtualization(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic := model.NewDiagnostic(
			c.ID(),
			"Virtualization capabilities",
			"Unable to collect virtualization information.",
			c.Component(),
			model.SeverityWarn,
			model.StatusSkip,
		)
		diagnostic.Evidence = []model.Evidence{
			{
				Description: "Collection error",
				Value:       err.Error(),
				Source:      "Operating system",
			},
		}

		return diagnostic, nil
	}

	status := model.StatusPass
	severity := model.SeverityInfo
	description := "Virtualization information was successfully collected."

	if !info.Supported {
		status = model.StatusSkip
		description = "Hardware virtualization support could not be confirmed."
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Virtualization capabilities",
		description,
		c.Component(),
		severity,
		status,
	)

	diagnostic.Evidence = []model.Evidence{
		{
			Description: "Hardware virtualization support",
			Value:       fmt.Sprintf("%t", info.Supported),
			Source:      info.Provider,
		},
		{
			Description: "Virtualization availability",
			Value:       fmt.Sprintf("%t", info.Available),
			Source:      info.Provider,
		},
		{
			Description: "Provider",
			Value:       info.Provider,
			Source:      "Operating system",
		},
		{
			Description: "Details",
			Value:       info.Details,
			Source:      "Operating system",
		},
	}

	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf("validating virtualization diagnostic: %w", err)
	}

	return diagnostic, nil
}
