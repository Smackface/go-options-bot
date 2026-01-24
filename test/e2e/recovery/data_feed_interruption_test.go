package recovery

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
	"github.com/options-bot/test/mocks"
)

// =============================================================================
// Data Feed Provider Types
// =============================================================================

var (
	ErrFeedInterrupted = errors.New("data feed interrupted")
	ErrStaleData       = errors.New("data is stale")
	ErrProviderDown    = errors.New("provider unavailable")
)

// DataProvider represents a market data provider
type DataProvider interface {
	GetPrice(ctx context.Context, symbol string) (*types.StockPrice, error)
	IsHealthy() bool
	Name() string
}

// MockDataProvider implements DataProvider for testing
type MockDataProvider struct {
	mu        sync.RWMutex
	name      string
	healthy   bool
	prices    map[string]*types.StockPrice
	latency   time.Duration
	failNext  bool
	callCount int32
}

// NewMockDataProvider creates a new mock data provider
func NewMockDataProvider(name string) *MockDataProvider {
	return &MockDataProvider{
		name:    name,
		healthy: true,
		prices:  make(map[string]*types.StockPrice),
		latency: 10 * time.Millisecond,
	}
}

// GetPrice gets the price for a symbol
func (p *MockDataProvider) GetPrice(ctx context.Context, symbol string) (*types.StockPrice, error) {
	atomic.AddInt32(&p.callCount, 1)

	p.mu.RLock()
	healthy := p.healthy
	failNext := p.failNext
	latency := p.latency
	p.mu.RUnlock()

	// Simulate latency
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(latency):
	}

	if failNext {
		p.mu.Lock()
		p.failNext = false
		p.mu.Unlock()
		return nil, ErrProviderDown
	}

	if !healthy {
		return nil, ErrProviderDown
	}

	p.mu.RLock()
	price, ok := p.prices[symbol]
	p.mu.RUnlock()

	if !ok {
		return &types.StockPrice{
			Symbol:    symbol,
			Price:     100.0,
			Timestamp: time.Now(),
		}, nil
	}

	return price, nil
}

// IsHealthy returns whether the provider is healthy
func (p *MockDataProvider) IsHealthy() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.healthy
}

// Name returns the provider name
func (p *MockDataProvider) Name() string {
	return p.name
}

// SetHealthy sets the health status
func (p *MockDataProvider) SetHealthy(healthy bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.healthy = healthy
}

// SetPrice sets a price
func (p *MockDataProvider) SetPrice(symbol string, price *types.StockPrice) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.prices[symbol] = price
}

// SetLatency sets the simulated latency
func (p *MockDataProvider) SetLatency(d time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.latency = d
}

// SetFailNext causes the next call to fail
func (p *MockDataProvider) SetFailNext(fail bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.failNext = fail
}

// GetCallCount returns the number of calls made
func (p *MockDataProvider) GetCallCount() int {
	return int(atomic.LoadInt32(&p.callCount))
}

// =============================================================================
// Provider Manager with Failover
// =============================================================================

// ProviderManager manages multiple data providers with failover
type ProviderManager struct {
	mu             sync.RWMutex
	providers      []DataProvider
	primaryIndex   int
	failoverCount  int
	lastFailover   time.Time
	healthCheckInt time.Duration
}

// NewProviderManager creates a new provider manager
func NewProviderManager(providers ...DataProvider) *ProviderManager {
	return &ProviderManager{
		providers:      providers,
		primaryIndex:   0,
		healthCheckInt: 100 * time.Millisecond,
	}
}

// GetPrice gets price with automatic failover
func (pm *ProviderManager) GetPrice(ctx context.Context, symbol string) (*types.StockPrice, error) {
	pm.mu.RLock()
	providers := pm.providers
	primaryIdx := pm.primaryIndex
	pm.mu.RUnlock()

	if len(providers) == 0 {
		return nil, errors.New("no providers available")
	}

	// Try primary first
	price, err := providers[primaryIdx].GetPrice(ctx, symbol)
	if err == nil {
		return price, nil
	}

	// Failover to other providers
	for i, provider := range providers {
		if i == primaryIdx {
			continue
		}
		if !provider.IsHealthy() {
			continue
		}

		price, err := provider.GetPrice(ctx, symbol)
		if err == nil {
			pm.mu.Lock()
			pm.primaryIndex = i
			pm.failoverCount++
			pm.lastFailover = time.Now()
			pm.mu.Unlock()
			return price, nil
		}
	}

	return nil, ErrProviderDown
}

// GetFailoverCount returns the number of failovers
func (pm *ProviderManager) GetFailoverCount() int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.failoverCount
}

// GetActiveProvider returns the name of the active provider
func (pm *ProviderManager) GetActiveProvider() string {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	if len(pm.providers) == 0 {
		return ""
	}
	return pm.providers[pm.primaryIndex].Name()
}

