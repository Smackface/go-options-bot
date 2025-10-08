package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
)

// MockTradingStrategy provides a mock implementation for trading strategies
type MockTradingStrategy struct {
	mock.Mock
}

// NewMockTradingStrategy creates a new mock trading strategy
func NewMockTradingStrategy() *MockTradingStrategy {
	return &MockTradingStrategy{}
}

// Analyze returns mock trading signals
func (m *MockTradingStrategy) Analyze(ctx context.Context, data *MockMarketData) ([]*MockTradeSignal, error) {
	args := m.Called(ctx, data)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*MockTradeSignal), args.Error(1)
}

// GetName returns the strategy name
func (m *MockTradingStrategy) GetName() string {
	args := m.Called()
	return args.String(0)
}

// GetParameters returns strategy parameters
func (m *MockTradingStrategy) GetParameters() map[string]interface{} {
	args := m.Called()
	return args.Get(0).(map[string]interface{})
}

// MockMarketData represents market data for testing
type MockMarketData struct {
	StockMovements   []*MockStockMovement   `json:"stock_movements"`
	OptionsChains    []*MockOptionsChain    `json:"options_chains"`
	MispricedOptions []*MockMispricedOption `json:"mispriced_options"`
	Timestamp        time.Time              `json:"timestamp"`
}

// MockTradeSignal represents a trading signal for testing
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

// MockSignalGenerator provides mock signal generation functionality
type MockSignalGenerator struct {
	mock.Mock
}

// NewMockSignalGenerator creates a new mock signal generator
func NewMockSignalGenerator() *MockSignalGenerator {
	return &MockSignalGenerator{}
}

// GenerateSignals returns mock trading signals
func (m *MockSignalGenerator) GenerateSignals(ctx context.Context, marketData *MockMarketData) ([]*MockTradeSignal, error) {
	args := m.Called(ctx, marketData)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*MockTradeSignal), args.Error(1)
}

// ValidateSignal validates a trading signal
func (m *MockSignalGenerator) ValidateSignal(ctx context.Context, signal *MockTradeSignal) error {
	args := m.Called(ctx, signal)
	return args.Error(0)
}

// PrioritizeSignals prioritizes a list of signals
func (m *MockSignalGenerator) PrioritizeSignals(signals []*MockTradeSignal) []*MockTradeSignal {
	args := m.Called(signals)
	return args.Get(0).([]*MockTradeSignal)
}

// MockPositionManager provides mock position management functionality
type MockPositionManager struct {
	mock.Mock
}

// NewMockPositionManager creates a new mock position manager
func NewMockPositionManager() *MockPositionManager {
	return &MockPositionManager{}
}

// OpenPosition creates a new position from a trading signal
func (m *MockPositionManager) OpenPosition(ctx context.Context, signal *MockTradeSignal) (*MockPosition, error) {
	args := m.Called(ctx, signal)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockPosition), args.Error(1)
}

// ClosePosition closes an existing position
func (m *MockPositionManager) ClosePosition(ctx context.Context, positionID string, reason string) (*MockClosedPosition, error) {
	args := m.Called(ctx, positionID, reason)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockClosedPosition), args.Error(1)
}

// GetOpenPositions returns all open positions
func (m *MockPositionManager) GetOpenPositions(ctx context.Context) ([]*MockPosition, error) {
	args := m.Called(ctx)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*MockPosition), args.Error(1)
}

// MonitorPositions monitors positions for exit conditions
func (m *MockPositionManager) MonitorPositions(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

// GetPosition returns a specific position
func (m *MockPositionManager) GetPosition(ctx context.Context, positionID string) (*MockPosition, error) {
	args := m.Called(ctx, positionID)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockPosition), args.Error(1)
}

// MockPosition represents a trading position for testing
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

// MockClosedPosition represents a closed position for testing
type MockClosedPosition struct {
	Position       *MockPosition `json:"position"`
	ExitPrice      float64       `json:"exit_price"`
	ExitReason     string        `json:"exit_reason"`
	ClosedAt       time.Time     `json:"closed_at"`
	FinalPL        float64       `json:"final_pl"`
	FinalPLPercent float64       `json:"final_pl_percent"`
	HoldingPeriod  time.Duration `json:"holding_period"`
}

// MockPaperTrader provides mock paper trading functionality
type MockPaperTrader struct {
	mock.Mock
}

// NewMockPaperTrader creates a new mock paper trader
func NewMockPaperTrader() *MockPaperTrader {
	return &MockPaperTrader{}
}

// ExecuteTrade executes a trade in simulation
func (m *MockPaperTrader) ExecuteTrade(ctx context.Context, signal *MockTradeSignal) (*MockTrade, error) {
	args := m.Called(ctx, signal)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockTrade), args.Error(1)
}

// GetCurrentPrice returns the current market price for position valuation
func (m *MockPaperTrader) GetCurrentPrice(ctx context.Context, symbol string) (float64, error) {
	args := m.Called(ctx, symbol)
	return args.Get(0).(float64), args.Error(1)
}

// SimulateSlippage simulates market slippage
func (m *MockPaperTrader) SimulateSlippage(ctx context.Context, expectedPrice float64) float64 {
	args := m.Called(ctx, expectedPrice)
	return args.Get(0).(float64)
}

// MockTrade represents a trade for testing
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

// MockRiskManager provides mock risk management functionality
type MockRiskManager struct {
	mock.Mock
}

