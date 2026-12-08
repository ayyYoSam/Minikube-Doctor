package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ayyYoSam/minikube-doctor/internal/findings"
	"github.com/ayyYoSam/minikube-doctor/internal/report"
)

const appName = "minikube-doctor"

var (
	ErrNilApp               = errors.New("cli app cannot be nil")
	ErrNilRunner            = errors.New("diagnostic runner cannot be nil")
	ErrNilContext           = errors.New("context cannot be nil")
	ErrNewTerminalRequested = errors.New("new terminal requested")
)

type Runner interface {
	Run(context.Context) (*findings.Collection, error)
}

type App struct {
	runner  Runner
	version string
}

func New(runner Runner, version string) *App {
	return &App{
		runner:  runner,
		version: version,
	}
}

func (a *App) Run(
	ctx context.Context,
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if a == nil {
		return ErrNilApp
	}

	if ctx == nil {
		return ErrNilContext
	}

	if stdout == nil || stderr == nil {
		return errors.New("output writers cannot be nil")
	}

	flags := flag.NewFlagSet(appName, flag.ContinueOnError)
	flags.SetOutput(stderr)

	jsonOutput := flags.Bool("json", false, "Output diagnostics as JSON")
	noColor := flags.Bool("no-color", false, "Disable terminal colors")
	showVersion := flags.Bool("version", false, "Show version")
	newTerminal := flags.Bool("new-terminal", false, "Open diagnostics in a new terminal window")

	flags.Usage = func() {
		fmt.Fprintf(stderr, "%s - Minikube diagnostic tool\n\n", appName)
		fmt.Fprintf(stderr, "Usage:\n  %s [flags]\n\n", appName)
		fmt.Fprintln(stderr, "Flags:")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}

	if *showVersion {
		version := a.version
		if version == "" {
			version = "dev"
		}

		_, err := fmt.Fprintf(stdout, "%s %s\n", appName, version)
		return err
	}

	if *newTerminal {
		return ErrNewTerminalRequested
	}

	if a.runner == nil {
		return ErrNilRunner
	}

	colorEnabled := !*noColor && os.Getenv("NO_COLOR") == ""

	if !*jsonOutput {
		if err := writeBanner(stdout, colorEnabled); err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Running diagnostics..."); err != nil {
			return err
		}
	}

	collection, err := a.runner.Run(ctx)
	if err != nil {
		return fmt.Errorf("run diagnostics: %w", err)
	}

	result := report.New(collection)

	if *jsonOutput {
		if err := result.WriteJSON(stdout); err != nil {
			return fmt.Errorf("write JSON report: %w", err)
		}

		return nil
	}

	if err := result.WriteTerminal(stdout); err != nil {
		return fmt.Errorf("write terminal report: %w", err)
	}

	return nil
}