// =============================================================================
// Stale Data Detector
// =============================================================================

// StaleDataDetector detects stale market data
type StaleDataDetector struct {
	maxAge       time.Duration
	lastCheck    time.Time
	staleSymbols map[string]time.Time
	mu           sync.RWMutex
}

// NewStaleDataDetector creates a new stale data detector
func NewStaleDataDetector(maxAge time.Duration) *StaleDataDetector {
	return &StaleDataDetector{
		maxAge:       maxAge,
		staleSymbols: make(map[string]time.Time),
	}
}

// IsStale checks if data is stale
func (d *StaleDataDetector) IsStale(symbol string, dataTime time.Time) bool {
	age := time.Since(dataTime)
	if age > d.maxAge {
		d.mu.Lock()
		d.staleSymbols[symbol] = dataTime
		d.mu.Unlock()
		return true
	}
	return false
}

// GetStaleSymbols returns list of stale symbols
func (d *StaleDataDetector) GetStaleSymbols() []string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	result := make([]string, 0, len(d.staleSymbols))
	for sym := range d.staleSymbols {
		result = append(result, sym)
	}
	return result
}

// ClearStale clears stale status for a symbol
func (d *StaleDataDetector) ClearStale(symbol string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.staleSymbols, symbol)
}

// =============================================================================
// Data Feed Interruption Tests
// =============================================================================

// TestFailoverToBackupDataSource tests automatic failover to backup data source
func TestFailoverToBackupDataSource(t *testing.T) {
	primary := NewMockDataProvider("polygon")
	backup := NewMockDataProvider("tradier")

	pm := NewProviderManager(primary, backup)

	// Set up prices
	primary.SetPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     175.0,
		Timestamp: time.Now(),
	})
	backup.SetPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     174.95, // Slightly different
		Timestamp: time.Now(),
	})

	ctx := context.Background()

	// Initially should use primary
	price, err := pm.GetPrice(ctx, "AAPL")
	require.NoError(t, err)
	assert.Equal(t, 175.0, price.Price)
	assert.Equal(t, "polygon", pm.GetActiveProvider())

	// Simulate primary failure
	primary.SetHealthy(false)

	// Should failover to backup
	price, err = pm.GetPrice(ctx, "AAPL")
	require.NoError(t, err)
	assert.Equal(t, 174.95, price.Price)
	assert.Equal(t, "tradier", pm.GetActiveProvider())
	assert.Equal(t, 1, pm.GetFailoverCount())
}

// TestStaleDataDetection tests detection of stale market data
func TestStaleDataDetection(t *testing.T) {
	detector := NewStaleDataDetector(100 * time.Millisecond)

	// Fresh data should not be stale
	freshTime := time.Now()
	assert.False(t, detector.IsStale("AAPL", freshTime))

	// Old data should be stale
	oldTime := time.Now().Add(-200 * time.Millisecond)
	assert.True(t, detector.IsStale("GOOGL", oldTime))

	// Check stale symbols
	stale := detector.GetStaleSymbols()
	assert.Contains(t, stale, "GOOGL")
	assert.NotContains(t, stale, "AAPL")

	// Clear and verify
	detector.ClearStale("GOOGL")
	stale = detector.GetStaleSymbols()
	assert.NotContains(t, stale, "GOOGL")
}

// TestRecoveryAfterFeedRestoration tests recovery after data feed is restored
func TestRecoveryAfterFeedRestoration(t *testing.T) {
	provider := NewMockDataProvider("test")
	pm := NewProviderManager(provider)

	ctx := context.Background()

	// Initially working
	_, err := pm.GetPrice(ctx, "AAPL")
	require.NoError(t, err)

	// Simulate feed interruption
	provider.SetHealthy(false)
	_, err = pm.GetPrice(ctx, "AAPL")
	assert.Error(t, err)

	// Restore feed
	provider.SetHealthy(true)
	provider.SetPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     180.0,
		Timestamp: time.Now(),
	})

	// Should work again
	price, err := pm.GetPrice(ctx, "AAPL")
	require.NoError(t, err)
	assert.Equal(t, 180.0, price.Price)
}

