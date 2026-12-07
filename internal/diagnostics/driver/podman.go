package driver

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type PodmanChecker struct {
	lookPath func(string) (string, error)
	run      dockerCommandRunner
}

func NewPodmanChecker() *PodmanChecker {
	return &PodmanChecker{
		lookPath: exec.LookPath,
		run:      runDockerCommand,
	}
}

func (c *PodmanChecker) ID() string {
	return "DRIVER-003"
}

func (c *PodmanChecker) Component() string {
	return "driver"
}

func (c *PodmanChecker) Check(ctx context.Context) (model.Diagnostic, error) {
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
		"Podman driver",
		"Inspected Podman CLI and container runtime availability.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	path, err := lookup("podman")
	if err != nil {
		diagnostic.Status = model.StatusSkip
		diagnostic.Evidence = []model.Evidence{
			{
				Description: "Podman CLI",
				Value:       "Not found in PATH",
				Source:      "Executable lookup",
			},
		}

		return diagnostic, nil
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Podman CLI",
		Value:       path,
		Source:      "Executable lookup",
	})

	clientVersion, err := executeDockerCheck(
		ctx,
		runner,
		path,
		"version",
		"--format",
		"{{.Client.Version}}",
	)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Check the Podman installation and executable permissions."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Podman client version",
			Value:       commandError(err),
			Source:      "podman version",
		})

		return diagnostic, nil
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Podman client version",
		Value:       clientVersion,
		Source:      "podman version",
	})

	serverVersion, err := executeDockerCheck(
		ctx,
		runner,
		path,
		"info",
		"--format",
		"{{.Host.RemoteSocket.Path}}",
	)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		// Podman may operate locally without a daemon.
		// A failed remote socket lookup must not be interpreted
		// as a failed local runtime.
		diagnostic.Status = model.StatusPass
		diagnostic.Description = "Podman CLI is available, but runtime information could not be retrieved."
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Podman runtime information",
			Value:       commandError(err),
			Source:      "podman info",
		})

		return diagnostic, nil
	}

	if strings.TrimSpace(serverVersion) == "" {
		serverVersion = "Not exposed by this Podman configuration"
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Podman remote socket",
		Value:       serverVersion,
		Source:      "podman info",
	})

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Podman runtime",
		Value:       "Information available",
		Source:      "podman info",
	})

	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf("validating Podman diagnostic: %w", err)
	}

	return diagnostic, nil
}

var errPodmanRuntimeUnavailable = errors.New("Podman runtime information unavailable")
