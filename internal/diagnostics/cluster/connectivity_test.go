package cluster

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

func TestConnectivityCheckerIdentity(t *testing.T) {
	checker := NewConnectivityChecker()

	if checker.ID() != "CLUSTER-001" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "cluster" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestConnectivityCheckerSuccess(t *testing.T) {
	checker := &ConnectivityChecker{
		lookPath: func(name string) (string, error) {
			if name != "kubectl" {
				t.Fatalf("unexpected executable: %s", name)
			}

			return "/usr/bin/kubectl", nil
		},
		run: func(_ context.Context, executable string, args ...string) (string, error) {
			if executable != "/usr/bin/kubectl" {
				t.Fatalf("unexpected executable path: %s", executable)
			}

			if len(args) != 1 || args[0] != "cluster-info" {
				t.Fatalf("unexpected arguments: %v", args)
			}

			return "Kubernetes control plane is running at https://127.0.0.1:8443", nil
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusPass {
		t.Fatalf("expected PASS, got %s", diagnostic.Status)
	}

	if diagnostic.Severity != model.SeverityInfo {
		t.Fatalf("expected INFO, got %s", diagnostic.Severity)
	}

	if len(diagnostic.Evidence) != 3 {
		t.Fatalf("expected 3 evidence entries, got %d", len(diagnostic.Evidence))
	}

	if err := diagnostic.Validate(); err != nil {
		t.Fatalf("invalid diagnostic: %v", err)
	}
}

func TestConnectivityCheckerKubectlNotInstalled(t *testing.T) {
	checker := &ConnectivityChecker{
		lookPath: func(string) (string, error) {
			return "", errors.New("not found")
		},
		run: func(context.Context, string, ...string) (string, error) {
			t.Fatal("command should not execute when kubectl is missing")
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

	if len(diagnostic.Evidence) != 1 {
		t.Fatalf("expected 1 evidence entry, got %d", len(diagnostic.Evidence))
	}

	if err := diagnostic.Validate(); err != nil {
		t.Fatalf("invalid diagnostic: %v", err)
	}
}

func TestConnectivityCheckerAPIServerUnavailable(t *testing.T) {
	checker := &ConnectivityChecker{
		lookPath: func(string) (string, error) {
			return "/usr/bin/kubectl", nil
		},
		run: func(context.Context, string, ...string) (string, error) {
			return "Unable to connect to the server", errors.New("exit status 1")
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

	if err := diagnostic.Validate(); err != nil {
		t.Fatalf("invalid diagnostic: %v", err)
	}
}

func TestConnectivityCheckerEmptyOutput(t *testing.T) {
	checker := &ConnectivityChecker{
		lookPath: func(string) (string, error) {
			return "/usr/bin/kubectl", nil
		},
		run: func(context.Context, string, ...string) (string, error) {
			return "  ", nil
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

func TestConnectivityCheckerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := NewConnectivityChecker()

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestConnectivityCheckerCancellationDuringExecution(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	checker := &ConnectivityChecker{
		lookPath: func(string) (string, error) {
			return "/usr/bin/kubectl", nil
		},
		run: func(ctx context.Context, _ string, _ ...string) (string, error) {
			cancel()
			return "", ctx.Err()
		},
	}

	defer cancel()

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestExecuteClusterCheckTimeout(t *testing.T) {
	runner := func(ctx context.Context, _ string, _ ...string) (string, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("expected command context to have a deadline")
		}

		return "cluster information", nil
	}

	_, err := executeClusterCheck(
		context.Background(),
		runner,
		"/usr/bin/kubectl",
		"cluster-info",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTruncateClusterOutput(t *testing.T) {
	input := strings.Repeat("a", 600)
	got := truncateClusterOutput(input, 512)

	if len(got) != 515 {
		t.Fatalf("expected 515 characters, got %d", len(got))
	}

	if !strings.HasSuffix(got, "...") {
		t.Fatal("expected output to end with ...")
	}
}

func TestExecuteClusterCheckPreservesOutput(t *testing.T) {
	runner := func(context.Context, string, ...string) (string, error) {
		return "  cluster reachable  ", nil
	}

	got, err := executeClusterCheck(
		context.Background(),
		runner,
		"kubectl",
		"cluster-info",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != "cluster reachable" {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestExecuteClusterCheckCommandFailure(t *testing.T) {
	runner := func(context.Context, string, ...string) (string, error) {
		return "connection refused", errors.New("exit status 1")
	}

	_, err := executeClusterCheck(
		context.Background(),
		runner,
		"kubectl",
		"cluster-info",
	)

	if err == nil {
		t.Fatal("expected command failure")
	}
}

func TestConnectivityCheckerCheckedAt(t *testing.T) {
	checker := &ConnectivityChecker{
		lookPath: func(string) (string, error) {
			return "", errors.New("not found")
		},
	}

	before := time.Now().UTC()

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	after := time.Now().UTC()

	if diagnostic.CheckedAt.Before(before) || diagnostic.CheckedAt.After(after) {
		t.Fatalf("unexpected CheckedAt timestamp: %v", diagnostic.CheckedAt)
	}
}
