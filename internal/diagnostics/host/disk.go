package host

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type DiskInfo struct {
	TotalBytes     uint64
	AvailableBytes uint64
}

type DiskProvider interface {
	Disk(ctx context.Context, path string) (DiskInfo, error)
}

type DiskChecker struct {
	provider DiskProvider
	path     string
}

func NewDiskChecker() *DiskChecker {
	return &DiskChecker{}
}

func (c *DiskChecker) ID() string {
	return "HOST-004"
}

func (c *DiskChecker) Component() string {
	return "host"
}

func (c *DiskChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	path := c.path
	if path == "" {
		var err error
		path, err = defaultDiskPath()
		if err != nil {
			return model.Diagnostic{}, fmt.Errorf("resolving disk path: %w", err)
		}
	}

	provider := c.provider
	if provider == nil {
		provider = newDiskProvider()
	}

	info, err := provider.Disk(ctx, path)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic := model.NewDiagnostic(
			c.ID(),
			"Disk space",
			"Unable to collect filesystem capacity information.",
			c.Component(),
			model.SeverityWarn,
			model.StatusSkip,
		)
		diagnostic.Evidence = []model.Evidence{
			{
				Description: "Inspected path",
				Value:       path,
				Source:      "Filesystem",
			},
			{
				Description: "Collection error",
				Value:       err.Error(),
				Source:      "Disk provider",
			},
		}

		return diagnostic, nil
	}

	if info.TotalBytes == 0 || info.AvailableBytes > info.TotalBytes {
		return model.Diagnostic{}, fmt.Errorf(
			"invalid disk information: total=%d available=%d",
			info.TotalBytes,
			info.AvailableBytes,
		)
	}

	usedBytes := info.TotalBytes - info.AvailableBytes

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Disk space",
		"Successfully collected filesystem capacity information.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	diagnostic.Evidence = []model.Evidence{
		{
			Description: "Inspected path",
			Value:       path,
			Source:      "Filesystem",
		},
		{
			Description: "Total space",
			Value:       formatBytes(info.TotalBytes),
			Source:      "Filesystem",
		},
		{
			Description: "Available space",
			Value:       formatBytes(info.AvailableBytes),
			Source:      "Filesystem",
		},
		{
			Description: "Used space",
			Value:       formatBytes(usedBytes),
			Source:      "Calculated from total and available space",
		},
	}

	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf("validating disk diagnostic: %w", err)
	}

	return diagnostic, nil
}

func defaultDiskPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	minikubePath := filepath.Join(home, ".minikube")

	if info, err := os.Stat(minikubePath); err == nil && info.IsDir() {
		return minikubePath, nil
	}

	return home, nil
}
