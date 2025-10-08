# Options Trading Bot Makefile

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOLINT=golangci-lint

# Binary names
BINARY_NAME=options-bot
BINARY_UNIX=$(BINARY_NAME)_unix
BINARY_WINDOWS=$(BINARY_NAME).exe

# Directories
BUILD_DIR=build
CMD_DIR=./cmd/trader
COVERAGE_DIR=coverage

# Version and build info
VERSION := $(shell git describe --tags --always --dirty)
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
COMMIT := $(shell git rev-parse HEAD)

# Linker flags
LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.commit=$(COMMIT)"

.PHONY: all build clean test coverage lint fmt help dev run deps tidy

# Default target
all: deps fmt lint test build

# Help target
help:
	@echo "Available targets:"
	@echo "  all       - Run deps, fmt, lint, test, and build"
	@echo "  build     - Build the binary"
	@echo "  clean     - Clean build artifacts"
	@echo "  test      - Run tests"
	@echo "  coverage  - Run tests with coverage"
	@echo "  lint      - Run linter"
	@echo "  fmt       - Format code"
	@echo "  run       - Run the application"
	@echo "  dev       - Run in development mode with auto-reload"
	@echo "  deps      - Download dependencies"
	@echo "  tidy      - Tidy and verify dependencies"
	@echo "  docker    - Build Docker image"
	@echo "  compose   - Run with docker-compose"

# Build the binary
build: deps
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) -v $(CMD_DIR)

# Build for Linux
build-linux: deps
	@echo "Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_UNIX) -v $(CMD_DIR)

# Build for Windows
build-windows: deps
	@echo "Building for Windows..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_WINDOWS) -v $(CMD_DIR)

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -rf $(COVERAGE_DIR)

# Run tests
test: deps
	@echo "Running tests..."
	$(GOTEST) -v -race ./...

# Run tests with coverage
coverage: deps
	@echo "Running tests with coverage..."
	@mkdir -p $(COVERAGE_DIR)
	$(GOTEST) -v -race -coverprofile=$(COVERAGE_DIR)/coverage.out ./...
	$(GOCMD) tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@echo "Coverage report generated: $(COVERAGE_DIR)/coverage.html"

# Run benchmarks
bench: deps
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# Run linter
lint:
	@echo "Running linter..."
	$(GOLINT) run ./...

# Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) -s -w .

# Run the application
run: build
	@echo "Running $(BINARY_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

# Development mode with auto-reload (requires air)
dev:
	@echo "Starting development mode..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air not found. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "Running without auto-reload..."; \
		$(GOCMD) run $(CMD_DIR)/main.go; \
	fi

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOGET) ./...

# Tidy and verify dependencies
tidy:
	@echo "Tidying dependencies..."
	$(GOMOD) tidy
	$(GOMOD) verify

# Update dependencies
update:
	@echo "Updating dependencies..."
	$(GOGET) -u ./...
	$(GOMOD) tidy

# Install development tools
install-tools:
	@echo "Installing development tools..."
	$(GOGET) github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GOGET) github.com/cosmtrek/air@latest

# Build Docker image
docker:
	@echo "Building Docker image..."
	docker build -t options-bot:latest .

# Run with docker-compose
compose:
	@echo "Starting with docker-compose..."
	docker-compose up --build

# Stop docker-compose
compose-down:
	@echo "Stopping docker-compose..."
	docker-compose down

# Initialize project (run once)
init: install-tools deps
	@echo "Initializing project..."
	@mkdir -p data logs configs
	@echo "Project initialized. Run 'make help' for available commands."

# Check if required tools are installed
check-tools:
	@echo "Checking required tools..."
	@command -v go >/dev/null 2>&1 || { echo "Go is not installed"; exit 1; }
	@command -v docker >/dev/null 2>&1 || { echo "Docker is not installed"; exit 1; }
	@command -v docker-compose >/dev/null 2>&1 || { echo "Docker Compose is not installed"; exit 1; }
	@echo "All required tools are available"

# Pre-commit checks
pre-commit: fmt lint test
	@echo "Pre-commit checks completed successfully"

# CI pipeline
ci: deps fmt lint test coverage build
	@echo "CI pipeline completed successfully"