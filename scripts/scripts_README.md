# scripts/ Directory - Build, Deployment & Automation Scripts

## Purpose & Responsibility

The `scripts/` directory contains **automation scripts for build, deployment, testing, and operational tasks** of the Options Trading Bot. These scripts standardize common development and operational workflows, ensuring consistent processes across different environments and reducing the potential for human error in critical operations.

## Architecture Role

In Clean Architecture, this represents **Frameworks & Drivers** layer tools for:

- **Build Automation**: Compilation, testing, and packaging scripts
- **Deployment Automation**: Environment setup and application deployment
- **Operational Scripts**: Monitoring, maintenance, and troubleshooting tools
- **Development Tools**: Code quality, testing, and development workflow scripts

## Directory Structure

```
scripts/
├── build.sh                 # Primary build script
├── test.sh                  # Comprehensive testing script
├── deploy.sh               # Deployment automation
├── setup/                  # Environment setup scripts
│   ├── install-deps.sh       # Install development dependencies
│   ├── setup-dev.sh         # Development environment setup
│   ├── setup-prod.sh        # Production environment setup
│   └── install-tools.sh     # Install required tools
├── ci/                     # Continuous Integration scripts
│   ├── pipeline.sh          # Main CI pipeline script
│   ├── quality-check.sh     # Code quality validation
│   ├── security-scan.sh     # Security vulnerability scanning
│   └── performance-test.sh  # Performance testing
├── deployment/             # Deployment specific scripts
│   ├── docker-deploy.sh     # Docker deployment
│   ├── k8s-deploy.sh        # Kubernetes deployment
│   ├── rollback.sh          # Deployment rollback
│   └── health-check.sh      # Post-deployment health verification
├── maintenance/            # Operational maintenance scripts
│   ├── backup.sh            # Data backup automation
│   ├── cleanup.sh           # Log and data cleanup
│   ├── monitor.sh           # System monitoring
│   └── restart.sh           # Graceful application restart
├── data/                   # Data management scripts
│   ├── migrate.sh           # Data migration utilities
│   ├── export-trades.sh     # Trade data export
│   ├── import-config.sh     # Configuration import
│   └── validate-data.sh     # Data integrity validation
└── utilities/              # General utility scripts
    ├── generate-certs.sh    # SSL certificate generation
    ├── update-version.sh    # Version number management
    ├── format-code.sh       # Code formatting
    └── generate-docs.sh     # Documentation generation
```

## Core Build Scripts

### 1. Primary Build Script (build.sh)

