package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type mockChecker struct {
	id         string
	component  string
	diagnostic model.Diagnostic
	err        error
	checkFunc  func(context.Context) (model.Diagnostic, error)
}

func (m *mockChecker) ID() string {
	return m.id
}

func (m *mockChecker) Component() string {
	return m.component
}

func (m *mockChecker) Check(ctx context.Context) (model.Diagnostic, error) {
	if m.checkFunc != nil {
		return m.checkFunc(ctx)
	}

	return m.diagnostic, m.err
}

func validDiagnostic(id, component string) model.Diagnostic {
	return model.Diagnostic{
		ID:          id,
		Name:        "Test diagnostic",
		Description: "Diagnostic used for engine tests",
		Severity:    model.SeverityInfo,
		Status:      model.StatusPass,
		Component:   component,
		CheckedAt:   time.Now().UTC(),
	}
}

func newTestEngine(t *testing.T, workers int) *Engine {
	t.Helper()

	engine, err := New(Config{Workers: workers})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}

	return engine
}

func TestNewRejectsInvalidWorkerCount(t *testing.T) {
	tests := []struct {
		name    string
		workers int
	}{
		{name: "zero workers", workers: 0},
		{name: "negative workers", workers: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(Config{Workers: tt.workers})

			if !errors.Is(err, ErrInvalidWorkers) {
				t.Fatalf("expected ErrInvalidWorkers, got %v", err)
			}
		})
	}
}

func TestNewCreatesEngine(t *testing.T) {
	engine, err := New(Config{Workers: 4})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if engine == nil {
		t.Fatal("expected engine, got nil")
	}
}

func TestRegisterChecker(t *testing.T) {
	engine := newTestEngine(t, 2)

	checker := &mockChecker{
		id:         "HOST-001",
		component:  "host",
		diagnostic: validDiagnostic("HOST-001", "host"),
	}

	if err := engine.Register(checker); err != nil {
		t.Fatalf("unexpected registration error: %v", err)
	}
}

func TestRegisterRejectsNilChecker(t *testing.T) {
	engine := newTestEngine(t, 1)

	if err := engine.Register(nil); !errors.Is(err, ErrNilChecker) {
		t.Fatalf("expected ErrNilChecker, got %v", err)
	}
}

func TestRegisterRejectsDuplicateID(t *testing.T) {
	engine := newTestEngine(t, 1)

	first := &mockChecker{
		id:         "HOST-001",
		component:  "host",
		diagnostic: validDiagnostic("HOST-001", "host"),
	}

	second := &mockChecker{
		id:         "HOST-001",
		component:  "driver",
		diagnostic: validDiagnostic("HOST-001", "driver"),
	}

	if err := engine.Register(first); err != nil {
		t.Fatal(err)
	}

	if err := engine.Register(second); !errors.Is(err, ErrDuplicateChecker) {
		t.Fatalf("expected ErrDuplicateChecker, got %v", err)
	}
}

func TestRegisterRejectsEmptyID(t *testing.T) {
	engine := newTestEngine(t, 1)

	checker := &mockChecker{
		component: "host",
	}

	if err := engine.Register(checker); err == nil {
		t.Fatal("expected empty ID error")
	}
}

func TestRegisterRejectsEmptyComponent(t *testing.T) {
	engine := newTestEngine(t, 1)

	checker := &mockChecker{
		id: "HOST-001",
	}

	if err := engine.Register(checker); err == nil {
		t.Fatal("expected empty component error")
	}
}

func TestRunExecutesAllCheckers(t *testing.T) {
	engine := newTestEngine(t, 3)

	checkers := []struct {
		id        string
		component string
	}{
		{"HOST-001", "host"},
		{"DRIVER-001", "driver"},
		{"CLUSTER-001", "cluster"},
	}

	for _, item := range checkers {
		checker := &mockChecker{
			id:         item.id,
			component:  item.component,
			diagnostic: validDiagnostic(item.id, item.component),
		}

		if err := engine.Register(checker); err != nil {
			t.Fatal(err)
		}
	}

	result, err := engine.Run(context.Background())
	if err != nil {
		t.Fatalf("unexpected execution error: %v", err)
	}

	if result.Len() != 3 {
		t.Fatalf("expected 3 diagnostics, got %d", result.Len())
	}
}

func TestRunReturnsDeterministicResults(t *testing.T) {
	engine := newTestEngine(t, 3)

	ids := []string{
		"HOST-003",
		"HOST-001",
		"HOST-002",
	}

	for _, id := range ids {
		checker := &mockChecker{
			id:         id,
			component:  "host",
			diagnostic: validDiagnostic(id, "host"),
		}

		if err := engine.Register(checker); err != nil {
			t.Fatal(err)
		}
	}

	result, err := engine.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	diagnostics := result.All()

	expected := []string{
		"HOST-001",
		"HOST-002",
		"HOST-003",
	}

	for i, diagnostic := range diagnostics {
		if diagnostic.ID != expected[i] {
			t.Errorf(
				"position %d: expected %s, got %s",
				i,
				expected[i],
				diagnostic.ID,
			)
		}
	}
}

