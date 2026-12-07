package cluster

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/internal/model"
)

func TestVersionCheckerIdentity(t *testing.T) {
	checker := NewVersionChecker()

	if checker.ID() != "CLUSTER-003" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "cluster" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestVersionCheckerCheck(t *testing.T) {
	tests := []struct {
		name        string
		output      string
		runErr      error
		lookPathErr error
		wantStatus  model.Status
	}{
		{
			name: "client and server versions available",
			output: `{
				"clientVersion": {"gitVersion": "v1.34.0"},
				"serverVersion": {"gitVersion": "v1.34.0"}
			}`,
			wantStatus: model.StatusPass,
		},
		{
			name: "server version missing",
			output: `{
				"clientVersion": {"gitVersion": "v1.34.0"}
			}`,
			wantStatus: model.StatusFail,
		},
		{
			name:       "invalid json",
			output:     `{invalid`,
			wantStatus: model.StatusFail,
		},
		{
			name:        "kubectl missing",
			lookPathErr: exec.ErrNotFound,
			wantStatus:  model.StatusSkip,
		},
		{
			name:       "kubectl command failed",
			runErr:     errors.New("unable to connect to server"),
			wantStatus: model.StatusFail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &VersionChecker{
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

func TestVersionCheckerContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := &VersionChecker{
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
