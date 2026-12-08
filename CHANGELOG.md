# Changelog

All notable changes to Minikube Doctor are documented in this file.

## [0.1.1] - 2026-12-08

### Added
- Added a Makefile with build, test, lint, formatting, and development targets.
- Added Docker support with a multi-stage Dockerfile.
- Added a `.dockerignore` to reduce the Docker build context.
- Added a GolangCI-Lint configuration for static analysis and code quality.
- Added a Jenkins pipeline for automated validation and builds.
- Added a GitHub Actions workflow for automated GitHub Releases.
- Added a cross-platform release script with binary builds and SHA-256 checksums.
- Added project development and release automation.

## [0.1.0] - 2026-12-07

### Added

- Initial Minikube Doctor command-line application.
- Diagnostic engine with concurrent checker execution.
- Checker registry for registering and managing diagnostic components.
- Diagnostic findings collection and deterministic result ordering.
- Host diagnostics:
  - Host environment detection.
  - Dependency discovery.
  - Disk space inspection.
  - Memory inspection.
  - Hardware virtualization inspection.
- Driver diagnostics:
  - Driver discovery.
  - Docker availability.
  - Hyper-V availability.
  - KVM availability.
  - Podman availability.
- Kubernetes cluster diagnostics:
  - Cluster connectivity.
  - Kubernetes context inspection.
  - Node discovery.
  - Node readiness.
  - Kubernetes version inspection.
- Network diagnostics:
  - DNS resolution.
  - Port availability.
  - Proxy configuration.
  - Container registry connectivity.
- Terminal diagnostic reports with summary, evidence, and remediation guidance.
- JSON report output through the `--json` flag.
- Command-line options for version information and color control.
- Context cancellation support for interrupting diagnostic execution.

### Infrastructure

- Introduced the initial Go project structure.
- Added a centralized diagnostic model.
- Added collector and engine abstractions.
- Added initial CLI entry point.