func TestRunContinuesAfterCheckerFailure(t *testing.T) {
	engine := newTestEngine(t, 2)

	expectedErr := errors.New("simulated host failure")

	checkers := []*mockChecker{
		{
			id:        "HOST-001",
			component: "host",
			err:       expectedErr,
		},
		{
			id:         "DRIVER-001",
			component:  "driver",
			diagnostic: validDiagnostic("DRIVER-001", "driver"),
		},
	}

	for _, checker := range checkers {
		if err := engine.Register(checker); err != nil {
			t.Fatal(err)
		}
	}

	result, err := engine.Run(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped checker error, got %v", err)
	}

	if result.Len() != 1 {
		t.Fatalf("expected 1 successful diagnostic, got %d", result.Len())
	}
}

func TestRunRejectsMismatchedDiagnosticID(t *testing.T) {
	engine := newTestEngine(t, 1)

	checker := &mockChecker{
		id:         "HOST-001",
		component:  "host",
		diagnostic: validDiagnostic("HOST-002", "host"),
	}

	if err := engine.Register(checker); err != nil {
		t.Fatal(err)
	}

	result, err := engine.Run(context.Background())

	if err == nil {
		t.Fatal("expected mismatched ID error")
	}

	if result.Len() != 0 {
		t.Fatalf("expected empty result, got %d", result.Len())
	}
}

func TestRunRejectsMismatchedComponent(t *testing.T) {
	engine := newTestEngine(t, 1)

	checker := &mockChecker{
		id:         "HOST-001",
		component:  "host",
		diagnostic: validDiagnostic("HOST-001", "driver"),
	}

	if err := engine.Register(checker); err != nil {
		t.Fatal(err)
	}

	result, err := engine.Run(context.Background())

	if err == nil {
		t.Fatal("expected mismatched component error")
	}

	if result.Len() != 0 {
		t.Fatalf("expected empty result, got %d", result.Len())
	}
}

func TestRunRejectsInvalidDiagnostic(t *testing.T) {
	engine := newTestEngine(t, 1)

	checker := &mockChecker{
		id:        "HOST-001",
		component: "host",
		diagnostic: model.Diagnostic{
			ID:        "HOST-001",
			Component: "host",
		},
	}

	if err := engine.Register(checker); err != nil {
		t.Fatal(err)
	}

	result, err := engine.Run(context.Background())

	if err == nil {
		t.Fatal("expected diagnostic validation error")
	}

	if result.Len() != 0 {
		t.Fatalf("expected empty result, got %d", result.Len())
	}
}

func TestRunHonorsWorkerLimit(t *testing.T) {
	const (
		workers = 2
		total   = 8
	)

	engine := newTestEngine(t, workers)

	var active atomic.Int32
	var maximum atomic.Int32

	for i := range total {
		id := fmt.Sprintf("HOST-%03d", i)

		checker := &mockChecker{
			id:        id,
			component: "host",
		}

		checker.checkFunc = func(ctx context.Context) (model.Diagnostic, error) {
			current := active.Add(1)
			defer active.Add(-1)

			for {
				observed := maximum.Load()
				if current <= observed || maximum.CompareAndSwap(observed, current) {
					break
				}
			}

			select {
			case <-time.After(20 * time.Millisecond):
				return validDiagnostic(id, "host"), nil
			case <-ctx.Done():
				return model.Diagnostic{}, ctx.Err()
			}
		}

		if err := engine.Register(checker); err != nil {
			t.Fatal(err)
		}
	}

	result, err := engine.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if result.Len() != total {
		t.Fatalf("expected %d results, got %d", total, result.Len())
	}

	if maximum.Load() > workers {
		t.Fatalf(
			"worker limit exceeded: maximum %d, configured %d",
			maximum.Load(),
			workers,
		)
	}
}

func TestRunWithCanceledContext(t *testing.T) {
	engine := newTestEngine(t, 1)

	checker := &mockChecker{
		id:         "HOST-001",
		component:  "host",
		diagnostic: validDiagnostic("HOST-001", "host"),
	}

	if err := engine.Register(checker); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := engine.Run(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if result.Len() != 0 {
		t.Fatalf("expected no results, got %d", result.Len())
	}
}

func TestRunWithNilContext(t *testing.T) {
	engine := newTestEngine(t, 1)

	_, err := engine.Run(nil)

	if err == nil {
		t.Fatal("expected nil context error")
	}
}

func TestRunWithNoCheckers(t *testing.T) {
	engine := newTestEngine(t, 2)

	result, err := engine.Run(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected empty collection, got nil")
	}

	if result.Len() != 0 {
		t.Fatalf("expected 0 results, got %d", result.Len())
	}
}

func TestRunConcurrentRegistration(t *testing.T) {
	engine := newTestEngine(t, 4)

	const total = 20

	var wg sync.WaitGroup

	for i := range total {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			id := fmt.Sprintf("HOST-%03d", index)

			checker := &mockChecker{
				id:         id,
				component:  "host",
				diagnostic: validDiagnostic(id, "host"),
			}

			if err := engine.Register(checker); err != nil {
				t.Errorf("registration failed: %v", err)
			}
		}(i)
	}

	wg.Wait()

	result, err := engine.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if result.Len() != total {
		t.Fatalf("expected %d results, got %d", total, result.Len())
	}
}
