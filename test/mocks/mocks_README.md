# test/mocks/ Directory - Mock Implementations & Test Doubles

## Purpose & Responsibility

The `test/mocks/` directory contains **comprehensive mock implementations and test doubles** for all external dependencies and internal interfaces of the Options Trading Bot. This directory enables isolated, fast, and deterministic testing by providing controllable implementations of all system dependencies.

## Architecture Role

In the Clean Architecture testing strategy, `test/mocks/` serves as the **Dependency Isolation Layer** that:

- **Enables Unit Testing**: Provides isolated testing without external dependencies
- **Supports Integration Testing**: Allows testing of component interactions with controlled behaviors
- **Facilitates Scenario Testing**: Enables testing of complex scenarios with predictable outcomes
- **Provides Performance Testing**: Offers high-performance alternatives to real implementations
- **Ensures Determinism**: Eliminates external variability for consistent test results

## Directory Structure & Files

```
test/mocks/
├── mocks_README.md           # This documentation file
├── market_data_mock.go       # Market data provider mocks
├── trading_mock.go           # Trading strategy and execution mocks
├── storage_mock.go           # Storage layer mocks
├── providers/                # Future: specific provider mocks
└── server/ ✅                # Mock server implementations [COMPLETED]
    ├── rate_limiter.go           # Token bucket rate limiting with comprehensive logging
    ├── failure_injector.go       # Circuit breaker and failure simulation with logging
    ├── polygon_mock_server.go    # Polygon.io API simulation
    ├── websocket_mock_server.go  # Real-time WebSocket data feeds
    ├── tradier_mock_server.go    # Tradier broker API simulation
    ├── notification_mock_server.go # Discord/Slack webhook simulation
    └── monitoring_mock_server.go # Prometheus/AlertManager simulation
```

## Core Mock Categories

### 1. Market Data Mocks (`market_data_mock.go`)

**Purpose**: Provides mock implementations for all market data operations including stock prices, options chains, market scanning, and real-time data feeds.

#### MockMarketDataProvider

**Interface Coverage**: Primary market data access interface
```go
type MockMarketDataProvider struct {
    mock.Mock
    responses map[string]*MockStockPrice
    delays    map[string]time.Duration
    failures  map[string]error
}
```

**Key Capabilities**:
- **Stock Price Simulation**: Configurable stock price responses
- **Options Chain Generation**: Realistic options chain data
- **Network Delay Simulation**: Configurable delays for testing timeouts
- **Failure Injection**: Configurable failures for error handling tests
- **Rate Limiting Simulation**: Behavior consistent with real API rate limits

**Key Methods**:
```go
// Core market data operations
func (m *MockMarketDataProvider) GetStockPrice(ctx context.Context, symbol string) (*MockStockPrice, error)
func (m *MockMarketDataProvider) GetOptionsChain(ctx context.Context, symbol string, expiry time.Time) (*MockOptionsChain, error)
func (m *MockMarketDataProvider) StreamPrices(ctx context.Context, symbols []string) (<-chan *MockPriceUpdate, error)
func (m *MockMarketDataProvider) IsMarketOpen(ctx context.Context) (bool, error)

// Configuration methods for testing
func (m *MockMarketDataProvider) SetStockPrice(symbol string, price *MockStockPrice)
func (m *MockMarketDataProvider) SetDelay(symbol string, delay time.Duration)
func (m *MockMarketDataProvider) SetFailure(symbol string, err error)
func (m *MockMarketDataProvider) ClearConfiguration()
```

**Usage Example**:
```go
func TestStockPriceRetrieval(t *testing.T) {
    mockProvider := NewMockMarketDataProvider()

    // Configure mock response
    mockPrice := CreateMockStockPrice("AAPL", 150.0)
    mockProvider.SetStockPrice("AAPL", mockPrice)

    // Test the functionality
    price, err := mockProvider.GetStockPrice(context.Background(), "AAPL")

    assert.NoError(t, err)
    assert.Equal(t, "AAPL", price.Symbol)
    assert.Equal(t, 150.0, price.Price)
}
```

#### MockStockScanner

**Interface Coverage**: Stock movement detection and scanning
```go
type MockStockScanner struct {
    mock.Mock
}
```