```bash
#!/bin/bash
# Options Trading Bot - Primary Build Script
# Comprehensive build pipeline with error handling and validation

set -euo pipefail  # Exit on error, undefined vars, pipe failures

# Configuration
readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
readonly BUILD_DIR="$PROJECT_ROOT/build"
readonly VERSION_FILE="$PROJECT_ROOT/VERSION"

# Colors for output
readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $*"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $*"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $*"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $*"
}

# Error handling
handle_error() {
    local line_number=$1
    log_error "Build failed at line $line_number"
    cleanup_on_failure
    exit 1
}

trap 'handle_error $LINENO' ERR

# Cleanup function
cleanup_on_failure() {
    log_warning "Cleaning up after build failure..."
    rm -rf "$BUILD_DIR"/*.tmp
    # Additional cleanup as needed
}

# Check prerequisites
check_prerequisites() {
    log_info "Checking build prerequisites..."

    # Check Go version
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed"
        exit 1
    fi

    local go_version
    go_version=$(go version | awk '{print $3}' | sed 's/go//')
    local required_version="1.21"

    if ! printf '%s\n%s\n' "$required_version" "$go_version" | sort -V -C; then
        log_error "Go version $go_version is too old. Required: $required_version or later"
        exit 1
    fi

    log_success "Go version $go_version detected"

    # Check required tools
    local tools=("git" "docker" "make")
    for tool in "${tools[@]}"; do
        if ! command -v "$tool" &> /dev/null; then
            log_warning "$tool not found (optional but recommended)"
        fi
    done
}

# Get version information
get_version_info() {
    local version
    local build_time
    local commit

    if [[ -f "$VERSION_FILE" ]]; then
        version=$(cat "$VERSION_FILE")
    else
        version="dev"
    fi

    if command -v git &> /dev/null && git rev-parse --git-dir > /dev/null 2>&1; then
        commit=$(git rev-parse --short HEAD)
        if [[ -z "$(git status --porcelain)" ]]; then
            version="$version-$commit"
        else
            version="$version-$commit-dirty"
        fi
    else
        commit="unknown"
    fi

    build_time=$(date -u '+%Y-%m-%d_%H:%M:%S')

    export BUILD_VERSION="$version"
    export BUILD_TIME="$build_time"
    export BUILD_COMMIT="$commit"

    log_info "Build version: $BUILD_VERSION"
    log_info "Build time: $BUILD_TIME"
    log_info "Commit: $BUILD_COMMIT"
}

# Clean previous builds
clean_build() {
    log_info "Cleaning previous builds..."
    rm -rf "$BUILD_DIR"
    mkdir -p "$BUILD_DIR"
    log_success "Build directory cleaned"
}

# Download and verify dependencies
download_dependencies() {
    log_info "Downloading and verifying dependencies..."

    cd "$PROJECT_ROOT"

    # Download dependencies
    go mod download
    go mod verify

    # Tidy up modules
    go mod tidy

    log_success "Dependencies downloaded and verified"
}

# Run linting
run_linting() {
    log_info "Running code linting..."

    cd "$PROJECT_ROOT"

    # Format code
    if ! gofmt -l . | grep -q .; then
        log_success "Code formatting is correct"
    else
        log_error "Code formatting issues found:"
        gofmt -l .
        log_info "Run 'gofmt -w .' to fix formatting issues"
        exit 1
    fi

    # Run golangci-lint if available
    if command -v golangci-lint &> /dev/null; then
        log_info "Running golangci-lint..."
        golangci-lint run ./...
        log_success "Linting completed successfully"
    else
        log_warning "golangci-lint not found, skipping advanced linting"

        # Basic go vet
        go vet ./...
        log_success "Basic go vet completed"
    fi
}

# Run tests
run_tests() {
    log_info "Running tests..."

    cd "$PROJECT_ROOT"

    # Create coverage directory
    mkdir -p "$BUILD_DIR/coverage"

    # Run tests with coverage
    go test -v -race -coverprofile="$BUILD_DIR/coverage/coverage.out" ./...

    # Generate coverage report
    go tool cover -html="$BUILD_DIR/coverage/coverage.out" -o "$BUILD_DIR/coverage/coverage.html"

    # Check coverage threshold
    local coverage_percent
    coverage_percent=$(go tool cover -func="$BUILD_DIR/coverage/coverage.out" | grep total | awk '{print $3}' | sed 's/%//')

    log_info "Test coverage: $coverage_percent%"

    if (( $(echo "$coverage_percent < 70" | bc -l) )); then
        log_warning "Test coverage ($coverage_percent%) is below recommended threshold (70%)"
    else
        log_success "Test coverage meets threshold"
    fi
}

# Build application
build_application() {
    log_info "Building application..."

    cd "$PROJECT_ROOT"

    local ldflags="-X main.version=$BUILD_VERSION -X main.buildTime=$BUILD_TIME -X main.commit=$BUILD_COMMIT"

    # Build for current platform
    log_info "Building for current platform..."
    go build -ldflags "$ldflags" -o "$BUILD_DIR/options-bot" ./cmd/trader

    # Build for Linux (production target)
    log_info "Building for Linux (production)..."
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
        -ldflags "$ldflags" \
        -o "$BUILD_DIR/options-bot-linux" \
        ./cmd/trader

    # Build for Windows (if needed)
    log_info "Building for Windows..."
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
        -ldflags "$ldflags" \
        -o "$BUILD_DIR/options-bot.exe" \
        ./cmd/trader

    log_success "Application built successfully"
}

# Validate builds
validate_builds() {
    log_info "Validating built binaries..."

    local binaries=("$BUILD_DIR/options-bot" "$BUILD_DIR/options-bot-linux")

    for binary in "${binaries[@]}"; do
        if [[ -f "$binary" ]]; then
            log_success "Binary exists: $(basename "$binary")"

            # Check if binary is executable
            if [[ -x "$binary" ]]; then
                log_success "Binary is executable: $(basename "$binary")"
            else
                log_warning "Binary is not executable: $(basename "$binary")"
            fi

            # Get binary size
            local size
            size=$(du -h "$binary" | cut -f1)
            log_info "Binary size: $(basename "$binary") - $size"
        else
            log_error "Binary not found: $(basename "$binary")"
            exit 1
        fi
    done
}

# Generate build artifacts
generate_artifacts() {
    log_info "Generating build artifacts..."

    # Create build info file
    cat > "$BUILD_DIR/build-info.json" << EOF
{
    "version": "$BUILD_VERSION",
    "build_time": "$BUILD_TIME",
    "commit": "$BUILD_COMMIT",
    "go_version": "$(go version | awk '{print $3}')",
    "platform": "$(uname -s)/$(uname -m)",
    "built_by": "${USER:-unknown}",
    "build_host": "${HOSTNAME:-unknown}"
}
EOF

    # Create checksums
    cd "$BUILD_DIR"
    sha256sum options-bot* > checksums.sha256

    log_success "Build artifacts generated"
}

# Main build function
main() {
    local start_time
    start_time=$(date +%s)

    log_info "Starting Options Trading Bot build process..."

    check_prerequisites
    get_version_info
    clean_build
    download_dependencies
    run_linting
    run_tests
    build_application
    validate_builds
    generate_artifacts

    local end_time
    end_time=$(date +%s)
    local duration=$((end_time - start_time))

    log_success "Build completed successfully in ${duration} seconds"
    log_info "Build artifacts available in: $BUILD_DIR"

    # Display build summary
    echo
    log_info "Build Summary:"
    echo "  Version: $BUILD_VERSION"
    echo "  Built at: $BUILD_TIME"
    echo "  Commit: $BUILD_COMMIT"
    echo "  Artifacts:"
    ls -la "$BUILD_DIR"
    echo
    log_info "Next steps:"
    echo "  • Set up your .env file: cp .env.example .env"
    echo "  • Configure your API keys in .env"
    echo "  • Run the bot: ./build/options-bot"
    echo "  • Or deploy with Docker: make docker && docker-compose up"
}

# Script execution
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi
```

