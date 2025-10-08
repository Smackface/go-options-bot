package mocks

import (
	"context"
	"sync"
	"time"

	"github.com/stretchr/testify/mock"
)

// MockTradeLogger provides mock trade logging functionality
type MockTradeLogger struct {
	mock.Mock
	mu     sync.RWMutex
	trades map[string]*MockTrade
}

// NewMockTradeLogger creates a new mock trade logger
func NewMockTradeLogger() *MockTradeLogger {
	return &MockTradeLogger{
		trades: make(map[string]*MockTrade),
	}
}

// LogTrade logs a completed trade
func (m *MockTradeLogger) LogTrade(ctx context.Context, trade *MockTrade) error {
	args := m.Called(ctx, trade)

	// Store trade in memory for retrieval
	m.mu.Lock()
	defer m.mu.Unlock()
	m.trades[trade.ID] = trade

	return args.Error(0)
}

// GetTradeHistory retrieves trade history
func (m *MockTradeLogger) GetTradeHistory(ctx context.Context, limit int) ([]*MockTrade, error) {
	args := m.Called(ctx, limit)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*MockTrade), args.Error(1)
}

// UpdatePortfolioStats updates portfolio statistics
func (m *MockTradeLogger) UpdatePortfolioStats(ctx context.Context, stats *MockPortfolioStats) error {
	args := m.Called(ctx, stats)
	return args.Error(0)
}

// GetPortfolioStats gets current portfolio statistics
func (m *MockTradeLogger) GetPortfolioStats(ctx context.Context) (*MockPortfolioStats, error) {
	args := m.Called(ctx)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockPortfolioStats), args.Error(1)
}

// ExportTrades exports trade data in specified format
func (m *MockTradeLogger) ExportTrades(ctx context.Context, format string) ([]byte, error) {
	args := m.Called(ctx, format)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

// GetStoredTrade retrieves a stored trade by ID (helper for testing)
func (m *MockTradeLogger) GetStoredTrade(id string) (*MockTrade, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	trade, exists := m.trades[id]
	return trade, exists
}

// ClearStoredTrades clears all stored trades (helper for testing)
func (m *MockTradeLogger) ClearStoredTrades() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.trades = make(map[string]*MockTrade)
}

// MockPortfolioStats represents portfolio statistics for testing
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

// MockStateStore provides mock application state management
type MockStateStore struct {
	mock.Mock
	mu    sync.RWMutex
	state *MockAppState
}

// NewMockStateStore creates a new mock state store
func NewMockStateStore() *MockStateStore {
	return &MockStateStore{}
}

// SaveState saves current application state
func (m *MockStateStore) SaveState(ctx context.Context, state *MockAppState) error {
	args := m.Called(ctx, state)

	// Store state in memory
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state = state

	return args.Error(0)
}

// LoadState loads previous application state
func (m *MockStateStore) LoadState(ctx context.Context) (*MockAppState, error) {
	args := m.Called(ctx)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockAppState), args.Error(1)
}

// Clear clears stored state
func (m *MockStateStore) Clear(ctx context.Context) error {
	args := m.Called(ctx)

	// Clear in-memory state
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state = nil

	return args.Error(0)
}

// GetStoredState retrieves the stored state (helper for testing)
func (m *MockStateStore) GetStoredState() *MockAppState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.state
}

// MockAppState represents complete application state for testing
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

// MockTradingSession represents a trading session for testing
type MockTradingSession struct {
	SessionID      string                         `json:"session_id"`
	StartTime      time.Time                      `json:"start_time"`
	EndTime        *time.Time                     `json:"end_time,omitempty"`
	Positions      map[string]*MockPosition       `json:"positions"`
	Trades         []*MockTrade                   `json:"trades"`
	Performance    *MockSessionPerformance        `json:"performance"`
	Configuration  *MockSessionConfiguration      `json:"configuration"`
}

// MockSessionPerformance represents session performance metrics
type MockSessionPerformance struct {
	TotalTrades      int     `json:"total_trades"`
	ProfitableTrades int     `json:"profitable_trades"`
	TotalPL          float64 `json:"total_pl"`
	MaxDrawdown      float64 `json:"max_drawdown"`
	WinRate          float64 `json:"win_rate"`
}

// MockSessionConfiguration represents session configuration
type MockSessionConfiguration struct {
	Strategy              string  `json:"strategy"`
	MaxPositions          int     `json:"max_positions"`
	MaxRiskPerTrade       float64 `json:"max_risk_per_trade"`
	StockMovementThreshold float64 `json:"stock_movement_threshold"`
	FOTMThreshold         float64 `json:"fotm_threshold"`
}

// MockJSONStorage provides mock JSON file operations
type MockJSONStorage struct {
	mock.Mock
	mu   sync.RWMutex
	data map[string]interface{}
}

// NewMockJSONStorage creates a new mock JSON storage
func NewMockJSONStorage() *MockJSONStorage {
	return &MockJSONStorage{
		data: make(map[string]interface{}),
	}
}

// WriteJSON writes data to a JSON file
func (m *MockJSONStorage) WriteJSON(ctx context.Context, filename string, data interface{}) error {
	args := m.Called(ctx, filename, data)

	// Store data in memory
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[filename] = data

	return args.Error(0)
}

