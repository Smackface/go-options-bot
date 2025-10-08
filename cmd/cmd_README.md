# cmd/ Directory - Application Entry Points

## Purpose & Responsibility

The `cmd/` directory contains the main application entry points for the Options Trading Bot. This follows the standard Go project layout convention where executable applications reside under `cmd/`. Each subdirectory represents a separate binary that can be built and deployed independently.

## Architecture Role

In the Clean Architecture pattern, the `cmd/` directory represents the **Frameworks & Drivers** layer - the outermost layer that contains the main application entry points. This layer is responsible for:

- Application bootstrapping and initialization
- Configuration loading and validation
- Dependency injection and service wiring
- Graceful shutdown handling
- Signal handling for UNIX-style process management

## Directory Structure

```
cmd/
└── trader/
    └── main.go     # Main trading bot application entry point
```

## Key Components

### trader/main.go

This is the primary executable for the Options Trading Bot. It serves as the composition root for the entire application, orchestrating the initialization and lifecycle management of all components.

**Key Responsibilities:**

1. **Application Lifecycle Management**
   - Initializes the trading application with proper configuration
   - Manages the application startup sequence
   - Handles graceful shutdown on termination signals
   - Implements timeout-based shutdown to prevent hanging processes

2. **Configuration Loading**
   - Loads configuration from multiple sources (files, environment variables, CLI flags)
   - Validates configuration completeness and correctness
   - Provides fallback to default configuration values

3. **Signal Handling**
   - Listens for SIGINT (Ctrl+C) and SIGTERM signals
   - Initiates graceful shutdown procedures
   - Ensures all resources are cleaned up properly

4. **Error Handling & Logging**
   - Captures and logs fatal errors during startup
   - Provides meaningful error messages for troubleshooting
   - Ensures proper exit codes for monitoring systems

## Implementation Details

### Dependency Injection Pattern

The main function uses dependency injection to wire up all application components:

```go
// Configuration is loaded first
cfg := loadConfig()

// Application is initialized with configuration
app := app.NewTradingApp(cfg)

// Application is started with context
app.Start(ctx)
```

### Context-Based Cancellation

The application uses Go's context pattern for propagating cancellation signals throughout the system:

- Root context is created with cancellation capability
- Context is passed to all major components
- Cancellation signal propagates through the entire system
- Components can check `ctx.Done()` to detect shutdown requests

### Graceful Shutdown

The shutdown sequence follows this pattern:

1. **Signal Reception**: OS signals are captured via `signal.Notify()`
2. **Context Cancellation**: Root context is cancelled to signal all goroutines
3. **Component Shutdown**: Each component receives cancellation and cleans up
4. **Timeout Protection**: Shutdown has a maximum timeout to prevent hanging
5. **Final Cleanup**: Resources are released and process exits cleanly

## Extension Points

### Adding New Executables

To add new executables (e.g., data importer, backtester, web dashboard):

1. Create new subdirectory under `cmd/`
2. Implement `main.go` with appropriate logic
3. Follow same patterns for configuration and shutdown
4. Update build scripts and Makefile

### Configuration Sources

The configuration loading can be extended to support:

- Command-line flags using `flag` or `cobra`
- Multiple configuration file formats (YAML, JSON, TOML)
- Remote configuration sources (etcd, Consul)
- Environment-specific overrides

## Build & Deployment

### Building the Binary

```bash
# Build for current platform
go build -o build/options-bot ./cmd/trader

# Build with version information
go build -ldflags "-X main.version=v1.0.0" -o build/options-bot ./cmd/trader

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o build/options-bot-linux ./cmd/trader
```

### Running the Application

```bash
# Run directly
./build/options-bot

# Run with environment variables
PRIMARY_API_KEY=your_key ./build/options-bot

# Run with custom config file
CONFIG_FILE=./configs/production.yaml ./build/options-bot
```

## Design Decisions

### Single vs Multiple Binaries

**Current Choice: Single Binary (`trader`)**
- Simpler deployment and operations
- Reduced complexity for MVP
- All functionality in one process

**Future Consideration: Multiple Binaries**
- `trader`: Core trading engine
- `backtest`: Historical backtesting
- `dashboard`: Web interface
- `importer`: Data import utilities

### Configuration Strategy

**Hierarchical Configuration Loading:**
1. Default values (hardcoded)
2. Configuration file
3. Environment variables
4. Command-line flags

This allows for flexible deployment across different environments while maintaining sensible defaults.

### Error Handling Philosophy

**Fail Fast at Startup:**
- Configuration errors cause immediate exit
- Missing dependencies are detected early
- Invalid states are caught before trading begins

**Graceful Degradation at Runtime:**
- Temporary failures don't crash the application
- Retry mechanisms handle transient errors
- Circuit breakers prevent cascade failures

## Monitoring & Observability

The main application provides several observability hooks:

- **Health Checks**: HTTP endpoint for container health monitoring
- **Metrics**: Prometheus-compatible metrics endpoint
- **Logging**: Structured logging with configurable levels
- **Tracing**: Distributed tracing for request flows

## Security Considerations

- **Secrets Management**: API keys loaded from environment, never hardcoded
- **Process Isolation**: Application runs as non-root user in containers
- **Resource Limits**: Memory and CPU limits enforced
- **Signal Security**: Only handles safe termination signals

## Performance Characteristics

- **Startup Time**: ~1-3 seconds for full initialization
- **Memory Usage**: ~50-100MB baseline, scales with position count
- **CPU Usage**: Low baseline, spikes during market scans
- **Shutdown Time**: <5 seconds for graceful termination

This design ensures the application is production-ready with proper lifecycle management, observability, and operational characteristics suitable for automated trading systems.