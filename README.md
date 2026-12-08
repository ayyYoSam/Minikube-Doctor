# Minikube Doctor

![License](https://img.shields.io/github/license/ayyYoSam/minikube-doctor)
[![Try minikube in the browser (needs github login)](https://img.shields.io/badge/Try%20minikube-in%20browser-%23326ce5?logo=kubernetes&logoColor=white)](https://codespaces.new/kubernetes/minikube?quickstart=1)

A diagnostic tool for Minikube environments.

![Minikube Doctor](docs/resources/minikube_banner.jpg)

## What is it 

Minikube Doctor is a command-line tool designed to inspect the host environment, virtualization drivers, Kubernetes cluster connectivity, and network configuration required by Minikube.

It collects diagnostic information, identifies potential issues, and provides actionable remediation guidance.

## Table of Contents

- [Features](#features)
- [Installation](#installation)
  - [Build from source](#build-from-source)
- [Usage](#usage)
  - [Command-line options](#command-line-options)
- [Diagnostic Components](#diagnostic-components)
- [Reports](#reports)
- [Development](#development)
  - [Requirements](#requirements)
  - [Available-commands](#available-commands)
  - [Docker](#docker)
  - [Testing](#testing)
- [Minikube-GitHub-Codespace](#minikube-github-codespace)
- [Contributing](#contributing)
- [Minikube-Documentation](#minikube-documentation)
- [Governance](#governance)
- [Community](#community)
- [Security-Policy](#security-policy)
    - [Security-Announcements](#security-announcements)
    - [Reporting-a-Vulnerability](#reporting-a-vulnerability)
    - [Supported-Versions](#supported-versions)
- [License](#license)

## Features

- **Host diagnostics** — inspect system dependencies, disk space, memory, and virtualization capabilities.
- **Driver diagnostics** — detect and inspect Docker, Podman, Hyper-V, and KVM availability.
- **Cluster diagnostics** — check Kubernetes connectivity, contexts, nodes, readiness, and version information.
- **Network diagnostics** — inspect DNS resolution, port availability, proxy configuration, and registry connectivity.
- **Structured reports** — display diagnostic results in the terminal or export them as JSON.
- **Concurrent execution** — run independent diagnostic checks using configurable workers.

## Installation

### Build from source

Requirements:
- Go (version specified in `go.mod`)
- Git

Clone the repository:

```bash
git clone https://github.com/ayyYoSam/minikube-doctor.git
cd minikube-doctor
```

Build the executable:

```bash
go build -o minikube-doctor ./cmd/mkdoctor
```

On Windows:

```powershell
go build -o minikube-doctor.exe ./cmd/mkdoctor
```

## Usage

Run all diagnostic checks:

```bash
./minikube-doctor
```

On Windows:

```powershell
.\minikube-doctor.exe
```

### Command-line options

| Option | Description |
|---|---|
| `--json` | Export the diagnostic report as JSON |
| `--no-color` | Disable terminal colors |
| `--version` | Display the application version |
| `--help` | Display usage information |

Export a JSON report:

```bash
./minikube-doctor --json
```

Display the application version:

```bash
./minikube-doctor --version
```

## Diagnostic Components

| Component | Checks |
|---|---|
| Host | Environment, dependencies, disk, memory, virtualization |
| Driver | Driver discovery, Docker, Hyper-V, KVM, Podman |
| Cluster | Connectivity, context, nodes, readiness, Kubernetes version |
| Network | DNS, ports, proxy, registry connectivity |

## Reports

Minikube Doctor produces a report containing:

- **PASS** — the diagnostic check completed successfully.
- **FAIL** — the check identified an issue.
- **SKIP** — the check could not or should not be executed.
- **ERROR** — the diagnostic check encountered an execution error.

Each diagnostic may include evidence and remediation guidance to help investigate detected issues.

## Development

### Requirements

- Go (version specified in `go.mod`)
- Git
- GNU Make
- [golangci-lint](https://golangci-lint.run/) (for linting)

### Available commands

The project includes a Makefile with common development tasks:

| Command | Description |
|---|---|
| `make build` | Build the executable |
| `make run` | Run Minikube Doctor |
| `make test` | Run the test suite |
| `make test-race` | Run tests with the race detector |
| `make test-coverage` | Generate test coverage report |
| `make lint` | Run static analysis |
| `make fmt` | Format Go source files |
| `make vet` | Run `go vet` |
| `make tidy` | Clean up Go dependencies |
| `make clean` | Remove build artifacts |

### Docker

Build the Docker image:

```bash
docker build -t minikube-doctor .
```

Run the container:

```bash
docker run --rm minikube-doctor
```

Note: Running inside a container may limit access to host-level resources, virtualization drivers, and Kubernetes configuration. Some diagnostics may require additional host access or configuration.

### Testing

Run the complete test suite:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

## Minikube GitHub Codespace

You can run minikube in a GitHub Codespace by clicking here:
[![Open in GitHub Codespaces](https://img.shields.io/badge/Open%20in-GitHub%20Codespaces-blue?logo=github)](https://codespaces.new/kubernetes/minikube?quickstart=1)

This will launch a Github Codespace. You can then run `minikube start` and `minikube dashboard` - You can then open Minikube Dashboard by clicking the link displayed in the terminal.  

You can also run Minikube in a Dev Container locally using your favorite IDE, for more information see Dev Containers <https://code.visualstudio.com/docs/devcontainers/containers>

## Contributing

Contributions, bug reports, and suggestions are welcome.

This document has moved to <https://minikube.sigs.k8s.io/docs/contrib/>

## Minikube Documentation

See <https://minikube.sigs.k8s.io/docs/>

## Governance

Kubernetes project is governed by a framework of principles, values, policies and processes to help our community and constituents towards our shared goals.

The [Kubernetes Community](https://github.com/kubernetes/community/blob/master/governance.md) is the launching point for learning about how we organize ourselves.

The [Kubernetes Steering community repo](https://github.com/kubernetes/steering) is used by the Kubernetes Steering Committee, which oversees governance of the Kubernetes project.

## Community

minikube is a Kubernetes [#sig-cluster-lifecycle](https://github.com/kubernetes/community/tree/master/sig-cluster-lifecycle)  project.

* [**#minikube on Kubernetes Slack**](https://kubernetes.slack.com/messages/minikube) - Live chat with minikube developers!
* [minikube-users mailing list](https://groups.google.com/g/minikube-users)
* [minikube-dev mailing list](https://groups.google.com/g/minikube-dev)

* [Contributing](https://minikube.sigs.k8s.io/docs/contrib/)
* [Development Roadmap](https://minikube.sigs.k8s.io/docs/contrib/roadmap/)

Join our community meetings:

* [Bi-weekly office hours, Mondays @ 11am PST](https://tinyurl.com/minikube-oh)
* [Triage Party](https://minikube.sigs.k8s.io/docs/contrib/triage/)

## Security Policy

### Security Announcements

Join the [kubernetes-security-announce] group for security and vulnerability announcements.

### Reporting a Vulnerability

Instructions for reporting a vulnerability can be found on the
[Kubernetes Security and Disclosure Information] page.

### Supported Versions

Information about supported Kubernetes versions can be found on the
[Kubernetes version and version skew support policy] page on the Kubernetes website.

[kubernetes-security-announce]: https://groups.google.com/forum/#!forum/kubernetes-security-announce
[Kubernetes version and version skew support policy]: https://kubernetes.io/docs/setup/release/version-skew-policy/#supported-versions
[Kubernetes Security and Disclosure Information]: https://kubernetes.io/docs/reference/issues-security/security/#report-a-vulnerability

## License

See the [LICENSE](LICENSE) file for license information.
