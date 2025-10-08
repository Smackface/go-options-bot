# test/ Directory - Comprehensive Testing Suite

## Purpose & Responsibility

The `test/` directory contains the **comprehensive testing infrastructure** for the Options Trading Bot, implementing multiple testing strategies including unit tests, integration tests, end-to-end tests, performance tests, and specialized financial trading scenarios. This directory ensures the reliability, correctness, and performance of all trading operations under various market conditions.

## Architecture Role

In Clean Architecture, testing spans all layers and serves multiple purposes:

- **Regression Prevention**: Ensuring changes don't break existing functionality
- **Documentation**: Tests serve as executable documentation of system behavior
- **Design Validation**: Testing validates architectural decisions and interfaces
- **Confidence Building**: Comprehensive testing enables confident deployments

## Directory Structure

```
test/
├── unit/                    # Unit tests for individual components
│   ├── trading/                # Trading logic unit tests
│   │   ├── strategy_test.go      # Trading strategy tests
│   │   ├── analyzer_test.go      # Market analysis tests
│   │   └── signals_test.go       # Signal generation tests
│   ├── execution/              # Execution layer unit tests
│   │   ├── paper_trader_test.go  # Paper trading tests
│   │   ├── positions_test.go     # Position management tests
│   │   └── risk_test.go          # Risk management tests
│   ├── data/                   # Data layer unit tests
│   │   ├── providers_test.go     # Data provider tests
│   │   ├── scanner_test.go       # Market scanner tests
│   │   └── models_test.go        # Data model tests
│   └── storage/               # Storage layer unit tests
│       ├── logs_test.go          # Trade logging tests
│       ├── state_test.go         # State management tests
│       └── json_test.go          # JSON operations tests
├── integration/             # Integration tests
│   ├── api/                    # API integration tests
│   │   ├── market_data_test.go   # Market data API tests
│   │   └── provider_test.go      # Provider integration tests
│   ├── database/               # Database integration tests
│   │   └── persistence_test.go   # Data persistence tests
│   └── external/               # External service tests
│       └── brokers_test.go       # Broker integration tests
├── e2e/                     # End-to-end tests
│   ├── trading_scenarios/      # Complete trading scenarios
│   │   ├── fotm_strategy_test.go # FOTM strategy E2E tests
│   │   ├── risk_limits_test.go   # Risk management E2E tests
│   │   └── portfolio_test.go     # Portfolio management E2E tests
│   └── system/                 # System-level E2E tests
│       ├── startup_test.go       # Application startup tests
│       ├── shutdown_test.go      # Graceful shutdown tests
│       └── recovery_test.go      # Error recovery tests
├── performance/             # Performance and load tests
│   ├── benchmarks/             # Benchmark tests
│   │   ├── trading_bench_test.go # Trading performance benchmarks
│   │   ├── data_bench_test.go    # Data processing benchmarks
│   │   └── storage_bench_test.go # Storage performance benchmarks
│   ├── load/                   # Load testing
│   │   ├── market_data_load.go   # Market data load tests
│   │   └── concurrent_trading.go # Concurrent trading tests
│   └── stress/                 # Stress testing
│       ├── memory_stress.go      # Memory usage stress tests
│       └── api_stress.go         # API rate limit stress tests
├── mocks/                   # Mock implementations and test doubles
│   ├── market_data_mock.go     # Mock market data provider
│   ├── broker_mock.go          # Mock broker interface
│   ├── storage_mock.go         # Mock storage implementations
│   └── server/                 # Mock servers for testing
│       ├── market_data_server.go # Mock market data server
│       └── broker_server.go      # Mock broker server
├── fixtures/                # Test data and fixtures
│   ├── market_data/            # Sample market data
│   │   ├── stock_prices.json     # Stock price test data
│   │   ├── options_chains.json   # Options chain test data
│   │   └── movements.json        # Stock movement test data
│   ├── trades/                 # Sample trade data
│   │   ├── successful_trades.json # Successful trade examples
│   │   ├── failed_trades.json    # Failed trade examples
│   │   └── portfolios.json       # Portfolio state examples
│   └── configurations/         # Test configurations
│       ├── test_config.yaml      # Test configuration
│       └── mock_config.yaml      # Mock service configuration
├── utils/                   # Test utilities and helpers
│   ├── test_helpers.go         # Common test helper functions
│   ├── data_generators.go      # Test data generation utilities
│   ├── assertions.go           # Custom assertion functions
│   └── cleanup.go              # Test cleanup utilities
└── coverage/                # Test coverage reports
    ├── coverage.html           # HTML coverage report
    ├── coverage.out            # Coverage data file
    └── coverage_by_package.txt # Package-level coverage breakdown
```

