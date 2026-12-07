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

type nodeCommandRunner func(context.Context, string, ...string) (string, error)

type NodesChecker struct {
	lookPath func(string) (string, error)
	run      nodeCommandRunner
}

type nodeList struct {
	Items []nodeItem `json:"items"`
}

type nodeItem struct {
	Metadata nodeMetadata `json:"metadata"`
	Status   nodeStatus   `json:"status"`
}

type nodeMetadata struct {
	Name string `json:"name"`
}

type nodeStatus struct {
	Conditions []nodeCondition `json:"conditions"`
}

type nodeCondition struct {
	Type   string `json:"type"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

func NewNodesChecker() *NodesChecker {
	return &NodesChecker{
		lookPath: exec.LookPath,
		run:      runNodesCommand,
	}
}

func (c *NodesChecker) ID() string {
	return "CLUSTER-002"
}

func (c *NodesChecker) Component() string {
	return "cluster"
}

func (c *NodesChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookup := c.lookPath
	if lookup == nil {
		lookup = exec.LookPath
	}

	runner := c.run
	if runner == nil {
		runner = runNodesCommand
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Kubernetes nodes",
		"Inspected the readiness conditions of nodes registered in the Kubernetes cluster.",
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

		return validateNodesDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "kubectl CLI",
		Value:       path,
		Source:      "Executable lookup",
	})

	output, err := executeNodesCheck(ctx, runner, path, "get", "nodes", "-o", "json")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Diagnostic{}, ctxErr
		}

		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "Unable to retrieve Kubernetes node information."
		diagnostic.Remediation = "Check cluster connectivity and ensure the current Kubernetes identity has permission to list nodes."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Node query",
			Value:       commandError(err),
			Source:      "kubectl get nodes",
		})

		return validateNodesDiagnostic(diagnostic)
	}

	var nodes nodeList
	if err := json.Unmarshal([]byte(output), &nodes); err != nil {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "Kubernetes returned node information in an invalid format."
		diagnostic.Remediation = "Check the kubectl version and the Kubernetes API response."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Node response",
			Value:       commandError(err),
			Source:      "kubectl get nodes -o json",
		})

		return validateNodesDiagnostic(diagnostic)
	}

	if len(nodes.Items) == 0 {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "The Kubernetes cluster does not contain any registered nodes."
		diagnostic.Remediation = "Check cluster provisioning and node registration."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Registered nodes",
			Value:       "No nodes found",
			Source:      "Kubernetes API",
		})

		return validateNodesDiagnostic(diagnostic)
	}

	readyCount := 0
	unhealthyNodes := make([]string, 0)

	for _, node := range nodes.Items {
		if err := ctx.Err(); err != nil {
			return model.Diagnostic{}, err
		}

		name := strings.TrimSpace(node.Metadata.Name)
		if name == "" {
			name = "unnamed-node"
		}

		ready, found := nodeReadyCondition(node.Status.Conditions)

		switch {
		case !found:
			unhealthyNodes = append(unhealthyNodes, name+": Ready condition missing")
		case ready:
			readyCount++
		default:
			unhealthyNodes = append(unhealthyNodes, name+": NotReady")
		}
	}

	total := len(nodes.Items)

	diagnostic.Evidence = append(diagnostic.Evidence,
		model.Evidence{
			Description: "Total nodes",
			Value:       fmt.Sprintf("%d", total),
			Source:      "Kubernetes API",
		},
		model.Evidence{
			Description: "Ready nodes",
			Value:       fmt.Sprintf("%d/%d", readyCount, total),
			Source:      "Node Ready conditions",
		},
	)

	if len(unhealthyNodes) > 0 {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Description = "One or more Kubernetes nodes are not reporting a healthy Ready condition."
		diagnostic.Remediation = "Inspect the affected nodes using kubectl describe node and investigate kubelet, runtime, and resource availability."

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Unhealthy nodes",
			Value:       strings.Join(unhealthyNodes, "; "),
			Source:      "Node Ready conditions",
		})
	} else {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Node health",
			Value:       "All registered nodes are Ready",
			Source:      "Node Ready conditions",
		})
	}

	return validateNodesDiagnostic(diagnostic)
}

func nodeReadyCondition(conditions []nodeCondition) (bool, bool) {
	for _, condition := range conditions {
		if condition.Type != "Ready" {
			continue
		}

		return condition.Status == "True", true
	}

	return false, false
}

func executeNodesCheck(
	ctx context.Context,
	runner nodeCommandRunner,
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

func runNodesCommand(
	ctx context.Context,
	executable string,
	args ...string,
) (string, error) {
	output, err := exec.CommandContext(ctx, executable, args...).CombinedOutput()
	return string(output), err
}

func validateNodesDiagnostic(diagnostic model.Diagnostic) (model.Diagnostic, error) {
	if err := diagnostic.Validate(); err != nil {
		return model.Diagnostic{}, fmt.Errorf(
			"validating Kubernetes nodes diagnostic: %w",
			err,
		)
	}

	return diagnostic, nil
}
