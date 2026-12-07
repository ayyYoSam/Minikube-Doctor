package host

import (
	"context"
	"runtime"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

func TestNew(t *testing.T) {
	checker := New()

	if checker == nil {
		t.Fatal("expected checker, got nil")
	}
}

func TestCheckerIdentity(t *testing.T) {
	checker := New()

	if checker.ID() != "HOST-001" {
		t.Errorf("unexpected checker ID: %s", checker.ID())
	}

	if checker.Component() != "host" {
		t.Errorf("unexpected component: %s", checker.Component())
	}
}

func TestCheckerCheck(t *testing.T) {
	checker := New()

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := diagnostic.Validate(); err != nil {
		t.Fatalf("invalid diagnostic: %v", err)
	}

	if diagnostic.ID != checker.ID() {
		t.Errorf("expected ID %s, got %s", checker.ID(), diagnostic.ID)
	}

	if diagnostic.Status != model.StatusPass {
		t.Errorf("expected PASS, got %s", diagnostic.Status)
	}

	if len(diagnostic.Evidence) != 3 {
		t.Fatalf("expected 3 evidence entries, got %d", len(diagnostic.Evidence))
	}

	expectedValues := map[string]string{
		"Operating system":    runtime.GOOS,
		"System architecture": runtime.GOARCH,
		"Logical CPU count":   formatInteger(runtime.NumCPU()),
	}

	for _, evidence := range diagnostic.Evidence {
		expected, exists := expectedValues[evidence.Description]
		if !exists {
			t.Errorf("unexpected evidence: %s", evidence.Description)
			continue
		}

		if evidence.Value != expected {
			t.Errorf(
				"evidence %q: expected %q, got %q",
				evidence.Description,
				expected,
				evidence.Value,
			)
		}
	}
}

func TestCheckerHonorsCanceledContext(t *testing.T) {
	checker := New()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := checker.Check(ctx)

	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}
