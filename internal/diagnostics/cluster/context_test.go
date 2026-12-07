package cluster

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/internal/model"
)

func TestContextCheckerIdentity(t *testing.T) {
	checker := NewContextChecker()

	if checker.ID() != "CLUSTER-005" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "cluster" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestContextCheckerCheck(t *testing.T) {
	tests := []struct {
		name        string
		output      string
		runErr      error
		lookPathErr error
		wantStatus  model.Status
	}{
		{
			name: "valid active context",
			output: `{
				"current-context": "minikube",
				"contexts": [
					{
						"name": "minikube",
						"context": {
							"cluster": "minikube",
							"namespace": "development"
						}
					}
				],
				"clusters": [
					{
						"name": "minikube",
						"cluster": {
							"server": "https://127.0.0.1:8443"
						}
					}
				]
			}`,
			wantStatus: model.StatusPass,
		},
		{
			name: "default namespace",
			output: `{
				"current-context": "minikube",
				"contexts": [
					{
						"name": "minikube",
						"context": {
							"cluster": "minikube"
						}
					}
				],
				"clusters": [
					{
						"name": "minikube",
						"cluster": {
							"server": "https://127.0.0.1:8443"
						}
					}
				]
			}`,
			wantStatus: model.StatusPass,
		},
		{
			name: "no current context",
			output: `{
				"contexts": [],
				"clusters": []
			}`,
			wantStatus: model.StatusFail,
		},
		{
			name: "context not found",
			output: `{
				"current-context": "missing",
				"contexts": [],
				"clusters": []
			}`,
			wantStatus: model.StatusFail,
		},
		{
			name: "context without cluster",
			output: `{
				"current-context": "minikube",
				"contexts": [
					{
						"name": "minikube",
						"context": {}
					}
				],
				"clusters": []
			}`,
			wantStatus: model.StatusFail,
		},
		{
			name: "referenced cluster missing",
			output: `{
				"current-context": "minikube",
				"contexts": [
					{
						"name": "minikube",
						"context": {
							"cluster": "missing"
						}
					}
				],
				"clusters": []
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
			runErr:     errors.New("invalid kubeconfig"),
			wantStatus: model.StatusFail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &ContextChecker{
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

func TestContextCheckerEvidence(t *testing.T) {
	checker := &ContextChecker{
		lookPath: func(string) (string, error) {
			return "kubectl", nil
		},
		run: func(context.Context, string, ...string) (string, error) {
			return `{
				"current-context": "minikube",
				"contexts": [{
					"name": "minikube",
					"context": {
						"cluster": "minikube",
						"namespace": "development"
					}
				}],
				"clusters": [{
					"name": "minikube",
					"cluster": {"server": "https://127.0.0.1:8443"}
				}]
			}`, nil
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}

	expected := []string{
		"minikube",
		"development",
	}

	for _, value := range expected {
		found := false

		for _, evidence := range diagnostic.Evidence {
			if strings.Contains(evidence.Value, value) {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("expected evidence containing %q", value)
		}
	}
}

func TestContextCheckerContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := &ContextChecker{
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
