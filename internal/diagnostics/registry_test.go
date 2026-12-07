package diagnostics

import (
	"testing"

	"github.com/ayyYoSam/minikube-doctor/internal/engine"
)

func TestNewDefaultRegistry(t *testing.T) {
	registry, err := NewDefaultRegistry()
	if err != nil {
		t.Fatalf("NewDefaultRegistry() error = %v", err)
	}

	if registry == nil {
		t.Fatal("NewDefaultRegistry() returned nil")
	}

	if got, want := registry.Len(), 10; got != want {
		t.Fatalf("registry.Len() = %d, want %d", got, want)
	}

	expectedIDs := map[string]bool{
		"HOST-001":   true,
		"HOST-002":   true,
		"HOST-003":   true,
		"HOST-004":   true,
		"HOST-005":   true,
		"DRIVER-001": true,
		"DRIVER-002": true,
		"DRIVER-003": true,
		"DRIVER-004": true,
		"DRIVER-005": true,
	}

	for _, checker := range registry.All() {
		if !expectedIDs[checker.ID()] {
			t.Errorf("unexpected checker ID: %s", checker.ID())
		}

		delete(expectedIDs, checker.ID())
	}

	for id := range expectedIDs {
		t.Errorf("missing checker ID: %s", id)
	}
}

func TestNewDefaultRegistryCreatesEngine(t *testing.T) {
	registry, err := NewDefaultRegistry()
	if err != nil {
		t.Fatalf("NewDefaultRegistry() error = %v", err)
	}

	instance, err := registry.NewEngine(engine.Config{
		Workers: 4,
	})
	if err != nil {
		t.Fatalf("NewEngine() error = %v", err)
	}

	if instance == nil {
		t.Fatal("NewEngine() returned nil")
	}
}
