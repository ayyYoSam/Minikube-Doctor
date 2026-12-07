//go:build !linux

package driver

import (
	"context"
	"fmt"
)

type unsupportedKVMInspector struct{}

func newKVMInspector() kvmInspector {
	return unsupportedKVMInspector{}
}

func (unsupportedKVMInspector) Inspect(context.Context) (KVMInfo, error) {
	return KVMInfo{}, fmt.Errorf("KVM inspection is supported only on Linux")
}
