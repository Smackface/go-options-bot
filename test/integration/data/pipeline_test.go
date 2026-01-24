package data_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/mocks"
)

// StockScannerPipeline implements a stock scanning data pipeline
type StockScannerPipeline struct {
	provider    *mocks.MockMarketDataProvider
	filters     []StockFilter
	batchSize   int
	concurrency int
}

// StockFilter defines a filter function for stock scanning
type StockFilter func(*types.StockPrice) bool

func NewStockScannerPipeline(provider *mocks.MockMarketDataProvider, batchSize, concurrency int) *StockScannerPipeline {
	return &StockScannerPipeline{
		provider:    provider,
		filters:     make([]StockFilter, 0),
		batchSize:   batchSize,
		concurrency: concurrency,
	}
}

func (p *StockScannerPipeline) AddFilter(f StockFilter) {
	p.filters = append(p.filters, f)
}

func (p *StockScannerPipeline) ScanSymbols(ctx context.Context, symbols []string) ([]*types.StockPrice, error) {
	results := make([]*types.StockPrice, 0)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Process in batches with concurrency limit
	sem := make(chan struct{}, p.concurrency)

	for i := 0; i < len(symbols); i += p.batchSize {
		end := i + p.batchSize
		if end > len(symbols) {
			end = len(symbols)
		}
		batch := symbols[i:end]

		for _, symbol := range batch {
			wg.Add(1)
			go func(sym string) {
				defer wg.Done()

				sem <- struct{}{}
				defer func() { <-sem }()

				price, err := p.provider.GetStockPrice(ctx, sym)
				if err != nil {
					return
				}

				// Apply filters
				for _, filter := range p.filters {
					if !filter(price) {
						return
					}
				}

				mu.Lock()
				results = append(results, price)
				mu.Unlock()
			}(symbol)
		}
	}

	wg.Wait()
	return results, nil
}

// TestStockScanningPipelineBasic tests basic stock scanning functionality
func TestStockScanningPipelineBasic(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	// Set up test data
	symbols := []string{"AAPL", "GOOGL", "MSFT", "AMZN", "META"}
	for i, sym := range symbols {
		provider.SetStockPrice(sym, &types.StockPrice{
			Symbol:        sym,
			Price:         100.0 + float64(i*10),
			ChangePercent: float64(i) * 0.5,
			Timestamp:     time.Now(),
		})
	}

	pipeline := NewStockScannerPipeline(provider, 2, 3)
	ctx := context.Background()

	results, err := pipeline.ScanSymbols(ctx, symbols)
	if err != nil {
		t.Fatalf("ScanSymbols failed: %v", err)
	}

	if len(results) != len(symbols) {
		t.Errorf("expected %d results, got %d", len(symbols), len(results))
	}
}

// TestStockScanningPipelineWithFilter tests filtering in the pipeline
func TestStockScanningPipelineWithFilter(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	// Set up stocks with varying movement percentages
	testData := map[string]float64{
		"AAPL":  2.5, // Above 2% threshold
		"GOOGL": 1.5, // Below threshold
		"MSFT":  3.0, // Above threshold
		"AMZN":  0.5, // Below threshold
		"META":  2.1, // Above threshold
	}

	for sym, change := range testData {
		provider.SetStockPrice(sym, &types.StockPrice{
			Symbol:        sym,
			Price:         100.0,
			ChangePercent: change,
			Timestamp:     time.Now(),
		})
	}

	pipeline := NewStockScannerPipeline(provider, 5, 2)

	// Add 2% movement filter
	pipeline.AddFilter(func(sp *types.StockPrice) bool {
		return sp.ChangePercent >= 2.0
	})

	ctx := context.Background()
	symbols := []string{"AAPL", "GOOGL", "MSFT", "AMZN", "META"}

	results, err := pipeline.ScanSymbols(ctx, symbols)
	if err != nil {
		t.Fatalf("ScanSymbols failed: %v", err)
	}

	// Should have 3 stocks above 2% threshold
	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}

	// Verify all results meet the filter criteria
	for _, result := range results {
		if result.ChangePercent < 2.0 {
			t.Errorf("stock %s has change %.2f%%, expected >= 2%%", result.Symbol, result.ChangePercent)
		}
	}
}

// OptionsChainCache implements caching for options chain data
type OptionsChainCache struct {
	mu        sync.RWMutex
	cache     map[string]*CachedChain
	ttl       time.Duration
	provider  *mocks.MockMarketDataProvider
	hitCount  int64
	missCount int64
}

type CachedChain struct {
	Chain     *types.OptionsChain
	CachedAt  time.Time
	ExpiresAt time.Time
}