## Testing Philosophy & Strategy

### 1. Test Pyramid Implementation

```
                    E2E Tests (Few)
                   /             \
              Integration Tests (Some)
             /                       \
        Unit Tests (Many)             \
       /                               \
   Fast, Isolated,                 Slow, Realistic,
   Deterministic                   End-to-End
```

### 2. Testing Principles

#### Deterministic Testing
All tests must be deterministic and repeatable:

```go
// Good: Deterministic test with controlled time
func TestTradeTimeout(t *testing.T) {
    mockTime := time.Date(2023, 10, 15, 9, 30, 0, 0, time.UTC)
    timeProvider := &MockTimeProvider{currentTime: mockTime}

    trader := NewPaperTrader(WithTimeProvider(timeProvider))
    // Test logic with controlled time
}

// Bad: Non-deterministic test
func TestTradeTimeout(t *testing.T) {
    trader := NewPaperTrader()
    time.Sleep(time.Second) // Flaky timing dependency
    // Test logic with real time
}
```

#### Fast Feedback
Unit tests should execute quickly to enable rapid development cycles:

```go
func TestOptionsPricingCalculation(t *testing.T) {
    // Fast test without external dependencies
    calculator := NewGreeksCalculator()

    option := &Option{
        Strike: 100.0,
        Expiry: time.Now().Add(30 * 24 * time.Hour),
        ImpliedVol: 0.25,
    }

    greeks, err := calculator.Calculate(option, 105.0)

    assert.NoError(t, err)
    assert.InDelta(t, 0.6, greeks.Delta, 0.1)
}
```

#### Comprehensive Coverage
Tests cover happy paths, edge cases, and error conditions:

```go
func TestPositionManager_OpenPosition(t *testing.T) {
    tests := []struct {
        name          string
        signal        *TradeSignal
        setup         func(*testing.T) *PositionManager
        expectError   bool
        expectedError string
    }{
        {
            name: "successful_position_creation",
            signal: validTradeSignal(),
            setup: setupValidPositionManager,
            expectError: false,
        },
        {
            name: "position_limit_exceeded",
            signal: validTradeSignal(),
            setup: setupPositionManagerAtLimit,
            expectError: true,
            expectedError: "position limit exceeded",
        },
        {
            name: "invalid_signal",
            signal: invalidTradeSignal(),
            setup: setupValidPositionManager,
            expectError: true,
            expectedError: "invalid trade signal",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            pm := tt.setup(t)
            position, err := pm.OpenPosition(context.Background(), tt.signal)

            if tt.expectError {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.expectedError)
                assert.Nil(t, position)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, position)
                assert.Equal(t, tt.signal.Symbol, position.Symbol)
            }
        })
    }
}
```

## Unit Testing Strategy

### 1. Trading Logic Unit Tests

