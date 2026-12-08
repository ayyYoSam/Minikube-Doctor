package network

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

const (
	registryURL     = "https://registry.k8s.io/v2/"
	registryTimeout = 10 * time.Second
)

type registryHTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

type RegistryConnectivityChecker struct {
	client registryHTTPClient
}

func NewRegistryConnectivityChecker() *RegistryConnectivityChecker {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	return &RegistryConnectivityChecker{
		client: &http.Client{
			Transport: transport,
			Timeout:   registryTimeout,
			CheckRedirect: func(
				req *http.Request,
				via []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *RegistryConnectivityChecker) ID() string {
	return "NETWORK-003"
}

func (c *RegistryConnectivityChecker) Component() string {
	return "network"
}

func (c *RegistryConnectivityChecker) Check(
	ctx context.Context,
) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	client := c.client
	if client == nil {
		client = NewRegistryConnectivityChecker().client
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Registry Connectivity",
		"Checks HTTPS connectivity to the Kubernetes image registry.",
		c.Component(),
		model.SeverityWarn,
		model.StatusFail,
	)

	checkCtx, cancel := context.WithTimeout(ctx, registryTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(
		checkCtx,
		http.MethodGet,
		registryURL,
		nil,
	)
	if err != nil {
		return model.Diagnostic{}, fmt.Errorf("create registry request: %w", err)
	}

	response, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return model.Diagnostic{}, ctx.Err()
		}

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Registry connection",
			Value:       classifyRegistryError(err),
			Source:      "HTTPS request",
		})

		diagnostic.Remediation = "Check DNS resolution, proxy settings, firewall rules and outbound HTTPS connectivity."

		return diagnostic, validateRegistryDiagnostic(diagnostic)
	}
	defer response.Body.Close()

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Registry endpoint",
		Value:       registryURL,
		Source:      "HTTPS request",
	})

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "HTTP response",
		Value:       fmt.Sprintf("HTTP %d %s", response.StatusCode, http.StatusText(response.StatusCode)),
		Source:      "HTTPS response",
	})

	if response.StatusCode >= http.StatusInternalServerError {
		diagnostic.Remediation = "The registry returned a server error. Retry later and check whether the registry is experiencing an outage."
		return diagnostic, validateRegistryDiagnostic(diagnostic)
	}

	// The Docker Registry API commonly returns 401 without authentication.
	// This still confirms that the HTTPS endpoint is reachable.
	diagnostic.Status = model.StatusPass
	diagnostic.Severity = model.SeverityInfo

	return diagnostic, validateRegistryDiagnostic(diagnostic)
}

func classifyRegistryError(err error) string {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return "DNS resolution failed: " + truncateDNSError(dnsErr.Error(), 256)
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "Connection timed out"
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return "Connection deadline exceeded"
	}

	return truncateDNSError(strings.TrimSpace(err.Error()), 512)
}

func validateRegistryDiagnostic(diagnostic model.Diagnostic) error {
	return diagnostic.Validate()
}