func NewOptionsChainCache(provider *mocks.MockMarketDataProvider, ttl time.Duration) *OptionsChainCache {
	return &OptionsChainCache{
		cache:    make(map[string]*CachedChain),
		ttl:      ttl,
		provider: provider,
	}
}

func (c *OptionsChainCache) GetChain(ctx context.Context, symbol string, expiry time.Time) (*types.OptionsChain, error) {
	key := symbol + expiry.Format("2006-01-02")

	// Check cache first
	c.mu.RLock()
	cached, exists := c.cache[key]
	c.mu.RUnlock()

	if exists && time.Now().Before(cached.ExpiresAt) {
		atomic.AddInt64(&c.hitCount, 1)
		return cached.Chain, nil
	}

	atomic.AddInt64(&c.missCount, 1)

	// Fetch from provider
	chain, err := c.provider.GetOptionsChain(ctx, symbol, expiry)
	if err != nil {
		return nil, err
	}

	// Update cache
	c.mu.Lock()
	c.cache[key] = &CachedChain{
		Chain:     chain,
		CachedAt:  time.Now(),
		ExpiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()

	return chain, nil
}

func (c *OptionsChainCache) GetStats() (hits, misses int64) {
	return atomic.LoadInt64(&c.hitCount), atomic.LoadInt64(&c.missCount)
}

func (c *OptionsChainCache) Invalidate(symbol string, expiry time.Time) {
	key := symbol + expiry.Format("2006-01-02")
	c.mu.Lock()
	delete(c.cache, key)
	c.mu.Unlock()
}

func (c *OptionsChainCache) Clear() {
	c.mu.Lock()
	c.cache = make(map[string]*CachedChain)
	c.mu.Unlock()
}

// TestOptionsChainCaching tests caching behavior
func TestOptionsChainCaching(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	expiry := time.Now().AddDate(0, 1, 0).Truncate(24 * time.Hour)
	provider.SetOptionsChain("AAPL", &types.OptionsChain{
		UnderlyingSymbol: "AAPL",
		UnderlyingPrice:  150.0,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	})

	cache := NewOptionsChainCache(provider, 1*time.Hour)
	ctx := context.Background()

	// First request - cache miss
	chain1, err := cache.GetChain(ctx, "AAPL", expiry)
	if err != nil {
		t.Fatalf("first GetChain failed: %v", err)
	}

	hits, misses := cache.GetStats()
	if hits != 0 || misses != 1 {
		t.Errorf("expected 0 hits, 1 miss; got %d hits, %d misses", hits, misses)
	}

	// Second request - cache hit
	chain2, err := cache.GetChain(ctx, "AAPL", expiry)
	if err != nil {
		t.Fatalf("second GetChain failed: %v", err)
	}

	hits, misses = cache.GetStats()
	if hits != 1 || misses != 1 {
		t.Errorf("expected 1 hit, 1 miss; got %d hits, %d misses", hits, misses)
	}

	// Verify same data returned
	if chain1.UnderlyingSymbol != chain2.UnderlyingSymbol {
		t.Error("cached data mismatch")
	}

	// Verify provider was only called once
	callCount := provider.GetCallStats().GetCallCount("GetOptionsChain")
	if callCount != 1 {
		t.Errorf("expected 1 provider call, got %d", callCount)
	}
}

// TestOptionsChainCacheExpiration tests cache TTL expiration
func TestOptionsChainCacheExpiration(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	expiry := time.Now().AddDate(0, 1, 0).Truncate(24 * time.Hour)
	provider.SetOptionsChain("AAPL", &types.OptionsChain{
		UnderlyingSymbol: "AAPL",
		UnderlyingPrice:  150.0,
		Expiry:           expiry,
		FetchedAt:        time.Now(),
	})

	// Very short TTL
	cache := NewOptionsChainCache(provider, 50*time.Millisecond)
	ctx := context.Background()

	// First request
	_, err := cache.GetChain(ctx, "AAPL", expiry)
	if err != nil {
		t.Fatalf("first GetChain failed: %v", err)
	}

	// Wait for expiration
	time.Sleep(100 * time.Millisecond)

	// Second request should be a miss (expired)
	_, err = cache.GetChain(ctx, "AAPL", expiry)
	if err != nil {
		t.Fatalf("second GetChain failed: %v", err)
	}

	_, misses := cache.GetStats()
	if misses != 2 {
		t.Errorf("expected 2 misses (both expired), got %d", misses)
	}
}

// TestOptionsChainCacheInvalidation tests manual cache invalidation
func TestOptionsChainCacheInvalidation(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	expiry := time.Now().AddDate(0, 1, 0).Truncate(24 * time.Hour)
	provider.SetOptionsChain("AAPL", &types.OptionsChain{
		UnderlyingSymbol: "AAPL",
		Expiry:           expiry,
		FetchedAt:        time.Now(),
	})

	cache := NewOptionsChainCache(provider, 1*time.Hour)
	ctx := context.Background()

	// Populate cache
	_, _ = cache.GetChain(ctx, "AAPL", expiry)

	// Invalidate
	cache.Invalidate("AAPL", expiry)

	// Next request should be a miss
	_, _ = cache.GetChain(ctx, "AAPL", expiry)

	_, misses := cache.GetStats()
	if misses != 2 {
		t.Errorf("expected 2 misses, got %d", misses)
	}
}

// DataFreshnessValidator validates data freshness
type DataFreshnessValidator struct {
	maxAge time.Duration
}

func NewDataFreshnessValidator(maxAge time.Duration) *DataFreshnessValidator {
	return &DataFreshnessValidator{maxAge: maxAge}
}

func (v *DataFreshnessValidator) IsStale(fetchedAt time.Time) bool {
	return time.Since(fetchedAt) > v.maxAge
}

func (v *DataFreshnessValidator) ValidateOptionsChain(chain *types.OptionsChain) error {
	if v.IsStale(chain.FetchedAt) {
		return errors.New("options chain data is stale")
	}
	return nil
}

func (v *DataFreshnessValidator) ValidateStockPrice(price *types.StockPrice) error {
	if v.IsStale(price.Timestamp) {
		return errors.New("stock price data is stale")
	}
	return nil
}

// TestDataFreshnessValidation tests data freshness checks
func TestDataFreshnessValidation(t *testing.T) {
	validator := NewDataFreshnessValidator(5 * time.Second)

	tests := []struct {
		name        string
		fetchedAt   time.Time
		expectStale bool
	}{
		{
			name:        "fresh data",
			fetchedAt:   time.Now(),
			expectStale: false,
		},
		{
			name:        "slightly old data",
			fetchedAt:   time.Now().Add(-3 * time.Second),
			expectStale: false,
		},
		{
			name:        "stale data",
			fetchedAt:   time.Now().Add(-10 * time.Second),
			expectStale: true,
		},
		{
			name:        "very stale data",
			fetchedAt:   time.Now().Add(-1 * time.Minute),
			expectStale: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isStale := validator.IsStale(tt.fetchedAt)
			if isStale != tt.expectStale {
				t.Errorf("IsStale() = %v, want %v", isStale, tt.expectStale)
			}
		})
	}
}

