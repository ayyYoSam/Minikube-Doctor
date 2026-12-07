package driver

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

func TestDockerCheckerIdentity(t *testing.T) {
	checker := NewDockerChecker()

	if checker.ID() != "DRIVER-002" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "driver" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestDockerCheckerSuccess(t *testing.T) {
	checker := &DockerChecker{
		lookPath: func(name string) (string, error) {
			if name != "docker" {
				t.Fatalf("unexpected executable: %s", name)
			}
			return "/usr/bin/docker", nil
		},
		run: func(_ context.Context, _ string, args ...string) (string, error) {
			switch args[0] {
			case "version":
				return "28.0.0", nil
			case "info":
				return "28.0.0", nil
			default:
				return "", errors.New("unexpected command")
			}
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusPass {
		t.Fatalf("expected PASS, got %s", diagnostic.Status)
	}

	if len(diagnostic.Evidence) != 4 {
		t.Fatalf("expected 4 evidence entries, got %d", len(diagnostic.Evidence))
	}

	if err := diagnostic.Validate(); err != nil {
		t.Fatalf("invalid diagnostic: %v", err)
	}
}

func TestDockerCheckerNotInstalled(t *testing.T) {
	checker := &DockerChecker{
		lookPath: func(string) (string, error) {
			return "", errors.New("not found")
		},
		run: func(context.Context, string, ...string) (string, error) {
			t.Fatal("Docker command should not execute when CLI is missing")
			return "", nil
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusSkip {
		t.Fatalf("expected SKIP, got %s", diagnostic.Status)
	}
}

func TestDockerCheckerDaemonUnavailable(t *testing.T) {
	checker := &DockerChecker{
		lookPath: func(string) (string, error) {
			return "/usr/bin/docker", nil
		},
		run: func(_ context.Context, _ string, args ...string) (string, error) {
			if args[0] == "version" {
				return "28.0.0", nil
			}
			return "Cannot connect to the Docker daemon", errors.New("exit status 1")
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusFail {
		t.Fatalf("expected FAIL, got %s", diagnostic.Status)
	}

	if diagnostic.Severity != model.SeverityWarn {
		t.Fatalf("expected WARN, got %s", diagnostic.Severity)
	}

	if diagnostic.Remediation == "" {
		t.Fatal("expected remediation guidance")
	}
}

func TestDockerCheckerClientCommandFailure(t *testing.T) {
	checker := &DockerChecker{
		lookPath: func(string) (string, error) {
			return "/usr/bin/docker", nil
		},
		run: func(context.Context, string, ...string) (string, error) {
			return "permission denied", errors.New("exit status 1")
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusFail {
		t.Fatalf("expected FAIL, got %s", diagnostic.Status)
	}
}

func TestDockerCheckerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := NewDockerChecker()

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestTruncateCommandOutput(t *testing.T) {
	input := strings.Repeat("a", 600)
	got := truncateCommandOutput(input, 512)

	if len(got) != 515 {
		t.Fatalf("expected 515 characters, got %d", len(got))
	}

	if !strings.HasSuffix(got, "...") {
		t.Fatal("expected output to end with ...")
	}
}
