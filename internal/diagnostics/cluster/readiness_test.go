package cluster

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/internal/model"
)

func TestReadinessCheckerIdentity(t *testing.T) {
	checker := NewReadinessChecker()

	if checker.ID() != "CLUSTER-004" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "cluster" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestReadinessCheckerCheck(t *testing.T) {
	tests := []struct {
		name        string
		output      string
		runErr      error
		lookPathErr error
		wantStatus  model.Status
	}{
		{
			name: "all readiness checks pass",
			output: `[+]ping ok
[+]log ok
[+]etcd ok
[+]informer-sync ok
readyz check passed`,
			wantStatus: model.StatusPass,
		},
		{
			name: "readiness check fails",
			output: `[+]ping ok
[-]etcd failed: unhealthy
readyz check failed`,
			wantStatus: model.StatusFail,
		},
		{
			name:       "no recognized checks",
			output:     "readyz check passed",
			wantStatus: model.StatusFail,
		},
		{
			name:        "kubectl missing",
			lookPathErr: exec.ErrNotFound,
			wantStatus:  model.StatusSkip,
		},
		{
			name:       "kubectl command failed",
			output:     "connection refused",
			runErr:     errors.New("exit status 1"),
			wantStatus: model.StatusFail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &ReadinessChecker{
				lookPath: func(string) (string, error) {
					return "kubectl", tt.lookPathErr
				},
				run: func(context.Context, string, ...string) (string, error) {
					return tt.output, tt.runErr
				},
			}

			diagnostic, err := checker.Check(context.Background())
			if err != nil {
				t.Fatalf("Check() error = %v", err)
			}

			if diagnostic.Status != tt.wantStatus {
				t.Fatalf("status = %s, want %s", diagnostic.Status, tt.wantStatus)
			}

			if err := diagnostic.Validate(); err != nil {
				t.Fatalf("invalid diagnostic: %v", err)
			}
		})
	}
}

func TestReadinessCheckerContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := &ReadinessChecker{
		lookPath: func(string) (string, error) {
			return "kubectl", nil
		},
		run: func(context.Context, string, ...string) (string, error) {
			t.Fatal("command should not execute with canceled context")
			return "", nil
		},
	}

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