**Key Methods**:
```go
func (m *MockStockScanner) ScanForMovements(ctx context.Context, threshold float64) ([]*MockStockMovement, error)
func (m *MockStockScanner) GetTopMovers(ctx context.Context, limit int) ([]*MockStockMovement, error)
```

#### MockOptionsAnalyzer

**Interface Coverage**: Options analysis and mispricing detection
```go
type MockOptionsAnalyzer struct {
    mock.Mock
}
```

**Key Methods**:
```go
func (m *MockOptionsAnalyzer) IdentifyFOTM(ctx context.Context, chain *MockOptionsChain, underlyingPrice float64) ([]*MockOption, error)
func (m *MockOptionsAnalyzer) DetectMispricing(ctx context.Context, options []*MockOption) ([]*MockMispricedOption, error)
func (m *MockOptionsAnalyzer) CalculateGreeks(ctx context.Context, option *MockOption, underlyingPrice float64) (*MockGreeks, error)
```

#### Mock Data Types

**Comprehensive data models for testing**:
```go
// Stock market data
type MockStockPrice struct {
    Symbol        string    `json:"symbol"`
    Price         float64   `json:"price"`
    Change        float64   `json:"change"`
    ChangePercent float64   `json:"change_percent"`
    Volume        int64     `json:"volume"`
    Timestamp     time.Time `json:"timestamp"`
}

// Options data
type MockOption struct {
    Symbol           string    `json:"symbol"`
    UnderlyingSymbol string    `json:"underlying_symbol"`
    Strike           float64   `json:"strike"`
    Expiry           time.Time `json:"expiry"`
    Type             string    `json:"type"`
    Bid              float64   `json:"bid"`
    Ask              float64   `json:"ask"`
    // ... complete options data structure
}

// Options chain
type MockOptionsChain struct {
    UnderlyingSymbol string                      `json:"underlying_symbol"`
    UnderlyingPrice  float64                     `json:"underlying_price"`
    Expiry           time.Time                   `json:"expiry"`
    Calls            map[float64]*MockOption     `json:"calls"`
    Puts             map[float64]*MockOption     `json:"puts"`
    FetchedAt        time.Time                   `json:"fetched_at"`
}
```

### 2. Trading & Execution Mocks (`trading_mock.go`)

**Purpose**: Provides mock implementations for trading strategies, signal generation, position management, and trade execution.

#### MockTradingStrategy

**Interface Coverage**: Core trading strategy interface
```go
type MockTradingStrategy struct {
    mock.Mock
}
```

**Key Methods**:
```go
func (m *MockTradingStrategy) Analyze(ctx context.Context, data *MockMarketData) ([]*MockTradeSignal, error)
func (m *MockTradingStrategy) GetName() string
func (m *MockTradingStrategy) GetParameters() map[string]interface{}
```

#### MockPositionManager

**Interface Coverage**: Position lifecycle management
```go
type MockPositionManager struct {
    mock.Mock
}
```

**Key Methods**:
```go
func (m *MockPositionManager) OpenPosition(ctx context.Context, signal *MockTradeSignal) (*MockPosition, error)
func (m *MockPositionManager) ClosePosition(ctx context.Context, positionID string, reason string) (*MockClosedPosition, error)
func (m *MockPositionManager) GetOpenPositions(ctx context.Context) ([]*MockPosition, error)
func (m *MockPositionManager) MonitorPositions(ctx context.Context) error
func (m *MockPositionManager) GetPosition(ctx context.Context, positionID string) (*MockPosition, error)
```

#### MockPaperTrader

**Interface Coverage**: Paper trading simulation
```go
type MockPaperTrader struct {
    mock.Mock
}
```

**Key Methods**:
```go
func (m *MockPaperTrader) ExecuteTrade(ctx context.Context, signal *MockTradeSignal) (*MockTrade, error)
func (m *MockPaperTrader) GetCurrentPrice(ctx context.Context, symbol string) (float64, error)
func (m *MockPaperTrader) SimulateSlippage(ctx context.Context, expectedPrice float64) float64
```

#### MockRiskManager

**Interface Coverage**: Risk assessment and control
```go
type MockRiskManager struct {
    mock.Mock
}
```

