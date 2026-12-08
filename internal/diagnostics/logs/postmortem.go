package logs

import (
	"context"
	"fmt"
	"time"

	"github.com/ayyYoSam/minikube-doctor/internal/collector"
	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type postmortemLogsCollector interface {
	Collect(context.Context) ([]collector.LogFile, error)
}

type PostmortemChecker struct {
	collector postmortemLogsCollector
}

func NewPostmortemChecker() *PostmortemChecker {
	return &PostmortemChecker{
		collector: collector.NewLogsCollector(""),
	}
}

func (c *PostmortemChecker) ID() string {
	return "LOGS-003"
}

func (c *PostmortemChecker) Component() string {
	return "logs"
}

func (c *PostmortemChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Minikube post-mortem logs",
		"Inspected the availability and metadata of Minikube post-mortem logs.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	logCollector := c.collector
	if logCollector == nil {
		logCollector = collector.NewLogsCollector("")
	}

	logFiles, err := logCollector.Collect(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "Unable to discover Minikube post-mortem logs."
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Log discovery",
			Value:       err.Error(),
			Source:      "Minikube temporary directory",
		})
		diagnostic.Remediation = "Check the operating system temporary directory and filesystem permissions."

		return validatePostmortemDiagnostic(diagnostic)
	}

	if len(logFiles) == 0 {
		diagnostic.Status = model.StatusSkip
		diagnostic.Description = "No Minikube post-mortem logs are currently available."
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Post-mortem logs",
			Value:       "No matching files found",
			Source:      "Minikube temporary directory",
		})
		diagnostic.Remediation = "Run Minikube commands that generate post-mortem logs if diagnostic history is required."

		return validatePostmortemDiagnostic(diagnostic)
	}

	var (
		totalSize int64
		oldest    time.Time
		newest    time.Time
	)

	for _, logFile := range logFiles {
		if err := ctx.Err(); err != nil {
			return model.Diagnostic{}, err
		}

		totalSize += logFile.Size

		if oldest.IsZero() || logFile.ModifiedAt.Before(oldest) {
			oldest = logFile.ModifiedAt
		}

		if newest.IsZero() || logFile.ModifiedAt.After(newest) {
			newest = logFile.ModifiedAt
		}
	}

	diagnostic.Evidence = append(diagnostic.Evidence,
		model.Evidence{
			Description: "Available post-mortem logs",
			Value:       fmt.Sprintf("%d", len(logFiles)),
			Source:      "Minikube temporary directory",
		},
		model.Evidence{
			Description: "Total log size",
			Value:       fmt.Sprintf("%d bytes", totalSize),
			Source:      "Filesystem metadata",
		},
		model.Evidence{
			Description: "Newest log",
			Value:       newest.UTC().Format(time.RFC3339),
			Source:      "Filesystem metadata",
		},
		model.Evidence{
			Description: "Oldest log",
			Value:       oldest.UTC().Format(time.RFC3339),
			Source:      "Filesystem metadata",
		},
	)

	return validatePostmortemDiagnostic(diagnostic)
}

func validatePostmortemDiagnostic(diagnostic model.Diagnostic) (model.Diagnostic, error) {
	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf(
			"validating Minikube post-mortem diagnostic: %w",
			err,
		)
	}

	return diagnostic, nil
}
