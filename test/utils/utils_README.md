# test/utils/ Directory - Core Testing Utilities

## Purpose & Responsibility

The `test/utils/` directory contains the **core testing utilities and helper functions** for the Options Trading Bot testing infrastructure. This directory provides the foundation for all testing activities, including test setup, financial calculations with precision, time manipulation, data generation, and comprehensive test environment management.

## Architecture Role

In the Clean Architecture testing strategy, `test/utils/` serves as the **Universal Testing Support Layer** that:

- **Enables TDD**: Provides tools and utilities that make Test-Driven Development effective and efficient
- **Ensures Determinism**: Provides controllable time, data, and environment management for reproducible tests
- **Supports Financial Precision**: Offers specialized tools for testing monetary calculations with required accuracy
- **Facilitates Isolation**: Provides mechanisms for test isolation, cleanup, and parallel execution
- **Abstracts Complexity**: Simplifies complex testing scenarios through builders and generators

## Directory Structure & Files

```
test/utils/
├── utils_README.md           # This documentation file
├── test_helpers.go           # Core testing utilities and setup
├── financial_helpers.go      # Financial calculation utilities with precision
├── time_helpers.go           # Time manipulation and trading hours utilities
├── data_builders.go          # Test data builders and factories
├── test_environment.go       # Complete test environment management
├── test_logger.go            # Enterprise-grade infrastructure logging system ✅ NEW
└── test_infrastructure_test.go # Validation tests for the utilities
```

## Core Components

### 1. test_helpers.go - Foundation Testing Utilities

**Purpose**: Provides fundamental testing utilities, context management, and test setup infrastructure.

**Key Features**:
- **Test Context Management**: Creates contexts with appropriate timeouts
- **Temporary Resource Management**: Handles temp directories and files with automatic cleanup
- **Test Configuration**: Provides configurable test settings and parallel execution support
- **Test Setup Automation**: Comprehensive test environment setup with lifecycle management
- **Assertion Utilities**: Common assertion patterns and eventually-consistent testing

**Key Functions**:
```go
// Context and timeout management
func TestContext(t *testing.T) (context.Context, context.CancelFunc)
func TestContextWithTimeout(t *testing.T, timeout time.Duration) (context.Context, context.CancelFunc)

// Resource management
func TempDir(t *testing.T) string
func TempFile(t *testing.T, pattern string) (*os.File, string)
func CreateTestDataDir(t *testing.T) string

// Test setup
func NewTestSetup(t *testing.T) *TestSetup
func ParallelTest(t *testing.T)

// Assertion utilities
func Eventually(t *testing.T, condition func() bool, timeout time.Duration, message string)
func RequireEventually(t *testing.T, condition func() bool, timeout, interval time.Duration, msgAndArgs ...interface{})
```

**Usage Example**:
```go
func TestMyFeature(t *testing.T) {
    ParallelTest(t)

    setup := NewTestSetup(t)
    ctx, cancel := TestContext(t)
    defer cancel()

    // Test implementation
    // Cleanup is automatic
}
```

### 2. financial_helpers.go - Financial Precision Utilities

**Purpose**: Provides specialized utilities for testing financial calculations with configurable precision and proper decimal arithmetic.

**Key Features**:
- **Decimal Precision**: Uses shopspring/decimal for exact monetary calculations
- **Configurable Tolerances**: Multiple precision levels for different testing scenarios
- **Currency-Aware Operations**: Proper handling of monetary values with currency validation
- **Options Greeks Testing**: Specialized utilities for testing options pricing calculations
- **Profit/Loss Calculations**: Comprehensive P&L testing with percentage calculations

**Key Types**:
```go
// Precision configuration
type FinancialPrecision struct {
    PricePrecision      int32   // Decimal places for prices
    PercentagePrecision int32   // Decimal places for percentages
    CurrencyPrecision   int32   // Decimal places for currency
    Tolerance           float64 // Tolerance for floating point comparisons
}

// Precise monetary values
type Money struct {
    decimal.Decimal
    Currency string
}

// Percentage handling
type Percentage struct {
    decimal.Decimal
}

// Options Greeks for testing
type OptionsGreeks struct {
    Delta decimal.Decimal
    Gamma decimal.Decimal
    Theta decimal.Decimal
    Vega  decimal.Decimal
    Rho   decimal.Decimal
}
```

