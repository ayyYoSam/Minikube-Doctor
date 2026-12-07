package host

import (
	"context"
	"fmt"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type MemoryChecker struct {
	provider MemoryProvider
}

func NewMemoryChecker() *MemoryChecker {
	return &MemoryChecker{}
}

func (c *MemoryChecker) ID() string {
	return "HOST-002"
}

func (c *MemoryChecker) Component() string {
	return "host"
}

func (c *MemoryChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	provider := c.provider
	if provider == nil {
		var err error
		provider, err = memoryProvider()
		if err != nil {
			return model.Diagnostic{}, err
		}
	}

	info, err := provider.Memory(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic := model.NewDiagnostic(
			c.ID(),
			"Physical memory",
			"Unable to collect physical memory information.",
			c.Component(),
			model.SeverityWarn,
			model.StatusSkip,
		)

		diagnostic.Evidence = []model.Evidence{
			{
				Description: "Collection error",
				Value:       err.Error(),
				Source:      "Memory provider",
			},
		}

		return diagnostic, nil
	}

	if info.TotalBytes == 0 || info.AvailableBytes > info.TotalBytes {
		return model.Diagnostic{}, fmt.Errorf(
			"invalid memory information: total=%d available=%d",
			info.TotalBytes,
			info.AvailableBytes,
		)
	}

	usedBytes := info.TotalBytes - info.AvailableBytes

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Physical memory",
		"Successfully collected physical memory information.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	diagnostic.Evidence = []model.Evidence{
		{
			Description: "Total physical memory",
			Value:       formatBytes(info.TotalBytes),
			Source:      "Operating system",
		},
		{
			Description: "Available physical memory",
			Value:       formatBytes(info.AvailableBytes),
			Source:      "Operating system",
		},
		{
			Description: "Used physical memory",
			Value:       formatBytes(usedBytes),
			Source:      "Calculated from total and available memory",
		},
	}

	return diagnostic, nil
}

func formatBytes(bytes uint64) string {
	const gib = 1024 * 1024 * 1024

	return fmt.Sprintf("%.2f GiB", float64(bytes)/float64(gib))
}
