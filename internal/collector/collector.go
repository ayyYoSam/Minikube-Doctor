package collector

import (
	"context"
	"errors"
	"fmt"

	"github.com/ayyYoSam/minikube-doctor/internal/engine"
	"github.com/ayyYoSam/minikube-doctor/internal/findings"
)

var (
	ErrNilCollector = errors.New("collector cannot be nil")
	ErrNilContext   = errors.New("context cannot be nil")
)

// Collector coordinates checker registration and diagnostic execution.
type Collector struct {
	registry *engine.Registry
	config   engine.Config
	options  Options
}

// New creates a collector that executes all registered checkers.
func New(config engine.Config) *Collector {
	collector, _ := NewWithOptions(config, Options{})
	return collector
}

// NewWithOptions creates a collector with custom execution options.
func NewWithOptions(config engine.Config, options Options) (*Collector, error) {
	normalized, err := normalizeOptions(options)
	if err != nil {
		return nil, fmt.Errorf("invalid collector options: %w", err)
	}

	return &Collector{
		registry: engine.NewRegistry(),
		config:   config,
		options:  normalized,
	}, nil
}

// Register adds a checker to the collector.
func (c *Collector) Register(checker engine.Checker) error {
	if c == nil {
		return ErrNilCollector
	}

	return c.registry.Register(checker)
}

// RegisterAll adds multiple checkers atomically.
func (c *Collector) RegisterAll(checkers ...engine.Checker) error {
	if c == nil {
		return ErrNilCollector
	}

	return c.registry.RegisterAll(checkers...)
}

// Run executes the selected checkers and collects their diagnostics.
func (c *Collector) Run(ctx context.Context) (*findings.Collection, error) {
	if c == nil {
		return nil, ErrNilCollector
	}

	if ctx == nil {
		return nil, ErrNilContext
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	registry, err := c.executionRegistry()
	if err != nil {
		return nil, err
	}

	runner, err := registry.NewEngine(c.config)
	if err != nil {
		return nil, fmt.Errorf("create diagnostic engine: %w", err)
	}

	results, err := runner.Run(ctx)
	if err != nil {
		return nil, fmt.Errorf("execute diagnostic checks: %w", err)
	}

	results.Sort()

	return results, nil
}

// executionRegistry creates a registry containing the selected checkers.
func (c *Collector) executionRegistry() (*engine.Registry, error) {
	checkers := c.registry.All()

	if len(c.options.Components) == 0 {
		return c.registry, nil
	}

	selected := make([]engine.Checker, 0, len(checkers))
	available := make(map[string]struct{})

	for _, checker := range checkers {
		component := checker.Component()
		available[component] = struct{}{}

		for _, requested := range c.options.Components {
			if component == requested {
				selected = append(selected, checker)
				break
			}
		}
	}

	for _, requested := range c.options.Components {
		if _, exists := available[requested]; !exists {
			return nil, fmt.Errorf("unknown diagnostic component %q", requested)
		}
	}

	registry := engine.NewRegistry()

	if err := registry.RegisterAll(selected...); err != nil {
		return nil, fmt.Errorf("register selected checkers: %w", err)
	}

	return registry, nil
}

// Len returns the number of registered checkers.
func (c *Collector) Len() int {
	if c == nil {
		return 0
	}

	return c.registry.Len()
}

// Checkers returns a snapshot of registered checkers.
func (c *Collector) Checkers() []engine.Checker {
	if c == nil {
		return nil
	}

	return c.registry.All()
}
