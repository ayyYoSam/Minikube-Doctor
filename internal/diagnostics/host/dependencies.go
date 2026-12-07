package host

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type commandRunner func(context.Context, string, ...string) (string, error)

type DependencyChecker struct {
	lookPath func(string) (string, error)
	run      commandRunner
}

type dependency struct {
	name string
	args []string
}

var hostDependencies = []dependency{
	{name: "minikube", args: []string{"version", "--short"}},
	{name: "kubectl", args: []string{"version", "--client=true"}},
	{name: "docker", args: []string{"--version"}},
	{name: "podman", args: []string{"--version"}},
}

func NewDependencyChecker() *DependencyChecker {
	return &DependencyChecker{
		lookPath: exec.LookPath,
		run:      runCommand,
	}
}

func (c *DependencyChecker) ID() string {
	return "HOST-003"
}

func (c *DependencyChecker) Component() string {
	return "host"
}

func (c *DependencyChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookup := c.lookPath
	if lookup == nil {
		lookup = exec.LookPath
	}

	runner := c.run
	if runner == nil {
		runner = runCommand
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"CLI dependencies",
		"Inspected the availability of common Minikube-related command-line tools.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	for _, item := range hostDependencies {
		if err := ctx.Err(); err != nil {
			return model.Diagnostic{}, err
		}

		path, err := lookup(item.name)
		if err != nil {
			diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
				Description: item.name,
				Value:       "Not found in PATH",
				Source:      "Executable lookup",
			})
			continue
		}

		commandCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		output, versionErr := runner(commandCtx, path, item.args...)
		cancel()

		value := path
		if versionErr == nil {
			version := strings.TrimSpace(output)
			if version != "" {
				value = fmt.Sprintf("%s (%s)", path, truncateOutput(version, 256))
			}
		} else {
			if ctx.Err() != nil {
				return model.Diagnostic{}, ctx.Err()
			}

			value = fmt.Sprintf("%s (version unavailable)", path)
		}

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: item.name,
			Value:       value,
			Source:      "PATH and version command",
		})
	}

	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf("validating dependency diagnostic: %w", err)
	}

	return diagnostic, nil
}

func runCommand(ctx context.Context, executable string, args ...string) (string, error) {
	output, err := exec.CommandContext(ctx, executable, args...).CombinedOutput()
	return string(output), err
}

func truncateOutput(value string, limit int) string {
	if len(value) <= limit {
		return value
	}

	return value[:limit] + "..."
}