### 2. Comprehensive Testing Script (test.sh)

```bash
#!/bin/bash
# Comprehensive Testing Script for Options Trading Bot

set -euo pipefail

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
readonly TEST_OUTPUT_DIR="$PROJECT_ROOT/test-results"

# Test configuration
readonly UNIT_TEST_TIMEOUT="5m"
readonly INTEGRATION_TEST_TIMEOUT="10m"
readonly BENCHMARK_TIMEOUT="15m"
readonly COVERAGE_THRESHOLD=70

source "$SCRIPT_DIR/utilities/logging.sh"

# Setup test environment
setup_test_environment() {
    log_info "Setting up test environment..."

    # Create test output directory
    mkdir -p "$TEST_OUTPUT_DIR"/{unit,integration,benchmark,coverage}

    # Set test environment variables
    export GO_ENV=test
    export TEST_DATA_DIR="$PROJECT_ROOT/test/testdata"
    export TEST_CONFIG_FILE="$PROJECT_ROOT/configs/test.yaml"

    # Create test configuration if it doesn't exist
    if [[ ! -f "$TEST_CONFIG_FILE" ]]; then
        create_test_config
    fi

    log_success "Test environment setup complete"
}

# Create test configuration
create_test_config() {
    log_info "Creating test configuration..."

    cat > "$TEST_CONFIG_FILE" << EOF
app:
  environment: "test"
  debug: true

trading:
  paper_trading: true
  initial_balance: 10000.0
  max_positions: 5

data:
  primary:
    name: "mock"
    api_key: "test-key"
    base_url: "http://localhost:8080"

storage:
  data_dir: "./test/data"
  logs_dir: "./test/logs"
  trade_log_file: "test-trades.json"

logging:
  level: "debug"
  output: "stdout"
EOF

    log_success "Test configuration created"
}

# Run unit tests
run_unit_tests() {
    log_info "Running unit tests..."

    cd "$PROJECT_ROOT"

    # Run unit tests with coverage
    go test -v -race -timeout="$UNIT_TEST_TIMEOUT" \
        -coverprofile="$TEST_OUTPUT_DIR/coverage/unit.out" \
        -covermode=atomic \
        -tags="unit" \
        ./... 2>&1 | tee "$TEST_OUTPUT_DIR/unit/results.log"

    # Generate coverage report
    go tool cover -html="$TEST_OUTPUT_DIR/coverage/unit.out" \
        -o "$TEST_OUTPUT_DIR/coverage/unit.html"

    # Check coverage
    local coverage
    coverage=$(go tool cover -func="$TEST_OUTPUT_DIR/coverage/unit.out" | \
               grep total | awk '{print $3}' | sed 's/%//')

    log_info "Unit test coverage: $coverage%"

    if (( $(echo "$coverage < $COVERAGE_THRESHOLD" | bc -l) )); then
        log_warning "Unit test coverage below threshold ($COVERAGE_THRESHOLD%)"
        return 1
    fi

    log_success "Unit tests completed successfully"
}

# Run integration tests
run_integration_tests() {
    log_info "Running integration tests..."

    cd "$PROJECT_ROOT"

    # Start test dependencies (mock services, databases, etc.)
    start_test_dependencies

    # Wait for dependencies to be ready
    wait_for_dependencies

    # Run integration tests
    go test -v -timeout="$INTEGRATION_TEST_TIMEOUT" \
        -tags="integration" \
        ./test/integration/... 2>&1 | tee "$TEST_OUTPUT_DIR/integration/results.log"

    # Cleanup test dependencies
    cleanup_test_dependencies

    log_success "Integration tests completed successfully"
}

# Start test dependencies
start_test_dependencies() {
    log_info "Starting test dependencies..."

    # Start mock market data server
    if [[ -f "$PROJECT_ROOT/test/mocks/market-data-server.sh" ]]; then
        "$PROJECT_ROOT/test/mocks/market-data-server.sh" start &
        echo $! > "$TEST_OUTPUT_DIR/mock-server.pid"
    fi

    # Start test database (if needed)
    if command -v docker &> /dev/null; then
        docker run -d --name test-redis \
            -p 6380:6379 \
            redis:alpine >/dev/null
        echo "test-redis" > "$TEST_OUTPUT_DIR/test-containers.txt"
    fi
}

# Wait for test dependencies
wait_for_dependencies() {
    log_info "Waiting for test dependencies to be ready..."

    # Wait for mock server
    local retries=30
    while ! curl -s http://localhost:8080/health >/dev/null && [[ $retries -gt 0 ]]; do
        sleep 1
        ((retries--))
    done

    if [[ $retries -eq 0 ]]; then
        log_error "Mock server failed to start"
        return 1
    fi

    log_success "Test dependencies ready"
}

# Cleanup test dependencies
cleanup_test_dependencies() {
    log_info "Cleaning up test dependencies..."

    # Stop mock server
    if [[ -f "$TEST_OUTPUT_DIR/mock-server.pid" ]]; then
        local pid
        pid=$(cat "$TEST_OUTPUT_DIR/mock-server.pid")
        if kill -0 "$pid" 2>/dev/null; then
            kill "$pid"
        fi
        rm -f "$TEST_OUTPUT_DIR/mock-server.pid"
    fi

    # Stop test containers
    if [[ -f "$TEST_OUTPUT_DIR/test-containers.txt" ]]; then
        while IFS= read -r container; do
            docker stop "$container" >/dev/null 2>&1 || true
            docker rm "$container" >/dev/null 2>&1 || true
        done < "$TEST_OUTPUT_DIR/test-containers.txt"
        rm -f "$TEST_OUTPUT_DIR/test-containers.txt"
    fi

    log_success "Test dependencies cleaned up"
}

# Run benchmarks
run_benchmarks() {
    log_info "Running benchmark tests..."

    cd "$PROJECT_ROOT"

    # Run benchmarks
    go test -bench=. -benchmem -timeout="$BENCHMARK_TIMEOUT" \
        -run=^$ ./... 2>&1 | tee "$TEST_OUTPUT_DIR/benchmark/results.log"

    # Generate benchmark comparison (if previous results exist)
    if [[ -f "$TEST_OUTPUT_DIR/benchmark/previous.log" ]]; then
        log_info "Comparing with previous benchmark results..."
        if command -v benchcmp &> /dev/null; then
            benchcmp "$TEST_OUTPUT_DIR/benchmark/previous.log" \
                     "$TEST_OUTPUT_DIR/benchmark/results.log" | \
                     tee "$TEST_OUTPUT_DIR/benchmark/comparison.txt"
        fi
    fi

    # Save current results as previous for next run
    cp "$TEST_OUTPUT_DIR/benchmark/results.log" \
       "$TEST_OUTPUT_DIR/benchmark/previous.log"

    log_success "Benchmark tests completed"
}

# Run security tests
run_security_tests() {
    log_info "Running security tests..."

    # Vulnerability scanning with gosec
    if command -v gosec &> /dev/null; then
        gosec -fmt json -out "$TEST_OUTPUT_DIR/security.json" ./...
        log_success "Security scan completed"
    else
        log_warning "gosec not found, skipping security tests"
    fi

    # Check for common security issues
    if command -v nancy &> /dev/null; then
        go list -json -m all | nancy sleuth 2>&1 | \
            tee "$TEST_OUTPUT_DIR/vulnerability-scan.log"
    fi
}

# Generate test report
generate_test_report() {
    log_info "Generating test report..."

    local report_file="$TEST_OUTPUT_DIR/test-report.html"

    cat > "$report_file" << EOF
<!DOCTYPE html>
<html>
<head>
    <title>Options Trading Bot - Test Report</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .header { background: #f4f4f4; padding: 20px; border-radius: 5px; }
        .section { margin: 20px 0; }
        .success { color: green; }
        .warning { color: orange; }
        .error { color: red; }
        .code { background: #f9f9f9; padding: 10px; border-radius: 3px; }
    </style>
</head>
<body>
    <div class="header">
        <h1>Options Trading Bot - Test Report</h1>
        <p>Generated: $(date)</p>
        <p>Build: $(git rev-parse --short HEAD 2>/dev/null || echo "unknown")</p>
    </div>

    <div class="section">
        <h2>Test Summary</h2>
        <ul>
            <li>Unit Tests: $(grep -c "PASS:" "$TEST_OUTPUT_DIR/unit/results.log" 2>/dev/null || echo "0") passed</li>
            <li>Integration Tests: $(grep -c "PASS:" "$TEST_OUTPUT_DIR/integration/results.log" 2>/dev/null || echo "0") passed</li>
            <li>Coverage: $(go tool cover -func="$TEST_OUTPUT_DIR/coverage/unit.out" 2>/dev/null | grep total | awk '{print $3}' || echo "N/A")</li>
        </ul>
    </div>
</body>
</html>
EOF

    log_success "Test report generated: $report_file"
}

# Main test function
main() {
    local test_type="${1:-all}"
    local start_time
    start_time=$(date +%s)

    log_info "Starting test suite: $test_type"

    setup_test_environment

    case "$test_type" in
        "unit")
            run_unit_tests
            ;;
        "integration")
            run_integration_tests
            ;;
        "benchmark")
            run_benchmarks
            ;;
        "security")
            run_security_tests
            ;;
        "all")
            run_unit_tests
            run_integration_tests
            run_benchmarks
            run_security_tests
            ;;
        *)
            log_error "Unknown test type: $test_type"
            echo "Usage: $0 [unit|integration|benchmark|security|all]"
            exit 1
            ;;
    esac

    generate_test_report

    local end_time
    end_time=$(date +%s)
    local duration=$((end_time - start_time))

    log_success "Test suite completed in ${duration} seconds"
}

# Cleanup on exit
trap cleanup_test_dependencies EXIT

# Script execution
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi
```

