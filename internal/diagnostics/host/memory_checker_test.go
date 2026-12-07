package host

import (
	"context"
	"errors"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

func TestMemoryCheckerIdentity(t *testing.T) {
	checker := NewMemoryChecker()

	if checker.ID() != "HOST-002" {
		t.Fatalf("unexpected checker ID: %s", checker.ID())
	}

	if checker.Component() != "host" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestMemoryCheckerCheck(t *testing.T) {
	checker := &MemoryChecker{
		provider: mockMemoryProvider{
			info: MemoryInfo{
				TotalBytes:     16 * 1024 * 1024 * 1024,
				AvailableBytes: 8 * 1024 * 1024 * 1024,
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

func TestMemoryCheckerProviderFailure(t *testing.T) {
	checker := &MemoryChecker{
		provider: mockMemoryProvider{
			err: errors.New("memory query failed"),
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusSkip {
		t.Fatalf("expected SKIP, got %s", diagnostic.Status)
	}

	if len(diagnostic.Evidence) == 0 {
		t.Fatal("expected error evidence")
	}
}

func TestMemoryCheckerInvalidMemory(t *testing.T) {
	checker := &MemoryChecker{
		provider: mockMemoryProvider{
			info: MemoryInfo{
				TotalBytes:     1024,
				AvailableBytes: 2048,
			},
		},
	}

	_, err := checker.Check(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid memory information")
	}
}

func TestMemoryCheckerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := NewMemoryChecker()

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestFormatBytes(t *testing.T) {
	got := formatBytes(1024 * 1024 * 1024)
	expected := "1.00 GiB"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}
