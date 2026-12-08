.PHONY: all build run test test-race test-coverage lint fmt vet tidy clean install help

APP_NAME := minikube-doctor
CMD_PATH := ./cmd/mkdoctor
BUILD_DIR := bin
COVERAGE_FILE := coverage.out

GO := go
GOFLAGS ?=
VERSION ?= dev

ifeq ($(OS),Windows_NT)
	EXE := .exe
	RM := powershell -NoProfile -Command "if (Test-Path '$(BUILD_DIR)') { Remove-Item -Recurse -Force '$(BUILD_DIR)' }; if (Test-Path '$(COVERAGE_FILE)') { Remove-Item -Force '$(COVERAGE_FILE)' }"
else
	EXE :=
	RM := rm -rf $(BUILD_DIR) $(COVERAGE_FILE)
endif

BINARY := $(BUILD_DIR)/$(APP_NAME)$(EXE)

all: test build

## Build the application
build:
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -ldflags "-X main.version=$(VERSION)" -o $(BINARY) $(CMD_PATH)

## Run the application
run:
	$(GO) run $(CMD_PATH)

## Run all tests
test:
	$(GO) test $(GOFLAGS) ./...

## Run tests with the race detector
test-race:
	$(GO) test $(GOFLAGS) -race ./...

## Generate test coverage report
test-coverage:
	$(GO) test $(GOFLAGS) -coverprofile=$(COVERAGE_FILE) ./...
	$(GO) tool cover -func=$(COVERAGE_FILE)

## Run static analysis
vet:
	$(GO) vet ./...

## Format Go source files
fmt:
	$(GO) fmt ./...

## Run golangci-lint
lint:
	golangci-lint run ./...

## Tidy Go dependencies
tidy:
	$(GO) mod tidy

## Install the application
install:
	$(GO) install $(GOFLAGS) -ldflags "-X main.version=$(VERSION)" $(CMD_PATH)

## Remove generated files
clean:
	$(RM)

## Display available commands
help:
	@echo "Minikube Doctor - Development commands"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  build          Build the application"
	@echo "  run            Run the application"
	@echo "  test           Run all tests"
	@echo "  test-race      Run tests with race detector"
	@echo "  test-coverage  Generate coverage report"
	@echo "  vet            Run go vet"
	@echo "  fmt            Format Go source files"
	@echo "  lint           Run golangci-lint"
	@echo "  tidy           Tidy Go dependencies"
	@echo "  install        Install the application"
	@echo "  clean          Remove generated files"
	@echo "  help           Display this help"