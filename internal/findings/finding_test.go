package findings

import (
	"testing"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

func newTestDiagnostic(
	id string,
	severity model.Severity,
	status model.Status,
	component string,
) model.Diagnostic {
	return model.Diagnostic{
		ID:          id,
		Name:        "Test diagnostic " + id,
		Description: "Diagnostic used for unit testing",
		Severity:    severity,
		Status:      status,
		Component:   component,
		Evidence: []model.Evidence{
			{
				Description: "Test evidence",
				Value:       "available",
				Source:      "unit-test",
			},
		},
		CheckedAt: time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC),
	}
}

func TestNewCollection(t *testing.T) {
	collection := NewCollection()

	if collection == nil {
		t.Fatal("expected collection, got nil")
	}

	if collection.Len() != 0 {
		t.Fatalf("expected empty collection, got %d items", collection.Len())
	}
}

func TestAddDiagnostic(t *testing.T) {
	collection := NewCollection()
	diagnostic := newTestDiagnostic(
		"HOST-001",
		model.SeverityInfo,
		model.StatusPass,
		"host",
	)

	if err := collection.Add(diagnostic); err != nil {
		t.Fatalf("unexpected error adding diagnostic: %v", err)
	}

	if collection.Len() != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", collection.Len())
	}
}

func TestAddRejectsInvalidDiagnostic(t *testing.T) {
	collection := NewCollection()

	diagnostic := model.Diagnostic{}

	if err := collection.Add(diagnostic); err == nil {
		t.Fatal("expected validation error, got nil")
	}

	if collection.Len() != 0 {
		t.Fatal("invalid diagnostic must not be added")
	}
}

func TestAddRejectsDuplicateID(t *testing.T) {
	collection := NewCollection()

	first := newTestDiagnostic(
		"HOST-001",
		model.SeverityInfo,
		model.StatusPass,
		"host",
	)

	second := newTestDiagnostic(
		"HOST-001",
		model.SeverityError,
		model.StatusFail,
		"host",
	)

	if err := collection.Add(first); err != nil {
		t.Fatalf("unexpected error adding first diagnostic: %v", err)
	}

	if err := collection.Add(second); err == nil {
		t.Fatal("expected duplicate ID error, got nil")
	}

	if collection.Len() != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", collection.Len())
	}
}

func TestAddAllIsAtomic(t *testing.T) {
	collection := NewCollection()

	existing := newTestDiagnostic(
		"HOST-001",
		model.SeverityInfo,
		model.StatusPass,
		"host",
	)

	if err := collection.Add(existing); err != nil {
		t.Fatal(err)
	}

	batch := []model.Diagnostic{
		newTestDiagnostic(
			"DRIVER-001",
			model.SeverityWarn,
			model.StatusFail,
			"driver",
		),
		newTestDiagnostic(
			"HOST-001",
			model.SeverityError,
			model.StatusFail,
			"host",
		),
	}

	if err := collection.AddAll(batch); err == nil {
		t.Fatal("expected duplicate ID error, got nil")
	}

	if collection.Len() != 1 {
		t.Fatalf(
			"AddAll must be atomic: expected 1 diagnostic, got %d",
			collection.Len(),
		)
	}
}

func TestAddAll(t *testing.T) {
	collection := NewCollection()

	diagnostics := []model.Diagnostic{
		newTestDiagnostic(
			"HOST-001",
			model.SeverityInfo,
			model.StatusPass,
			"host",
		),
		newTestDiagnostic(
			"DRIVER-001",
			model.SeverityWarn,
			model.StatusFail,
			"driver",
		),
	}

	if err := collection.AddAll(diagnostics); err != nil {
		t.Fatalf("unexpected error adding diagnostics: %v", err)
	}

	if collection.Len() != 2 {
		t.Fatalf("expected 2 diagnostics, got %d", collection.Len())
	}
}

func TestBySeverity(t *testing.T) {
	collection := NewCollection()

	diagnostics := []model.Diagnostic{
		newTestDiagnostic("HOST-001", model.SeverityInfo, model.StatusPass, "host"),
		newTestDiagnostic("DRIVER-001", model.SeverityWarn, model.StatusFail, "driver"),
		newTestDiagnostic("CLUSTER-001", model.SeverityError, model.StatusFail, "cluster"),
	}

	if err := collection.AddAll(diagnostics); err != nil {
		t.Fatal(err)
	}

	result := collection.BySeverity(model.SeverityError)

	if len(result) != 1 {
		t.Fatalf("expected 1 ERROR diagnostic, got %d", len(result))
	}

	if result[0].ID != "CLUSTER-001" {
		t.Fatalf("unexpected diagnostic: %s", result[0].ID)
	}
}