**Key Functions**:
```go
// Money operations
func NewMoney(amount float64, currency string) Money
func CalculateProfitLoss(entry, exit Money) Money
func CalculateProfitLossPercentage(entry, exit Money) Percentage

// Precision assertions
func AssertMoneyEqual(t *testing.T, expected, actual Money, precision *FinancialPrecision, msgAndArgs ...interface{})
func AssertPercentageEqual(t *testing.T, expected, actual Percentage, precision *FinancialPrecision, msgAndArgs ...interface{})
func AssertFinancialFloat(t *testing.T, expected, actual float64, msgAndArgs ...interface{})

// Trading calculations
func TradeProfitLossCalculation(entryPrice, exitPrice Money, quantity int, commissions Money) (Money, Percentage)
```

**Usage Example**:
```go
func TestProfitCalculation(t *testing.T) {
    precision := DefaultFinancialPrecision()

    entry := NewMoney(100.00, "USD")
    exit := NewMoney(110.00, "USD")

    profit := CalculateProfitLoss(entry, exit)
    expectedProfit := NewMoney(10.00, "USD")

    AssertMoneyEqual(t, expectedProfit, profit, precision)
}
```

### 3. time_helpers.go - Time Manipulation Utilities

**Purpose**: Provides controllable time providers and trading hours simulation for deterministic testing.

**Key Features**:
- **Mock Time Provider**: Controllable time that can be advanced, frozen, or set to specific moments
- **Trading Hours Simulation**: Realistic market hours and calendar functionality
- **Timer Mocking**: Mock timers that fire based on controlled time advancement
- **Timezone Support**: Proper handling of market timezones (NY, UTC, etc.)
- **Deterministic Testing**: Eliminates time-based test flakiness

**Key Types**:
```go
// Time provider interface for dependency injection
type TimeProvider interface {
    Now() time.Time
    Sleep(duration time.Duration)
    After(duration time.Duration) <-chan time.Time
    Since(t time.Time) time.Duration
    Until(t time.Time) time.Duration
}

// Mock implementation
type MockTimeProvider struct {
    currentTime time.Time
    // ... internal state
}

// Trading hours representation
type TradingHours struct {
    MarketOpen  time.Time
    MarketClose time.Time
    Timezone    *time.Location
}
```

**Key Functions**:
```go
// Time providers
func NewMockTimeProvider(startTime time.Time) *MockTimeProvider
func (m *MockTimeProvider) AdvanceTime(duration time.Duration)
func (m *MockTimeProvider) SetTime(t time.Time)

// Trading hours
func NewTradingHours(date time.Time, timezone *time.Location) *TradingHours
func (th *TradingHours) IsMarketOpen(t time.Time) bool
func (th *TradingHours) NextMarketOpen(from time.Time) time.Time

// Convenience functions
func NewYorkTime(year int, month time.Month, day, hour, min, sec int) time.Time
func MarketOpenTime(date time.Time) time.Time
func MarketCloseTime(date time.Time) time.Time
func Freeze(t time.Time) *MockTimeProvider
```

**Usage Example**:
```go
func TestTimeBasedLogic(t *testing.T) {
    // Freeze time at market open
    marketOpen := MarketOpenTime(time.Now())
    timeProvider := Freeze(marketOpen)

    // Test logic
    assert.True(t, isMarketTime(timeProvider.Now()))

    // Advance to market close
    timeProvider.AdvanceTime(6*time.Hour + 30*time.Minute)
    assert.False(t, isMarketTime(timeProvider.Now()))
}
```

### 4. data_builders.go - Test Data Builders and Factories

**Purpose**: Provides builder patterns and factories for creating realistic test data for stocks, options, trades, and market scenarios.

**Key Features**:
- **Fluent Builder APIs**: Easy-to-use builder patterns with method chaining
- **Realistic Data Generation**: Creates data that mimics real market conditions
- **FOTM Options Support**: Specialized builders for far out-of-the-money options
- **Scenario Building**: Complete market scenarios with correlated data
- **Random Data Generation**: Reproducible random data with configurable seeds

**Key Builders**:
```go
// Stock data builder
type StockBuilder struct {
    symbol        string
    price         float64
    openPrice     float64
    volume        int64
    changePercent float64
    timestamp     time.Time
}

// Options builder
type OptionBuilder struct {
    symbol           string
    underlyingSymbol string
    strike           float64
    expiry           time.Time
    optionType       string
    bid              float64
    ask              float64
    // ... other fields
}

// Options chain builder
type OptionsChainBuilder struct {
    underlyingSymbol string
    underlyingPrice  float64
    expiry           time.Time
    strikes          []float64
    fetchedAt        time.Time
}

// Trade builder
type TradeBuilder struct {
    id               string
    ticker           string
    underlyingSymbol string
    // ... other fields
}
```

