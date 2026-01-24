package mocks

import (
	"context"
	"sync"
	"time"

	"github.com/options-bot/pkg/types"
)

// MockMarketDataProvider implements interfaces.MarketDataProvider for testing.
// It provides configurable responses, delays, failure injection, and rate limiting.
type MockMarketDataProvider struct {
	mu sync.RWMutex

	// Configuration
	config *MockConfig

	// Data storage
	stockPrices   map[string]*types.StockPrice
	optionsChains map[string]*types.OptionsChain
	marketOpen    bool

	// Testing infrastructure
	rateLimiter     *RateLimiter
	failureInjector *FailureInjector
	callStats       *CallStats

	// Streaming support
	priceUpdateChan chan *types.PriceUpdate
	streamActive    bool
	streamCancel    context.CancelFunc
}

// MockMarketDataProviderOption is a functional option for configuring MockMarketDataProvider
type MockMarketDataProviderOption func(*MockMarketDataProvider)

// NewMockMarketDataProvider creates a new mock market data provider with optional configuration
func NewMockMarketDataProvider(opts ...MockMarketDataProviderOption) *MockMarketDataProvider {
	m := &MockMarketDataProvider{
		config:        DefaultMockConfig(),
		stockPrices:   make(map[string]*types.StockPrice),
		optionsChains: make(map[string]*types.OptionsChain),
		marketOpen:    true,
		callStats:     NewCallStats(),
	}

	for _, opt := range opts {
		opt(m)
	}

	// Initialize rate limiter if enabled
	if m.config.RateLimitEnabled {
		m.rateLimiter = NewRateLimiter(m.config.RateLimitPerSecond, m.config.RateLimitBurst)
	}

	// Initialize failure injector if failure rate is set
	if m.config.FailureRate > 0 {
		m.failureInjector = NewFailureInjector(m.config.FailureRate, m.config.FailureError)
	}

	return m
}

// WithConfig sets the mock configuration
func WithConfig(config *MockConfig) MockMarketDataProviderOption {
	return func(m *MockMarketDataProvider) {
		m.config = config
	}
}

// WithResponseDelay sets the response delay
func WithResponseDelay(delay time.Duration) MockMarketDataProviderOption {
	return func(m *MockMarketDataProvider) {
		m.config.ResponseDelay = delay
	}
}

// WithFailureRate sets the failure rate for injected failures
func WithFailureRate(rate float64, err error) MockMarketDataProviderOption {
	return func(m *MockMarketDataProvider) {
		m.config.FailureRate = rate
		if err != nil {
			m.config.FailureError = err
		}
	}
}

// WithRateLimiting enables rate limiting with the specified parameters
func WithRateLimiting(ratePerSecond, burst int) MockMarketDataProviderOption {
	return func(m *MockMarketDataProvider) {
		m.config.RateLimitEnabled = true
		m.config.RateLimitPerSecond = ratePerSecond
		m.config.RateLimitBurst = burst
	}
}

// WithDeterministicFailures configures deterministic failure patterns
func WithDeterministicFailures(pattern []bool, err error) MockMarketDataProviderOption {
	return func(m *MockMarketDataProvider) {
		m.failureInjector = NewDeterministicFailureInjector(pattern, err)
	}
}

// SetStockPrice sets the stock price for a symbol
func (m *MockMarketDataProvider) SetStockPrice(symbol string, price *types.StockPrice) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stockPrices[symbol] = price
}

// SetOptionsChain sets the options chain for a symbol and expiry
func (m *MockMarketDataProvider) SetOptionsChain(symbol string, chain *types.OptionsChain) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := symbol + chain.Expiry.Format("2006-01-02")
	m.optionsChains[key] = chain
}

// SetMarketOpen sets whether the market is open
func (m *MockMarketDataProvider) SetMarketOpen(open bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.marketOpen = open
}

// applyDelayAndCheck applies configured delay and checks for rate limits/failures
func (m *MockMarketDataProvider) applyDelayAndCheck(ctx context.Context) error {
	// Check rate limit first
	if m.rateLimiter != nil && !m.rateLimiter.Allow() {
		return ErrRateLimited
	}

	// Check for failure injection
	if m.failureInjector != nil && m.failureInjector.ShouldFail() {
		return m.failureInjector.GetError()
	}

	// Apply response delay
	if m.config.ResponseDelay > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(m.config.ResponseDelay):
		}
	}

	// Check timeout
	if m.config.TimeoutDuration > 0 {
		deadline, ok := ctx.Deadline()
		if ok && time.Now().After(deadline) {
			return ErrTimeout
		}
	}

	return nil
}