**Key Methods**:
```go
func (m *MockRiskManager) ValidateSignal(ctx context.Context, signal *MockTradeSignal) error
func (m *MockRiskManager) CalculatePositionSize(ctx context.Context, signal *MockTradeSignal, portfolio *MockPortfolio) (int, error)
func (m *MockRiskManager) CheckExitConditions(ctx context.Context, position *MockPosition, currentPrice float64) (*MockExitSignal, error)
```

#### Trading Data Types

**Complete trading data models**:
```go
// Trading signals
type MockTradeSignal struct {
    ID               string            `json:"id"`
    Symbol           string            `json:"symbol"`
    UnderlyingSymbol string            `json:"underlying_symbol"`
    Strike           float64           `json:"strike"`
    Expiry           time.Time         `json:"expiry"`
    OptionType       string            `json:"option_type"`
    Action           string            `json:"action"`
    Confidence       float64           `json:"confidence"`
    ExpectedPrice    float64           `json:"expected_price"`
    Quantity         int               `json:"quantity"`
    Reason           string            `json:"reason"`
    Priority         float64           `json:"priority"`
    Metadata         map[string]string `json:"metadata"`
    GeneratedAt      time.Time         `json:"generated_at"`
}

// Trading positions
type MockPosition struct {
    ID               string            `json:"id"`
    Symbol           string            `json:"symbol"`
    UnderlyingSymbol string            `json:"underlying_symbol"`
    Strike           float64           `json:"strike"`
    Expiry           time.Time         `json:"expiry"`
    OptionType       string            `json:"option_type"`
    Quantity         int               `json:"quantity"`
    EntryPrice       float64           `json:"entry_price"`
    CurrentPrice     float64           `json:"current_price"`
    ProfitLoss       float64           `json:"profit_loss"`
    ProfitLossPercent float64          `json:"profit_loss_percent"`
    Status           string            `json:"status"`
    OpenedAt         time.Time         `json:"opened_at"`
    LastUpdated      time.Time         `json:"last_updated"`
    ProfitTarget     float64           `json:"profit_target"`
    StopLoss         float64           `json:"stop_loss"`
    Metadata         map[string]string `json:"metadata"`
}

// Complete trades
type MockTrade struct {
    ID               string     `json:"id"`
    Ticker           string     `json:"ticker"`
    UnderlyingSymbol string     `json:"underlying_symbol"`
    Strike           float64    `json:"strike"`
    Expiry           time.Time  `json:"expiry"`
    OptionType       string     `json:"option_type"`
    Quantity         int        `json:"quantity"`
    PurchasePrice    float64    `json:"purchase_price"`
    SellPrice        *float64   `json:"sell_price,omitempty"`
    TimeBought       time.Time  `json:"time_bought"`
    TimeSold         *time.Time `json:"time_sold,omitempty"`
    ProfitPercentage *float64   `json:"profit_percentage,omitempty"`
    Status           string     `json:"status"`
    ExitReason       *string    `json:"exit_reason,omitempty"`
    ProfitLoss       float64    `json:"profit_loss"`
    TransactionCost  float64    `json:"transaction_cost"`
    SignalID         string     `json:"signal_id"`
    Strategy         string     `json:"strategy"`
}
```

### 3. Storage Mocks (`storage_mock.go`)

**Purpose**: Provides mock implementations for all data persistence operations including trade logging, state management, and JSON file operations.

### 4. Mock Server Infrastructure (`server/`) ✅ **COMPLETED**

**Purpose**: Provides production-quality mock servers that simulate all external API dependencies with realistic behavior, comprehensive logging, and advanced testing capabilities.

#### Rate Limiting System (`rate_limiter.go`)

**Interface Coverage**: Token bucket rate limiting for all mock servers
```go
type RateLimiter struct {
    mu             sync.Mutex
    tokens         int
    maxTokens      int
    refillRate     int // tokens per minute
    lastRefill     time.Time
    requestCount   int64
    rateLimitHits  int64
    logger         *testutils.InfrastructureLogger
    name           string // identifier for this rate limiter
}
```

**Key Features**:
- **Industry-Standard Algorithm**: Token bucket implementation matching real API providers
- **Configurable Limits**: Per-minute and burst limits for different services
- **Comprehensive Logging**: Detailed logging of token consumption, refill operations, and rate limit decisions
- **Statistics Tracking**: Request counts, rate limit hits, and performance metrics
- **Named Instances**: Multiple rate limiters with distinct logging identities

