package diagnostics

import (
	"testing"

	"github.com/ayyYoSam/minikube-doctor/internal/engine"
)

func TestNewDefaultRegistry(t *testing.T) {
	registry, err := NewDefaultRegistry()
	if err != nil {
		t.Fatalf("NewDefaultRegistry() returned an error: %v", err)
	}

	if registry == nil {
		t.Fatal("NewDefaultRegistry() returned a nil registry")
	}

	expectedIDs := []string{
		"HOST-001",
		"HOST-002",
		"HOST-003",
		"HOST-004",
		"HOST-005",
		"DRIVER-001",
		"DRIVER-002",
		"DRIVER-003",
		"DRIVER-004",
		"DRIVER-005",
		"LOGS-001",
		"LOGS-002",
		"LOGS-003",
	}

	checkers := registry.All()

	if len(checkers) != len(expectedIDs) {
		t.Fatalf(
			"expected %d checkers, got %d",
			len(expectedIDs),
			len(checkers),
		)
	}

	registeredIDs := make(map[string]struct{}, len(checkers))

	for _, checker := range checkers {
		if checker == nil {
			t.Fatal("registry contains a nil checker")
		}

		id := checker.ID()

		if _, exists := registeredIDs[id]; exists {
			t.Errorf("duplicate checker ID: %s", id)
		}

		registeredIDs[id] = struct{}{}
	}

	for _, expectedID := range expectedIDs {
		if _, exists := registeredIDs[expectedID]; !exists {
			t.Errorf("expected checker ID %q was not registered", expectedID)
		}
	}
}

var _ engine.Checker = (nil)