// TestDataFreshnessValidationForOptionsChain tests chain freshness validation
func TestDataFreshnessValidationForOptionsChain(t *testing.T) {
	validator := NewDataFreshnessValidator(5 * time.Second)

	freshChain := &types.OptionsChain{
		UnderlyingSymbol: "AAPL",
		FetchedAt:        time.Now(),
	}

	staleChain := &types.OptionsChain{
		UnderlyingSymbol: "AAPL",
		FetchedAt:        time.Now().Add(-10 * time.Second),
	}

	if err := validator.ValidateOptionsChain(freshChain); err != nil {
		t.Errorf("fresh chain should be valid: %v", err)
	}

	if err := validator.ValidateOptionsChain(staleChain); err == nil {
		t.Error("stale chain should be invalid")
	}
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	mu               sync.Mutex
	state            CircuitState
	failures         int
	successes        int
	failureThreshold int
	successThreshold int
	timeout          time.Duration
	lastFailure      time.Time
	onStateChange    func(CircuitState)
}

type CircuitState int

const (
	CircuitClosed CircuitState = iota
	CircuitOpen
	CircuitHalfOpen
)

func (s CircuitState) String() string {
	switch s {
	case CircuitClosed:
		return "closed"
	case CircuitOpen:
		return "open"
	case CircuitHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

func NewCircuitBreaker(failureThreshold, successThreshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:            CircuitClosed,
		failureThreshold: failureThreshold,
		successThreshold: successThreshold,
		timeout:          timeout,
	}
}

func (cb *CircuitBreaker) Call(fn func() error) error {
	cb.mu.Lock()

	// Check if circuit should transition from open to half-open
	if cb.state == CircuitOpen && time.Since(cb.lastFailure) >= cb.timeout {
		cb.setState(CircuitHalfOpen)
	}

	if cb.state == CircuitOpen {
		cb.mu.Unlock()
		return errors.New("circuit breaker is open")
	}

	cb.mu.Unlock()

	// Execute the function
	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.failures++
		cb.successes = 0
		cb.lastFailure = time.Now()

		if cb.failures >= cb.failureThreshold {
			cb.setState(CircuitOpen)
		}
		return err
	}

	cb.successes++
	cb.failures = 0

	if cb.state == CircuitHalfOpen && cb.successes >= cb.successThreshold {
		cb.setState(CircuitClosed)
	}

	return nil
}

