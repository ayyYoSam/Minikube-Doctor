package network

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

const (
	dnsCheckTarget  = "registry.k8s.io"
	dnsCheckTimeout = 5 * time.Second
)

type dnsLookupFunc func(context.Context, string) ([]string, error)

type DNSChecker struct {
	lookupHost dnsLookupFunc
}

func NewDNSChecker() *DNSChecker {
	return &DNSChecker{
		lookupHost: net.DefaultResolver.LookupHost,
	}
}

func (c *DNSChecker) ID() string {
	return "NETWORK-001"
}

func (c *DNSChecker) Component() string {
	return "network"
}

func (c *DNSChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookupHost := c.lookupHost
	if lookupHost == nil {
		lookupHost = net.DefaultResolver.LookupHost
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"DNS Resolution",
		"Checks whether the environment can resolve the Kubernetes image registry hostname.",
		c.Component(),
		model.SeverityWarn,
		model.StatusFail,
	)

	checkCtx, cancel := context.WithTimeout(ctx, dnsCheckTimeout)
	defer cancel()

	addresses, err := lookupHost(checkCtx, dnsCheckTarget)
	if err != nil {
		if ctx.Err() != nil {
			return model.Diagnostic{}, ctx.Err()
		}

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "DNS lookup",
			Value:       truncateDNSError(err.Error(), 512),
			Source:      "net.DefaultResolver.LookupHost",
		})

		diagnostic.Remediation = "Check your DNS configuration, network connectivity and configured DNS servers."

		return diagnostic, validateDNSDiagnostic(diagnostic)
	}

	if len(addresses) == 0 {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "DNS lookup",
			Value:       "DNS lookup returned no IP addresses",
			Source:      "net.DefaultResolver.LookupHost",
		})

		diagnostic.Remediation = "Verify that your configured DNS servers can resolve external hostnames."

		return diagnostic, validateDNSDiagnostic(diagnostic)
	}

	diagnostic.Status = model.StatusPass
	diagnostic.Severity = model.SeverityInfo

	diagnostic.Evidence = append(diagnostic.Evidence,
		model.Evidence{
			Description: "Resolved hostname",
			Value:       dnsCheckTarget,
			Source:      "net.DefaultResolver.LookupHost",
		},
		model.Evidence{
			Description: "Resolved addresses",
			Value:       strings.Join(addresses, ", "),
			Source:      "DNS response",
		},
	)

	return diagnostic, validateDNSDiagnostic(diagnostic)
}

func validateDNSDiagnostic(diagnostic model.Diagnostic) error {
	return diagnostic.Validate()
}

func truncateDNSError(value string, limit int) string {
	value = strings.TrimSpace(value)

	if len(value) <= limit {
		return value
	}

	return value[:limit] + "..."
}

var _ = errors.Is
var _ = fmt.Errorf