// ReadJSON reads data from a JSON file
func (m *MockJSONStorage) ReadJSON(ctx context.Context, filename string, target interface{}) error {
	args := m.Called(ctx, filename, target)
	return args.Error(0)
}

// FileExists checks if a file exists
func (m *MockJSONStorage) FileExists(filename string) bool {
	args := m.Called(filename)
	return args.Bool(0)
}

// DeleteFile deletes a file
func (m *MockJSONStorage) DeleteFile(filename string) error {
	args := m.Called(filename)

	// Remove from memory storage
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, filename)

	return args.Error(0)
}

// BackupFile creates a backup of a file
func (m *MockJSONStorage) BackupFile(filename string) error {
	args := m.Called(filename)
	return args.Error(0)
}

// GetStoredData retrieves stored data (helper for testing)
func (m *MockJSONStorage) GetStoredData(filename string) (interface{}, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	data, exists := m.data[filename]
	return data, exists
}

// ClearStoredData clears all stored data (helper for testing)
func (m *MockJSONStorage) ClearStoredData() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = make(map[string]interface{})
}

// Helper functions for creating mock storage objects

// CreateMockPortfolioStats creates mock portfolio statistics
func CreateMockPortfolioStats() *MockPortfolioStats {
	return &MockPortfolioStats{
		TotalTrades:       10,
		WinningTrades:     6,
		LosingTrades:      4,
		WinRate:           0.60,
		TotalProfits:      1500.0,
		TotalLosses:       -800.0,
		NetProfitLoss:     700.0,
		InitialInvestment: 10000.0,
		FinalInvestment:   10700.0,
		MaxDrawdown:       -500.0,
		CurrentDrawdown:   0.0,
		SharpeRatio:       1.2,
		ProfitFactor:      1.875, // TotalProfits / abs(TotalLosses)
		AvgWinningTrade:   250.0,  // TotalProfits / WinningTrades
		AvgLosingTrade:    -200.0, // TotalLosses / LosingTrades
		LargestWin:        500.0,
		LargestLoss:       -350.0,
		LastUpdated:       time.Now(),
	}
}

// CreateMockAppState creates mock application state
func CreateMockAppState() *MockAppState {
	portfolio := CreateMockPortfolio(10000.0)
	stats := CreateMockPortfolioStats()

	return &MockAppState{
		Portfolio:          portfolio,
		OpenTrades:         make(map[string]*MockPosition),
		ClosedTrades:       make([]*MockClosedPosition, 0),
		Configuration:      make(map[string]interface{}),
		PerformanceMetrics: stats,
		LastRuntime:        time.Now(),
		Version:            "1.0.0-test",
	}
}

// CreateMockTradingSession creates mock trading session
func CreateMockTradingSession() *MockTradingSession {
	return &MockTradingSession{
		SessionID: "test-session-001",
		StartTime: time.Now(),
		Positions: make(map[string]*MockPosition),
		Trades:    make([]*MockTrade, 0),
		Performance: &MockSessionPerformance{
			TotalTrades:      0,
			ProfitableTrades: 0,
			TotalPL:          0.0,
			MaxDrawdown:      0.0,
			WinRate:          0.0,
		},
		Configuration: &MockSessionConfiguration{
			Strategy:               "FOTM_Mispricing",
			MaxPositions:           10,
			MaxRiskPerTrade:        0.02,
			StockMovementThreshold: 0.02,
			FOTMThreshold:          0.20,
		},
	}
}

// StorageTestSetup provides utilities for setting up storage mocks
type StorageTestSetup struct {
	TradeLogger *MockTradeLogger
	StateStore  *MockStateStore
	JSONStorage *MockJSONStorage
}

// NewStorageTestSetup creates a new storage test setup
func NewStorageTestSetup() *StorageTestSetup {
	return &StorageTestSetup{
		TradeLogger: NewMockTradeLogger(),
		StateStore:  NewMockStateStore(),
		JSONStorage: NewMockJSONStorage(),
	}
}

// ConfigureDefaults sets up default mock behaviors
func (sts *StorageTestSetup) ConfigureDefaults() {
	// Default successful operations
	sts.TradeLogger.On("LogTrade", mock.Anything, mock.Anything).Return(nil)
	sts.TradeLogger.On("UpdatePortfolioStats", mock.Anything, mock.Anything).Return(nil)

	sts.StateStore.On("SaveState", mock.Anything, mock.Anything).Return(nil)
	sts.StateStore.On("Clear", mock.Anything).Return(nil)

	sts.JSONStorage.On("WriteJSON", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	sts.JSONStorage.On("FileExists", mock.Anything).Return(true)
	sts.JSONStorage.On("DeleteFile", mock.Anything).Return(nil)
	sts.JSONStorage.On("BackupFile", mock.Anything).Return(nil)
}

// Clear clears all mock data and call history
func (sts *StorageTestSetup) Clear() {
	sts.TradeLogger.ClearStoredTrades()
	sts.JSONStorage.ClearStoredData()

	// Reset mock call expectations
	sts.TradeLogger.ExpectedCalls = nil
	sts.TradeLogger.Calls = nil
	sts.StateStore.ExpectedCalls = nil
	sts.StateStore.Calls = nil
	sts.JSONStorage.ExpectedCalls = nil
	sts.JSONStorage.Calls = nil
}