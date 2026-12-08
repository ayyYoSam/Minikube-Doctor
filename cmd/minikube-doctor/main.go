package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"github.com/ayyYoSam/minikube-doctor/internal/cli"
	"github.com/ayyYoSam/minikube-doctor/internal/collector"
	"github.com/ayyYoSam/minikube-doctor/internal/diagnostics/cluster"
	"github.com/ayyYoSam/minikube-doctor/internal/diagnostics/driver"
	"github.com/ayyYoSam/minikube-doctor/internal/diagnostics/host"
	"github.com/ayyYoSam/minikube-doctor/internal/diagnostics/network"
	"github.com/ayyYoSam/minikube-doctor/internal/engine"
	"github.com/ayyYoSam/minikube-doctor/internal/launcher"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	diagnosticCollector := collector.New(engine.Config{
		Workers: runtime.NumCPU(),
	})

	checkers := []engine.Checker{
		host.New(),
		host.NewDependencyChecker(),
		host.NewDiskChecker(),
		host.NewMemoryChecker(),
		host.NewVirtualizationChecker(),

		driver.NewDiscoveryChecker(),
		driver.NewDockerChecker(),
		driver.NewHyperVChecker(),
		driver.NewKVMChecker(),
		driver.NewPodmanChecker(),

		cluster.NewConnectivityChecker(),
		cluster.NewContextChecker(),
		cluster.NewNodesChecker(),
		cluster.NewReadinessChecker(),
		cluster.NewVersionChecker(),

		network.NewDNSChecker(),
		network.NewPortChecker(),
		network.NewProxyChecker(),
		network.NewRegistryConnectivityChecker(),
	}

	if err := diagnosticCollector.RegisterAll(checkers...); err != nil {
		return fmt.Errorf("register diagnostic checkers: %w", err)
	}

	app := cli.New(diagnosticCollector, version)
	args := os.Args[1:]

	err := app.Run(ctx, args, os.Stdout, os.Stderr)

	if errors.Is(err, cli.ErrNewTerminalRequested) {
		return openNewTerminal(args)
	}

	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("diagnostics interrupted: %w", ctx.Err())
		}

		return fmt.Errorf("run CLI: %w", err)
	}

	return nil
}

func openNewTerminal(args []string) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}

	childArgs := removeNewTerminalFlag(args)

	if err := launcher.New().Open(executable, childArgs...); err != nil {
		return fmt.Errorf("launch new terminal: %w", err)
	}

	return nil
}

func removeNewTerminalFlag(args []string) []string {
	filtered := make([]string, 0, len(args))

	for _, arg := range args {
		if arg == "--new-terminal" ||
			arg == "-new-terminal" ||
			strings.HasPrefix(arg, "--new-terminal=") ||
			strings.HasPrefix(arg, "-new-terminal=") {
			continue
		}

		filtered = append(filtered, arg)
	}

	return filtered
}
