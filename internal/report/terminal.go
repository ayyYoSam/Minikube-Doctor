package report

import (
	"fmt"
	"io"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

func (r *Report) WriteTerminal(writer io.Writer) error {
	if r == nil {
		return fmt.Errorf("report cannot be nil")
	}

	if writer == nil {
		return fmt.Errorf("terminal writer cannot be nil")
	}

	if _, err := fmt.Fprintln(writer, "MINIKUBE DOCTOR REPORT"); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(
		writer,
		"Generated at: %s\n\n",
		r.GeneratedAt.Format("2006-01-02 15:04:05 UTC"),
	); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(writer, "SUMMARY"); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(
		writer,
		"Total: %d | PASS: %d | FAIL: %d | SKIP: %d\n",
		r.Summary.Total,
		r.Summary.Passed,
		r.Summary.Failed,
		r.Summary.Skipped,
	); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(
		writer,
		"Errors: %d | Warnings: %d\n\n",
		r.Summary.Errors,
		r.Summary.Warnings,
	); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(writer, "DIAGNOSTICS"); err != nil {
		return err
	}

	for _, diagnostic := range r.Diagnostics {
		if err := writeDiagnostic(writer, diagnostic); err != nil {
			return err
		}
	}

	return nil
}

func writeDiagnostic(writer io.Writer, diagnostic model.Diagnostic) error {
	if _, err := fmt.Fprintf(
		writer,
		"\n[%s] %s - %s\n",
		diagnostic.Status,
		diagnostic.ID,
		diagnostic.Name,
	); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(
		writer,
		"Component: %s | Severity: %s\n",
		diagnostic.Component,
		diagnostic.Severity,
	); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(
		writer,
		"Description: %s\n",
		diagnostic.Description,
	); err != nil {
		return err
	}

	for _, evidence := range diagnostic.Evidence {
		if _, err := fmt.Fprintf(
			writer,
			"  Evidence: %s = %s (source: %s)\n",
			evidence.Description,
			evidence.Value,
			evidence.Source,
		); err != nil {
			return err
		}
	}

	if diagnostic.Remediation != "" {
		if _, err := fmt.Fprintf(
			writer,
			"  Remediation: %s\n",
			diagnostic.Remediation,
		); err != nil {
			return err
		}
	}

	return nil
}
