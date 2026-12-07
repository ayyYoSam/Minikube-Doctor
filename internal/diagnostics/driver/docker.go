package driver

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type dockerCommandRunner func(context.Context, string, ...string) (string, error)

type DockerChecker struct {
	lookPath func(string) (string, error)
	run      dockerCommandRunner
}

func NewDockerChecker() *DockerChecker {
	return &DockerChecker{
		lookPath: exec.LookPath,
		run:      runDockerCommand,
	}
}

func (c *DockerChecker) ID() string {
	return "DRIVER-002"
}

func (c *DockerChecker) Component() string {
	return "driver"
}

func (c *DockerChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookup := c.lookPath
	if lookup == nil {
		lookup = exec.LookPath
	}

	runner := c.run
	if runner == nil {
		runner = runDockerCommand
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Docker driver",
		"Inspected Docker CLI and daemon availability.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	path, err := lookup("docker")
	if err != nil {
		diagnostic.Status = model.StatusSkip
		diagnostic.Evidence = []model.Evidence{
			{
				Description: "Docker CLI",
				Value:       "Not found in PATH",
				Source:      "Executable lookup",
			},
		}

		return diagnostic, nil
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Docker CLI",
		Value:       path,
		Source:      "Executable lookup",
	})

	clientVersion, err := executeDockerCheck(ctx, runner, path,
		"version", "--format", "{{.Client.Version}}")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Check the Docker CLI installation and its execution permissions."
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Docker client version",
			Value:       commandError(err),
			Source:      "docker version",
		})

		return diagnostic, nil
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Docker client version",
		Value:       clientVersion,
		Source:      "docker version",
	})

	serverVersion, err := executeDockerCheck(ctx, runner, path,
		"info", "--format", "{{.ServerVersion}}")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "Docker CLI is available, but the daemon could not be reached."
		diagnostic.Remediation = "Check Docker daemon status and access permissions for the current user."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Docker daemon",
			Value:       commandError(err),
			Source:      "docker info",
		})

		return diagnostic, nil
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Docker server version",
		Value:       serverVersion,
		Source:      "docker info",
	})

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Docker daemon",
		Value:       "Accessible",
		Source:      "docker info",
	})

	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf("validating Docker diagnostic: %w", err)
	}

	return diagnostic, nil
}

func executeDockerCheck(
	ctx context.Context,
	runner dockerCommandRunner,
	executable string,
	args ...string,
) (string, error) {
	commandCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	output, err := runner(commandCtx, executable, args...)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		return "", fmt.Errorf("%s: %w", truncateCommandOutput(output, 512), err)
	}

	value := strings.TrimSpace(output)
	if value == "" {
		return "", fmt.Errorf("command returned empty output")
	}

	return truncateCommandOutput(value, 512), nil
}

func runDockerCommand(
	ctx context.Context,
	executable string,
	args ...string,
) (string, error) {
	output, err := exec.CommandContext(ctx, executable, args...).CombinedOutput()
	return string(output), err
}

func commandError(err error) string {
	return truncateCommandOutput(err.Error(), 512)
}

func truncateCommandOutput(value string, limit int) string {
	value = strings.TrimSpace(value)

	if len(value) <= limit {
		return value
	}

	return value[:limit] + "..."
}
