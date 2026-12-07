package engine

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Registry stores the diagnostic checkers available to an engine.
type Registry struct {
	mu       sync.RWMutex
	checkers map[string]Checker
}

// NewRegistry creates an empty checker registry.
func NewRegistry() *Registry {
	return &Registry{
		checkers: make(map[string]Checker),
	}
}

// Register adds a checker to the registry.
func (r *Registry) Register(checker Checker) error {
	if checker == nil {
		return fmt.Errorf("checker cannot be nil")
	}

	id := strings.TrimSpace(checker.ID())
	component := strings.TrimSpace(checker.Component())

	if id == "" {
		return fmt.Errorf("checker ID cannot be empty")
	}

	if component == "" {
		return fmt.Errorf("checker component cannot be empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.checkers[id]; exists {
		return fmt.Errorf("checker %q is already registered", id)
	}

	r.checkers[id] = checker
	return nil
}

// RegisterAll registers multiple checkers atomically.
// If any checker is invalid or duplicated, none are registered.
func (r *Registry) RegisterAll(checkers ...Checker) error {
	seen := make(map[string]struct{}, len(checkers))

	for _, checker := range checkers {
		if checker == nil {
			return fmt.Errorf("checker cannot be nil")
		}

		id := strings.TrimSpace(checker.ID())
		component := strings.TrimSpace(checker.Component())

		if id == "" {
			return fmt.Errorf("checker ID cannot be empty")
		}

		if component == "" {
			return fmt.Errorf("checker %q has an empty component", id)
		}

		if _, exists := seen[id]; exists {
			return fmt.Errorf("checker %q appears more than once", id)
		}

		seen[id] = struct{}{}
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for _, checker := range checkers {
		id := strings.TrimSpace(checker.ID())

		if _, exists := r.checkers[id]; exists {
			return fmt.Errorf("checker %q is already registered", id)
		}
	}

	for _, checker := range checkers {
		r.checkers[strings.TrimSpace(checker.ID())] = checker
	}

	return nil
}

// All returns a snapshot of registered checkers in deterministic order.
func (r *Registry) All() []Checker {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Checker, 0, len(r.checkers))

	for _, checker := range r.checkers {
		result = append(result, checker)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID() < result[j].ID()
	})

	return result
}

// Len returns the number of registered checkers.
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.checkers)
}

// NewEngine creates an engine containing all registered checkers.
func (r *Registry) NewEngine(config Config) (*Engine, error) {
	engine, err := New(config)
	if err != nil {
		return nil, err
	}

	for _, checker := range r.All() {
		if err := engine.Register(checker); err != nil {
			return nil, fmt.Errorf(
				"registering checker %q in engine: %w",
				checker.ID(),
				err,
			)
		}
	}

	return engine, nil
}
