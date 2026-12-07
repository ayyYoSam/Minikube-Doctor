package host

import (
	"context"
	"errors"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type mockDiskProvider struct {
	info DiskInfo
	err  error
}

func (m mockDiskProvider) Disk(ctx context.Context, _ string) (DiskInfo, error) {
	if err := ctx.Err(); err != nil {
		return DiskInfo{}, err
	}

	return m.info, m.err
}

func TestDiskCheckerIdentity(t *testing.T) {
	checker := NewDiskChecker()

	if checker.ID() != "HOST-004" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "host" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestDiskCheckerCheck(t *testing.T) {
	checker := &DiskChecker{
		path: "C:\\Users\\test\\.minikube",
		provider: mockDiskProvider{
			info: DiskInfo{
				TotalBytes:     100 * 1024 * 1024 * 1024,
				AvailableBytes: 40 * 1024 * 1024 * 1024,
			},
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

func TestDiskCheckerProviderFailure(t *testing.T) {
	checker := &DiskChecker{
		path: "test",
		provider: mockDiskProvider{
			err: errors.New("filesystem unavailable"),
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

func TestDiskCheckerInvalidInformation(t *testing.T) {
	checker := &DiskChecker{
		path: "test",
		provider: mockDiskProvider{
			info: DiskInfo{
				TotalBytes:     1024,
				AvailableBytes: 2048,
			},
		},
	}

	_, err := checker.Check(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid disk information")
	}
}

func TestDiskCheckerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := NewDiskChecker()

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