func TestByStatus(t *testing.T) {
	collection := NewCollection()

	diagnostics := []model.Diagnostic{
		newTestDiagnostic("HOST-001", model.SeverityInfo, model.StatusPass, "host"),
		newTestDiagnostic("DRIVER-001", model.SeverityWarn, model.StatusFail, "driver"),
		newTestDiagnostic("CLUSTER-001", model.SeverityInfo, model.StatusSkip, "cluster"),
	}

	if err := collection.AddAll(diagnostics); err != nil {
		t.Fatal(err)
	}

	result := collection.ByStatus(model.StatusSkip)

	if len(result) != 1 {
		t.Fatalf("expected 1 skipped diagnostic, got %d", len(result))
	}

	if result[0].ID != "CLUSTER-001" {
		t.Fatalf("unexpected diagnostic: %s", result[0].ID)
	}
}

func TestByComponent(t *testing.T) {
	collection := NewCollection()

	diagnostics := []model.Diagnostic{
		newTestDiagnostic("HOST-001", model.SeverityInfo, model.StatusPass, "host"),
		newTestDiagnostic("HOST-002", model.SeverityWarn, model.StatusFail, "host"),
		newTestDiagnostic("DRIVER-001", model.SeverityInfo, model.StatusPass, "driver"),
	}

	if err := collection.AddAll(diagnostics); err != nil {
		t.Fatal(err)
	}

	result := collection.ByComponent("host")

	if len(result) != 2 {
		t.Fatalf("expected 2 host diagnostics, got %d", len(result))
	}
}

func TestFailuresErrorsAndWarnings(t *testing.T) {
	collection := NewCollection()

	diagnostics := []model.Diagnostic{
		newTestDiagnostic("HOST-001", model.SeverityInfo, model.StatusPass, "host"),
		newTestDiagnostic("HOST-002", model.SeverityWarn, model.StatusFail, "host"),
		newTestDiagnostic("DRIVER-001", model.SeverityError, model.StatusFail, "driver"),
		newTestDiagnostic("CLUSTER-001", model.SeverityInfo, model.StatusSkip, "cluster"),
	}

	if err := collection.AddAll(diagnostics); err != nil {
		t.Fatal(err)
	}

	if got := len(collection.Failures()); got != 2 {
		t.Errorf("expected 2 failures, got %d", got)
	}

	if got := len(collection.Errors()); got != 1 {
		t.Errorf("expected 1 error, got %d", got)
	}

	if got := len(collection.Warnings()); got != 1 {
		t.Errorf("expected 1 warning, got %d", got)
	}

	if !collection.HasFailures() {
		t.Error("expected HasFailures to return true")
	}

	if !collection.HasErrors() {
		t.Error("expected HasErrors to return true")
	}
}

func TestSort(t *testing.T) {
	collection := NewCollection()

	diagnostics := []model.Diagnostic{
		newTestDiagnostic("HOST-002", model.SeverityInfo, model.StatusPass, "host"),
		newTestDiagnostic("DRIVER-001", model.SeverityWarn, model.StatusFail, "driver"),
		newTestDiagnostic("CLUSTER-001", model.SeverityError, model.StatusFail, "cluster"),
		newTestDiagnostic("HOST-001", model.SeverityInfo, model.StatusPass, "host"),
	}

	if err := collection.AddAll(diagnostics); err != nil {
		t.Fatal(err)
	}

	collection.Sort()

	expected := []string{
		"CLUSTER-001",
		"DRIVER-001",
		"HOST-001",
		"HOST-002",
	}

	result := collection.All()

	for i, diagnostic := range result {
		if diagnostic.ID != expected[i] {
			t.Errorf(
				"position %d: expected %s, got %s",
				i,
				expected[i],
				diagnostic.ID,
			)
		}
	}
}

func TestAllReturnsIndependentCopy(t *testing.T) {
	collection := NewCollection()

	diagnostic := newTestDiagnostic(
		"HOST-001",
		model.SeverityInfo,
		model.StatusPass,
		"host",
	)

	if err := collection.Add(diagnostic); err != nil {
		t.Fatal(err)
	}

	result := collection.All()
	result[0].ID = "MODIFIED"
	result[0].Evidence[0].Value = "modified"

	original := collection.All()

	if original[0].ID != "HOST-001" {
		t.Fatal("modifying returned diagnostics must not modify the collection")
	}

	if original[0].Evidence[0].Value != "available" {
		t.Fatal("modifying returned evidence must not modify the collection")
	}
}

func TestNilCollection(t *testing.T) {
	var collection *Collection

	if collection.Len() != 0 {
		t.Error("nil collection should have zero length")
	}

	if collection.All() != nil {
		t.Error("nil collection should return nil from All")
	}

	if collection.HasFailures() {
		t.Error("nil collection should not report failures")
	}

	if err := collection.Add(model.Diagnostic{}); err == nil {
		t.Error("adding to nil collection should return an error")
	}
}