**Key Functions**:
```go
// Builder creation
func NewStockBuilder() *StockBuilder
func NewOptionBuilder() *OptionBuilder
func NewOptionsChainBuilder() *OptionsChainBuilder
func NewTradeBuilder() *TradeBuilder

// Market scenario building
func NewMarketDataBuilder() *MarketDataBuilder
func (mdb *MarketDataBuilder) WithSignificantMovements() *MarketDataBuilder
func (mdb *MarketDataBuilder) WithOptionsChain(symbol string, underlyingPrice float64) *MarketDataBuilder

// Random data generation
func NewRandomDataGenerator(seed int64) *RandomDataGenerator
func (rdg *RandomDataGenerator) RandomSymbol() string
func (rdg *RandomDataGenerator) RandomPrice(min, max float64) float64
```

**Usage Example**:
```go
func TestTradeScenario(t *testing.T) {
    // Create a profitable AAPL trade
    trade := NewTradeBuilder().
        WithUnderlying("AAPL").
        WithStrike(155.0).
        WithPurchasePrice(5.50).
        WithProfitableExit().
        BuildTrade()

    assert.Equal(t, "AAPL", trade["underlying_symbol"])
    assert.Equal(t, "closed", trade["status"])

    // Create FOTM options chain
    chain := NewOptionsChainBuilder().
        WithUnderlying("AAPL", 150.0).
        WithFOTMStrikes().
        BuildOptionsChain()

    assert.NotEmpty(t, chain["calls"])
}
```

### 5. test_environment.go - Complete Test Environment Management

**Purpose**: Provides comprehensive test environment setup that orchestrates all testing utilities, mocks, and configurations for different testing scenarios.

### 6. test_logger.go - Enterprise-Grade Infrastructure Logging System ✅ **NEW**

**Purpose**: Provides production-quality logging infrastructure specifically designed for testing environments, offering complete visibility into system behavior during test execution.

**Key Features**:
- **Enterprise-Grade Logging**: 5 log levels with structured data and performance monitoring
- **Specialized Categories**: 10 distinct categories for comprehensive system coverage
- **Real-time Visibility**: See exactly what's happening in tests without reading code
- **Performance Monitoring**: Built-in statistics collection and metrics tracking
- **Method-level Tracing**: Detailed operation monitoring with TraceLogger
- **Configurable Output**: JSON and human-readable formats with buffering capabilities

**Key Types**:
```go
// Log levels for different severity levels
type LogLevel int
const (
    TRACE LogLevel = iota  // Detailed execution flow and method-level operations
    DEBUG                  // Component interactions and internal state changes
    INFO                   // Normal operational events and lifecycle changes
    WARN                   // Non-critical issues and rate limiting events
    ERROR                  // Error conditions and failures
)

// Log categories for different system components
type LogCategory string
const (
    CategoryServer      LogCategory = "SERVER"      // Mock server lifecycle and configuration
    CategoryRequest     LogCategory = "REQUEST"     // Incoming API request logging
    CategoryResponse    LogCategory = "RESPONSE"    // API response logging with timing
    CategoryRateLimit   LogCategory = "RATE_LIMIT"  // Token bucket operations and limits
    CategoryFailure     LogCategory = "FAILURE"     // Failure injection and circuit breakers
    CategoryMarketData  LogCategory = "MARKET_DATA" // Market data generation and simulation
    CategoryStats       LogCategory = "STATS"       // Performance metrics and reporting
    CategoryIntegration LogCategory = "INTEGRATION" // Cross-component integration
    CategoryLifecycle   LogCategory = "LIFECYCLE"   // Component startup/shutdown
    CategoryConfig      LogCategory = "CONFIG"      // Configuration loading and validation
)

// Enterprise-grade infrastructure logger
type InfrastructureLogger struct {
    mu              sync.RWMutex
    minLevel        LogLevel
    enabledCategories map[LogCategory]bool
    output          io.Writer
    jsonFormat      bool
    showTimestamp   bool
    showComponent   bool
    bufferSize      int
    buffer          []LogEntry
    stats           map[string]int64
}

// Logger configuration
type LoggerConfig struct {
    MinLevel          LogLevel
    EnabledCategories []LogCategory
    Output            io.Writer
    JSONFormat        bool
    ShowTimestamp     bool
    ShowComponent     bool
    BufferSize        int
}

// Structured log entry
type LogEntry struct {
    Timestamp   time.Time              `json:"timestamp"`
    Level       string                 `json:"level"`
    Category    string                 `json:"category"`
    Component   string                 `json:"component"`
    Event       string                 `json:"event"`
    Message     string                 `json:"message"`
    Data        map[string]interface{} `json:"data,omitempty"`
    Duration    *time.Duration         `json:"duration,omitempty"`
    RequestID   string                 `json:"request_id,omitempty"`
    TraceID     string                 `json:"trace_id,omitempty"`
}

// Method-level tracing
type TraceLogger struct {
    logger    *InfrastructureLogger
    component string
    method    string
    startTime time.Time
    data      map[string]interface{}
}
```

