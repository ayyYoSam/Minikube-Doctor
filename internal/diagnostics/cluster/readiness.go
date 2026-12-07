package cluster

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type readinessCommandRunner func(context.Context, string, ...string) (string, error)

type ReadinessChecker struct {
	lookPath func(string) (string, error)
	run      readinessCommandRunner
}

func NewReadinessChecker() *ReadinessChecker {
	return &ReadinessChecker{
		lookPath: exec.LookPath,
		run:      runReadinessCommand,
	}
}

func (c *ReadinessChecker) ID() string {
	return "CLUSTER-004"
}

func (c *ReadinessChecker) Component() string {
	return "cluster"
}

func (c *ReadinessChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookup := c.lookPath
	if lookup == nil {
		lookup = exec.LookPath
	}

	runner := c.run
	if runner == nil {
		runner = runReadinessCommand
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Kubernetes API Server readiness",
		"Inspected the readiness checks exposed by the Kubernetes API Server.",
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

		return validateReadinessDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "kubectl CLI",
		Value:       path,
		Source:      "Executable lookup",
	})

	output, err := executeReadinessCheck(
		ctx,
		runner,
		path,
		"get",
		"--raw=/readyz?verbose",
	)

	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "Unable to retrieve Kubernetes API Server readiness information."
		diagnostic.Remediation = "Check API Server availability, cluster connectivity, and permissions to access the readiness endpoint."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "API Server readiness",
			Value:       commandError(err),
			Source:      "kubectl get --raw=/readyz?verbose",
		})

		return validateReadinessDiagnostic(diagnostic)
	}

	checks, failed := parseReadinessOutput(output)

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Readiness checks",
		Value:       fmt.Sprintf("%d", len(checks)),
		Source:      "Kubernetes API Server /readyz",
	})

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Failed readiness checks",
		Value:       fmt.Sprintf("%d", len(failed)),
		Source:      "Kubernetes API Server /readyz",
	})

	if len(checks) == 0 {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "The Kubernetes API Server returned no recognizable readiness checks."
		diagnostic.Remediation = "Inspect the API Server readiness endpoint and verify the Kubernetes version."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Readiness response",
			Value:       truncateClusterOutput(output, 512),
			Source:      "Kubernetes API Server /readyz",
		})

		return validateReadinessDiagnostic(diagnostic)
	}

	if len(failed) > 0 {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "One or more Kubernetes API Server readiness checks failed."
		diagnostic.Remediation = "Inspect the failed readiness checks and investigate the corresponding API Server components."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Failed checks",
			Value:       truncateClusterOutput(strings.Join(failed, "; "), 512),
			Source:      "Kubernetes API Server /readyz",
		})
	} else {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "API Server readiness",
			Value:       "All reported readiness checks passed",
			Source:      "Kubernetes API Server /readyz",
		})
	}

	return validateReadinessDiagnostic(diagnostic)
}

func parseReadinessOutput(output string) ([]string, []string) {
	var checks []string
	var failed []string

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)

		if line == "" || line == "ok" {
			continue
		}

		if strings.HasPrefix(line, "[+]") {
			check := strings.TrimSpace(strings.TrimPrefix(line, "[+]"))

			if check == "" {
				continue
			}

			checks = append(checks, check)

			if !strings.HasSuffix(strings.TrimSpace(line), " ok") {
				failed = append(failed, check)
			}

			continue
		}

		if strings.HasPrefix(line, "[-]") {
			check := strings.TrimSpace(strings.TrimPrefix(line, "[-]"))

			if check != "" {
				checks = append(checks, check)
				failed = append(failed, check)
			}
		}
	}

	return checks, failed
}

func executeReadinessCheck(
	ctx context.Context,
	runner readinessCommandRunner,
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

	return truncateClusterOutput(value, 4096), nil
}

func runReadinessCommand(
	ctx context.Context,
	executable string,
	args ...string,
) (string, error) {
	output, err := exec.CommandContext(ctx, executable, args...).CombinedOutput()
	return string(output), err
}

func validateReadinessDiagnostic(diagnostic model.Diagnostic) (model.Diagnostic, error) {
	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf(
			"validating Kubernetes readiness diagnostic: %w",
			err,
		)
	}

	return diagnostic, nil
}