## Deployment Scripts

### 3. Deployment Automation (deploy.sh)

```bash
#!/bin/bash
# Deployment Script for Options Trading Bot

set -euo pipefail

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

source "$SCRIPT_DIR/utilities/logging.sh"

# Deployment configuration
readonly DEPLOYMENT_TIMEOUT=300
readonly HEALTH_CHECK_RETRIES=30
readonly ROLLBACK_ENABLED=true

# Deploy to environment
deploy_to_environment() {
    local environment="$1"
    local version="$2"

    log_info "Deploying version $version to $environment environment..."

    case "$environment" in
        "development"|"dev")
            deploy_development "$version"
            ;;
        "staging"|"stage")
            deploy_staging "$version"
            ;;
        "production"|"prod")
            deploy_production "$version"
            ;;
        *)
            log_error "Unknown environment: $environment"
            exit 1
            ;;
    esac
}

# Development deployment
deploy_development() {
    local version="$1"

    log_info "Deploying to development environment..."

    # Build and start with Docker Compose
    cd "$PROJECT_ROOT"

    export BUILD_VERSION="$version"
    docker-compose -f docker-compose.dev.yml build
    docker-compose -f docker-compose.dev.yml up -d

    # Wait for health check
    wait_for_health_check "http://localhost:8081/health"

    log_success "Development deployment completed"
}

# Production deployment
deploy_production() {
    local version="$1"

    log_info "Deploying to production environment..."

    # Pre-deployment checks
    run_pre_deployment_checks "$version"

    # Create backup point
    create_deployment_backup

    # Deploy to Kubernetes
    deploy_to_kubernetes "$version"

    # Run post-deployment verification
    verify_deployment "$version"

    log_success "Production deployment completed"
}

# Kubernetes deployment
deploy_to_kubernetes() {
    local version="$1"

    log_info "Deploying to Kubernetes cluster..."

    # Update deployment with new image version
    kubectl set image deployment/options-bot \
        options-bot="options-bot:$version" \
        -n options-trading

    # Wait for rollout to complete
    kubectl rollout status deployment/options-bot \
        -n options-trading \
        --timeout="${DEPLOYMENT_TIMEOUT}s"

    log_success "Kubernetes deployment completed"
}

# Health check function
wait_for_health_check() {
    local health_url="$1"
    local retries="$HEALTH_CHECK_RETRIES"

    log_info "Waiting for application health check..."

    while [[ $retries -gt 0 ]]; do
        if curl -sf "$health_url" >/dev/null 2>&1; then
            log_success "Application is healthy"
            return 0
        fi

        log_info "Health check failed, retrying... ($retries attempts left)"
        sleep 10
        ((retries--))
    done

    log_error "Application failed health check after $HEALTH_CHECK_RETRIES attempts"
    return 1
}

# Rollback function
rollback_deployment() {
    local environment="$1"
    local target_version="${2:-previous}"

    log_warning "Rolling back deployment in $environment environment..."

    case "$environment" in
        "kubernetes"|"k8s")
            kubectl rollout undo deployment/options-bot -n options-trading
            kubectl rollout status deployment/options-bot -n options-trading
            ;;
        "docker")
            docker-compose down
            docker-compose up -d --build
            ;;
        *)
            log_error "Rollback not supported for environment: $environment"
            exit 1
            ;;
    esac

    log_success "Rollback completed"
}

# Main deployment function
main() {
    local action="${1:-deploy}"
    local environment="${2:-development}"
    local version="${3:-latest}"

    case "$action" in
        "deploy")
            deploy_to_environment "$environment" "$version"
            ;;
        "rollback")
            rollback_deployment "$environment" "$version"
            ;;
        "health-check")
            wait_for_health_check "http://localhost:8081/health"
            ;;
        *)
            echo "Usage: $0 [deploy|rollback|health-check] [environment] [version]"
            exit 1
            ;;
    esac
}

if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi
```

