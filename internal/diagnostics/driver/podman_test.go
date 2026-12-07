package driver

import (
	"context"
	"errors"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

func TestPodmanCheckerIdentity(t *testing.T) {
	checker := NewPodmanChecker()

	if checker.ID() != "DRIVER-003" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "driver" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestPodmanCheckerSuccess(t *testing.T) {
	checker := &PodmanChecker{
		lookPath: func(name string) (string, error) {
			if name != "podman" {
				t.Fatalf("unexpected executable: %s", name)
			}

			return "/usr/bin/podman", nil
		},
		run: func(_ context.Context, _ string, args ...string) (string, error) {
			switch args[0] {
			case "version":
				return "5.0.0", nil
			case "info":
				return "/run/user/1000/podman/podman.sock", nil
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

	if err := diagnostic.Validate(); err != nil {
		t.Fatalf("invalid diagnostic: %v", err)
	}
}

func TestPodmanCheckerNotInstalled(t *testing.T) {
	checker := &PodmanChecker{
		lookPath: func(string) (string, error) {
			return "", errors.New("not found")
		},
		run: func(context.Context, string, ...string) (string, error) {
			t.Fatal("Podman command should not execute")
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

func TestPodmanCheckerRuntimeUnavailable(t *testing.T) {
	checker := &PodmanChecker{
		lookPath: func(string) (string, error) {
			return "/usr/bin/podman", nil
		},
		run: func(_ context.Context, _ string, args ...string) (string, error) {
			if args[0] == "version" {
				return "5.0.0", nil
			}

			return "runtime unavailable", errors.New("exit status 125")
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusPass {
		t.Fatalf("expected PASS for available CLI, got %s", diagnostic.Status)
	}
}

func TestPodmanCheckerClientFailure(t *testing.T) {
	checker := &PodmanChecker{
		lookPath: func(string) (string, error) {
			return "/usr/bin/podman", nil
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

func TestPodmanCheckerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := NewPodmanChecker()

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