```go
// test/unit/trading/strategy_test.go
package trading

import (
    "context"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"

    "github.com/options-bot/internal/trading/strategy"
    "github.com/options-bot/pkg/types"
    "github.com/options-bot/test/mocks"
)

func TestFOTMMispricingStrategy_Analyze(t *testing.T) {
    t.Parallel()

    mockAnalyzer := &mocks.MockOptionsAnalyzer{}
    strategy := strategy.NewFOTMMispricingStrategy(
        0.02, // 2% stock movement threshold
        0.20, // 20% FOTM threshold
        0.70, // 70% confidence threshold
        mockAnalyzer,
    )

    t.Run("generates_signals_for_significant_movements", func(t *testing.T) {
        // Setup test data
        marketData := &types.MarketData{
            StockMovements: []*types.StockMovement{
                {
                    Symbol:        "AAPL",
                    CurrentPrice:  150.0,
                    ChangePercent: 0.025, // 2.5% movement
                    DetectedAt:    time.Now(),
                },
            },
            OptionsChains: []*types.OptionsChain{
                createTestOptionsChain("AAPL", 150.0),
            },
        }

        // Setup mock expectations
        fotmOptions := []*types.Option{
            createTestOption("AAPL", 180.0, types.Call), // 20% OTM
        }
        mockAnalyzer.On("IdentifyFOTM", mock.Anything, mock.Anything, 150.0).
            Return(fotmOptions, nil)

        mispricedOptions := []*types.MispricedOption{
            {
                Option:      fotmOptions[0],
                Confidence:  0.75,
                PricingGap:  0.10,
                DetectedAt:  time.Now(),
            },
        }
        mockAnalyzer.On("DetectMispricing", mock.Anything, fotmOptions).
            Return(mispricedOptions, nil)

        // Execute test
        signals, err := strategy.Analyze(context.Background(), marketData)

        // Verify results
        assert.NoError(t, err)
        assert.Len(t, signals, 1)
        assert.Equal(t, "AAPL", signals[0].UnderlyingSymbol)
        assert.Equal(t, 180.0, signals[0].Strike)
        assert.Equal(t, types.Call, signals[0].OptionType)
        assert.Equal(t, 0.75, signals[0].Confidence)

        mockAnalyzer.AssertExpectations(t)
    })

    t.Run("filters_movements_below_threshold", func(t *testing.T) {
        marketData := &types.MarketData{
            StockMovements: []*types.StockMovement{
                {
                    Symbol:        "MSFT",
                    CurrentPrice:  300.0,
                    ChangePercent: 0.015, // 1.5% movement (below 2% threshold)
                    DetectedAt:    time.Now(),
                },
            },
        }

        signals, err := strategy.Analyze(context.Background(), marketData)

        assert.NoError(t, err)
        assert.Empty(t, signals, "Should not generate signals for movements below threshold")
    })

    t.Run("filters_low_confidence_mispricing", func(t *testing.T) {
        marketData := &types.MarketData{
            StockMovements: []*types.StockMovement{
                {
                    Symbol:        "GOOGL",
                    CurrentPrice:  2800.0,
                    ChangePercent: 0.03, // 3% movement
                    DetectedAt:    time.Now(),
                },
            },
            OptionsChains: []*types.OptionsChain{
                createTestOptionsChain("GOOGL", 2800.0),
            },
        }

        fotmOptions := []*types.Option{
            createTestOption("GOOGL", 3360.0, types.Call), // 20% OTM
        }
        mockAnalyzer.On("IdentifyFOTM", mock.Anything, mock.Anything, 2800.0).
            Return(fotmOptions, nil)

        lowConfidenceMispricing := []*types.MispricedOption{
            {
                Option:     fotmOptions[0],
                Confidence: 0.60, // Below 70% threshold
                PricingGap: 0.05,
                DetectedAt: time.Now(),
            },
        }
        mockAnalyzer.On("DetectMispricing", mock.Anything, fotmOptions).
            Return(lowConfidenceMispricing, nil)

        signals, err := strategy.Analyze(context.Background(), marketData)

        assert.NoError(t, err)
        assert.Empty(t, signals, "Should not generate signals for low confidence mispricing")

        mockAnalyzer.AssertExpectations(t)
    })
}

func createTestOptionsChain(symbol string, underlyingPrice float64) *types.OptionsChain {
    expiry := time.Now().Add(30 * 24 * time.Hour) // 30 days out

    return &types.OptionsChain{
        UnderlyingSymbol: symbol,
        UnderlyingPrice:  underlyingPrice,
        Expiry:          expiry,
        Calls:           make(map[float64]types.Option),
        Puts:            make(map[float64]types.Option),
        FetchedAt:       time.Now(),
    }
}

func createTestOption(symbol string, strike float64, optionType types.OptionType) *types.Option {
    return &types.Option{
        Symbol:           fmt.Sprintf("%s_%s_%.0f", symbol, optionType, strike),
        UnderlyingSymbol: symbol,
        Strike:          strike,
        Expiry:          time.Now().Add(30 * 24 * time.Hour),
        Type:            optionType,
        Bid:             1.50,
        Ask:             1.60,
        Mark:            1.55,
        Volume:          100,
        OpenInterest:    500,
        ImpliedVol:      0.25,
        LastUpdated:     time.Now(),
    }
}
```