// NewMockRiskManager creates a new mock risk manager
func NewMockRiskManager() *MockRiskManager {
	return &MockRiskManager{}
}

// ValidateSignal validates a trading signal against risk parameters
func (m *MockRiskManager) ValidateSignal(ctx context.Context, signal *MockTradeSignal) error {
	args := m.Called(ctx, signal)
	return args.Error(0)
}

// CalculatePositionSize calculates appropriate position size
func (m *MockRiskManager) CalculatePositionSize(ctx context.Context, signal *MockTradeSignal, portfolio *MockPortfolio) (int, error) {
	args := m.Called(ctx, signal, portfolio)
	return args.Int(0), args.Error(1)
}

// CheckExitConditions checks position exit conditions
func (m *MockRiskManager) CheckExitConditions(ctx context.Context, position *MockPosition, currentPrice float64) (*MockExitSignal, error) {
	args := m.Called(ctx, position, currentPrice)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockExitSignal), args.Error(1)
}

// MockPortfolio represents a portfolio for testing
type MockPortfolio struct {
	Balance        float64        `json:"balance"`
	InitialBalance float64        `json:"initial_balance"`
	Positions      []*MockPosition `json:"positions"`
	TotalValue     float64        `json:"total_value"`
	TotalPL        float64        `json:"total_pl"`
	TotalPLPercent float64        `json:"total_pl_percent"`
	MarginUsed     float64        `json:"margin_used"`
	BuyingPower    float64        `json:"buying_power"`
	LastUpdated    time.Time      `json:"last_updated"`
}

// MockExitSignal represents an exit signal for testing
type MockExitSignal struct {
	PositionID string    `json:"position_id"`
	Reason     string    `json:"reason"`
	Price      float64   `json:"price"`
	Timestamp  time.Time `json:"timestamp"`
}

// Helper functions for creating mock objects

// CreateMockTradeSignal creates a mock trade signal with default values
func CreateMockTradeSignal(symbol, underlying string, strike float64) *MockTradeSignal {
	return &MockTradeSignal{
		ID:               "test-signal-001",
		Symbol:           symbol,
		UnderlyingSymbol: underlying,
		Strike:           strike,
		Expiry:           time.Now().Add(30 * 24 * time.Hour),
		OptionType:       "call",
		Action:           "buy",
		Confidence:       0.75,
		ExpectedPrice:    5.50,
		Quantity:         1,
		Reason:           "FOTM mispricing detected",
		Priority:         1.0,
		Metadata:         make(map[string]string),
		GeneratedAt:      time.Now(),
	}
}

// CreateMockPosition creates a mock position with default values
func CreateMockPosition(signal *MockTradeSignal) *MockPosition {
	return &MockPosition{
		ID:               "test-position-001",
		Symbol:           signal.Symbol,
		UnderlyingSymbol: signal.UnderlyingSymbol,
		Strike:           signal.Strike,
		Expiry:           signal.Expiry,
		OptionType:       signal.OptionType,
		Quantity:         signal.Quantity,
		EntryPrice:       signal.ExpectedPrice,
		CurrentPrice:     signal.ExpectedPrice,
		ProfitLoss:       0.0,
		ProfitLossPercent: 0.0,
		Status:           "open",
		OpenedAt:         time.Now(),
		LastUpdated:      time.Now(),
		ProfitTarget:     signal.ExpectedPrice * 2.0, // 100% profit target
		StopLoss:         signal.ExpectedPrice * 0.4, // 60% stop loss
		Metadata:         make(map[string]string),
	}
}

// CreateMockTrade creates a mock trade with default values
func CreateMockTrade(signal *MockTradeSignal) *MockTrade {
	return &MockTrade{
		ID:               "test-trade-001",
		Ticker:           signal.Symbol,
		UnderlyingSymbol: signal.UnderlyingSymbol,
		Strike:           signal.Strike,
		Expiry:           signal.Expiry,
		OptionType:       signal.OptionType,
		Quantity:         signal.Quantity,
		PurchasePrice:    signal.ExpectedPrice,
		TimeBought:       time.Now(),
		Status:           "open",
		ProfitLoss:       0.0,
		TransactionCost:  1.0, // $1 commission
		SignalID:         signal.ID,
		Strategy:         "FOTM_Mispricing",
	}
}

// CreateMockPortfolio creates a mock portfolio with default values
func CreateMockPortfolio(initialBalance float64) *MockPortfolio {
	return &MockPortfolio{
		Balance:        initialBalance,
		InitialBalance: initialBalance,
		Positions:      make([]*MockPosition, 0),
		TotalValue:     initialBalance,
		TotalPL:        0.0,
		TotalPLPercent: 0.0,
		MarginUsed:     0.0,
		BuyingPower:    initialBalance,
		LastUpdated:    time.Now(),
	}
}

// CreateMockMarketData creates comprehensive mock market data
func CreateMockMarketData() *MockMarketData {
	return &MockMarketData{
		StockMovements: []*MockStockMovement{
			CreateMockStockMovement("AAPL", 0.025),
			CreateMockStockMovement("GOOGL", -0.03),
			CreateMockStockMovement("TSLA", 0.045),
		},
		OptionsChains: []*MockOptionsChain{
			CreateMockOptionsChain("AAPL", 150.0),
			CreateMockOptionsChain("GOOGL", 2800.0),
			CreateMockOptionsChain("TSLA", 800.0),
		},
		MispricedOptions: make([]*MockMispricedOption, 0),
		Timestamp:        time.Now(),
	}
}