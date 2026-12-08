package report

import (
	"time"

	"github.com/ayyYoSam/minikube-doctor/internal/findings"
	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type Summary struct {
	Total    int `json:"total"`
	Passed   int `json:"passed"`
	Failed   int `json:"failed"`
	Skipped  int `json:"skipped"`
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
}

type Report struct {
	GeneratedAt time.Time          `json:"generated_at"`
	Summary     Summary            `json:"summary"`
	Diagnostics []model.Diagnostic `json:"diagnostics"`
}

func New(collection *findings.Collection) *Report {
	report := &Report{
		GeneratedAt: time.Now().UTC(),
		Diagnostics: make([]model.Diagnostic, 0),
	}

	if collection == nil {
		return report
	}

	diagnostics := collection.All()

	report.Diagnostics = diagnostics
	report.Summary = buildSummary(diagnostics)

	return report
}

func buildSummary(diagnostics []model.Diagnostic) Summary {
	summary := Summary{
		Total: len(diagnostics),
	}

	for _, diagnostic := range diagnostics {
		switch diagnostic.Status {
		case model.StatusPass:
			summary.Passed++
		case model.StatusFail:
			summary.Failed++
		case model.StatusSkip:
			summary.Skipped++
		}

		switch diagnostic.Severity {
		case model.SeverityError:
			summary.Errors++
		case model.SeverityWarn:
			summary.Warnings++
		}
	}

	return summary
}

func (r *Report) HasFailures() bool {
	return r != nil && r.Summary.Failed > 0
}

func (r *Report) HasErrors() bool {
	return r != nil && r.Summary.Errors > 0
}

func (r *Report) Successful() bool {
	return r != nil && r.Summary.Failed == 0
}