**Key Functions**:
```go
// Logger creation and configuration
func NewInfrastructureLogger(config *LoggerConfig) *InfrastructureLogger
func DefaultLoggerConfig() *LoggerConfig
func VerboseLoggerConfig() *LoggerConfig

// Core logging methods
func (il *InfrastructureLogger) Log(level LogLevel, category LogCategory, component, event, message string, data map[string]interface{})
func (il *InfrastructureLogger) LogWithDuration(level LogLevel, category LogCategory, component, event, message string, duration time.Duration, data map[string]interface{})

// Specialized logging methods
func (il *InfrastructureLogger) LogRequest(component, method, path, remoteAddr string, data map[string]interface{})
func (il *InfrastructureLogger) LogResponse(component string, statusCode int, duration time.Duration, data map[string]interface{})
func (il *InfrastructureLogger) LogServerStart(component, url string, config map[string]interface{})
func (il *InfrastructureLogger) LogServerStop(component string, stats map[string]interface{})
func (il *InfrastructureLogger) LogRateLimit(component string, allowed bool, remaining int, data map[string]interface{})
func (il *InfrastructureLogger) LogFailureInjection(component, failureType, reason string, data map[string]interface{})
func (il *InfrastructureLogger) LogMarketData(component, symbol string, dataType string, value interface{}, data map[string]interface{})
func (il *InfrastructureLogger) LogStats(component string, stats map[string]interface{})

// Statistics and monitoring
func (il *InfrastructureLogger) GetStats() map[string]int64
func (il *InfrastructureLogger) GetBufferedLogs(limit int) []LogEntry

// Global logger management
func GetGlobalLogger() *InfrastructureLogger
func SetGlobalLogger(logger *InfrastructureLogger)

// Convenience functions
func LogInfo(category LogCategory, component, message string, data map[string]interface{})
func LogDebug(category LogCategory, component, message string, data map[string]interface{})
func LogWarn(category LogCategory, component, message string, data map[string]interface{})
func LogError(category LogCategory, component, message string, data map[string]interface{})

// Method-level tracing
func StartTrace(component, method string, data map[string]interface{}) *TraceLogger
func (tl *TraceLogger) End(result string, resultData map[string]interface{})
func (tl *TraceLogger) EndWithError(err error, resultData map[string]interface{})
```

**Usage Examples**:
```go
// Configure comprehensive logging for testing
func setupVerboseLogging() {
    verboseLogger := testutils.NewInfrastructureLogger(testutils.VerboseLoggerConfig())
    testutils.SetGlobalLogger(verboseLogger)
}

// Log server lifecycle events
testutils.LogInfo(testutils.CategoryServer, "PolygonMockServer", "Server started", map[string]interface{}{
    "url": serverURL,
    "config": serverConfig,
})

// Log rate limiting decisions
logger.LogRateLimit("RateLimiter", allowed, remaining, map[string]interface{}{
    "request_count": requestCount,
    "limit_hits": limitHits,
})

// Log failure injection events
logger.LogFailureInjection("FailureInjector", "timeout", "Random failure triggered", map[string]interface{}{
    "failure_rate": 0.1,
    "roll": 0.05,
})

// Method-level tracing
trace := testutils.StartTrace("TradingEngine", "process_signal", map[string]interface{}{
    "symbol": "AAPL",
    "signal_type": "mispricing",
})

// Process the signal...

trace.End("success", map[string]interface{}{
    "trades_generated": 2,
    "processing_time": "150ms",
})

// Error tracing
if err != nil {
    trace.EndWithError(err, map[string]interface{}{
        "error_type": "validation_failed",
    })
}
```

