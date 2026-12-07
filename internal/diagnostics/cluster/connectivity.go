package cluster

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type clusterCommandRunner func(context.Context, string, ...string) (string, error)

type ConnectivityChecker struct {
	lookPath func(string) (string, error)
	run      clusterCommandRunner
}

func NewConnectivityChecker() *ConnectivityChecker {
	return &ConnectivityChecker{
		lookPath: exec.LookPath,
		run:      runClusterCommand,
	}
}

func (c *ConnectivityChecker) ID() string {
	return "CLUSTER-001"
}

func (c *ConnectivityChecker) Component() string {
	return "cluster"
}

func (c *ConnectivityChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookup := c.lookPath
	if lookup == nil {
		lookup = exec.LookPath
	}

	runner := c.run
	if runner == nil {
		runner = runClusterCommand
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Kubernetes connectivity",
		"Inspected kubectl availability and connectivity to the Kubernetes API Server.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	path, err := lookup("kubectl")
	if err != nil {
		diagnostic.Status = model.StatusSkip
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "kubectl CLI",
			Value:       "Not found in PATH",
			Source:      "Executable lookup",
		})

		return validateConnectivityDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "kubectl CLI",
		Value:       path,
		Source:      "Executable lookup",
	})

	output, err := executeClusterCheck(ctx, runner, path, "cluster-info")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "The kubectl CLI is available, but the Kubernetes API Server could not be reached."
		diagnostic.Remediation = "Check the active Kubernetes context, cluster availability, network connectivity, and API Server configuration."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Kubernetes API Server",
			Value:       commandError(err),
			Source:      "kubectl cluster-info",
		})

		return validateConnectivityDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Kubernetes API Server",
		Value:       output,
		Source:      "kubectl cluster-info",
	})

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Cluster connectivity",
		Value:       "Accessible",
		Source:      "kubectl cluster-info",
	})

	return validateConnectivityDiagnostic(diagnostic)
}

func executeClusterCheck(
	ctx context.Context,
	runner clusterCommandRunner,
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

		return "", fmt.Errorf("%s: %w", truncateClusterOutput(output, 512), err)
	}

	value := strings.TrimSpace(output)
	if value == "" {
		return "", fmt.Errorf("command returned empty output")
	}

	return truncateClusterOutput(value, 512), nil
}

func runClusterCommand(
	ctx context.Context,
	executable string,
	args ...string,
) (string, error) {
	output, err := exec.CommandContext(ctx, executable, args...).CombinedOutput()
	return string(output), err
}

func validateConnectivityDiagnostic(
	diagnostic model.Diagnostic,
) (model.Diagnostic, error) {
	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf(
			"validating Kubernetes connectivity diagnostic: %w",
			err,
		)
	}

	return diagnostic, nil
}

func truncateClusterOutput(value string, limit int) string {
	value = strings.TrimSpace(value)

	if len(value) <= limit {
		return value
	}

	return value[:limit] + "..."
}

func commandError(err error) string {
	return truncateClusterOutput(err.Error(), 512)
}