### 2. Risk Management Unit Tests

```go
// test/unit/execution/risk_test.go
func TestRiskManager_ValidateSignal(t *testing.T) {
    t.Parallel()

    riskLimits := &types.RiskLimits{
        MaxPositions:     10,
        MaxRiskPerTrade:  0.02, // 2%
        MaxPortfolioRisk: 0.10, // 10%
    }

    portfolio := &types.Portfolio{
        Balance:     10000.0,
        Positions:   make([]*types.Position, 5), // 5 open positions
    }

    riskManager := risk.NewRiskManager(riskLimits, portfolio)

    t.Run("validates_position_limit", func(t *testing.T) {
        // Fill portfolio to position limit
        portfolio.Positions = make([]*types.Position, 10)

        signal := &types.TradeSignal{
            Symbol:        "TSLA_CALL_1000",
            ExpectedPrice: 5.0,
            Quantity:      1,
        }

        err := riskManager.ValidateSignal(context.Background(), signal)

        assert.Error(t, err)
        assert.Contains(t, err.Error(), "maximum position limit reached")
    })

    t.Run("validates_trade_risk_limit", func(t *testing.T) {
        portfolio.Positions = make([]*types.Position, 5) // Below limit

        highRiskSignal := &types.TradeSignal{
            Symbol:        "RISKY_CALL_500",
            ExpectedPrice: 300.0, // $300 * 1 contract = 3% of $10,000 portfolio
            Quantity:      1,
        }

        err := riskManager.ValidateSignal(context.Background(), highRiskSignal)

        assert.Error(t, err)
        assert.Contains(t, err.Error(), "trade risk")
        assert.Contains(t, err.Error(), "exceeds limit")
    })

    t.Run("allows_valid_trade", func(t *testing.T) {
        portfolio.Positions = make([]*types.Position, 5) // Below limit

        validSignal := &types.TradeSignal{
            Symbol:        "VALID_CALL_200",
            ExpectedPrice: 100.0, // $100 * 1 contract = 1% of $10,000 portfolio
            Quantity:      1,
        }

        err := riskManager.ValidateSignal(context.Background(), validSignal)

        assert.NoError(t, err)
    })
}
```

## Integration Testing Strategy

### 1. Market Data Integration Tests

```go
// test/integration/api/market_data_test.go
func TestMarketDataProvider_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }

    // Load test configuration
    config := loadTestConfig(t)

    // Use sandbox/test API endpoints
    provider := providers.NewPolygonProvider(
        config.TestAPIKey,
        config.SandboxBaseURL,
    )

    t.Run("fetches_real_stock_price", func(t *testing.T) {
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        stockPrice, err := provider.GetStockPrice(ctx, "AAPL")

        assert.NoError(t, err)
        assert.NotNil(t, stockPrice)
        assert.Equal(t, "AAPL", stockPrice.Symbol)
        assert.Greater(t, stockPrice.Price, 0.0)
        assert.False(t, stockPrice.Timestamp.IsZero())
    })

    t.Run("handles_invalid_symbol", func(t *testing.T) {
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        _, err := provider.GetStockPrice(ctx, "INVALID_SYMBOL")

        assert.Error(t, err)
        assert.Contains(t, err.Error(), "not found")
    })

    t.Run("respects_rate_limits", func(t *testing.T) {
        ctx := context.Background()

        start := time.Now()

        // Make multiple rapid requests
        for i := 0; i < 5; i++ {
            _, err := provider.GetStockPrice(ctx, "AAPL")
            assert.NoError(t, err)
        }

        duration := time.Since(start)
        expectedMinimum := time.Second // Should take at least 1 second due to rate limiting

        assert.GreaterOrEqual(t, duration, expectedMinimum)
    })
}
```