// GetStockPrice retrieves the current stock price for a symbol
func (m *MockMarketDataProvider) GetStockPrice(ctx context.Context, symbol string) (*types.StockPrice, error) {
	m.callStats.Record("GetStockPrice", symbol)

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	price, ok := m.stockPrices[symbol]
	if !ok {
		// Return a default price if not configured
		return &types.StockPrice{
			Symbol:        symbol,
			Price:         100.0,
			Change:        0,
			ChangePercent: 0,
			Volume:        1000000,
			Timestamp:     time.Now(),
		}, nil
	}

	return price, nil
}

// GetOptionsChain retrieves the options chain for a symbol and expiry
func (m *MockMarketDataProvider) GetOptionsChain(ctx context.Context, symbol string, expiry time.Time) (*types.OptionsChain, error) {
	m.callStats.Record("GetOptionsChain", symbol, expiry)

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	key := symbol + expiry.Format("2006-01-02")
	chain, ok := m.optionsChains[key]
	if !ok {
		// Return an empty chain if not configured
		return &types.OptionsChain{
			UnderlyingSymbol: symbol,
			UnderlyingPrice:  100.0,
			Expiry:           expiry,
			Calls:            make(map[float64]types.Option),
			Puts:             make(map[float64]types.Option),
			FetchedAt:        time.Now(),
		}, nil
	}

	return chain, nil
}

// StreamPrices starts streaming price updates for the given symbols
func (m *MockMarketDataProvider) StreamPrices(ctx context.Context, symbols []string) (<-chan *types.PriceUpdate, error) {
	m.callStats.Record("StreamPrices", symbols)

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Close any existing stream
	if m.streamActive && m.streamCancel != nil {
		m.streamCancel()
	}

	m.priceUpdateChan = make(chan *types.PriceUpdate, 100)
	m.streamActive = true

	// Create a cancellable context for the stream
	streamCtx, cancel := context.WithCancel(ctx)
	m.streamCancel = cancel

	// Start a goroutine to handle stream lifecycle
	go func() {
		<-streamCtx.Done()
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.priceUpdateChan != nil {
			close(m.priceUpdateChan)
			m.priceUpdateChan = nil
		}
		m.streamActive = false
	}()

	return m.priceUpdateChan, nil
}

// SendPriceUpdate sends a price update through the stream (for testing)
func (m *MockMarketDataProvider) SendPriceUpdate(update *types.PriceUpdate) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if !m.streamActive || m.priceUpdateChan == nil {
		return false
	}

	select {
	case m.priceUpdateChan <- update:
		return true
	default:
		return false // Channel full
	}
}

// CloseStream closes the price update stream
func (m *MockMarketDataProvider) CloseStream() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.streamCancel != nil {
		m.streamCancel()
		m.streamCancel = nil
	}
}

// IsMarketOpen returns whether the market is currently open
func (m *MockMarketDataProvider) IsMarketOpen(ctx context.Context) (bool, error) {
	m.callStats.Record("IsMarketOpen")

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return false, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.marketOpen, nil
}

// GetCallStats returns the call statistics for this mock
func (m *MockMarketDataProvider) GetCallStats() *CallStats {
	return m.callStats
}

// GetFailureStats returns the failure injection statistics
func (m *MockMarketDataProvider) GetFailureStats() (requestCount, failureCount, consecutiveFails int) {
	if m.failureInjector == nil {
		return 0, 0, 0
	}
	return m.failureInjector.Stats()
}

// Reset resets the mock to its initial state
func (m *MockMarketDataProvider) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.stockPrices = make(map[string]*types.StockPrice)
	m.optionsChains = make(map[string]*types.OptionsChain)
	m.marketOpen = true

	if m.callStats != nil {
		m.callStats.Reset()
	}
	if m.failureInjector != nil {
		m.failureInjector.Reset()
	}
	if m.rateLimiter != nil {
		m.rateLimiter.Reset()
	}
	if m.streamCancel != nil {
		m.streamCancel()
	}
}

// SetFailureInjector sets a custom failure injector
func (m *MockMarketDataProvider) SetFailureInjector(injector *FailureInjector) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failureInjector = injector
}

// SetRateLimiter sets a custom rate limiter
func (m *MockMarketDataProvider) SetRateLimiter(limiter *RateLimiter) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rateLimiter = limiter
}

// SetResponseDelay updates the response delay
func (m *MockMarketDataProvider) SetResponseDelay(delay time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.config.ResponseDelay = delay
}
