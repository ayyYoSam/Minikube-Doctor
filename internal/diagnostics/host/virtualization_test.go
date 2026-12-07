package host

import (
	"context"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type mockVirtualizationProvider struct {
	info VirtualizationInfo
	err  error
}

func (m mockVirtualizationProvider) Virtualization(ctx context.Context) (VirtualizationInfo, error) {
	if err := ctx.Err(); err != nil {
		return VirtualizationInfo{}, err
	}

	return m.info, m.err
}

func TestVirtualizationCheckerIdentity(t *testing.T) {
	checker := NewVirtualizationChecker()

	if checker.ID() != "HOST-005" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}
}

func TestVirtualizationCheckerCheck(t *testing.T) {
	checker := &VirtualizationChecker{
		provider: mockVirtualizationProvider{
			info: VirtualizationInfo{
				Supported: true,
				Available: true,
				Provider:  "test",
				Details:   "Virtualization enabled",
			},
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if diagnostic.Status != model.StatusPass {
		t.Fatalf("expected PASS, got %s", diagnostic.Status)
	}

	if err := diagnostic.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestVirtualizationCheckerUnsupported(t *testing.T) {
	checker := &VirtualizationChecker{
		provider: mockVirtualizationProvider{
			info: VirtualizationInfo{
				Provider: "test",
			},
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if diagnostic.Status != model.StatusSkip {
		t.Fatalf("expected SKIP, got %s", diagnostic.Status)
	}
}
