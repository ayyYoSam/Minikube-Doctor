package logs

import (
	"context"
	"errors"
	"fmt"

	"github.com/ayyYoSam/minikube-doctor/internal/collector"
	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type auditLogCollector interface {
	Collect(context.Context) (*collector.AuditLog, error)
}

type AuditChecker struct {
	collector auditLogCollector
}

func NewAuditChecker() *AuditChecker {
	return &AuditChecker{
		collector: collector.NewAuditCollector(""),
	}
}

func (c *AuditChecker) ID() string {
	return "LOGS-001"
}

func (c *AuditChecker) Component() string {
	return "logs"
}

func (c *AuditChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Minikube audit log",
		"Inspected the availability and basic integrity of the Minikube CLI audit log.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	logCollector := c.collector
	if logCollector == nil {
		logCollector = collector.NewAuditCollector("")
	}

	auditLog, err := logCollector.Collect(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		switch {
		case errors.Is(err, collector.ErrAuditLogNotFound):
			diagnostic.Status = model.StatusSkip
			diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
				Description: "Audit log",
				Value:       "Not found",
				Source:      "Minikube filesystem",
			})

			diagnostic.Remediation = "Run Minikube commands and verify the configured Minikube home directory if audit logging is expected."

		case errors.Is(err, collector.ErrAuditLogEmpty):
			diagnostic.Status = model.StatusFail
			diagnostic.Severity = model.SeverityWarn
			diagnostic.Description = "The Minikube audit log exists but contains no data."
			diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
				Description: "Audit log",
				Value:       "Empty file",
				Source:      "Minikube filesystem",
			})
			diagnostic.Remediation = "Verify Minikube audit logging and inspect the audit log file."

		default:
			diagnostic.Status = model.StatusFail
			diagnostic.Severity = model.SeverityWarn
			diagnostic.Description = "Unable to inspect the Minikube audit log."
			diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
				Description: "Audit log inspection",
				Value:       err.Error(),
				Source:      "Minikube filesystem",
			})
			diagnostic.Remediation = "Check filesystem permissions and the configured Minikube home directory."
		}

		return validateAuditDiagnostic(diagnostic)
	}

	if auditLog == nil {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "The audit log collector returned no result."
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Audit log collection",
			Value:       "No result returned",
			Source:      "Audit collector",
		})
		diagnostic.Remediation = "Inspect the audit collector implementation and Minikube log directory."

		return validateAuditDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence,
		model.Evidence{
			Description: "Audit log path",
			Value:       auditLog.Path,
			Source:      "Minikube filesystem",
		},
		model.Evidence{
			Description: "Audit log size",
			Value:       fmt.Sprintf("%d bytes", auditLog.Size),
			Source:      "Filesystem metadata",
		},
		model.Evidence{
			Description: "Last modification",
			Value:       auditLog.ModifiedAt.UTC().Format("2006-01-02T15:04:05Z"),
			Source:      "Filesystem metadata",
		},
	)

	if auditLog.Size == 0 || len(auditLog.Content) == 0 {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "The Minikube audit log contains no readable data."
		diagnostic.Remediation = "Verify the audit log file and Minikube logging configuration."
	}

	return validateAuditDiagnostic(diagnostic)
}

func validateAuditDiagnostic(diagnostic model.Diagnostic) (model.Diagnostic, error) {
	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf(
			"validating Minikube audit diagnostic: %w",
			err,
		)
	}

	return diagnostic, nil
}
