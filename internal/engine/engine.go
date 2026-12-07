package engine

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/ayyYoSam/minikube-doctor/internal/findings"
	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

var (
	ErrNilChecker       = errors.New("checker cannot be nil")
	ErrDuplicateChecker = errors.New("duplicate checker ID")
	ErrInvalidWorkers   = errors.New("worker count must be greater than zero")
)

// Config defines the engine execution settings.
type Config struct {
	// Workers defines the maximum number of concurrent checks.
	Workers int
}

// Engine coordinates diagnostic checks and aggregates their results.
type Engine struct {
	mu       sync.RWMutex
	checkers []Checker
	config   Config
}

// New creates a diagnostic engine with the provided configuration.
func New(config Config) (*Engine, error) {
	if config.Workers < 1 {
		return nil, ErrInvalidWorkers
	}

	return &Engine{
		checkers: make([]Checker, 0),
		config:   config,
	}, nil
}

// Register adds a checker to the engine.
func (e *Engine) Register(checker Checker) error {
	if e == nil {
		return errors.New("engine cannot be nil")
	}

	if checker == nil {
		return ErrNilChecker
	}

	id := strings.TrimSpace(checker.ID())
	if id == "" {
		return errors.New("checker ID cannot be empty")
	}

	if strings.TrimSpace(checker.Component()) == "" {
		return errors.New("checker component cannot be empty")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	for _, registered := range e.checkers {
		if registered.ID() == id {
			return fmt.Errorf("%w: %s", ErrDuplicateChecker, id)
		}
	}

	e.checkers = append(e.checkers, checker)

	sort.Slice(e.checkers, func(i, j int) bool {
		return e.checkers[i].ID() < e.checkers[j].ID()
	})

	return nil
}

// Run executes all registered diagnostic checks.
//
// Checks run concurrently, with concurrency limited by Config.Workers.
// Results are sorted deterministically before being returned.
func (e *Engine) Run(ctx context.Context) (*findings.Collection, error) {
	if e == nil {
		return nil, errors.New("engine cannot be nil")
	}

	if ctx == nil {
		return nil, errors.New("context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	e.mu.RLock()
	checkers := append([]Checker(nil), e.checkers...)
	workers := e.config.Workers
	e.mu.RUnlock()

	results := make([]model.Diagnostic, len(checkers))
	errorsByIndex := make([]error, len(checkers))

	if len(checkers) == 0 {
		return findings.NewCollection(), nil
	}

	jobs := make(chan int)
	var wg sync.WaitGroup

	workerCount := min(workers, len(checkers))

	for range workerCount {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for index := range jobs {
				if err := ctx.Err(); err != nil {
					errorsByIndex[index] = err
					continue
				}

				diagnostic, err := checkers[index].Check(ctx)
				if err != nil {
					errorsByIndex[index] = fmt.Errorf(
						"checker %q failed: %w",
						checkers[index].ID(),
						err,
					)
					continue
				}

				if diagnostic.ID != checkers[index].ID() {
					errorsByIndex[index] = fmt.Errorf(
						"checker %q returned diagnostic ID %q",
						checkers[index].ID(),
						diagnostic.ID,
					)
					continue
				}

				if diagnostic.Component != checkers[index].Component() {
					errorsByIndex[index] = fmt.Errorf(
						"checker %q returned unexpected component %q",
						checkers[index].ID(),
						diagnostic.Component,
					)
					continue
				}

				if err := diagnostic.Validate(); err != nil {
					errorsByIndex[index] = fmt.Errorf(
						"checker %q returned invalid diagnostic: %w",
						checkers[index].ID(),
						err,
					)
					continue
				}

				results[index] = diagnostic
			}
		}()
	}

dispatch:
	for index := range checkers {
		select {
		case jobs <- index:
		case <-ctx.Done():
			break dispatch
		}
	}

	close(jobs)
	wg.Wait()

	collection := findings.NewCollection()

	var executionErrors []error

	for index, executionErr := range errorsByIndex {
		if executionErr != nil {
			executionErrors = append(executionErrors, executionErr)
			continue
		}

		// A checker not dispatched because of cancellation has no result.
		if results[index].ID == "" {
			continue
		}

		if err := collection.Add(results[index]); err != nil {
			executionErrors = append(
				executionErrors,
				fmt.Errorf("collecting diagnostic %q: %w", results[index].ID, err),
			)
		}
	}

	collection.Sort()

	if ctx.Err() != nil {
		executionErrors = append(executionErrors, ctx.Err())
	}

	return collection, errors.Join(executionErrors...)
}
