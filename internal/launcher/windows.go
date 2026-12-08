//go:build windows

package launcher

import (
	"fmt"
	"os/exec"
	"strings"
)

type windowsLauncher struct{}

func newPlatformLauncher() Launcher {
	return &windowsLauncher{}
}

func (l *windowsLauncher) Open(executable string, args ...string) error {
	if strings.TrimSpace(executable) == "" {
		return ErrEmptyExecutable
	}

	commandArgs := []string{
		"/c",
		"start",
		"Minikube Doctor",
		"cmd.exe",
		"/k",
		executable,
	}
	commandArgs = append(commandArgs, args...)

	cmd := exec.Command("cmd.exe", commandArgs...)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("open Windows terminal: %w", err)
	}

	return nil
}
