package cluster

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/internal/model"
)

func TestNodesCheckerIdentity(t *testing.T) {
	checker := NewNodesChecker()

	if checker.ID() != "CLUSTER-002" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "cluster" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestNodesCheckerCheck(t *testing.T) {
	tests := []struct {
		name        string
		output      string
		runErr      error
		lookPathErr error
		wantStatus  model.Status
	}{
		{
			name: "all nodes ready",
			output: `{
				"items": [
					{
						"metadata": {"name": "node-1"},
						"status": {
							"conditions": [
								{"type": "Ready", "status": "True"}
							]
						}
					},
					{
						"metadata": {"name": "node-2"},
						"status": {
							"conditions": [
								{"type": "Ready", "status": "True"}
							]
						}
					}
				]
			}`,
			wantStatus: model.StatusPass,
		},
		{
			name: "node not ready",
			output: `{
				"items": [
					{
						"metadata": {"name": "node-1"},
						"status": {
							"conditions": [
								{"type": "Ready", "status": "False"}
							]
						}
					}
				]
			}`,
			wantStatus: model.StatusFail,
		},
		{
			name:       "no nodes",
			output:     `{"items":[]}`,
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
			runErr:     errors.New("connection refused"),
			wantStatus: model.StatusFail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &NodesChecker{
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

func TestNodesCheckerContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := &NodesChecker{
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

func TestNodesCheckerFailureHasRemediation(t *testing.T) {
	checker := &NodesChecker{
		lookPath: func(string) (string, error) {
			return "kubectl", nil
		},
		run: func(context.Context, string, ...string) (string, error) {
			return "", errors.New("connection refused")
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}

	if diagnostic.Status != model.StatusFail {
		t.Fatalf("status = %s, want FAIL", diagnostic.Status)
	}

	if strings.TrimSpace(diagnostic.Remediation) == "" {
		t.Fatal("expected remediation for failed diagnostic")
	}
}
