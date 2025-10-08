package testutils

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/options-bot/test/mocks"
)

// TestEnvironment provides a comprehensive test environment setup
type TestEnvironment struct {
	// Test configuration
	Config    *TestConfig
	Setup     *TestSetup
	Logger    *TestLogger
	TimeProvider TimeProvider

	// Mock services
	MarketData  *mocks.MockMarketDataProvider
	Scanner     *mocks.MockStockScanner
	Analyzer    *mocks.MockOptionsAnalyzer
	Strategy    *mocks.MockTradingStrategy
	Generator   *mocks.MockSignalGenerator
	PositionMgr *mocks.MockPositionManager
	PaperTrader *mocks.MockPaperTrader
	RiskMgr     *mocks.MockRiskManager
	TradeLogger *mocks.MockTradeLogger
	StateStore  *mocks.MockStateStore
	JSONStorage *mocks.MockJSONStorage

	// Test state
	mu           sync.RWMutex
	cleanupFuncs []func()
	teardownOnce sync.Once
}

// NewTestEnvironment creates a comprehensive test environment
func NewTestEnvironment(t *testing.T) *TestEnvironment {
	env := &TestEnvironment{
		Config:       DefaultTestConfig(),
		Setup:        NewTestSetup(t),
		Logger:       NewTestLogger(t),
		TimeProvider: NewMockTimeProvider(time.Now()),
		cleanupFuncs: make([]func(), 0),
	}

	// Initialize mock services
	env.initializeMocks()

	// Configure default behaviors
	env.configureDefaultBehaviors()

	// Register cleanup
	t.Cleanup(env.Teardown)

	return env
}

// initializeMocks creates all mock service instances
func (env *TestEnvironment) initializeMocks() {
	env.MarketData = mocks.NewMockMarketDataProvider()
	env.Scanner = mocks.NewMockStockScanner()
	env.Analyzer = mocks.NewMockOptionsAnalyzer()
	env.Strategy = mocks.NewMockTradingStrategy()
	env.Generator = mocks.NewMockSignalGenerator()
	env.PositionMgr = mocks.NewMockPositionManager()
	env.PaperTrader = mocks.NewMockPaperTrader()
	env.RiskMgr = mocks.NewMockRiskManager()
	env.TradeLogger = mocks.NewMockTradeLogger()
	env.StateStore = mocks.NewMockStateStore()
	env.JSONStorage = mocks.NewMockJSONStorage()
}

// configureDefaultBehaviors sets up default mock behaviors for common scenarios
func (env *TestEnvironment) configureDefaultBehaviors() {
	// Market data defaults
	env.MarketData.On("IsMarketOpen", mock.Anything).Return(true, nil)

	// Strategy defaults
	env.Strategy.On("GetName").Return("TestStrategy")
	env.Strategy.On("GetParameters").Return(map[string]interface{}{
		"threshold": 0.02,
		"confidence": 0.70,
	})

	// Risk management defaults (allow all trades)
	env.RiskMgr.On("ValidateSignal", mock.Anything, mock.Anything).Return(nil)
	env.RiskMgr.On("CalculatePositionSize", mock.Anything, mock.Anything, mock.Anything).Return(1, nil)

	// Storage defaults (successful operations)
	env.TradeLogger.On("LogTrade", mock.Anything, mock.Anything).Return(nil)
	env.TradeLogger.On("UpdatePortfolioStats", mock.Anything, mock.Anything).Return(nil)
	env.StateStore.On("SaveState", mock.Anything, mock.Anything).Return(nil)
	env.JSONStorage.On("WriteJSON", mock.Anything, mock.Anything, mock.Anything).Return(nil)
}

// AddCleanup adds a cleanup function to be executed during teardown
func (env *TestEnvironment) AddCleanup(cleanup func()) {
	env.mu.Lock()
	defer env.mu.Unlock()
	env.cleanupFuncs = append(env.cleanupFuncs, cleanup)
}

// Teardown cleans up the test environment
func (env *TestEnvironment) Teardown() {
	env.teardownOnce.Do(func() {
		env.mu.Lock()
		defer env.mu.Unlock()

		// Run cleanup functions in reverse order (LIFO)
		for i := len(env.cleanupFuncs) - 1; i >= 0; i-- {
			if env.cleanupFuncs[i] != nil {
				env.cleanupFuncs[i]()
			}
		}

		// Clear mock data
		env.MarketData.ClearConfiguration()
		env.TradeLogger.ClearStoredTrades()
		env.JSONStorage.ClearStoredData()
	})
}

// WithMarketOpen configures the environment for market open hours
func (env *TestEnvironment) WithMarketOpen(isOpen bool) *TestEnvironment {
	env.MarketData.ExpectedCalls = nil // Clear previous expectations
	env.MarketData.On("IsMarketOpen", mock.Anything).Return(isOpen, nil)
	return env
}

