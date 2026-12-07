package engine

import (
	"context"
	"errors"
	"testing"

	"github.com/ayyYoSam/minikube-doctor/pkg/model"
)

type registryTestChecker struct {
	id        string
	component string
}

func (c registryTestChecker) ID() string {
	return c.id
}

func (c registryTestChecker) Component() string {
	return c.component
}

func (c registryTestChecker) Check(context.Context) (model.Diagnostic, error) {
	return model.Diagnostic{}, errors.New("not implemented")
}

func TestNewRegistry(t *testing.T) {
	registry := NewRegistry()

	if registry == nil {
		t.Fatal("expected registry")
	}

	if registry.Len() != 0 {
		t.Fatalf("expected empty registry, got %d", registry.Len())
	}
}

func TestRegistryRegister(t *testing.T) {
	registry := NewRegistry()

	checker := registryTestChecker{
		id:        "HOST-001",
		component: "host",
	}

	if err := registry.Register(checker); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if registry.Len() != 1 {
		t.Fatalf("expected 1 checker, got %d", registry.Len())
	}
}

func TestRegistryRejectsNilChecker(t *testing.T) {
	registry := NewRegistry()

	if err := registry.Register(nil); err == nil {
		t.Fatal("expected error for nil checker")
	}
}

func TestRegistryRejectsEmptyID(t *testing.T) {
	registry := NewRegistry()

	checker := registryTestChecker{
		component: "host",
	}

	if err := registry.Register(checker); err == nil {
		t.Fatal("expected error for empty ID")
	}
}

func TestRegistryRejectsEmptyComponent(t *testing.T) {
	registry := NewRegistry()

	checker := registryTestChecker{
		id: "HOST-001",
	}

	if err := registry.Register(checker); err == nil {
		t.Fatal("expected error for empty component")
	}
}

func TestRegistryRejectsDuplicate(t *testing.T) {
	registry := NewRegistry()

	checker := registryTestChecker{
		id:        "HOST-001",
		component: "host",
	}

	if err := registry.Register(checker); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := registry.Register(checker); err == nil {
		t.Fatal("expected duplicate registration error")
	}

	if registry.Len() != 1 {
		t.Fatalf("expected 1 checker, got %d", registry.Len())
	}
}

func TestRegistryRegisterAll(t *testing.T) {
	registry := NewRegistry()

	checkers := []Checker{
		registryTestChecker{id: "HOST-001", component: "host"},
		registryTestChecker{id: "HOST-002", component: "host"},
		registryTestChecker{id: "DRIVER-001", component: "driver"},
	}

	if err := registry.RegisterAll(checkers...); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if registry.Len() != 3 {
		t.Fatalf("expected 3 checkers, got %d", registry.Len())
	}
}

func TestRegistryRegisterAllIsAtomic(t *testing.T) {
	registry := NewRegistry()

	existing := registryTestChecker{
		id:        "HOST-001",
		component: "host",
	}

	if err := registry.Register(existing); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err := registry.RegisterAll(
		registryTestChecker{id: "HOST-002", component: "host"},
		registryTestChecker{id: "HOST-001", component: "host"},
	)

	if err == nil {
		t.Fatal("expected duplicate registration error")
	}

	if registry.Len() != 1 {
		t.Fatalf("registration was not atomic: got %d checkers", registry.Len())
	}
}

func TestRegistryRegisterAllRejectsDuplicatesInBatch(t *testing.T) {
	registry := NewRegistry()

	err := registry.RegisterAll(
		registryTestChecker{id: "HOST-001", component: "host"},
		registryTestChecker{id: "HOST-001", component: "host"},
	)

	if err == nil {
		t.Fatal("expected duplicate ID error")
	}

	if registry.Len() != 0 {
		t.Fatalf("expected empty registry, got %d", registry.Len())
	}
}

func TestRegistryAllIsSorted(t *testing.T) {
	registry := NewRegistry()

	if err := registry.RegisterAll(
		registryTestChecker{id: "HOST-003", component: "host"},
		registryTestChecker{id: "DRIVER-002", component: "driver"},
		registryTestChecker{id: "HOST-001", component: "host"},
	); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	checkers := registry.All()

	expected := []string{
		"DRIVER-002",
		"HOST-001",
		"HOST-003",
	}

	for i, checker := range checkers {
		if checker.ID() != expected[i] {
			t.Fatalf(
				"position %d: expected %s, got %s",
				i,
				expected[i],
				checker.ID(),
			)
		}
	}
}

func TestRegistryAllReturnsSnapshot(t *testing.T) {
	registry := NewRegistry()

	_ = registry.Register(registryTestChecker{
		id:        "HOST-001",
		component: "host",
	})

	snapshot := registry.All()
	snapshot = append(snapshot, registryTestChecker{
		id:        "HOST-002",
		component: "host",
	})

	if registry.Len() != 1 {
		t.Fatal("modifying snapshot changed registry")
	}
}

func TestRegistryNewEngine(t *testing.T) {
	registry := NewRegistry()

	if err := registry.RegisterAll(
		registryTestChecker{id: "HOST-001", component: "host"},
		registryTestChecker{id: "DRIVER-001", component: "driver"},
	); err != nil {
		t.Fatalf("unexpected registration error: %v", err)
	}

	engine, err := registry.NewEngine(Config{
		Workers: 2,
	})
	if err != nil {
		t.Fatalf("unexpected engine creation error: %v", err)
	}

	if engine == nil {
		t.Fatal("expected engine")
	}
}

func TestRegistryNewEngineRejectsInvalidConfig(t *testing.T) {
	registry := NewRegistry()

	_, err := registry.NewEngine(Config{
		Workers: 0,
	})

	if err == nil {
		t.Fatal("expected invalid configuration error")
	}
}