**Key Methods**:
```go
func NewRateLimiter(requestsPerMinute, burstLimit int) *RateLimiter
func NewRateLimiterWithName(name string, requestsPerMinute, burstLimit int) *RateLimiter
func (rl *RateLimiter) Allow() bool
func (rl *RateLimiter) Remaining() int
func (rl *RateLimiter) RequestCount() int64
func (rl *RateLimiter) RateLimitHits() int64
func (rl *RateLimiter) Reset()
```

#### Failure Injection System (`failure_injector.go`)

**Interface Coverage**: Configurable failure simulation with circuit breaker patterns
```go
type FailureInjector struct {
    mu               sync.RWMutex
    failureRate      float64
    timeoutRate      float64
    failureCount     int64
    timeoutCount     int64
    circuitBreakerOpen bool
    consecutiveFailures int
    customFailures   map[string]*InjectedFailure
    globalFailures   []*InjectedFailure
    logger           *testutils.InfrastructureLogger
    name             string // identifier for this injector
}
```

**Key Features**:
- **Circuit Breaker Patterns**: Automatic failure detection and recovery
- **Configurable Failure Types**: Timeout, server error, service unavailable, network error, invalid response, rate limit exceeded
- **Probability-Based Simulation**: Realistic failure rate simulation
- **Comprehensive Logging**: Detailed logging of failure evaluation, injection decisions, and circuit breaker state changes
- **Custom Failure Injection**: Endpoint-specific and global failure configuration

**Key Methods**:
```go
func NewFailureInjector(failureRate, timeoutRate float64) *FailureInjector
func NewFailureInjectorWithName(name string, failureRate, timeoutRate float64) *FailureInjector
func (fi *FailureInjector) ShouldFail() *InjectedFailure
func (fi *FailureInjector) GetStats() map[string]interface{}
func (fi *FailureInjector) OpenCircuitBreaker()
func (fi *FailureInjector) CloseCircuitBreaker()
func (fi *FailureInjector) Reset()
```

#### Polygon.io Mock Server (`polygon_mock_server.go`)

**Interface Coverage**: Complete Polygon.io API simulation
```go
type PolygonMockServer struct {
    server      *httptest.Server
    config      *PolygonServerConfig
    marketData  *fixtures.MarketDataFixtures
    rateLimiter *RateLimiter
    failureInjector *FailureInjector
    stats       *ServerStats
}
```

**Key Features**:
- **Complete API Coverage**: Stock prices, options chains, market calendar, historical data
- **Realistic Rate Limiting**: 5 requests/second with burst allowance (matches real API)
- **WebSocket Support**: Real-time market data streaming simulation
- **Market Simulation**: Dynamic price movements with volatility
- **Error Simulation**: API failures, authentication errors, timeouts
- **Configurable Latency**: 100-200ms typical response times

**Supported Endpoints**:
- `/v2/aggs/ticker/{ticker}/range/{multiplier}/{timespan}/{from}/{to}` - Historical aggregates
- `/v2/snapshot/locale/us/markets/stocks/tickers` - Market snapshot
- `/v3/reference/tickers` - Ticker reference data
- `/v2/reference/markets` - Market calendar
- **WebSocket streams** for real-time data

#### Tradier Mock Server (`tradier_mock_server.go`)

**Interface Coverage**: Complete Tradier broker API simulation
```go
type TradierMockServer struct {
    server      *httptest.Server
    config      *TradierServerConfig
    marketData  *fixtures.MarketDataFixtures
    rateLimiter *RateLimiter
    failureInjector *FailureInjector
    accounts    map[string]*TradierAccount
    orders      map[string]*TradierOrder
    positions   map[string]*TradierPosition
}
```

**Key Features**:
- **Complete Broker API**: Account management, order placement, position tracking
- **Realistic Trading Flow**: Order processing, fills, settlements, commission calculation
- **Account Simulation**: Margin, buying power, position calculations
- **Order Management**: Pending, filled, canceled, rejected states
- **Paper Trading Simulation**: Complete trade lifecycle without real money
- **P&L Calculations**: Real-time profit/loss tracking

