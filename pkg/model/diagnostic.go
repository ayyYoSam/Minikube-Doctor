package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Severity represents the impact level of a diagnostic finding.
type Severity string

const (
	SeverityInfo  Severity = "INFO"
	SeverityWarn  Severity = "WARN"
	SeverityError Severity = "ERROR"
)

// Status represents the execution result of a diagnostic check.
type Status string

const (
	StatusPass Status = "PASS"
	StatusFail Status = "FAIL"
	StatusSkip Status = "SKIP"
)

// Diagnostic represents the result of a single diagnostic check.
//
// A diagnostic is an immutable-by-convention value produced by a
// diagnostic checker and consumed by the diagnostic engine or reporters.
type Diagnostic struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Severity    Severity   `json:"severity"`
	Status      Status     `json:"status"`
	Component   string     `json:"component"`
	Evidence    []Evidence `json:"evidence,omitempty"`
	Remediation string     `json:"remediation,omitempty"`
	CheckedAt   time.Time  `json:"checked_at"`
}

// Evidence represents a piece of information supporting a diagnostic finding.
type Evidence struct {
	Description string `json:"description"`
	Value       string `json:"value,omitempty"`
	Source      string `json:"source,omitempty"`
}

// Validate checks whether the diagnostic contains valid and consistent data.
func (d Diagnostic) Validate() error {
	var validationErrors []error

	if strings.TrimSpace(d.ID) == "" {
		validationErrors = append(validationErrors, errors.New("diagnostic ID is required"))
	}

	if strings.TrimSpace(d.Name) == "" {
		validationErrors = append(validationErrors, errors.New("diagnostic name is required"))
	}

	if strings.TrimSpace(d.Description) == "" {
		validationErrors = append(validationErrors, errors.New("diagnostic description is required"))
	}

	if strings.TrimSpace(d.Component) == "" {
		validationErrors = append(validationErrors, errors.New("diagnostic component is required"))
	}

	switch d.Severity {
	case SeverityInfo, SeverityWarn, SeverityError:
	default:
		validationErrors = append(
			validationErrors,
			fmt.Errorf("invalid severity %q", d.Severity),
		)
	}

	switch d.Status {
	case StatusPass, StatusFail, StatusSkip:
	default:
		validationErrors = append(
			validationErrors,
			fmt.Errorf("invalid status %q", d.Status),
		)
	}

	if d.Status == StatusFail && d.Severity == SeverityInfo {
		validationErrors = append(
			validationErrors,
			errors.New("a failed diagnostic cannot have INFO severity"),
		)
	}

	if d.CheckedAt.IsZero() {
		validationErrors = append(
			validationErrors,
			errors.New("diagnostic checked_at timestamp is required"),
		)
	}

	for i, evidence := range d.Evidence {
		if strings.TrimSpace(evidence.Description) == "" {
			validationErrors = append(
				validationErrors,
				fmt.Errorf("evidence at index %d must have a description", i),
			)
		}
	}

	return errors.Join(validationErrors...)
}

// IsFailure reports whether the diagnostic check failed.
func (d Diagnostic) IsFailure() bool {
	return d.Status == StatusFail
}

// IsSkipped reports whether the diagnostic check was skipped.
func (d Diagnostic) IsSkipped() bool {
	return d.Status == StatusSkip
}

// IsPassing reports whether the diagnostic check passed.
func (d Diagnostic) IsPassing() bool {
	return d.Status == StatusPass
}

// HasSeverity reports whether the diagnostic has the specified severity.
func (d Diagnostic) HasSeverity(severity Severity) bool {
	return d.Severity == severity
}

// HasEvidence reports whether the diagnostic contains evidence.
func (d Diagnostic) HasEvidence() bool {
	return len(d.Evidence) > 0
}

// NewDiagnostic creates a diagnostic with the current UTC timestamp.
func NewDiagnostic(
	id string,
	name string,
	description string,
	component string,
	severity Severity,
	status Status,
) Diagnostic {
	return Diagnostic{
		ID:          id,
		Name:        name,
		Description: description,
		Component:   component,
		Severity:    severity,
		Status:      status,
		CheckedAt:   time.Now().UTC(),
	}
}