### 2. Database Integration Tests

```go
// test/integration/database/persistence_test.go
func TestTradeLogger_DatabaseIntegration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping database integration test in short mode")
    }

    // Setup test database
    db := setupTestDatabase(t)
    defer cleanupTestDatabase(t, db)

    logger := logs.NewDatabaseTradeLogger(db)

    t.Run("stores_and_retrieves_trade", func(t *testing.T) {
        trade := &types.Trade{
            ID:               "test-trade-001",
            Ticker:           "AAPL_CALL_150",
            UnderlyingSymbol: "AAPL",
            Strike:          150.0,
            Expiry:          time.Now().Add(30 * 24 * time.Hour),
            OptionType:      types.Call,
            Quantity:        1,
            PurchasePrice:   5.50,
            TimeBought:      time.Now(),
            Status:          types.Open,
        }

        // Store trade
        err := logger.LogTrade(context.Background(), trade)
        assert.NoError(t, err)

        // Retrieve trade
        trades, err := logger.GetTradeHistory(context.Background(), 10)
        assert.NoError(t, err)
        assert.Len(t, trades, 1)
        assert.Equal(t, trade.ID, trades[0].ID)
        assert.Equal(t, trade.Strike, trades[0].Strike)
    })

    t.Run("handles_concurrent_writes", func(t *testing.T) {
        var wg sync.WaitGroup
        tradeCount := 10

        for i := 0; i < tradeCount; i++ {
            wg.Add(1)
            go func(id int) {
                defer wg.Done()

                trade := &types.Trade{
                    ID:               fmt.Sprintf("concurrent-trade-%03d", id),
                    Ticker:           "TEST_TRADE",
                    UnderlyingSymbol: "TEST",
                    PurchasePrice:   float64(id),
                    TimeBought:      time.Now(),
                }

                err := logger.LogTrade(context.Background(), trade)
                assert.NoError(t, err)
            }(i)
        }

        wg.Wait()

        // Verify all trades were stored
        trades, err := logger.GetTradeHistory(context.Background(), 100)
        assert.NoError(t, err)
        assert.GreaterOrEqual(t, len(trades), tradeCount)
    })
}

func setupTestDatabase(t *testing.T) *sql.DB {
    // Setup test database connection
    // Use Docker test container or in-memory database
    db, err := sql.Open("sqlite3", ":memory:")
    require.NoError(t, err)

    // Run migrations
    err = runMigrations(db)
    require.NoError(t, err)

    return db
}
```

## End-to-End Testing Strategy

### 1. Complete Trading Scenarios