func (cb *CircuitBreaker) setState(state CircuitState) {
	if cb.state != state {
		cb.state = state
		if cb.onStateChange != nil {
			cb.onStateChange(state)
		}
	}
}

func (cb *CircuitBreaker) GetState() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.state = CircuitClosed
	cb.failures = 0
	cb.successes = 0
}

// TestCircuitBreakerBasicOperation tests basic circuit breaker behavior
func TestCircuitBreakerBasicOperation(t *testing.T) {
	cb := NewCircuitBreaker(3, 2, 100*time.Millisecond)

	// Initial state should be closed
	if cb.GetState() != CircuitClosed {
		t.Errorf("expected closed state, got %s", cb.GetState())
	}

	// Successful calls should work
	for i := 0; i < 5; i++ {
		err := cb.Call(func() error { return nil })
		if err != nil {
			t.Errorf("successful call %d failed: %v", i, err)
		}
	}

	if cb.GetState() != CircuitClosed {
		t.Errorf("expected closed state after successes, got %s", cb.GetState())
	}
}

// TestCircuitBreakerOpenOnFailures tests circuit opening on failures
func TestCircuitBreakerOpenOnFailures(t *testing.T) {
	cb := NewCircuitBreaker(3, 2, 100*time.Millisecond)

	testError := errors.New("service unavailable")

	// Three failures should open the circuit
	for i := 0; i < 3; i++ {
		_ = cb.Call(func() error { return testError })
	}

	if cb.GetState() != CircuitOpen {
		t.Errorf("expected open state after 3 failures, got %s", cb.GetState())
	}

	// Calls should be rejected when open
	err := cb.Call(func() error { return nil })
	if err == nil || err.Error() != "circuit breaker is open" {
		t.Errorf("expected circuit breaker open error, got: %v", err)
	}
}

// TestCircuitBreakerHalfOpenTransition tests transition to half-open state
func TestCircuitBreakerHalfOpenTransition(t *testing.T) {
	cb := NewCircuitBreaker(3, 2, 50*time.Millisecond)

	// Open the circuit
	for i := 0; i < 3; i++ {
		_ = cb.Call(func() error { return errors.New("fail") })
	}

	if cb.GetState() != CircuitOpen {
		t.Fatalf("expected open state, got %s", cb.GetState())
	}

	// Wait for timeout
	time.Sleep(100 * time.Millisecond)

	// Next call should transition to half-open and execute
	err := cb.Call(func() error { return nil })
	if err != nil {
		t.Errorf("half-open call failed: %v", err)
	}

	if cb.GetState() != CircuitHalfOpen {
		t.Errorf("expected half-open state, got %s", cb.GetState())
	}
}

// TestCircuitBreakerRecovery tests full recovery from open to closed
func TestCircuitBreakerRecovery(t *testing.T) {
	cb := NewCircuitBreaker(3, 2, 50*time.Millisecond)

	stateChanges := make([]CircuitState, 0)
	cb.onStateChange = func(state CircuitState) {
		stateChanges = append(stateChanges, state)
	}

	// Open the circuit
	for i := 0; i < 3; i++ {
		_ = cb.Call(func() error { return errors.New("fail") })
	}

	// Wait for timeout
	time.Sleep(100 * time.Millisecond)

	// Successful calls should close the circuit
	for i := 0; i < 2; i++ {
		err := cb.Call(func() error { return nil })
		if err != nil {
			t.Errorf("recovery call %d failed: %v", i, err)
		}
	}

	if cb.GetState() != CircuitClosed {
		t.Errorf("expected closed state after recovery, got %s", cb.GetState())
	}

	// Verify state transitions
	if len(stateChanges) < 2 {
		t.Errorf("expected at least 2 state changes, got %d", len(stateChanges))
	}
}

// TestCircuitBreakerFailInHalfOpen tests failure while half-open
func TestCircuitBreakerFailInHalfOpen(t *testing.T) {
	cb := NewCircuitBreaker(3, 2, 50*time.Millisecond)

	// Open the circuit
	for i := 0; i < 3; i++ {
		_ = cb.Call(func() error { return errors.New("fail") })
	}

	// Wait for timeout
	time.Sleep(100 * time.Millisecond)

	// Fail while half-open
	_ = cb.Call(func() error { return errors.New("fail again") })

	// Should go back to open
	if cb.GetState() != CircuitOpen {
		t.Errorf("expected open state after half-open failure, got %s", cb.GetState())
	}
}