## Utility Scripts

### 4. Logging Utility (utilities/logging.sh)

```bash
#!/bin/bash
# Shared logging utilities for all scripts

# Colors
readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly PURPLE='\033[0;35m'
readonly CYAN='\033[0;36m'
readonly NC='\033[0m'

# Logging functions
log_debug() {
    if [[ "${DEBUG:-false}" == "true" ]]; then
        echo -e "${PURPLE}[DEBUG]${NC} $(date '+%Y-%m-%d %H:%M:%S') $*" >&2
    fi
}

log_info() {
    echo -e "${BLUE}[INFO]${NC} $(date '+%Y-%m-%d %H:%M:%S') $*"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $(date '+%Y-%m-%d %H:%M:%S') $*"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $(date '+%Y-%m-%d %H:%M:%S') $*" >&2
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $(date '+%Y-%m-%d %H:%M:%S') $*" >&2
}

log_step() {
    echo -e "${CYAN}[STEP]${NC} $(date '+%Y-%m-%d %H:%M:%S') $*"
}

# Progress indicators
show_progress() {
    local current="$1"
    local total="$2"
    local description="$3"
    local percent=$((current * 100 / total))
    local filled=$((percent / 2))
    local empty=$((50 - filled))

    printf "\r${BLUE}[PROGRESS]${NC} $description: ["
    printf "%*s" $filled '' | tr ' ' '='
    printf "%*s" $empty '' | tr ' ' '-'
    printf "] %d%% (%d/$total)" $percent $current $total
}

# Timer functions
start_timer() {
    export TIMER_START=$(date +%s)
}

end_timer() {
    local end_time=$(date +%s)
    local duration=$((end_time - TIMER_START))
    echo $duration
}

format_duration() {
    local duration="$1"
    local hours=$((duration / 3600))
    local minutes=$(((duration % 3600) / 60))
    local seconds=$((duration % 60))

    if [[ $hours -gt 0 ]]; then
        printf "%02d:%02d:%02d" $hours $minutes $seconds
    elif [[ $minutes -gt 0 ]]; then
        printf "%02d:%02d" $minutes $seconds
    else
        printf "%ds" $seconds
    fi
}
```

