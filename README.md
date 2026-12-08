# Minikube Doctor

![Go Version](https://img.shields.io/github/go-mod/go-version/ayyYoSam/minikube-doctor)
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
- [Contributing](#contributing)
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

Run the test suite:

```bash
go test ./...
```

Build the project:

```bash
go build ./cmd/mkdoctor
```

## Contributing

Contributions, bug reports, and suggestions are welcome.

Please open an issue to discuss significant changes before submitting a pull request.

## License

See the [LICENSE](LICENSE) file for license information.