**Supported Endpoints**:
- `/v1/accounts` - Account information
- `/v1/accounts/{account_id}/orders` - Order placement and management
- `/v1/accounts/{account_id}/positions` - Position tracking
- `/v1/accounts/{account_id}/balances` - Account balances
- `/v1/markets/quotes` - Real-time quotes
- `/v1/markets/options/chains` - Options chains

#### WebSocket Mock Server (`websocket_mock_server.go`)

**Interface Coverage**: Real-time data streaming simulation
```go
type WebSocketMockServer struct {
    server      *httptest.Server
    upgrader    websocket.Upgrader
    clients     map[*websocket.Conn]*ClientInfo
    marketData  *fixtures.MarketDataFixtures
    rateLimiter *RateLimiter
    config      *WebSocketServerConfig
    broadcasting bool
}
```

**Key Features**:
- **Real-time Data Streaming**: Live market data simulation
- **Multi-client Support**: Concurrent WebSocket connections
- **Heartbeat Mechanism**: Connection health monitoring
- **Message Broadcasting**: Efficient data distribution
- **Subscription Management**: Client-specific data filtering
- **Connection Resilience**: Automatic reconnection testing support

**Supported Data Types**:
- Stock price updates
- Options chain changes
- Market status updates
- Trading volume data
- Real-time quotes

#### Notification Mock Server (`notification_mock_server.go`)

**Interface Coverage**: Discord and Slack webhook simulation
```go
type NotificationMockServer struct {
    server          *httptest.Server
    config          *NotificationServerConfig
    failureInjector *FailureInjector
    discordLimiter  *RateLimiter
    slackLimiter    *RateLimiter
    discordStats    *WebhookStats
    slackStats      *WebhookStats
    webhookHistory  []WebhookMessage
}
```

**Key Features**:
- **Discord Webhooks**: Complete Discord API simulation with rate limiting
- **Slack Integration**: Webhook endpoints with payload validation
- **Message History**: Tracking and retrieval of sent notifications
- **Rate Limiting**: Discord (5/5s), Slack (1/1s) rate limits
- **Format Validation**: Discord embeds and Slack attachments
- **Failure Simulation**: Network issues, authentication failures

**Supported Endpoints**:
- `/discord/webhooks/{webhook_id}/{token}` - Discord webhook delivery
- `/slack/webhooks/{team_id}/{webhook_id}/{token}` - Slack webhook delivery

#### Monitoring Mock Server (`monitoring_mock_server.go`)

**Interface Coverage**: Prometheus and AlertManager simulation
```go
type MonitoringMockServer struct {
    server      *httptest.Server
    config      *MonitoringServerConfig
    rateLimiter *RateLimiter
    metrics     map[string]*MetricSeries
    alerts      map[string]*AlertRule
    activeAlerts map[string]*ActiveAlert
    dashboards  map[string]*Dashboard
}
```

**Key Features**:
- **Prometheus Compatibility**: Metrics collection and querying
- **AlertManager Simulation**: Alert rules and active alert management
- **Health Checks**: System component health monitoring
- **Metrics Collection**: Time-series data simulation
- **Dashboard Support**: Mock endpoints for visualization tools
- **Query Language**: Basic PromQL query simulation

**Supported Endpoints**:
- `/api/v1/query` - Prometheus query API
- `/api/v1/query_range` - Range queries
- `/api/v1/label/__name__/values` - Metric names
- `/api/v1/alerts` - Active alerts
- `/api/v1/rules` - Alert rules
- `/api/v1/status/buildinfo` - Build information

### Mock Server Usage Examples

#### Basic Setup
```go
// Initialize market data fixtures
marketData := fixtures.NewMarketDataFixtures()

// Create Polygon mock server
polygonConfig := server.DefaultPolygonConfig()
polygonServer := server.NewPolygonMockServer(polygonConfig, marketData)
defer polygonServer.Close()

// Create Tradier mock server
tradierConfig := server.DefaultTradierConfig()
tradierServer := server.NewTradierMockServer(tradierConfig, marketData)
defer tradierServer.Close()
```