// FailoverPipeline implements failover between data providers
type FailoverPipeline struct {
	primary      *mocks.MockMarketDataProvider
	secondary    *mocks.MockMarketDataProvider
	circuitBreaker *CircuitBreaker
	useSecondary int64
}

func NewFailoverPipeline(primary, secondary *mocks.MockMarketDataProvider, cb *CircuitBreaker) *FailoverPipeline {
	return &FailoverPipeline{
		primary:        primary,
		secondary:      secondary,
		circuitBreaker: cb,
	}
}

func (p *FailoverPipeline) GetStockPrice(ctx context.Context, symbol string) (*types.StockPrice, error) {
	var result *types.StockPrice

	err := p.circuitBreaker.Call(func() error {
		var err error
		result, err = p.primary.GetStockPrice(ctx, symbol)
		return err
	})

	if err == nil {
		return result, nil
	}

	// Failover to secondary
	atomic.AddInt64(&p.useSecondary, 1)
	return p.secondary.GetStockPrice(ctx, symbol)
}

func (p *FailoverPipeline) GetSecondaryUsageCount() int64 {
	return atomic.LoadInt64(&p.useSecondary)
}

// TestFailoverPipelineWithCircuitBreaker tests failover with circuit breaker
func TestFailoverPipelineWithCircuitBreaker(t *testing.T) {
	primary := mocks.NewMockMarketDataProvider(
		mocks.WithDeterministicFailures([]bool{true, true, true, true}, mocks.ErrServiceUnavailable),
	)

	secondary := mocks.NewMockMarketDataProvider()
	secondary.SetStockPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     150.0,
		Timestamp: time.Now(),
	})

	cb := NewCircuitBreaker(3, 2, 100*time.Millisecond)
	pipeline := NewFailoverPipeline(primary, secondary, cb)

	ctx := context.Background()

	// First 3 failures should open circuit
	for i := 0; i < 3; i++ {
		_, _ = pipeline.GetStockPrice(ctx, "AAPL")
	}

	// Circuit should be open, subsequent calls go to secondary directly
	price, err := pipeline.GetStockPrice(ctx, "AAPL")
	if err != nil {
		t.Fatalf("expected success via secondary, got error: %v", err)
	}

	if price.Price != 150.0 {
		t.Errorf("expected price 150.0, got %f", price.Price)
	}

	if pipeline.GetSecondaryUsageCount() < 1 {
		t.Error("expected secondary to be used at least once")
	}
}

// TestPipelineConcurrency tests concurrent pipeline operations
func TestPipelineConcurrency(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	symbols := []string{"AAPL", "GOOGL", "MSFT", "AMZN", "META", "NFLX", "TSLA", "NVDA"}
	for _, sym := range symbols {
		provider.SetStockPrice(sym, &types.StockPrice{
			Symbol:        sym,
			Price:         100.0,
			ChangePercent: 2.5,
			Timestamp:     time.Now(),
		})
	}

	pipeline := NewStockScannerPipeline(provider, 4, 4)
	pipeline.AddFilter(func(sp *types.StockPrice) bool {
		return sp.ChangePercent >= 2.0
	})

	// Run concurrent scans
	var wg sync.WaitGroup
	results := make(chan int, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := context.Background()
			r, err := pipeline.ScanSymbols(ctx, symbols)
			if err != nil {
				results <- -1
				return
			}
			results <- len(r)
		}()
	}

	wg.Wait()
	close(results)

	for count := range results {
		if count != len(symbols) {
			t.Errorf("expected %d results, got %d", len(symbols), count)
		}
	}
}

// TestPipelineContextCancellation tests context cancellation handling
func TestPipelineContextCancellation(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider(
		mocks.WithResponseDelay(100 * time.Millisecond),
	)

	symbols := []string{"AAPL", "GOOGL", "MSFT"}
	for _, sym := range symbols {
		provider.SetStockPrice(sym, &types.StockPrice{
			Symbol:    sym,
			Price:     100.0,
			Timestamp: time.Now(),
		})
	}

	pipeline := NewStockScannerPipeline(provider, 3, 1)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := pipeline.ScanSymbols(ctx, symbols)
	// With timeout shorter than response delay, we expect incomplete results
	// but no panic or hang
	_ = err
}
