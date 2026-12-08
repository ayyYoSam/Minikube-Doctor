package logs

import (
	"context"
	"fmt"

	"github.com/ayyYoSam/minikube-doctor/internal/collector"
	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type integrityLogsCollector interface {
	Collect(context.Context) ([]collector.LogFile, error)
	Read(context.Context, collector.LogFile) ([]byte, error)
}

type IntegrityChecker struct {
	collector integrityLogsCollector
}

func NewIntegrityChecker() *IntegrityChecker {
	return &IntegrityChecker{
		collector: collector.NewLogsCollector(""),
	}
}

func (c *IntegrityChecker) ID() string {
	return "LOGS-002"
}

func (c *IntegrityChecker) Component() string {
	return "logs"
}

func (c *IntegrityChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Minikube log integrity",
		"Inspected discovered Minikube post-mortem logs for basic file integrity and readability.",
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
		diagnostic.Description = "Unable to inspect Minikube post-mortem logs."
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Log discovery",
			Value:       err.Error(),
			Source:      "Minikube temporary directory",
		})
		diagnostic.Remediation = "Check the operating system temporary directory and filesystem permissions."

		return validateIntegrityDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Discovered log files",
		Value:       fmt.Sprintf("%d", len(logFiles)),
		Source:      "Minikube temporary directory",
	})

	if len(logFiles) == 0 {
		diagnostic.Status = model.StatusSkip
		diagnostic.Description = "No Minikube post-mortem logs were found to inspect."
		diagnostic.Remediation = "Run Minikube commands that generate post-mortem logs if this diagnostic evidence is required."

		return validateIntegrityDiagnostic(diagnostic)
	}

	var (
		emptyFiles  int
		unreadable  int
		totalSize   int64
		invalidLogs []string
	)

	for _, logFile := range logFiles {
		if err := ctx.Err(); err != nil {
			return model.Diagnostic{}, err
		}

		totalSize += logFile.Size

		content, err := logCollector.Read(ctx, logFile)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return model.Diagnostic{}, ctxErr
			}

			unreadable++
			invalidLogs = append(invalidLogs, fmt.Sprintf(
				"%s: %v",
				logFile.Name,
				err,
			))
			continue
		}

		if len(content) == 0 {
			emptyFiles++
			invalidLogs = append(invalidLogs, fmt.Sprintf(
				"%s: empty file",
				logFile.Name,
			))
		}
	}

	diagnostic.Evidence = append(diagnostic.Evidence,
		model.Evidence{
			Description: "Total log size",
			Value:       fmt.Sprintf("%d bytes", totalSize),
			Source:      "Filesystem metadata",
		},
		model.Evidence{
			Description: "Empty log files",
			Value:       fmt.Sprintf("%d", emptyFiles),
			Source:      "File inspection",
		},
		model.Evidence{
			Description: "Unreadable log files",
			Value:       fmt.Sprintf("%d", unreadable),
			Source:      "File inspection",
		},
	)

	if len(invalidLogs) > 0 {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "One or more Minikube post-mortem logs are empty or unreadable."
		diagnostic.Remediation = "Inspect the affected log files and verify filesystem permissions."

		for _, invalidLog := range invalidLogs {
			diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
				Description: "Invalid log file",
				Value:       invalidLog,
				Source:      "File inspection",
			})
		}
	}

	return validateIntegrityDiagnostic(diagnostic)
}

func validateIntegrityDiagnostic(diagnostic model.Diagnostic) (model.Diagnostic, error) {
	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf(
			"validating Minikube log integrity diagnostic: %w",
			err,
		)
	}

	return diagnostic, nil
}
