.PHONY: help build run run-local run-dev run-prod test clean fmt vet deps install

# Variables
BINARY_NAME=seat-catalog
BINARY_PATH=bin/$(BINARY_NAME)
MAIN_PATH=cmd/server/main.go
GO_CMD=go
GO_BUILD=$(GO_CMD) build
GO_RUN=$(GO_CMD) run
GO_TEST=$(GO_CMD) test
GO_FMT=$(GO_CMD) fmt
GO_VET=$(GO_CMD) vet
GO_MOD=$(GO_CMD) mod

# Default target
.DEFAULT_GOAL := help

## help: Show this help message
help:
	@echo 'Usage:'
	@echo '  make <target>'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

## build: Build the application binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p bin
	$(GO_BUILD) -o $(BINARY_PATH) $(MAIN_PATH)
	@echo "Build complete: $(BINARY_PATH)"

## run: Run the application (uses ENV environment variable, defaults to local)
run:
	@echo "Running $(BINARY_NAME)..."
	$(GO_RUN) $(MAIN_PATH)

## run-local: Run the application with local environment
run-local:
	@echo "Running $(BINARY_NAME) with local environment..."
	@ENV=local $(GO_RUN) $(MAIN_PATH)

## run-dev: Run the application with development environment
run-dev:
	@echo "Running $(BINARY_NAME) with development environment..."
	@ENV=development $(GO_RUN) $(MAIN_PATH)

## run-prod: Run the application with production environment
run-prod:
	@echo "Running $(BINARY_NAME) with production environment..."
	@ENV=production $(GO_RUN) $(MAIN_PATH)

## test: Run all tests
test:
	@echo "Running tests..."
	$(GO_TEST) -v ./...

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	$(GO_TEST) -v -coverprofile=coverage.out ./...
	$(GO_CMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

## fmt: Format Go code
fmt:
	@echo "Formatting Go code..."
	$(GO_FMT) ./...

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GO_VET) ./...

## lint: Run golangci-lint (if installed)
lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		echo "Running golangci-lint..."; \
		golangci-lint run; \
	else \
		echo "golangci-lint not found. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GO_MOD) download

## tidy: Tidy go.mod and go.sum
tidy:
	@echo "Tidying go.mod and go.sum..."
	$(GO_MOD) tidy

## install: Install the binary to $GOPATH/bin
install: build
	@echo "Installing $(BINARY_NAME)..."
	@cp $(BINARY_PATH) $(GOPATH)/bin/$(BINARY_NAME)
	@echo "Installed to $(GOPATH)/bin/$(BINARY_NAME)"

## clean: Remove build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

## clean-all: Remove build artifacts and Go cache
clean-all: clean
	@echo "Cleaning Go cache..."
	$(GO_CMD) clean -cache -modcache -testcache
	@echo "Clean all complete"

## check: Run fmt, vet, and test
check: fmt vet test
	@echo "All checks passed!"
