package network

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type portListenFunc func(string, string) (net.Listener, error)

type PortChecker struct {
	listen portListenFunc
}

type portTarget struct {
	name string
	port int
}

var minikubePorts = []portTarget{
	{name: "Kubernetes API server", port: 8443},
	{name: "SSH", port: 22},
	{name: "Docker daemon", port: 2376},
}

func NewPortChecker() *PortChecker {
	return &PortChecker{
		listen: net.Listen,
	}
}

func (c *PortChecker) ID() string {
	return "NETWORK-004"
}

func (c *PortChecker) Component() string {
	return "network"
}

func (c *PortChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	listen := c.listen
	if listen == nil {
		listen = net.Listen
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Local TCP Port Availability",
		"Checks whether common Minikube TCP ports are available on the local host.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	occupied := make([]string, 0)

	for _, target := range minikubePorts {
		if err := ctx.Err(); err != nil {
			return model.Diagnostic{}, err
		}

		address := net.JoinHostPort("127.0.0.1", strconv.Itoa(target.port))

		listener, err := listen("tcp", address)
		if err != nil {
			occupied = append(occupied, fmt.Sprintf("%s (%d)", target.name, target.port))

			diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
				Description: "TCP port availability",
				Value:       fmt.Sprintf("%s: port %d is unavailable", target.name, target.port),
				Source:      "net.Listen",
			})

			continue
		}

		if closeErr := listener.Close(); closeErr != nil {
			diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
				Description: "TCP port listener cleanup",
				Value:       fmt.Sprintf("Could not release temporary listener on port %d: %s", target.port, closeErr),
				Source:      "net.Listener.Close",
			})
		}

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "TCP port availability",
			Value:       fmt.Sprintf("%s: port %d is available", target.name, target.port),
			Source:      "net.Listen",
		})
	}

	if len(occupied) > 0 {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn
		diagnostic.Remediation = "Inspect processes using the reported ports and adjust conflicting services or Minikube configuration."
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Unavailable ports",
			Value:       strings.Join(occupied, ", "),
			Source:      "net.Listen",
		})
	}

	return diagnostic, diagnostic.Validate()
}