// WithTimeFreeze freezes time at a specific moment
func (env *TestEnvironment) WithTimeFreeze(t time.Time) *TestEnvironment {
	env.TimeProvider = NewMockTimeProvider(t)
	return env
}

// WithTradingHours configures specific trading hours
func (env *TestEnvironment) WithTradingHours(date time.Time) *TestEnvironment {
	tradingHours := NewTradingHours(date, time.UTC)
	marketOpen := tradingHours.IsMarketOpen(date)
	env.WithMarketOpen(marketOpen)
	return env
}

// ScenarioBuilder helps build specific test scenarios
type ScenarioBuilder struct {
	env *TestEnvironment
}

// NewScenario creates a new scenario builder
func (env *TestEnvironment) NewScenario() *ScenarioBuilder {
	return &ScenarioBuilder{env: env}
}

// WithSignificantStockMovement sets up a scenario with significant stock movements
func (sb *ScenarioBuilder) WithSignificantStockMovement(symbol string, changePercent float64) *ScenarioBuilder {
	movement := mocks.CreateMockStockMovement(symbol, changePercent)
	movements := []*mocks.MockStockMovement{movement}

	sb.env.Scanner.On("ScanForMovements", mock.Anything, mock.Anything).Return(movements, nil)
	return sb
}

// WithMispricedOptions sets up a scenario with mispriced options
func (sb *ScenarioBuilder) WithMispricedOptions(symbol string, underlyingPrice float64) *ScenarioBuilder {
	chain := mocks.CreateMockOptionsChain(symbol, underlyingPrice)
	sb.env.MarketData.On("GetOptionsChain", mock.Anything, symbol, mock.Anything).Return(chain, nil)

	// Create mispriced option
	mispricedOption := &mocks.MockMispricedOption{
		Option:      mocks.CreateMockOption(symbol+"_C_120", symbol, 120.0, "call"),
		Reason:      "bid_relationship_anomaly",
		Confidence:  0.75,
		ExpectedBid: 3.0,
		ActualBid:   2.5,
		PricingGap:  0.5,
		DetectedAt:  time.Now(),
	}

	mispricedOptions := []*mocks.MockMispricedOption{mispricedOption}
	sb.env.Analyzer.On("DetectMispricing", mock.Anything, mock.Anything).Return(mispricedOptions, nil)

	return sb
}

// WithProfitableTradeExecution sets up a scenario where trades are profitable
func (sb *ScenarioBuilder) WithProfitableTradeExecution() *ScenarioBuilder {
	// Configure paper trader to simulate profitable execution
	sb.env.PaperTrader.On("ExecuteTrade", mock.Anything, mock.Anything).Return(
		func(ctx context.Context, signal *mocks.MockTradeSignal) *mocks.MockTrade {
			trade := mocks.CreateMockTrade(signal)
			return trade
		}, nil)

	// Configure position manager for profitable closing
	sb.env.PositionMgr.On("ClosePosition", mock.Anything, mock.Anything, "profit_target").Return(
		func(ctx context.Context, positionID, reason string) *mocks.MockClosedPosition {
			position := mocks.CreateMockPosition(mocks.CreateMockTradeSignal("TEST_C_120", "TEST", 120.0))
			position.ID = positionID

			return &mocks.MockClosedPosition{
				Position:       position,
				ExitPrice:      position.EntryPrice * 2.1, // 110% profit
				ExitReason:     reason,
				ClosedAt:       time.Now(),
				FinalPL:        position.EntryPrice * 1.1, // Net profit
				FinalPLPercent: 110.0,
				HoldingPeriod:  2 * time.Hour,
			}
		}, nil)

	return sb
}

// WithRiskLimits sets up risk management with specific limits
func (sb *ScenarioBuilder) WithRiskLimits(maxPositions int, maxRiskPerTrade float64) *ScenarioBuilder {
	// Configure risk manager to enforce limits
	sb.env.RiskMgr.ExpectedCalls = nil // Clear previous expectations

	callCount := 0
	sb.env.RiskMgr.On("ValidateSignal", mock.Anything, mock.Anything).Return(
		func(ctx context.Context, signal *mocks.MockTradeSignal) error {
			callCount++
			if callCount > maxPositions {
				return ErrPositionLimitExceeded
			}
			if signal.ExpectedPrice*float64(signal.Quantity) > maxRiskPerTrade*10000 { // Assuming $10k portfolio
				return ErrRiskLimitExceeded
			}
			return nil
		})

	return sb
}

// Build completes the scenario setup
func (sb *ScenarioBuilder) Build() *TestEnvironment {
	return sb.env
}

// Common error types for testing
var (
	ErrPositionLimitExceeded = fmt.Errorf("position limit exceeded")
	ErrRiskLimitExceeded    = fmt.Errorf("risk limit exceeded")
	ErrMarketClosed         = fmt.Errorf("market is closed")
	ErrInvalidSignal        = fmt.Errorf("invalid signal")
)

