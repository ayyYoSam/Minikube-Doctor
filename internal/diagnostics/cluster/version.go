package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type versionCommandRunner func(context.Context, string, ...string) (string, error)

type VersionChecker struct {
	lookPath func(string) (string, error)
	run      versionCommandRunner
}

type kubernetesVersionResponse struct {
	ClientVersion kubernetesVersion `json:"clientVersion"`
	ServerVersion kubernetesVersion `json:"serverVersion"`
}

type kubernetesVersion struct {
	Major        string `json:"major"`
	Minor        string `json:"minor"`
	GitVersion   string `json:"gitVersion"`
	GitCommit    string `json:"gitCommit"`
	GitTreeState string `json:"gitTreeState"`
	BuildDate    string `json:"buildDate"`
	GoVersion    string `json:"goVersion"`
	Compiler     string `json:"compiler"`
	Platform     string `json:"platform"`
}

func NewVersionChecker() *VersionChecker {
	return &VersionChecker{
		lookPath: exec.LookPath,
		run:      runVersionCommand,
	}
}

func (c *VersionChecker) ID() string {
	return "CLUSTER-003"
}

func (c *VersionChecker) Component() string {
	return "cluster"
}

func (c *VersionChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookup := c.lookPath
	if lookup == nil {
		lookup = exec.LookPath
	}

	runner := c.run
	if runner == nil {
		runner = runVersionCommand
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Kubernetes version",
		"Inspected the Kubernetes client and API Server versions.",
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

		return validateVersionDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "kubectl CLI",
		Value:       path,
		Source:      "Executable lookup",
	})

	output, err := executeVersionCheck(ctx, runner, path, "version", "-o", "json")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "Unable to retrieve Kubernetes version information."
		diagnostic.Remediation = "Check the active Kubernetes context, API Server availability, and kubectl configuration."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Version query",
			Value:       commandError(err),
			Source:      "kubectl version -o json",
		})

		return validateVersionDiagnostic(diagnostic)
	}

	var versions kubernetesVersionResponse

	if err := json.Unmarshal([]byte(output), &versions); err != nil {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "Kubernetes returned version information in an invalid format."
		diagnostic.Remediation = "Check the kubectl version and the Kubernetes API response."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Version response",
			Value:       commandError(err),
			Source:      "kubectl version -o json",
		})

		return validateVersionDiagnostic(diagnostic)
	}

	clientVersion := strings.TrimSpace(versions.ClientVersion.GitVersion)

	if clientVersion == "" {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "Unable to identify the installed Kubernetes client version."
		diagnostic.Remediation = "Check the kubectl installation and version command output."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Client version",
			Value:       "Not reported",
			Source:      "kubectl version -o json",
		})

		return validateVersionDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Kubernetes client version",
		Value:       clientVersion,
		Source:      "kubectl version -o json",
	})

	serverVersion := strings.TrimSpace(versions.ServerVersion.GitVersion)

	if serverVersion == "" {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "The Kubernetes client version was identified, but the API Server version could not be retrieved."
		diagnostic.Remediation = "Check cluster availability, the active Kubernetes context, and API Server connectivity."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Kubernetes server version",
			Value:       "Not reported",
			Source:      "kubectl version -o json",
		})

		return validateVersionDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Kubernetes server version",
		Value:       serverVersion,
		Source:      "kubectl version -o json",
	})

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Kubernetes server platform",
		Value:       strings.TrimSpace(versions.ServerVersion.Platform),
		Source:      "Kubernetes API",
	})

	return validateVersionDiagnostic(diagnostic)
}

func executeVersionCheck(
	ctx context.Context,
	runner versionCommandRunner,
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

		return "", fmt.Errorf("%s: %w", truncateVersionOutput(output, 512), err)
	}

	value := strings.TrimSpace(output)
	if value == "" {
		return "", fmt.Errorf("command returned empty output")
	}

	return value, nil
}

func runVersionCommand(
	ctx context.Context,
	executable string,
	args ...string,
) (string, error) {
	output, err := exec.CommandContext(ctx, executable, args...).CombinedOutput()
	return string(output), err
}

func validateVersionDiagnostic(diagnostic model.Diagnostic) (model.Diagnostic, error) {
	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf(
			"validating Kubernetes version diagnostic: %w",
			err,
		)
	}

	return diagnostic, nil
}

func truncateVersionOutput(value string, limit int) string {
	value = strings.TrimSpace(value)

	if len(value) <= limit {
		return value
	}

	return value[:limit] + "..."
}