```go
// test/e2e/trading_scenarios/fotm_strategy_test.go
func TestFOTMTradingStrategy_EndToEnd(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping E2E test in short mode")
    }

    // Setup complete application with test configuration
    app := setupTestApplication(t)
    defer cleanupTestApplication(t, app)

    // Start mock market data server
    mockServer := startMockMarketDataServer(t)
    defer mockServer.Close()

    t.Run("complete_fotm_trading_cycle", func(t *testing.T) {
        ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
        defer cancel()

        // Start the trading application
        go func() {
            err := app.Start(ctx)
            if err != nil && err != context.Canceled {
                t.Errorf("Application start failed: %v", err)
            }
        }()

        // Wait for application to be ready
        waitForApplicationReady(t, app)

        // Simulate significant stock movement
        mockServer.SimulateStockMovement("AAPL", 150.0, 0.025) // 2.5% move

        // Simulate options chain with mispricing
        mockServer.SimulateOptionsChain("AAPL", createMispricedOptionsChain())

        // Wait for trade signal generation and execution
        time.Sleep(5 * time.Second)

        // Verify trade was executed
        trades := getExecutedTrades(t, app)
        assert.NotEmpty(t, trades, "Expected at least one trade to be executed")

        trade := trades[0]
        assert.Equal(t, "AAPL", trade.UnderlyingSymbol)
        assert.Equal(t, types.Open, trade.Status)
        assert.Greater(t, trade.PurchasePrice, 0.0)

        // Simulate price movement for profit target
        newPrice := trade.PurchasePrice * 2.1 // Trigger profit target
        mockServer.UpdateOptionPrice(trade.Ticker, newPrice)

        // Wait for position to be closed
        time.Sleep(5 * time.Second)

        // Verify position was closed at profit target
        closedTrades := getClosedTrades(t, app)
        assert.NotEmpty(t, closedTrades, "Expected trade to be closed at profit target")

        closedTrade := closedTrades[0]
        assert.Equal(t, trade.ID, closedTrade.Position.ID)
        assert.Equal(t, types.ProfitTarget, closedTrade.ExitReason)
        assert.Greater(t, closedTrade.FinalPL, 0.0, "Expected profitable trade")
    })

    t.Run("risk_management_stops_excessive_risk", func(t *testing.T) {
        // Configure low risk limits
        app.UpdateRiskLimits(&types.RiskLimits{
            MaxPositions:    1,
            MaxRiskPerTrade: 0.001, // 0.1% very low limit
        })

        // Simulate expensive option signal
        mockServer.SimulateStockMovement("TSLA", 800.0, 0.03)
        mockServer.SimulateOptionsChain("TSLA", createExpensiveOptionsChain())

        time.Sleep(3 * time.Second)

        // Verify no trades were executed due to risk limits
        trades := getExecutedTrades(t, app)
        assert.Empty(t, trades, "Expected no trades due to risk limits")

        // Verify risk rejection was logged
        riskEvents := getRiskEvents(t, app)
        assert.NotEmpty(t, riskEvents)
        assert.Contains(t, riskEvents[0].Reason, "risk limit exceeded")
    })
}
```

## Performance Testing Strategy

### 1. Benchmark Tests

```go
// test/performance/benchmarks/trading_bench_test.go
func BenchmarkTradingStrategy_Analyze(b *testing.B) {
    strategy := setupBenchmarkStrategy()
    marketData := generateLargeMarketDataset(1000) // 1000 stock movements

    b.ResetTimer()
    b.ReportAllocs()

    for i := 0; i < b.N; i++ {
        signals, err := strategy.Analyze(context.Background(), marketData)
        if err != nil {
            b.Fatalf("Strategy analysis failed: %v", err)
        }
        _ = signals // Prevent optimization
    }
}

func BenchmarkOptionsAnalyzer_DetectMispricing(b *testing.B) {
    analyzer := setupBenchmarkAnalyzer()
    options := generateLargeOptionsDataset(10000) // 10,000 options

    b.ResetTimer()
    b.ReportAllocs()

    for i := 0; i < b.N; i++ {
        mispriced, err := analyzer.DetectMispricing(context.Background(), options)
        if err != nil {
            b.Fatalf("Mispricing detection failed: %v", err)
        }
        _ = mispriced
    }
}

func BenchmarkTradeLogger_ConcurrentWrites(b *testing.B) {
    logger := setupBenchmarkLogger()

    b.ResetTimer()
    b.SetParallelism(10) // 10 concurrent writers

    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            trade := generateRandomTrade()
            err := logger.LogTrade(context.Background(), trade)
            if err != nil {
                b.Fatalf("Trade logging failed: %v", err)
            }
        }
    })
}
```

### 2. Load Testing

```go
// test/performance/load/market_data_load.go
func TestMarketDataProvider_LoadHandling(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping load test in short mode")
    }

    provider := setupLoadTestProvider(t)

    // Test concurrent requests
    concurrency := 50
    requestsPerGoroutine := 100

    var wg sync.WaitGroup
    errors := make(chan error, concurrency*requestsPerGoroutine)

    start := time.Now()

    for i := 0; i < concurrency; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()

            for j := 0; j < requestsPerGoroutine; j++ {
                _, err := provider.GetStockPrice(context.Background(), "AAPL")
                if err != nil {
                    errors <- err
                }
            }
        }()
    }

    wg.Wait()
    close(errors)

    duration := time.Since(start)
    totalRequests := concurrency * requestsPerGoroutine

    // Check error rate
    errorCount := len(errors)
    errorRate := float64(errorCount) / float64(totalRequests)

    t.Logf("Load test results:")
    t.Logf("  Total requests: %d", totalRequests)
    t.Logf("  Duration: %v", duration)
    t.Logf("  Requests/second: %.2f", float64(totalRequests)/duration.Seconds())
    t.Logf("  Error rate: %.2f%%", errorRate*100)

    assert.Less(t, errorRate, 0.05, "Error rate should be less than 5%")
}
```

