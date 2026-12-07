package driver

import (
	"context"
	"errors"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type mockHyperVInspector struct {
	info HyperVInfo
	err  error
}

func (m mockHyperVInspector) Inspect(context.Context) (HyperVInfo, error) {
	return m.info, m.err
}

func TestHyperVCheckerIdentity(t *testing.T) {
	checker := NewHyperVChecker()

	if checker.ID() != "DRIVER-005" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "driver" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestHyperVCheckerSuccess(t *testing.T) {
	checker := &HyperVChecker{
		goos: "windows",
		inspector: mockHyperVInspector{
			info: HyperVInfo{
				HypervisorPresent:             true,
				VirtualizationFirmwareEnabled: true,
				VMMSServicePresent:            true,
				VMMSServiceStatus:             "Running",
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

	if err := diagnostic.Validate(); err != nil {
		t.Fatalf("invalid diagnostic: %v", err)
	}
}

func TestHyperVCheckerUnsupportedPlatform(t *testing.T) {
	checker := &HyperVChecker{
		goos: "linux",
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusSkip {
		t.Fatalf("expected SKIP, got %s", diagnostic.Status)
	}
}

func TestHyperVCheckerVirtualizationDisabled(t *testing.T) {
	checker := &HyperVChecker{
		goos: "windows",
		inspector: mockHyperVInspector{
			info: HyperVInfo{
				HypervisorPresent:             false,
				VirtualizationFirmwareEnabled: false,
			},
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

func TestHyperVCheckerHypervisorUnavailable(t *testing.T) {
	checker := &HyperVChecker{
		goos: "windows",
		inspector: mockHyperVInspector{
			info: HyperVInfo{
				HypervisorPresent:             false,
				VirtualizationFirmwareEnabled: true,
				VMMSServicePresent:            true,
				VMMSServiceStatus:             "Running",
			},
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

func TestHyperVCheckerServiceUnavailable(t *testing.T) {
	checker := &HyperVChecker{
		goos: "windows",
		inspector: mockHyperVInspector{
			info: HyperVInfo{
				HypervisorPresent:             true,
				VirtualizationFirmwareEnabled: true,
				VMMSServicePresent:            false,
				VMMSServiceStatus:             "NotFound",
			},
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

func TestHyperVCheckerServiceStopped(t *testing.T) {
	checker := &HyperVChecker{
		goos: "windows",
		inspector: mockHyperVInspector{
			info: HyperVInfo{
				HypervisorPresent:             true,
				VirtualizationFirmwareEnabled: true,
				VMMSServicePresent:            true,
				VMMSServiceStatus:             "Stopped",
			},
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

func TestHyperVCheckerInspectionError(t *testing.T) {
	checker := &HyperVChecker{
		goos: "windows",
		inspector: mockHyperVInspector{
			err: errors.New("inspection failed"),
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusSkip {
		t.Fatalf("expected SKIP, got %s", diagnostic.Status)
	}

	if diagnostic.Severity != model.SeverityWarn {
		t.Fatalf("expected WARN, got %s", diagnostic.Severity)
	}
}

func TestHyperVCheckerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := &HyperVChecker{
		goos: "windows",
	}

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
