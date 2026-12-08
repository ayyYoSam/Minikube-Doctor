package cli

import (
	"fmt"
	"io"
)

const (
	colorBlue  = "\033[34m"
	colorCyan  = "\033[36m"
	colorGreen = "\033[32m"
	colorReset = "\033[0m"
)

func writeBanner(w io.Writer, colorEnabled bool) error {
	title := "minikube-doctor"
	subtitle := "Diagnostic tool for Minikube environments"

	if colorEnabled {
		title = colorCyan + title + colorReset
		subtitle = colorBlue + subtitle + colorReset
	}

	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(w, title); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(w, subtitle); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}

	return nil
}
