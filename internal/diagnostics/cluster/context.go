package cluster

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/ayyYoSam/minikube-doctor/internal/model"
)

type contextCommandRunner func(context.Context, string, ...string) (string, error)

type ContextChecker struct {
	lookPath func(string) (string, error)
	run      contextCommandRunner
}

func NewContextChecker() *ContextChecker {
	return &ContextChecker{
		lookPath: exec.LookPath,
		run:      runContextCommand,
	}
}

func (c *ContextChecker) ID() string {
	return "CLUSTER-005"
}

func (c *ContextChecker) Component() string {
	return "cluster"
}

type kubeconfigView struct {
	CurrentContext string `json:"current-context"`

	Contexts []struct {
		Name    string `json:"name"`
		Context struct {
			Cluster   string `json:"cluster"`
			Namespace string `json:"namespace"`
		} `json:"context"`
	} `json:"contexts"`

	Clusters []struct {
		Name    string `json:"name"`
		Cluster struct {
			Server string `json:"server"`
		} `json:"cluster"`
	} `json:"clusters"`
}

func (c *ContextChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookPath := c.lookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}

	run := c.run
	if run == nil {
		run = runContextCommand
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Kubernetes Context",
		"Checks the active Kubernetes context, associated cluster and default namespace.",
		c.Component(),
		model.SeverityWarn,
		model.StatusFail,
	)

	if _, err := lookPath("kubectl"); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			diagnostic.Status = model.StatusSkip
			diagnostic.Severity = model.SeverityInfo
			diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
				Description: "kubectl availability",
				Value:       "kubectl was not found in PATH",
				Source:      "exec.LookPath",
			})
			return diagnostic, validateContextDiagnostic(diagnostic)
		}

		return model.Diagnostic{}, fmt.Errorf("locate kubectl: %w", err)
	}

	output, err := executeContextCheck(ctx, run)
	if err != nil {
		if ctx.Err() != nil {
			return model.Diagnostic{}, ctx.Err()
		}

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Kubeconfig inspection",
			Value:       commandError(err),
			Source:      "kubectl config view --minify -o json",
		})
		diagnostic.Remediation = "Check your kubeconfig file and ensure a valid Kubernetes context is configured."
		return diagnostic, validateContextDiagnostic(diagnostic)
	}

	var config kubeconfigView
	if err := json.Unmarshal([]byte(output), &config); err != nil {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Kubeconfig parsing",
			Value:       fmt.Sprintf("Unable to parse kubectl output: %s", err),
			Source:      "kubectl config view --minify -o json",
		})
		diagnostic.Remediation = "Check whether your kubeconfig is valid and can be read by kubectl."
		return diagnostic, validateContextDiagnostic(diagnostic)
	}

	if strings.TrimSpace(config.CurrentContext) == "" {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Active context",
			Value:       "No current Kubernetes context is configured",
			Source:      "kubeconfig",
		})
		diagnostic.Remediation = "Configure a context with kubectl config use-context."
		return diagnostic, validateContextDiagnostic(diagnostic)
	}

	var activeContext *struct {
		Name    string `json:"name"`
		Context struct {
			Cluster   string `json:"cluster"`
			Namespace string `json:"namespace"`
		} `json:"context"`
	}

	for i := range config.Contexts {
		if config.Contexts[i].Name == config.CurrentContext {
			activeContext = &config.Contexts[i]
			break
		}
	}

	if activeContext == nil {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Active context",
			Value:       config.CurrentContext,
			Source:      "kubeconfig",
		})
		diagnostic.Remediation = "Verify that the active context exists in your kubeconfig."
		return diagnostic, validateContextDiagnostic(diagnostic)
	}

	clusterName := strings.TrimSpace(activeContext.Context.Cluster)
	if clusterName == "" {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Associated cluster",
			Value:       "The active context does not reference a cluster",
			Source:      "kubeconfig",
		})
		diagnostic.Remediation = "Update the active context to reference a valid cluster."
		return diagnostic, validateContextDiagnostic(diagnostic)
	}

	clusterFound := false
	for _, cluster := range config.Clusters {
		if cluster.Name == clusterName {
			clusterFound = true
			break
		}
	}

	if !clusterFound {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Associated cluster",
			Value:       fmt.Sprintf("Cluster %q was not found in the minified kubeconfig", clusterName),
			Source:      "kubeconfig",
		})
		diagnostic.Remediation = "Verify the cluster entry referenced by the active context."
		return diagnostic, validateContextDiagnostic(diagnostic)
	}

	namespace := strings.TrimSpace(activeContext.Context.Namespace)
	if namespace == "" {
		namespace = "default"
	}

	diagnostic.Status = model.StatusPass
	diagnostic.Severity = model.SeverityInfo
	diagnostic.Evidence = append(diagnostic.Evidence,
		model.Evidence{
			Description: "Active context",
			Value:       config.CurrentContext,
			Source:      "kubeconfig",
		},
		model.Evidence{
			Description: "Associated cluster",
			Value:       clusterName,
			Source:      "kubeconfig",
		},
		model.Evidence{
			Description: "Default namespace",
			Value:       namespace,
			Source:      "kubeconfig",
		},
	)

	return diagnostic, validateContextDiagnostic(diagnostic)
}

func executeContextCheck(
	ctx context.Context,
	run contextCommandRunner,
) (string, error) {
	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return run(checkCtx, "kubectl", "config", "view", "--minify", "-o", "json")
}

func runContextCommand(
	ctx context.Context,
	name string,
	args ...string,
) (string, error) {
	output, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}

	return string(output), nil
}

func validateContextDiagnostic(diagnostic model.Diagnostic) error {
	return diagnostic.Validate()
}
