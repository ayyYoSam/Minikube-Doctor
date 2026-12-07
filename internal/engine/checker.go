package engine

import (
	"context"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

// Checker represents an independent diagnostic check.
//
// Implementations must respect context cancellation and must not
// perform destructive operations.
type Checker interface {
	ID() string
	Component() string
	Check(ctx context.Context) (model.Diagnostic, error)
}