## Operational Scripts

### 5. Monitoring Script (maintenance/monitor.sh)

```bash
#!/bin/bash
# System monitoring script for Options Trading Bot

set -euo pipefail

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$(dirname "$SCRIPT_DIR")/utilities/logging.sh"

# Monitoring configuration
readonly CHECK_INTERVAL=60
readonly ALERT_THRESHOLD_CPU=80
readonly ALERT_THRESHOLD_MEMORY=85
readonly ALERT_THRESHOLD_DISK=90

# Check application health
check_application_health() {
    log_info "Checking application health..."

    local health_url="http://localhost:8081/health"

    if curl -sf "$health_url" >/dev/null 2>&1; then
        local health_status
        health_status=$(curl -s "$health_url" | jq -r '.status' 2>/dev/null || echo "unknown")

        if [[ "$health_status" == "healthy" ]]; then
            log_success "Application is healthy"
            return 0
        else
            log_warning "Application health status: $health_status"
            return 1
        fi
    else
        log_error "Application health check failed"
        return 1
    fi
}

# Check system resources
check_system_resources() {
    log_info "Checking system resources..."

    # CPU usage
    local cpu_usage
    cpu_usage=$(top -bn1 | grep "Cpu(s)" | awk '{print $2}' | sed 's/%us,//')

    if (( $(echo "$cpu_usage > $ALERT_THRESHOLD_CPU" | bc -l) )); then
        log_warning "High CPU usage: $cpu_usage%"
    else
        log_info "CPU usage: $cpu_usage%"
    fi

    # Memory usage
    local memory_usage
    memory_usage=$(free | grep Mem | awk '{printf "%.1f", $3/$2 * 100.0}')

    if (( $(echo "$memory_usage > $ALERT_THRESHOLD_MEMORY" | bc -l) )); then
        log_warning "High memory usage: $memory_usage%"
    else
        log_info "Memory usage: $memory_usage%"
    fi

    # Disk usage
    local disk_usage
    disk_usage=$(df / | tail -1 | awk '{print $5}' | sed 's/%//')

    if [[ $disk_usage -gt $ALERT_THRESHOLD_DISK ]]; then
        log_warning "High disk usage: $disk_usage%"
    else
        log_info "Disk usage: $disk_usage%"
    fi
}

# Check trading metrics
check_trading_metrics() {
    log_info "Checking trading metrics..."

    local metrics_url="http://localhost:8082/metrics"

    if curl -sf "$metrics_url" >/dev/null 2>&1; then
        # Extract key trading metrics
        local open_positions
        local daily_pnl
        local total_trades

        open_positions=$(curl -s "$metrics_url" | grep "open_positions" | awk '{print $2}' || echo "0")
        daily_pnl=$(curl -s "$metrics_url" | grep "daily_pnl" | awk '{print $2}' || echo "0")
        total_trades=$(curl -s "$metrics_url" | grep "total_trades" | awk '{print $2}' || echo "0")

        log_info "Open positions: $open_positions"
        log_info "Daily P&L: $daily_pnl"
        log_info "Total trades: $total_trades"
    else
        log_warning "Unable to fetch trading metrics"
    fi
}

# Main monitoring loop
monitor_continuously() {
    log_info "Starting continuous monitoring (interval: ${CHECK_INTERVAL}s)..."

    while true; do
        log_step "Running health checks..."

        check_application_health
        check_system_resources
        check_trading_metrics

        log_info "Monitoring cycle completed, sleeping for ${CHECK_INTERVAL} seconds..."
        sleep "$CHECK_INTERVAL"
    done
}

# One-time check
run_single_check() {
    log_info "Running single monitoring check..."

    check_application_health
    check_system_resources
    check_trading_metrics

    log_success "Monitoring check completed"
}

# Main function
main() {
    local mode="${1:-single}"

    case "$mode" in
        "continuous"|"daemon")
            monitor_continuously
            ;;
        "single"|"once")
            run_single_check
            ;;
        *)
            echo "Usage: $0 [continuous|single]"
            exit 1
            ;;
    esac
}

if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi
```

This comprehensive collection of scripts provides robust automation for all aspects of building, testing, deploying, and maintaining the Options Trading Bot, ensuring consistent and reliable operations across different environments and deployment scenarios.