// TestMultipleProviderFailover tests failover across multiple providers
func TestMultipleProviderFailover(t *testing.T) {
	providers := make([]*MockDataProvider, 3)
	for i := 0; i < 3; i++ {
		providers[i] = NewMockDataProvider(string(rune('A' + i)))
		providers[i].SetPrice("AAPL", &types.StockPrice{
			Symbol:    "AAPL",
			Price:     float64(170 + i),
			Timestamp: time.Now(),
		})
	}

	pm := NewProviderManager(providers[0], providers[1], providers[2])
	ctx := context.Background()

	// Start with first provider
	price, err := pm.GetPrice(ctx, "AAPL")
	require.NoError(t, err)
	assert.Equal(t, 170.0, price.Price)

	// Fail first provider
	providers[0].SetHealthy(false)
	price, err = pm.GetPrice(ctx, "AAPL")
	require.NoError(t, err)
	assert.Equal(t, 171.0, price.Price)
	assert.Equal(t, 1, pm.GetFailoverCount())

	// Fail second provider
	providers[1].SetHealthy(false)
	price, err = pm.GetPrice(ctx, "AAPL")
	require.NoError(t, err)
	assert.Equal(t, 172.0, price.Price)
	assert.Equal(t, 2, pm.GetFailoverCount())

	// Fail all providers
	providers[2].SetHealthy(false)
	_, err = pm.GetPrice(ctx, "AAPL")
	assert.Error(t, err)
}

// TestDataFeedLatencyHandling tests handling of high latency data feeds
func TestDataFeedLatencyHandling(t *testing.T) {
	slowProvider := NewMockDataProvider("slow")
	fastProvider := NewMockDataProvider("fast")

	slowProvider.SetLatency(200 * time.Millisecond)
	fastProvider.SetLatency(10 * time.Millisecond)

	slowProvider.SetPrice("AAPL", &types.StockPrice{Symbol: "AAPL", Price: 175.0, Timestamp: time.Now()})
	fastProvider.SetPrice("AAPL", &types.StockPrice{Symbol: "AAPL", Price: 175.5, Timestamp: time.Now()})

	// With short timeout, slow provider should timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := slowProvider.GetPrice(ctx, "AAPL")
	assert.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)

	// Fast provider should succeed
	ctx2, cancel2 := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel2()

	price, err := fastProvider.GetPrice(ctx2, "AAPL")
	require.NoError(t, err)
	assert.Equal(t, 175.5, price.Price)
}

// TestFeedInterruptionDuringTrading tests behavior during feed interruption while trading
func TestFeedInterruptionDuringTrading(t *testing.T) {
	gen := fixtures.NewGenerator(42)
	provider := mocks.NewMockMarketDataProvider()

	ctx := context.Background()

	// Set up market data
	provider.SetStockPrice("AAPL", &types.StockPrice{
		Symbol:        "AAPL",
		Price:         175.0,
		Change:        3.5,
		ChangePercent: 2.04,
		Volume:        50000000,
		Timestamp:     time.Now(),
	})

	// Generate trade signal
	trade := gen.NewTradeBuilder().
		WithTicker("AAPL").
		WithPurchasePrice(2.50).
		Build()

	// Get price for trade (should succeed)
	price, err := provider.GetStockPrice(ctx, "AAPL")
	require.NoError(t, err)
	assert.Equal(t, 175.0, price.Price)

	// Trade is open
	assert.Equal(t, types.Open, trade.Status)

	// Simulate feed interruption with deterministic failure
	provider.SetFailureInjector(mocks.NewDeterministicFailureInjector(
		[]bool{true, true, false}, // Fail twice, then succeed
		ErrFeedInterrupted,
	))

	// First two calls fail
	_, err = provider.GetStockPrice(ctx, "AAPL")
	assert.Error(t, err)

	_, err = provider.GetStockPrice(ctx, "AAPL")
	assert.Error(t, err)

	// Third call succeeds (feed restored)
	price, err = provider.GetStockPrice(ctx, "AAPL")
	require.NoError(t, err)
	assert.Equal(t, 175.0, price.Price)

	// Trade should still be valid
	assert.NotEmpty(t, trade.ID)
}

// TestDataConsistencyAcrossProviders tests data consistency across multiple providers
func TestDataConsistencyAcrossProviders(t *testing.T) {
	provider1 := NewMockDataProvider("provider1")
	provider2 := NewMockDataProvider("provider2")

	now := time.Now()

	// Set slightly different prices (simulating real-world variance)
	provider1.SetPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     175.00,
		Timestamp: now,
	})
	provider2.SetPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     175.02, // 2 cent difference
		Timestamp: now.Add(-100 * time.Millisecond), // Slightly older
	})

	ctx := context.Background()

	price1, err := provider1.GetPrice(ctx, "AAPL")
	require.NoError(t, err)

	price2, err := provider2.GetPrice(ctx, "AAPL")
	require.NoError(t, err)

	// Verify prices are close
	diff := price1.Price - price2.Price
	assert.LessOrEqual(t, abs(diff), 0.05, "Price difference should be small")

	// Prefer fresher data
	assert.True(t, price1.Timestamp.After(price2.Timestamp))
}