#### Advanced Configuration
```go
// Configure high failure rate for resilience testing
config := server.DefaultPolygonConfig()
config.FailureRate = 0.1 // 10% failure rate
config.TimeoutRate = 0.05 // 5% timeout rate
config.BaseLatency = 500 * time.Millisecond

server := server.NewPolygonMockServer(config, marketData)

// Test system behavior under adverse conditions
testSystemResilience(server.URL())
```

#### Performance Testing
```go
// Configure for load testing
config := server.DefaultTradierConfig()
config.BaseLatency = 50 * time.Millisecond
config.RequestsPerMinute = 1000

server := server.NewTradierMockServer(config, marketData)

// Run concurrent trading simulation
benchmarkTradingPerformance(server.URL(), 100) // 100 concurrent traders
```

#### MockTradeLogger

**Interface Coverage**: Trade data persistence
```go
type MockTradeLogger struct {
    mock.Mock
    trades map[string]*MockTrade
}
```

**Key Features**:
- **In-Memory Storage**: Stores trades in memory for test verification
- **Thread-Safe Operations**: Concurrent access protection
- **Lifecycle Management**: Setup and cleanup automation

**Key Methods**:
```go
func (m *MockTradeLogger) LogTrade(ctx context.Context, trade *MockTrade) error
func (m *MockTradeLogger) GetTradeHistory(ctx context.Context, limit int) ([]*MockTrade, error)
func (m *MockTradeLogger) UpdatePortfolioStats(ctx context.Context, stats *MockPortfolioStats) error
func (m *MockTradeLogger) GetPortfolioStats(ctx context.Context) (*MockPortfolioStats, error)
func (m *MockTradeLogger) ExportTrades(ctx context.Context, format string) ([]byte, error)

// Test helper methods
func (m *MockTradeLogger) GetStoredTrade(id string) (*MockTrade, bool)
func (m *MockTradeLogger) ClearStoredTrades()
```

#### MockStateStore

**Interface Coverage**: Application state management
```go
type MockStateStore struct {
    mock.Mock
    state *MockAppState
}
```

**Key Methods**:
```go
func (m *MockStateStore) SaveState(ctx context.Context, state *MockAppState) error
func (m *MockStateStore) LoadState(ctx context.Context) (*MockAppState, error)
func (m *MockStateStore) Clear(ctx context.Context) error

// Test helper methods
func (m *MockStateStore) GetStoredState() *MockAppState
```

#### MockJSONStorage

**Interface Coverage**: JSON file operations
```go
type MockJSONStorage struct {
    mock.Mock
    data map[string]interface{}
}
```

**Key Methods**:
```go
func (m *MockJSONStorage) WriteJSON(ctx context.Context, filename string, data interface{}) error
func (m *MockJSONStorage) ReadJSON(ctx context.Context, filename string, target interface{}) error
func (m *MockJSONStorage) FileExists(filename string) bool
func (m *MockJSONStorage) DeleteFile(filename string) error
func (m *MockJSONStorage) BackupFile(filename string) error

// Test helper methods
func (m *MockJSONStorage) GetStoredData(filename string) (interface{}, bool)
func (m *MockJSONStorage) ClearStoredData()
```

#### Storage Data Types

**Complete storage data models**:
```go
// Portfolio statistics
type MockPortfolioStats struct {
    TotalTrades        int       `json:"total_trades"`
    WinningTrades      int       `json:"winning_trades"`
    LosingTrades       int       `json:"losing_trades"`
    WinRate            float64   `json:"win_rate"`
    TotalProfits       float64   `json:"total_profits"`
    TotalLosses        float64   `json:"total_losses"`
    NetProfitLoss      float64   `json:"net_profit_loss"`
    InitialInvestment  float64   `json:"initial_investment"`
    FinalInvestment    float64   `json:"final_investment"`
    MaxDrawdown        float64   `json:"max_drawdown"`
    CurrentDrawdown    float64   `json:"current_drawdown"`
    SharpeRatio        float64   `json:"sharpe_ratio"`
    ProfitFactor       float64   `json:"profit_factor"`
    AvgWinningTrade    float64   `json:"avg_winning_trade"`
    AvgLosingTrade     float64   `json:"avg_losing_trade"`
    LargestWin         float64   `json:"largest_win"`
    LargestLoss        float64   `json:"largest_loss"`
    LastUpdated        time.Time `json:"last_updated"`
}

// Application state
type MockAppState struct {
    Portfolio          *MockPortfolio             `json:"portfolio"`
    OpenTrades         map[string]*MockPosition   `json:"open_trades"`
    ClosedTrades       []*MockClosedPosition      `json:"closed_trades"`
    Configuration      map[string]interface{}     `json:"configuration"`
    TradingSession     *MockTradingSession        `json:"trading_session"`
    PerformanceMetrics *MockPortfolioStats        `json:"performance_metrics"`
    LastRuntime        time.Time                  `json:"last_runtime"`
    Version            string                     `json:"version"`
}
```

