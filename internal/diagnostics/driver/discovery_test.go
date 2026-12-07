package driver

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

func TestDiscoveryCheckerIdentity(t *testing.T) {
	checker := NewDiscoveryChecker()

	if checker.ID() != "DRIVER-001" {
		t.Fatalf("unexpected ID: %s", checker.ID())
	}

	if checker.Component() != "driver" {
		t.Fatalf("unexpected component: %s", checker.Component())
	}
}

func TestDiscoveryCheckerFindsExecutables(t *testing.T) {
	checker := &DiscoveryChecker{
		goos: "windows",
		lookPath: func(name string) (string, error) {
			switch name {
			case "docker":
				return `C:\Tools\docker.exe`, nil
			case "podman":
				return "", errors.New("not found")
			case "powershell.exe":
				return `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`, nil
			case "VBoxManage":
				return "", errors.New("not found")
			default:
				return "", errors.New("unexpected executable")
			}
		},
		stat: os.Stat,
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if diagnostic.Status != model.StatusPass {
		t.Fatalf("expected PASS, got %s", diagnostic.Status)
	}

	if len(diagnostic.Evidence) != len(supportedDrivers) {
		t.Fatalf(
			"expected %d evidence entries, got %d",
			len(supportedDrivers),
			len(diagnostic.Evidence),
		)
	}

	for _, evidence := range diagnostic.Evidence {
		if evidence.Description == "Docker" &&
			!strings.Contains(evidence.Value, "Detected:") {
			t.Errorf("expected Docker to be detected, got %q", evidence.Value)
		}

		if evidence.Description == "KVM" &&
			evidence.Value != "Not applicable on windows" {
			t.Errorf("expected KVM to be not applicable, got %q", evidence.Value)
		}
	}
}

func TestDiscoveryCheckerKVMResource(t *testing.T) {
	directory := t.TempDir()
	devicePath := filepath.Join(directory, "kvm")
	if err := os.WriteFile(devicePath, nil, 0600); err != nil {
		t.Fatal(err)
	}

	checker := &DiscoveryChecker{
		goos:     "linux",
		lookPath: func(string) (string, error) { return "", errors.New("not found") },
		stat:     os.Stat,
	}

	originalDrivers := supportedDrivers
	t.Cleanup(func() {
		supportedDrivers = originalDrivers
	})

	supportedDrivers = []driverDefinition{
		{
			name:        "KVM",
			description: "Test KVM device",
			platforms:   []string{"linux"},
			resource:    devicePath,
		},
	}

	diagnostic, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(diagnostic.Evidence) != 1 {
		t.Fatalf("expected one evidence entry, got %d", len(diagnostic.Evidence))
	}

	if !strings.Contains(diagnostic.Evidence[0].Value, "not a device") {
		t.Fatalf("expected regular file to be rejected as device, got %q",
			diagnostic.Evidence[0].Value)
	}
}

func TestSupportsPlatform(t *testing.T) {
	tests := []struct {
		name      string
		platforms []string
		goos      string
		expected  bool
	}{
		{
			name:      "supported platform",
			platforms: []string{"linux", "darwin"},
			goos:      "linux",
			expected:  true,
		},
		{
			name:      "unsupported platform",
			platforms: []string{"linux"},
			goos:      "windows",
			expected:  false,
		},
		{
			name:      "case insensitive",
			platforms: []string{"Linux"},
			goos:      "linux",
			expected:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := supportsPlatform(test.platforms, test.goos)
			if got != test.expected {
				t.Fatalf("expected %t, got %t", test.expected, got)
			}
		})
	}
}

func TestDiscoveryCheckerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := NewDiscoveryChecker()

	_, err := checker.Check(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