## Mock Infrastructure

### 1. Market Data Mocks

```go
// test/mocks/market_data_mock.go
type MockMarketDataProvider struct {
    mock.Mock
    responses map[string]*types.StockPrice
    delays    map[string]time.Duration
}

func (m *MockMarketDataProvider) GetStockPrice(ctx context.Context, symbol string) (*types.StockPrice, error) {
    args := m.Called(ctx, symbol)

    // Simulate network delay if configured
    if delay, exists := m.delays[symbol]; exists {
        time.Sleep(delay)
    }

    // Return pre-configured response if available
    if response, exists := m.responses[symbol]; exists {
        return response, nil
    }

    return args.Get(0).(*types.StockPrice), args.Error(1)
}

func (m *MockMarketDataProvider) SetStockPrice(symbol string, price *types.StockPrice) {
    if m.responses == nil {
        m.responses = make(map[string]*types.StockPrice)
    }
    m.responses[symbol] = price
}

func (m *MockMarketDataProvider) SetDelay(symbol string, delay time.Duration) {
    if m.delays == nil {
        m.delays = make(map[string]time.Duration)
    }
    m.delays[symbol] = delay
}

func (m *MockMarketDataProvider) SimulateFailure(symbol string, err error) {
    m.On("GetStockPrice", mock.Anything, symbol).Return((*types.StockPrice)(nil), err)
}
```

### 2. Test Data Generators

```go
// test/utils/data_generators.go
func GenerateRandomStockMovement() *types.StockMovement {
    symbols := []string{"AAPL", "GOOGL", "MSFT", "TSLA", "NVDA"}

    return &types.StockMovement{
        Symbol:        symbols[rand.Intn(len(symbols))],
        CurrentPrice:  100.0 + rand.Float64()*400.0, // $100-$500
        ChangePercent: (rand.Float64()-0.5) * 0.1,    // ±5%
        Volume:        int64(rand.Intn(10000000)),
        DetectedAt:    time.Now(),
    }
}

func GenerateOptionsChain(symbol string, underlyingPrice float64, strikes int) *types.OptionsChain {
    chain := &types.OptionsChain{
        UnderlyingSymbol: symbol,
        UnderlyingPrice:  underlyingPrice,
        Expiry:          time.Now().Add(30 * 24 * time.Hour),
        Calls:           make(map[float64]types.Option),
        Puts:            make(map[float64]types.Option),
        FetchedAt:       time.Now(),
    }

    // Generate strike prices around current price
    for i := 0; i < strikes; i++ {
        strike := underlyingPrice * (0.8 + float64(i)*0.4/float64(strikes))

        chain.Calls[strike] = generateOption(symbol, strike, types.Call)
        chain.Puts[strike] = generateOption(symbol, strike, types.Put)
    }

    return chain
}

func generateOption(symbol string, strike float64, optionType types.OptionType) types.Option {
    bid := rand.Float64() * 10.0
    ask := bid + rand.Float64()*2.0

    return types.Option{
        Symbol:           fmt.Sprintf("%s_%s_%.0f", symbol, optionType, strike),
        UnderlyingSymbol: symbol,
        Strike:          strike,
        Type:            optionType,
        Bid:             bid,
        Ask:             ask,
        Mark:            (bid + ask) / 2,
        Volume:          int64(rand.Intn(1000)),
        OpenInterest:    int64(rand.Intn(5000)),
        ImpliedVol:      0.15 + rand.Float64()*0.50, // 15%-65% IV
        LastUpdated:     time.Now(),
    }
}
```

This comprehensive testing infrastructure ensures that the Options Trading Bot is thoroughly validated across all scenarios, from individual component functionality to complete system behavior under load, providing confidence in the reliability and correctness of trading operations.