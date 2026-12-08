package network

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type environmentLookupFunc func(string) (string, bool)

type ProxyChecker struct {
	lookupEnv environmentLookupFunc
}

func NewProxyChecker() *ProxyChecker {
	return &ProxyChecker{
		lookupEnv: os.LookupEnv,
	}
}

func (c *ProxyChecker) ID() string {
	return "NETWORK-002"
}

func (c *ProxyChecker) Component() string {
	return "network"
}

func (c *ProxyChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return model.Diagnostic{}, err
	}

	lookupEnv := c.lookupEnv
	if lookupEnv == nil {
		lookupEnv = os.LookupEnv
	}

	diagnostic := model.NewDiagnostic(
		c.ID(),
		"Proxy Configuration",
		"Checks HTTP and HTTPS proxy environment variables for valid configuration.",
		c.Component(),
		model.SeverityInfo,
		model.StatusPass,
	)

	proxyVariables := []string{
		"HTTP_PROXY",
		"HTTPS_PROXY",
		"ALL_PROXY",
		"http_proxy",
		"https_proxy",
		"all_proxy",
	}

	configured := 0
	invalid := make([]string, 0)

	for _, variable := range proxyVariables {
		value, exists := lookupEnv(variable)
		if !exists || strings.TrimSpace(value) == "" {
			continue
		}

		configured++

		if err := validateProxyURL(value); err != nil {
			invalid = append(invalid, variable)
			continue
		}

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Configured proxy",
			Value:       fmt.Sprintf("%s is configured with a valid URL", variable),
			Source:      "environment",
		})
	}

	if configured == 0 {
		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Proxy configuration",
			Value:       "No HTTP, HTTPS or ALL proxy environment variables are configured",
			Source:      "environment",
		})

		return diagnostic, validateProxyDiagnostic(diagnostic)
	}

	if len(invalid) > 0 {
		diagnostic.Status = model.StatusFail
		diagnostic.Severity = model.SeverityWarn

		diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
			Description: "Invalid proxy configuration",
			Value:       strings.Join(invalid, ", "),
			Source:      "environment",
		})

		diagnostic.Remediation = "Verify that configured proxy variables contain valid URLs with a supported scheme and hostname."

		return diagnostic, validateProxyDiagnostic(diagnostic)
	}

	diagnostic.Evidence = append(diagnostic.Evidence, model.Evidence{
		Description: "Proxy configuration",
		Value:       fmt.Sprintf("%d proxy environment variable(s) configured", configured),
		Source:      "environment",
	})

	return diagnostic, validateProxyDiagnostic(diagnostic)
}

func validateProxyURL(value string) error {
	value = strings.TrimSpace(value)

	parsed, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("parse proxy URL: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" && parsed.Scheme != "socks5" && parsed.Scheme != "socks5h" {
		return fmt.Errorf("unsupported proxy scheme")
	}

	if parsed.Hostname() == "" {
		return fmt.Errorf("proxy hostname is missing")
	}

	return nil
}

func validateProxyDiagnostic(diagnostic model.Diagnostic) error {
	return diagnostic.Validate()
}
