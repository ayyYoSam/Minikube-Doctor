package driver

import (
	"context"
	"errors"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type mockKVMInspector struct {
	info KVMInfo
	err  error
}

func (m mockKVMInspector) Inspect(context.Context) (KVMInfo, error) {
	return m.info, m.err
}

func TestKVMCheckerIdentity(t *testing.T) {
	checker := NewKVMChecker()

	if checker.ID() != "DRIVER-004" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "driver" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestKVMCheckerSuccess(t *testing.T) {
	checker := &KVMChecker{
		goos: "linux",
		inspector: mockKVMInspector{
			info: KVMInfo{
				Architecture:      "amd64",
				CPUVirtualization: true,
				DeviceExists:      true,
				DeviceAccessible:  true,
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

func TestKVMCheckerUnsupportedPlatform(t *testing.T) {
	checker := &KVMChecker{
		goos: "windows",
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusSkip {
		t.Fatalf("expected SKIP, got %s", diagnostic.Status)
	}
}

func TestKVMCheckerMissingVirtualization(t *testing.T) {
	checker := &KVMChecker{
		goos: "linux",
		inspector: mockKVMInspector{
			info: KVMInfo{
				Architecture:      "amd64",
				CPUVirtualization: false,
				DeviceExists:      false,
				DeviceAccessible:  false,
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

	if diagnostic.Remediation == "" {
		t.Fatal("expected remediation guidance")
	}
}

func TestKVMCheckerMissingDevice(t *testing.T) {
	checker := &KVMChecker{
		goos: "linux",
		inspector: mockKVMInspector{
			info: KVMInfo{
				Architecture:      "amd64",
				CPUVirtualization: true,
				DeviceExists:      false,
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

func TestKVMCheckerPermissionDenied(t *testing.T) {
	checker := &KVMChecker{
		goos: "linux",
		inspector: mockKVMInspector{
			info: KVMInfo{
				Architecture:      "amd64",
				CPUVirtualization: true,
				DeviceExists:      true,
				DeviceAccessible:  false,
				Details:           "permission denied",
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

func TestKVMCheckerInspectorError(t *testing.T) {
	checker := &KVMChecker{
		goos: "linux",
		inspector: mockKVMInspector{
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

func TestDetectVirtualizationFlags(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "Intel VT-x",
			input: "flags : fpu sse sse2 vmx avx",
			want:  true,
		},
		{
			name:  "AMD-V",
			input: "flags : fpu sse sse2 svm avx",
			want:  true,
		},
		{
			name:  "No virtualization",
			input: "flags : fpu sse sse2 avx",
			want:  false,
		},
		{
			name:  "Empty input",
			input: "",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := detectVirtualizationFlags([]byte(tt.input))
			if got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