// AssertionHelpers provides common assertion patterns for trading tests
type AssertionHelpers struct {
	t   *testing.T
	env *TestEnvironment
}

// NewAssertionHelpers creates assertion helpers for the test environment
func (env *TestEnvironment) NewAssertions(t *testing.T) *AssertionHelpers {
	return &AssertionHelpers{t: t, env: env}
}

// AssertTradeLogged verifies that a trade was logged
func (ah *AssertionHelpers) AssertTradeLogged(tradeID string) {
	trade, exists := ah.env.TradeLogger.GetStoredTrade(tradeID)
	require.True(ah.t, exists, "Trade %s should be logged", tradeID)
	require.NotNil(ah.t, trade, "Logged trade should not be nil")
}

// AssertSignalGenerated verifies that a signal was generated
func (ah *AssertionHelpers) AssertSignalGenerated(symbol string) {
	ah.env.Generator.AssertCalled(ah.t, "GenerateSignals", mock.Anything, mock.Anything)
}

// AssertPositionOpened verifies that a position was opened
func (ah *AssertionHelpers) AssertPositionOpened(signalID string) {
	ah.env.PositionMgr.AssertCalled(ah.t, "OpenPosition", mock.Anything, mock.MatchedBy(func(signal *mocks.MockTradeSignal) bool {
		return signal.ID == signalID
	}))
}

// AssertRiskValidated verifies that risk validation was performed
func (ah *AssertionHelpers) AssertRiskValidated() {
	ah.env.RiskMgr.AssertCalled(ah.t, "ValidateSignal", mock.Anything, mock.Anything)
}

// AssertMarketDataFetched verifies that market data was fetched
func (ah *AssertionHelpers) AssertMarketDataFetched(symbol string) {
	ah.env.MarketData.AssertCalled(ah.t, "GetStockPrice", mock.Anything, symbol)
}

// IntegrationTestSetup provides setup for integration tests
type IntegrationTestSetup struct {
	*TestEnvironment
	realTimeProvider TimeProvider
	testDuration     time.Duration
}

// NewIntegrationTestSetup creates setup for integration tests
func NewIntegrationTestSetup(t *testing.T, duration time.Duration) *IntegrationTestSetup {
	env := NewTestEnvironment(t)

	return &IntegrationTestSetup{
		TestEnvironment:  env,
		realTimeProvider: &RealTimeProvider{},
		testDuration:     duration,
	}
}

// WithRealTime switches to real time provider for integration testing
func (its *IntegrationTestSetup) WithRealTime() *IntegrationTestSetup {
	its.TimeProvider = its.realTimeProvider
	return its
}

// RunWithTimeout runs a test function with timeout
func (its *IntegrationTestSetup) RunWithTimeout(t *testing.T, testFunc func(context.Context)) {
	ctx, cancel := context.WithTimeout(context.Background(), its.testDuration)
	defer cancel()

	testFunc(ctx)
}

// BenchmarkSetup provides setup for benchmark tests
type BenchmarkSetup struct {
	*TestEnvironment
	dataSize int
}

// NewBenchmarkSetup creates setup for benchmark tests
func NewBenchmarkSetup(b *testing.B, dataSize int) *BenchmarkSetup {
	// Create a mock test for environment setup
	mockT := &testing.T{}
	env := NewTestEnvironment(mockT)

	return &BenchmarkSetup{
		TestEnvironment: env,
		dataSize:        dataSize,
	}
}

// GenerateLargeDataset creates a large dataset for performance testing
func (bs *BenchmarkSetup) GenerateLargeDataset() *mocks.MockMarketData {
	generator := NewRandomDataGenerator(42) // Fixed seed for reproducible benchmarks

	marketData := &mocks.MockMarketData{
		StockMovements:   make([]*mocks.MockStockMovement, bs.dataSize),
		OptionsChains:    make([]*mocks.MockOptionsChain, bs.dataSize/10), // Fewer chains than movements
		MispricedOptions: make([]*mocks.MockMispricedOption, 0),
		Timestamp:        time.Now(),
	}

	// Generate stock movements
	for i := 0; i < bs.dataSize; i++ {
		symbol := generator.RandomSymbol()
		changePercent := generator.RandomChangePercent(0.1) // Up to 10% change
		marketData.StockMovements[i] = mocks.CreateMockStockMovement(symbol, changePercent)
	}

	// Generate options chains
	for i := 0; i < bs.dataSize/10; i++ {
		symbol := generator.RandomSymbol()
		price := generator.RandomPrice(50, 500)
		marketData.OptionsChains[i] = mocks.CreateMockOptionsChain(symbol, price)
	}

	return marketData
}

// CleanupBenchmark cleans up benchmark resources
func (bs *BenchmarkSetup) CleanupBenchmark() {
	bs.Teardown()
}