## Helper Functions & Factories

### Data Creation Helpers

**Convenient factory functions for creating mock objects with realistic defaults**:

```go
// Market data creation
func CreateMockStockPrice(symbol string, price float64) *MockStockPrice
func CreateMockOption(symbol, underlying string, strike float64, optionType string) *MockOption
func CreateMockOptionsChain(symbol string, underlyingPrice float64) *MockOptionsChain
func CreateMockStockMovement(symbol string, changePercent float64) *MockStockMovement

// Trading data creation
func CreateMockTradeSignal(symbol, underlying string, strike float64) *MockTradeSignal
func CreateMockPosition(signal *MockTradeSignal) *MockPosition
func CreateMockTrade(signal *MockTradeSignal) *MockTrade
func CreateMockPortfolio(initialBalance float64) *MockPortfolio

// Storage data creation
func CreateMockPortfolioStats() *MockPortfolioStats
func CreateMockAppState() *MockAppState
func CreateMockTradingSession() *MockTradingSession

// Comprehensive scenarios
func CreateMockMarketData() *MockMarketData
```

### Setup Utilities

**Utilities for common mock setup patterns**:

```go
// Storage test setup
type StorageTestSetup struct {
    TradeLogger *MockTradeLogger
    StateStore  *MockStateStore
    JSONStorage *MockJSONStorage
}

func NewStorageTestSetup() *StorageTestSetup
func (sts *StorageTestSetup) ConfigureDefaults()
func (sts *StorageTestSetup) Clear()
```

## Mock Behavior Configuration

### Basic Mock Setup

```go
func TestWithMockBehavior(t *testing.T) {
    mockProvider := NewMockMarketDataProvider()

    // Configure expected calls
    mockProvider.On("GetStockPrice", mock.Anything, "AAPL").Return(
        CreateMockStockPrice("AAPL", 150.0), nil)

    // Use the mock
    price, err := mockProvider.GetStockPrice(context.Background(), "AAPL")

    // Verify expectations
    assert.NoError(t, err)
    mockProvider.AssertExpectations(t)
}
```

### Advanced Mock Configuration

```go
func TestWithAdvancedMockBehavior(t *testing.T) {
    mockProvider := NewMockMarketDataProvider()

    // Configure delays and failures
    mockProvider.SetDelay("SLOW", 2*time.Second)
    mockProvider.SetFailure("ERROR", errors.New("network error"))

    // Configure conditional responses
    mockProvider.On("GetStockPrice", mock.Anything, "AAPL").Return(
        func(ctx context.Context, symbol string) *MockStockPrice {
            return CreateMockStockPrice(symbol, 150.0)
        }, nil)

    // Test behavior
    start := time.Now()
    _, err := mockProvider.GetStockPrice(context.Background(), "SLOW")
    duration := time.Since(start)

    assert.NoError(t, err)
    assert.GreaterOrEqual(t, duration, 2*time.Second)
}
```

### Scenario-Based Configuration

```go
func TestTradingScenario(t *testing.T) {
    env := NewTestEnvironment(t)

    // Configure market scenario
    env.MarketData.On("GetStockPrice", mock.Anything, "AAPL").Return(
        CreateMockStockPrice("AAPL", 150.0), nil)

    env.Scanner.On("ScanForMovements", mock.Anything, 0.02).Return(
        []*MockStockMovement{
            CreateMockStockMovement("AAPL", 0.025),
        }, nil)

    env.Analyzer.On("DetectMispricing", mock.Anything, mock.Anything).Return(
        []*MockMispricedOption{
            {Option: CreateMockOption("AAPL_C_155", "AAPL", 155.0, "call")},
        }, nil)

    // Test the complete scenario
    // ...
}
```