**Configuration Examples**:
```go
// Minimal logging for fast tests
minimalConfig := &LoggerConfig{
    MinLevel: INFO,
    EnabledCategories: []LogCategory{CategoryServer, CategoryFailure},
    Output: os.Stdout,
    JSONFormat: false,
    ShowTimestamp: false,
    BufferSize: 100,
}

// Comprehensive logging for debugging
verboseConfig := &LoggerConfig{
    MinLevel: TRACE,
    EnabledCategories: []LogCategory{
        CategoryServer, CategoryRequest, CategoryResponse,
        CategoryRateLimit, CategoryFailure, CategoryMarketData,
        CategoryStats, CategoryIntegration, CategoryLifecycle, CategoryConfig,
    },
    Output: os.Stdout,
    JSONFormat: false,
    ShowTimestamp: true,
    ShowComponent: true,
    BufferSize: 1000,
}

// JSON logging for automated analysis
jsonConfig := &LoggerConfig{
    MinLevel: DEBUG,
    EnabledCategories: []LogCategory{CategoryStats, CategoryFailure},
    Output: logFile,
    JSONFormat: true,
    BufferSize: 500,
}
```

**Integration with Mock Infrastructure**:
The InfrastructureLogger is fully integrated throughout the mock infrastructure:

- **Rate Limiters**: Log token consumption, refill operations, and rate limit decisions
- **Failure Injectors**: Log failure evaluation, circuit breaker state, and injection decisions
- **Mock Servers**: Log server lifecycle, request/response cycles, and performance metrics
- **WebSocket Servers**: Log connection management, message broadcasting, and client interactions
- **Demo Applications**: Showcase comprehensive logging capabilities with real-time visibility

**Benefits for Testing**:
- **Complete Visibility**: See exactly what's happening during test execution without reading code
- **Performance Monitoring**: Built-in timing and statistics collection for performance analysis
- **Debugging Support**: Detailed logging helps identify issues quickly
- **Test Documentation**: Logs serve as documentation of system behavior during tests
- **Regression Detection**: Compare log patterns across test runs to detect regressions

**Key Features**:
- **Complete Environment Setup**: Orchestrates all testing components in a single setup
- **Mock Service Integration**: Provides pre-configured mock services with realistic behaviors
- **Scenario Building**: Builds complete testing scenarios for different trading conditions
- **Environment Types**: Supports unit, integration, and benchmark testing environments
- **Assertion Helpers**: Provides common assertion patterns for trading-specific operations

**Key Types**:
```go
// Complete test environment
type TestEnvironment struct {
    Config      *TestConfig
    Setup       *TestSetup
    Logger      *TestLogger
    TimeProvider TimeProvider

    // All mock services
    MarketData  *mocks.MockMarketDataProvider
    Scanner     *mocks.MockStockScanner
    // ... other mocks
}

// Scenario builder for complex test setups
type ScenarioBuilder struct {
    env *TestEnvironment
}

// Assertion helpers
type AssertionHelpers struct {
    t   *testing.T
    env *TestEnvironment
}
```

**Key Functions**:
```go
// Environment creation
func NewTestEnvironment(t *testing.T) *TestEnvironment
func NewIntegrationTestSetup(t *testing.T, duration time.Duration) *IntegrationTestSetup
func NewBenchmarkSetup(b *testing.B, dataSize int) *BenchmarkSetup

// Scenario building
func (env *TestEnvironment) NewScenario() *ScenarioBuilder
func (sb *ScenarioBuilder) WithSignificantStockMovement(symbol string, changePercent float64) *ScenarioBuilder
func (sb *ScenarioBuilder) WithMispricedOptions(symbol string, underlyingPrice float64) *ScenarioBuilder
func (sb *ScenarioBuilder) WithProfitableTradeExecution() *ScenarioBuilder

// Assertions
func (env *TestEnvironment) NewAssertions(t *testing.T) *AssertionHelpers
func (ah *AssertionHelpers) AssertTradeLogged(tradeID string)
func (ah *AssertionHelpers) AssertSignalGenerated(symbol string)
```

