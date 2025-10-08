package mocks

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/stretchr/testify/mock"
)

// MockMarketDataProvider provides a mock implementation for testing market data operations
type MockMarketDataProvider struct {
	mock.Mock
	mu        sync.RWMutex
	responses map[string]*MockStockPrice
	delays    map[string]time.Duration
	failures  map[string]error
}

// MockStockPrice represents a mock stock price for testing
type MockStockPrice struct {
	Symbol        string    `json:"symbol"`
	Price         float64   `json:"price"`
	Change        float64   `json:"change"`
	ChangePercent float64   `json:"change_percent"`
	Volume        int64     `json:"volume"`
	Timestamp     time.Time `json:"timestamp"`
}

// MockOptionsChain represents a mock options chain for testing
type MockOptionsChain struct {
	UnderlyingSymbol string                      `json:"underlying_symbol"`
	UnderlyingPrice  float64                     `json:"underlying_price"`
	Expiry           time.Time                   `json:"expiry"`
	Calls            map[float64]*MockOption     `json:"calls"`
	Puts             map[float64]*MockOption     `json:"puts"`
	FetchedAt        time.Time                   `json:"fetched_at"`
}

// MockOption represents a mock option for testing
type MockOption struct {
	Symbol           string    `json:"symbol"`
	UnderlyingSymbol string    `json:"underlying_symbol"`
	Strike           float64   `json:"strike"`
	Expiry           time.Time `json:"expiry"`
	Type             string    `json:"type"`
	Bid              float64   `json:"bid"`
	Ask              float64   `json:"ask"`
	Mark             float64   `json:"mark"`
	Volume           int64     `json:"volume"`
	OpenInterest     int64     `json:"open_interest"`
	ImpliedVol       float64   `json:"implied_volatility"`
	Delta            float64   `json:"delta"`
	Gamma            float64   `json:"gamma"`
	Theta            float64   `json:"theta"`
	Vega             float64   `json:"vega"`
	LastUpdated      time.Time `json:"last_updated"`
}

// NewMockMarketDataProvider creates a new mock market data provider
func NewMockMarketDataProvider() *MockMarketDataProvider {
	return &MockMarketDataProvider{
		responses: make(map[string]*MockStockPrice),
		delays:    make(map[string]time.Duration),
		failures:  make(map[string]error),
	}
}

// GetStockPrice returns a mock stock price
func (m *MockMarketDataProvider) GetStockPrice(ctx context.Context, symbol string) (*MockStockPrice, error) {
	args := m.Called(ctx, symbol)

	// Check for configured failure
	m.mu.RLock()
	if err, exists := m.failures[symbol]; exists {
		m.mu.RUnlock()
		return nil, err
	}

	// Simulate network delay if configured
	if delay, exists := m.delays[symbol]; exists {
		m.mu.RUnlock()
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	} else {
		m.mu.RUnlock()
	}

	// Return pre-configured response if available
	m.mu.RLock()
	if response, exists := m.responses[symbol]; exists {
		m.mu.RUnlock()
		return response, nil
	}
	m.mu.RUnlock()

	// Return mock arguments
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockStockPrice), args.Error(1)
}

// GetOptionsChain returns a mock options chain
func (m *MockMarketDataProvider) GetOptionsChain(ctx context.Context, symbol string, expiry time.Time) (*MockOptionsChain, error) {
	args := m.Called(ctx, symbol, expiry)

	// Check for configured failure
	m.mu.RLock()
	chainKey := symbol + "_" + expiry.Format("2006-01-02")
	if err, exists := m.failures[chainKey]; exists {
		m.mu.RUnlock()
		return nil, err
	}
	m.mu.RUnlock()

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockOptionsChain), args.Error(1)
}

// StreamPrices simulates price streaming
func (m *MockMarketDataProvider) StreamPrices(ctx context.Context, symbols []string) (<-chan *MockPriceUpdate, error) {
	args := m.Called(ctx, symbols)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(<-chan *MockPriceUpdate), args.Error(1)
}

// IsMarketOpen returns whether the market is open
func (m *MockMarketDataProvider) IsMarketOpen(ctx context.Context) (bool, error) {
	args := m.Called(ctx)
	return args.Bool(0), args.Error(1)
}

// MockPriceUpdate represents a price update for streaming
type MockPriceUpdate struct {
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Timestamp time.Time `json:"timestamp"`
}

// Configuration methods for test setup

// SetStockPrice configures a specific stock price response
func (m *MockMarketDataProvider) SetStockPrice(symbol string, price *MockStockPrice) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responses[symbol] = price
}

// SetDelay configures a network delay for a specific symbol
func (m *MockMarketDataProvider) SetDelay(symbol string, delay time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.delays[symbol] = delay
}

// SetFailure configures a failure response for a specific symbol
func (m *MockMarketDataProvider) SetFailure(symbol string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failures[symbol] = err
}

// ClearConfiguration clears all configured responses, delays, and failures
func (m *MockMarketDataProvider) ClearConfiguration() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responses = make(map[string]*MockStockPrice)
	m.delays = make(map[string]time.Duration)
	m.failures = make(map[string]error)
}

// MockStockScanner provides mock stock scanning functionality
type MockStockScanner struct {
	mock.Mock
}

// NewMockStockScanner creates a new mock stock scanner
func NewMockStockScanner() *MockStockScanner {
	return &MockStockScanner{}
}

// ScanForMovements returns mock stock movements
func (m *MockStockScanner) ScanForMovements(ctx context.Context, threshold float64) ([]*MockStockMovement, error) {
	args := m.Called(ctx, threshold)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*MockStockMovement), args.Error(1)
}