## Testing Patterns

### Unit Test Pattern

```go
func TestSingleComponent(t *testing.T) {
    ParallelTest(t)

    // Create specific mocks needed
    mockProvider := NewMockMarketDataProvider()
    mockLogger := NewMockTradeLogger()

    // Configure expected behavior
    mockProvider.On("GetStockPrice", mock.Anything, "AAPL").Return(
        CreateMockStockPrice("AAPL", 150.0), nil)
    mockLogger.On("LogTrade", mock.Anything, mock.Anything).Return(nil)

    // Test the component
    component := NewComponent(mockProvider, mockLogger)
    result, err := component.ProcessStock("AAPL")

    // Verify results and expectations
    assert.NoError(t, err)
    mockProvider.AssertExpectations(t)
    mockLogger.AssertExpectations(t)
}
```

### Integration Test Pattern

```go
func TestComponentIntegration(t *testing.T) {
    env := NewTestEnvironment(t)

    // Configure realistic scenario
    env.NewScenario().
        WithSignificantStockMovement("AAPL", 0.025).
        WithMispricedOptions("AAPL", 150.0).
        Build()

    // Test integration
    result := RunTradingCycle(env)

    // Verify integration results
    assertions := env.NewAssertions(t)
    assertions.AssertTradeLogged("expected-trade-id")
}
```

### Performance Test Pattern

```go
func BenchmarkWithMocks(b *testing.B) {
    setup := NewBenchmarkSetup(b, 1000)
    defer setup.CleanupBenchmark()

    // Generate large mock dataset
    data := setup.GenerateLargeDataset()

    // Configure mocks for performance
    setup.MarketData.On("GetStockPrice", mock.Anything, mock.Anything).Return(
        func(ctx context.Context, symbol string) *MockStockPrice {
            return CreateMockStockPrice(symbol, 100.0)
        }, nil)

    b.ResetTimer()
    b.ReportAllocs()

    for i := 0; i < b.N; i++ {
        _ = ProcessMarketData(data)
    }
}
```

## Mock Verification

### Call Verification

```go
// Verify specific calls were made
mockProvider.AssertCalled(t, "GetStockPrice", mock.Anything, "AAPL")

// Verify call count
mockProvider.AssertNumberOfCalls(t, "GetStockPrice", 1)

// Verify no unexpected calls
mockProvider.AssertExpectations(t)
```

### State Verification

```go
// Verify mock internal state
trade, exists := mockLogger.GetStoredTrade("trade-001")
assert.True(t, exists)
assert.Equal(t, "AAPL", trade.UnderlyingSymbol)

// Verify data was stored
data, exists := mockStorage.GetStoredData("portfolio.json")
assert.True(t, exists)
```

## Best Practices

### Mock Design
- **Interface Compliance**: Ensure mocks implement the same interfaces as real implementations
- **Realistic Behavior**: Configure mocks to behave like real systems (delays, errors, rate limits)
- **State Management**: Provide internal state access for test verification
- **Thread Safety**: Ensure mocks are safe for parallel test execution

### Test Organization
- **Mock Lifecycle**: Create, configure, use, verify, and cleanup mocks properly
- **Expectation Management**: Set clear expectations and verify them
- **Error Scenarios**: Test both success and failure scenarios
- **Edge Cases**: Include edge cases and boundary conditions

### Performance
- **Lightweight Operations**: Keep mock operations fast and lightweight
- **Memory Management**: Clean up mock state between tests
- **Realistic Delays**: Use delays sparingly and only when testing timeout behavior
- **Batch Operations**: Support batch operations for performance testing

## Dependencies

- **External**: github.com/stretchr/testify/mock (mock framework)
- **Internal**: No internal dependencies (mocks are self-contained)

## Thread Safety

All mock implementations in this directory are designed to be thread-safe:
- **Concurrent Access**: Safe for parallel test execution
- **State Protection**: Internal state is protected with mutexes where necessary
- **Isolation**: Mock instances are isolated between tests

This comprehensive mock infrastructure enables reliable, fast, and deterministic testing of all Options Trading Bot components, supporting both isolated unit testing and complex integration scenarios.