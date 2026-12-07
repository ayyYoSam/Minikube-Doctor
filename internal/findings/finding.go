package findings

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

// Collection represents a collection of diagnostic findings.
type Collection struct {
	items []model.Diagnostic
}

// NewCollection creates an empty findings collection.
func NewCollection() *Collection {
	return &Collection{
		items: make([]model.Diagnostic, 0),
	}
}

// Add validates and adds a diagnostic to the collection.
func (c *Collection) Add(diagnostic model.Diagnostic) error {
	if c == nil {
		return errors.New("findings collection is nil")
	}

	if err := diagnostic.Validate(); err != nil {
		return fmt.Errorf("invalid diagnostic: %w", err)
	}

	for _, existing := range c.items {
		if existing.ID == diagnostic.ID {
			return fmt.Errorf("duplicate diagnostic ID %q", diagnostic.ID)
		}
	}

	diagnostic.Evidence = append([]model.Evidence(nil), diagnostic.Evidence...)
	c.items = append(c.items, diagnostic)

	return nil
}

// AddAll validates and adds multiple diagnostics.
// If any diagnostic is invalid, nothing is added.
func (c *Collection) AddAll(diagnostics []model.Diagnostic) error {
	if c == nil {
		return errors.New("findings collection is nil")
	}

	pending := make(map[string]struct{}, len(c.items)+len(diagnostics))

	for _, existing := range c.items {
		pending[existing.ID] = struct{}{}
	}

	for _, diagnostic := range diagnostics {
		if err := diagnostic.Validate(); err != nil {
			return fmt.Errorf("invalid diagnostic %q: %w", diagnostic.ID, err)
		}

		if _, exists := pending[diagnostic.ID]; exists {
			return fmt.Errorf("duplicate diagnostic ID %q", diagnostic.ID)
		}

		pending[diagnostic.ID] = struct{}{}
	}

	for _, diagnostic := range diagnostics {
		diagnostic.Evidence = append([]model.Evidence(nil), diagnostic.Evidence...)
		c.items = append(c.items, diagnostic)
	}

	return nil
}

// All returns a copy of all diagnostics.
func (c *Collection) All() []model.Diagnostic {
	if c == nil {
		return nil
	}

	result := make([]model.Diagnostic, len(c.items))
	copy(result, c.items)

	for i := range result {
		result[i].Evidence = append(
			[]model.Evidence(nil),
			result[i].Evidence...,
		)
	}

	return result
}

// BySeverity returns diagnostics matching the specified severity.
func (c *Collection) BySeverity(severity model.Severity) []model.Diagnostic {
	return c.filter(func(d model.Diagnostic) bool {
		return d.Severity == severity
	})
}

// ByStatus returns diagnostics matching the specified status.
func (c *Collection) ByStatus(status model.Status) []model.Diagnostic {
	return c.filter(func(d model.Diagnostic) bool {
		return d.Status == status
	})
}

// ByComponent returns diagnostics belonging to a component.
func (c *Collection) ByComponent(component string) []model.Diagnostic {
	component = strings.TrimSpace(component)

	return c.filter(func(d model.Diagnostic) bool {
		return d.Component == component
	})
}

// Failures returns all failed diagnostics.
func (c *Collection) Failures() []model.Diagnostic {
	return c.ByStatus(model.StatusFail)
}

// Errors returns failed diagnostics with ERROR severity.
func (c *Collection) Errors() []model.Diagnostic {
	return c.filter(func(d model.Diagnostic) bool {
		return d.Status == model.StatusFail &&
			d.Severity == model.SeverityError
	})
}

// Warnings returns failed diagnostics with WARN severity.
func (c *Collection) Warnings() []model.Diagnostic {
	return c.filter(func(d model.Diagnostic) bool {
		return d.Status == model.StatusFail &&
			d.Severity == model.SeverityWarn
	})
}

// Len returns the number of diagnostics in the collection.
func (c *Collection) Len() int {
	if c == nil {
		return 0
	}

	return len(c.items)
}

// HasFailures reports whether at least one diagnostic failed.
func (c *Collection) HasFailures() bool {
	return len(c.Failures()) > 0
}

// HasErrors reports whether at least one ERROR-level diagnostic failed.
func (c *Collection) HasErrors() bool {
	return len(c.Errors()) > 0
}

// Sort orders diagnostics deterministically by severity, component and ID.
func (c *Collection) Sort() {
	if c == nil {
		return
	}

	severityOrder := map[model.Severity]int{
		model.SeverityError: 0,
		model.SeverityWarn:  1,
		model.SeverityInfo:  2,
	}

	sort.Slice(c.items, func(i, j int) bool {
		left := c.items[i]
		right := c.items[j]

		if severityOrder[left.Severity] != severityOrder[right.Severity] {
			return severityOrder[left.Severity] < severityOrder[right.Severity]
		}

		if left.Component != right.Component {
			return left.Component < right.Component
		}

		return left.ID < right.ID
	})
}

func (c *Collection) filter(predicate func(model.Diagnostic) bool) []model.Diagnostic {
	if c == nil {
		return nil
	}

	result := make([]model.Diagnostic, 0)

	for _, diagnostic := range c.items {
		if predicate(diagnostic) {
			result = append(result, diagnostic)
		}
	}

	return result
}
