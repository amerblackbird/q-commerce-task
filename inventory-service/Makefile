# Variables
APP_NAME = products-service
BINARY_DIR = bin
COVERAGE_FILE = coverage.out
COVERAGE_HTML = coverage.html

# Default target
.PHONY: all
all: clean build

# Build the application
.PHONY: build
build:
    @echo "Building $(APP_NAME)..."
    @mkdir -p $(BINARY_DIR)
    go build -o $(BINARY_DIR)/$(APP_NAME) ./cmd/server

# Run the application
.PHONY: run
run: build
    @echo "Running $(APP_NAME)..."
    ./$(BINARY_DIR)/$(APP_NAME)

# Clean build artifacts
.PHONY: clean
clean:
    @echo "Cleaning build artifacts..."
    @rm -rf $(BINARY_DIR)
    @rm -f $(COVERAGE_FILE) $(COVERAGE_HTML)

# Go maintenance tasks
.PHONY: tidy
tidy:
    @echo "Running go mod tidy..."
    go mod tidy

.PHONY: fmt
fmt:
    @echo "Formatting code..."
    go fmt ./...

# Test targets
.PHONY: test
test:
    @echo "Running tests..."
    go test -v ./...

.PHONY: test-short
test-short:
    @echo "Running short tests..."
    go test -short -v ./...

.PHONY: test-race
test-race:
    @echo "Running tests with race detector..."
    go test -race -v ./...

.PHONY: test-coverage
test-coverage:
    @echo "Running tests with coverage..."
    go test -v -coverprofile=$(COVERAGE_FILE) ./...
    go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
    @echo "Coverage report generated: $(COVERAGE_HTML)"

.PHONY: test-integration
test-integration:
    @echo "Running integration tests..."
    go test -v -tags=integration ./...

.PHONY: benchmark
benchmark:
    @echo "Running benchmarks..."
    go test -bench=. -benchmem ./...

# Linting targets
.PHONY: lint
lint:
    @echo "Running linter..."
    golangci-lint run

.PHONY: lint-fix
lint-fix:
    @echo "Running linter with auto-fix..."
    golangci-lint run --fix

# CI target
.PHONY: ci-test
ci-test: lint test-race test-coverage
    @echo "All CI tests passed!"

# Docker targets
.PHONY: docker-build
docker-build:
    @echo "Building Docker image..."
    docker build -t $(APP_NAME):latest .

.PHONY: docker-run
docker-run: docker-build
    @echo "Running Docker container..."
    docker run -p 8080:8080 -p 9091:9091 $(APP_NAME):latest

.PHONY: docker-compose-up
docker-compose-up:
    @echo "Starting services with docker-compose..."
    docker-compose up -d

.PHONY: docker-compose-down
docker-compose-down:
    @echo "Stopping services..."
    docker-compose down

# Development workflow
.PHONY: dev
dev: fmt tidy lint test
    @echo "Development checks completed!"

# Help
.PHONY: help
help:
    @echo "Available targets:"
    @echo ""
    @echo "Build & Run:"
    @echo "  build            - Build the application"
    @echo "  run              - Build and run the application"
    @echo "  clean            - Clean build artifacts"
    @echo ""
    @echo "Code Quality:"
    @echo "  fmt              - Format code"
    @echo "  tidy             - Run go mod tidy"
    @echo "  lint             - Run linter"
    @echo "  lint-fix         - Run linter with auto-fix"
    @echo ""
    @echo "Testing:"
    @echo "  test             - Run all tests"
    @echo "  test-short       - Run tests (skip integration tests)"
    @echo "  test-race        - Run tests with race detector"
    @echo "  test-coverage    - Run tests with coverage report"
    @echo "  test-integration - Run integration tests only"
    @echo "  benchmark        - Run benchmarks"
    @echo ""
    @echo "CI/CD:"
    @echo "  ci-test          - Run all CI tests (lint + race + coverage)"
    @echo "  dev              - Run development checks (fmt + tidy + lint + test)"
    @echo ""
    @echo "Docker:"
    @echo "  docker-build     - Build Docker image"
    @echo "  docker-run       - Build and run Docker container"
    @echo "  docker-compose-up   - Start all services with docker-compose"
    @echo "  docker-compose-down - Stop all services"
    @echo ""
    @echo "  help             - Show this help message"