**Usage Example**:
```go
func TestCompleteTradeScenario(t *testing.T) {
    env := NewTestEnvironment(t).
        NewScenario().
        WithSignificantStockMovement("AAPL", 0.025). // 2.5% move
        WithMispricedOptions("AAPL", 150.0).
        WithProfitableTradeExecution().
        Build()

    assertions := env.NewAssertions(t)

    // Run trading logic
    // ...

    // Verify results
    assertions.AssertTradeLogged("trade-001")
    assertions.AssertSignalGenerated("AAPL")
}
```

## Testing Infrastructure Features

### Financial Precision Testing
- **Decimal Arithmetic**: All monetary calculations use precise decimal arithmetic
- **Configurable Tolerance**: Different precision levels for different testing scenarios
- **Currency Validation**: Ensures currency consistency in calculations
- **Rounding Control**: Proper rounding rules for financial calculations

### Time Control
- **Deterministic Testing**: Eliminates time-based test flakiness
- **Market Hours Simulation**: Realistic trading hours and calendar functionality
- **Time Advancement**: Controlled time progression for testing time-dependent logic
- **Timezone Support**: Proper handling of market timezones

### Test Isolation
- **Parallel Execution**: Tests can run in parallel without interference
- **Resource Cleanup**: Automatic cleanup of temporary resources
- **State Isolation**: Each test gets a clean environment
- **Mock Isolation**: Mock configurations don't leak between tests

### Performance Testing
- **Benchmark Support**: Specialized setup for performance testing
- **Memory Profiling**: Built-in memory allocation tracking
- **Large Dataset Generation**: Configurable data sizes for load testing
- **Reproducible Results**: Fixed seeds for consistent benchmark results

## Usage Guidelines

### For Unit Tests
```go
func TestMyFunction(t *testing.T) {
    ParallelTest(t)

    setup := NewTestSetup(t)
    precision := DefaultFinancialPrecision()

    // Use builders for test data
    stock := NewStockBuilder().
        WithSymbol("AAPL").
        WithPrice(150.0).
        BuildStockPrice()

    // Test with financial precision
    result := MyFunction(stock)
    AssertFinancialFloat(t, 150.0, result.Price)
}
```

### For Integration Tests
```go
func TestIntegration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }

    env := NewTestEnvironment(t).
        WithMarketOpen(true).
        WithTimeFreeze(MarketOpenTime(time.Now()))

    // Integration test logic
}
```

### For Benchmark Tests
```go
func BenchmarkCalculation(b *testing.B) {
    setup := NewBenchmarkSetup(b, 1000)
    defer setup.CleanupBenchmark()

    data := setup.GenerateLargeDataset()

    b.ResetTimer()
    b.ReportAllocs()

    for i := 0; i < b.N; i++ {
        _ = ExpensiveCalculation(data)
    }
}
```

## Best Practices

### Test Data Creation
- **Use Builders**: Always use builder patterns for creating test data
- **Realistic Data**: Ensure test data mimics real market conditions
- **Reproducible Seeds**: Use fixed seeds for reproducible random data
- **Edge Cases**: Include edge cases and boundary conditions

### Financial Testing
- **Use Decimal Types**: Always use Money and Percentage types for financial values
- **Appropriate Precision**: Choose appropriate precision levels for different scenarios
- **Currency Consistency**: Ensure currency consistency across calculations
- **Tolerance Levels**: Use appropriate tolerance levels for floating-point comparisons

### Time Testing
- **Mock Time**: Always use MockTimeProvider for time-dependent tests
- **Market Hours**: Use proper market hours and timezone handling
- **Deterministic Progression**: Advance time deterministically, not with real delays
- **Trading Calendar**: Consider market holidays and weekends

### Environment Management
- **Comprehensive Setup**: Use TestEnvironment for complex scenarios
- **Proper Cleanup**: Ensure all resources are properly cleaned up
- **Scenario Building**: Use scenario builders for complex test setups
- **Assertion Helpers**: Use provided assertion helpers for common patterns

## Dependencies

- **External**: github.com/stretchr/testify (assertions and mocks)
- **External**: github.com/shopspring/decimal (financial precision)
- **Internal**: github.com/options-bot/test/mocks (mock implementations)

## Performance Characteristics

- **Test Execution**: Optimized for parallel execution
- **Memory Usage**: Efficient memory management with resource pooling
- **Cleanup Overhead**: Minimal cleanup overhead with automated resource management
- **Data Generation**: Fast test data generation with caching where appropriate

This testing utilities directory provides the foundation for comprehensive, reliable, and maintainable testing of the Options Trading Bot, enabling confident Test-Driven Development of financial trading logic.