// GetTopMovers returns mock top movers
func (m *MockStockScanner) GetTopMovers(ctx context.Context, limit int) ([]*MockStockMovement, error) {
	args := m.Called(ctx, limit)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*MockStockMovement), args.Error(1)
}

// MockStockMovement represents a stock movement for testing
type MockStockMovement struct {
	Symbol        string    `json:"symbol"`
	CurrentPrice  float64   `json:"current_price"`
	OpenPrice     float64   `json:"open_price"`
	Change        float64   `json:"change"`
	ChangePercent float64   `json:"change_percent"`
	Volume        int64     `json:"volume"`
	DetectedAt    time.Time `json:"detected_at"`
}

// MockOptionsAnalyzer provides mock options analysis functionality
type MockOptionsAnalyzer struct {
	mock.Mock
}

// NewMockOptionsAnalyzer creates a new mock options analyzer
func NewMockOptionsAnalyzer() *MockOptionsAnalyzer {
	return &MockOptionsAnalyzer{}
}

// IdentifyFOTM returns mock FOTM options
func (m *MockOptionsAnalyzer) IdentifyFOTM(ctx context.Context, chain *MockOptionsChain, underlyingPrice float64) ([]*MockOption, error) {
	args := m.Called(ctx, chain, underlyingPrice)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*MockOption), args.Error(1)
}

// DetectMispricing returns mock mispriced options
func (m *MockOptionsAnalyzer) DetectMispricing(ctx context.Context, options []*MockOption) ([]*MockMispricedOption, error) {
	args := m.Called(ctx, options)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*MockMispricedOption), args.Error(1)
}

// CalculateGreeks returns mock Greeks calculations
func (m *MockOptionsAnalyzer) CalculateGreeks(ctx context.Context, option *MockOption, underlyingPrice float64) (*MockGreeks, error) {
	args := m.Called(ctx, option, underlyingPrice)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MockGreeks), args.Error(1)
}

// MockMispricedOption represents a mispriced option for testing
type MockMispricedOption struct {
	Option      *MockOption `json:"option"`
	Reason      string      `json:"reason"`
	Confidence  float64     `json:"confidence"`
	ExpectedBid float64     `json:"expected_bid"`
	ActualBid   float64     `json:"actual_bid"`
	PricingGap  float64     `json:"pricing_gap"`
	DetectedAt  time.Time   `json:"detected_at"`
}

// MockGreeks represents options Greeks for testing
type MockGreeks struct {
	Delta float64 `json:"delta"`
	Gamma float64 `json:"gamma"`
	Theta float64 `json:"theta"`
	Vega  float64 `json:"vega"`
	Rho   float64 `json:"rho"`
}

// Helper functions for creating test data

// CreateMockStockPrice creates a mock stock price with default values
func CreateMockStockPrice(symbol string, price float64) *MockStockPrice {
	return &MockStockPrice{
		Symbol:        symbol,
		Price:         price,
		Change:        price * 0.02, // 2% change
		ChangePercent: 0.02,
		Volume:        1000000,
		Timestamp:     time.Now(),
	}
}

// CreateMockOption creates a mock option with default values
func CreateMockOption(symbol, underlying string, strike float64, optionType string) *MockOption {
	return &MockOption{
		Symbol:           symbol,
		UnderlyingSymbol: underlying,
		Strike:           strike,
		Expiry:           time.Now().Add(30 * 24 * time.Hour),
		Type:             optionType,
		Bid:              2.50,
		Ask:              2.60,
		Mark:             2.55,
		Volume:           100,
		OpenInterest:     500,
		ImpliedVol:       0.25,
		Delta:            0.50,
		Gamma:            0.05,
		Theta:            -0.02,
		Vega:             0.10,
		LastUpdated:      time.Now(),
	}
}

// CreateMockOptionsChain creates a mock options chain with realistic data
func CreateMockOptionsChain(symbol string, underlyingPrice float64) *MockOptionsChain {
	chain := &MockOptionsChain{
		UnderlyingSymbol: symbol,
		UnderlyingPrice:  underlyingPrice,
		Expiry:           time.Now().Add(30 * 24 * time.Hour),
		Calls:            make(map[float64]*MockOption),
		Puts:             make(map[float64]*MockOption),
		FetchedAt:        time.Now(),
	}

	// Generate strikes around the underlying price
	for i := -5; i <= 5; i++ {
		strike := underlyingPrice + float64(i)*5 // $5 increments

		// Create call option
		callSymbol := symbol + "_C_" + time.Now().Add(30*24*time.Hour).Format("060102") + "_" + fmt.Sprintf("%.0f", strike)
		call := CreateMockOption(callSymbol, symbol, strike, "call")
		chain.Calls[strike] = call

		// Create put option
		putSymbol := symbol + "_P_" + time.Now().Add(30*24*time.Hour).Format("060102") + "_" + fmt.Sprintf("%.0f", strike)
		put := CreateMockOption(putSymbol, symbol, strike, "put")
		chain.Puts[strike] = put
	}

	return chain
}

// CreateMockStockMovement creates a mock stock movement
func CreateMockStockMovement(symbol string, changePercent float64) *MockStockMovement {
	currentPrice := 100.0 // Base price
	openPrice := currentPrice / (1 + changePercent)
	change := currentPrice - openPrice

	return &MockStockMovement{
		Symbol:        symbol,
		CurrentPrice:  currentPrice,
		OpenPrice:     openPrice,
		Change:        change,
		ChangePercent: changePercent,
		Volume:        1000000,
		DetectedAt:    time.Now(),
	}
}