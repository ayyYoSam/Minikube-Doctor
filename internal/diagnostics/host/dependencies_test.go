package host

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

func TestDependencyCheckerIdentity(t *testing.T) {
	checker := NewDependencyChecker()

	if checker.ID() != "HOST-003" {
		t.Fatalf("unexpected checker ID: %s", checker.ID())
	}

	if checker.Component() != "host" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestDependencyCheckerFindsInstalledTools(t *testing.T) {
	checker := &DependencyChecker{
		lookPath: func(name string) (string, error) {
			return "/usr/bin/" + name, nil
		},
		run: func(_ context.Context, executable string, _ ...string) (string, error) {
			return executable + " version 1.0.0", nil
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusPass {
		t.Fatalf("expected PASS, got %s", diagnostic.Status)
	}

	if len(diagnostic.Evidence) != len(hostDependencies) {
		t.Fatalf(
			"expected %d evidence entries, got %d",
			len(hostDependencies),
			len(diagnostic.Evidence),
		)
	}

	for _, evidence := range diagnostic.Evidence {
		if !strings.Contains(evidence.Value, "version 1.0.0") {
			t.Errorf("expected version information for %s, got %q",
				evidence.Description, evidence.Value)
		}
	}
}

func TestDependencyCheckerMissingTools(t *testing.T) {
	checker := &DependencyChecker{
		lookPath: func(string) (string, error) {
			return "", errors.New("executable not found")
		},
		run: func(context.Context, string, ...string) (string, error) {
			t.Fatal("version command should not run for missing tools")
			return "", nil
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, evidence := range diagnostic.Evidence {
		if evidence.Value != "Not found in PATH" {
			t.Errorf("unexpected value for %s: %s",
				evidence.Description, evidence.Value)
		}
	}
}

func TestDependencyCheckerVersionFailure(t *testing.T) {
	checker := &DependencyChecker{
		lookPath: func(name string) (string, error) {
			return "/usr/bin/" + name, nil
		},
		run: func(context.Context, string, ...string) (string, error) {
			return "", errors.New("version command failed")
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, evidence := range diagnostic.Evidence {
		if !strings.Contains(evidence.Value, "version unavailable") {
			t.Errorf("expected unavailable version for %s, got %q",
				evidence.Description, evidence.Value)
		}
	}
}

func TestDependencyCheckerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := NewDependencyChecker()

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestTruncateOutput(t *testing.T) {
	input := strings.Repeat("a", 300)
	got := truncateOutput(input, 256)

	if len(got) != 259 {
		t.Fatalf("expected 259 characters, got %d", len(got))
	}

	if !strings.HasSuffix(got, "...") {
		t.Fatal("expected truncated output to end with ...")
	}
}
