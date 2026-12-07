//go:build !windows

package driver

import (
	"context"
	"fmt"
)

type unsupportedHyperVInspector struct{}

func newHyperVInspector() hyperVInspector {
	return unsupportedHyperVInspector{}
}

func (unsupportedHyperVInspector) Inspect(context.Context) (HyperVInfo, error) {
	return HyperVInfo{}, fmt.Errorf("Hyper-V inspection is supported only on Windows")
}