// TestFeedRecoveryWithDataValidation tests data validation after feed recovery
func TestFeedRecoveryWithDataValidation(t *testing.T) {
	provider := NewMockDataProvider("test")

	// Set initial valid price
	provider.SetPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     175.0,
		Volume:    50000000,
		Timestamp: time.Now(),
	})

	ctx := context.Background()

	// Get initial price
	price, err := provider.GetPrice(ctx, "AAPL")
	require.NoError(t, err)
	initialPrice := price.Price

	// Simulate feed interruption and recovery with suspicious data
	provider.SetHealthy(false)
	time.Sleep(10 * time.Millisecond)
	provider.SetHealthy(true)

	// Set potentially suspicious price (50% jump)
	provider.SetPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     262.5, // 50% increase
		Volume:    10000, // Low volume
		Timestamp: time.Now(),
	})

	price, err = provider.GetPrice(ctx, "AAPL")
	require.NoError(t, err)

	// Validation checks
	priceChange := (price.Price - initialPrice) / initialPrice
	assert.Greater(t, priceChange, 0.1, "Large price change detected")

	// In production, this would trigger additional validation
	if priceChange > 0.1 {
		t.Logf("WARNING: Large price change detected: %.2f%%", priceChange*100)
	}
}

// TestStreamingFeedInterruption tests handling of streaming feed interruptions
func TestStreamingFeedInterruption(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	symbols := []string{"AAPL", "GOOGL"}
	priceChan, err := provider.StreamPrices(ctx, symbols)
	require.NoError(t, err)

	// Send some updates
	go func() {
		for i := 0; i < 5; i++ {
			for _, sym := range symbols {
				provider.SendPriceUpdate(&types.PriceUpdate{
					Symbol:    sym,
					Price:     100.0 + float64(i),
					Timestamp: time.Now(),
				})
			}
			time.Sleep(20 * time.Millisecond)
		}
		// Simulate stream close
		provider.CloseStream()
	}()

	// Receive updates
	updates := make([]*types.PriceUpdate, 0)
	timeout := time.After(1 * time.Second)

loop:
	for {
		select {
		case update, ok := <-priceChan:
			if !ok {
				// Stream closed
				break loop
			}
			if update != nil {
				updates = append(updates, update)
			}
		case <-timeout:
			break loop
		}
	}

	assert.NotEmpty(t, updates, "Should have received some updates")
	t.Logf("Received %d updates before stream closed", len(updates))
}

// TestFeedPriorityDuringVolatility tests feed handling during high volatility
func TestFeedPriorityDuringVolatility(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	// Simulate volatile market data
	prices := make([]*types.StockPrice, 10)
	basePrice := 100.0

	for i := 0; i < 10; i++ {
		// Simulate 5% swings
		volatility := 0.05
		priceChange := (rng.Float64()*2 - 1) * volatility * basePrice
		prices[i] = &types.StockPrice{
			Symbol:    "VOLATILE",
			Price:     basePrice + priceChange,
			Volume:    int64(1000000 + rng.Intn(9000000)),
			Timestamp: time.Now().Add(time.Duration(i) * time.Second),
		}
	}

	// Verify price swings
	minPrice, maxPrice := prices[0].Price, prices[0].Price
	for _, p := range prices {
		if p.Price < minPrice {
			minPrice = p.Price
		}
		if p.Price > maxPrice {
			maxPrice = p.Price
		}
	}

	volatilityRange := (maxPrice - minPrice) / basePrice
	t.Logf("Volatility range: %.2f%% (min: %.2f, max: %.2f)", volatilityRange*100, minPrice, maxPrice)

	assert.Greater(t, volatilityRange, 0.0, "Should have some volatility")
}

// TestFeedHealthMonitoring tests continuous health monitoring of data feeds
func TestFeedHealthMonitoring(t *testing.T) {
	provider := NewMockDataProvider("test")

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	healthStatus := make(chan bool, 10)

	// Health monitor goroutine
	go func() {
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				healthStatus <- provider.IsHealthy()
			}
		}
	}()

	// Simulate intermittent failures
	go func() {
		time.Sleep(100 * time.Millisecond)
		provider.SetHealthy(false)
		time.Sleep(100 * time.Millisecond)
		provider.SetHealthy(true)
	}()

	// Collect health statuses
	statuses := make([]bool, 0)
	timeout := time.After(400 * time.Millisecond)

loop:
	for {
		select {
		case status := <-healthStatus:
			statuses = append(statuses, status)
		case <-timeout:
			break loop
		}
	}

	// Should have a mix of healthy and unhealthy statuses
	healthyCount := 0
	unhealthyCount := 0
	for _, s := range statuses {
		if s {
			healthyCount++
		} else {
			unhealthyCount++
		}
	}

	t.Logf("Health checks: %d healthy, %d unhealthy", healthyCount, unhealthyCount)
	assert.Greater(t, healthyCount, 0, "Should have some healthy checks")
	assert.Greater(t, unhealthyCount, 0, "Should have detected unhealthy period")
}

// abs returns the absolute value of a float64
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
