package data_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/mocks"
)

// TradierAPIResponse represents Tradier API response structure
type TradierAPIResponse struct {
	Quotes  *TradierQuotes  `json:"quotes,omitempty"`
	Options *TradierOptions `json:"options,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// TradierQuotes represents Tradier quotes response
type TradierQuotes struct {
	Quote *TradierQuote `json:"quote,omitempty"`
}

// TradierQuote represents a single Tradier quote
type TradierQuote struct {
	Symbol           string  `json:"symbol"`
	Description      string  `json:"description"`
	Last             float64 `json:"last"`
	Change           float64 `json:"change"`
	ChangePercentage float64 `json:"change_percentage"`
	Volume           int64   `json:"volume"`
	Bid              float64 `json:"bid"`
	Ask              float64 `json:"ask"`
}

// TradierOptions represents Tradier options chain response
type TradierOptions struct {
	Option []TradierOption `json:"option,omitempty"`
}

// TradierOption represents a single option contract from Tradier
type TradierOption struct {
	Symbol           string  `json:"symbol"`
	Description      string  `json:"description"`
	Strike           float64 `json:"strike"`
	ExpirationDate   string  `json:"expiration_date"`
	OptionType       string  `json:"option_type"`
	Bid              float64 `json:"bid"`
	Ask              float64 `json:"ask"`
	Last             float64 `json:"last"`
	Volume           int64   `json:"volume"`
	OpenInterest     int64   `json:"open_interest"`
	ImpliedVolatility float64 `json:"implied_volatility"`
}

// MockTradierServer creates a test HTTP server that mimics Tradier API
type MockTradierServer struct {
	*httptest.Server
	mu              sync.RWMutex
	responses       map[string]interface{}
	requestCount    int64
	accessToken     string
	isHealthy       bool
	responseDelay   time.Duration
	failPattern     []bool
	failIndex       int
}

func NewMockTradierServer() *MockTradierServer {
	m := &MockTradierServer{
		responses:   make(map[string]interface{}),
		accessToken: "Bearer valid-tradier-token",
		isHealthy:   true,
	}

	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&m.requestCount, 1)

		m.mu.RLock()
		delay := m.responseDelay
		healthy := m.isHealthy
		m.mu.RUnlock()

		// Simulate network delay
		if delay > 0 {
			time.Sleep(delay)
		}

		// Check health
		if !healthy {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"error": "service unavailable"})
			return
		}

		// Check failure pattern
		m.mu.Lock()
		shouldFail := false
		if len(m.failPattern) > 0 {
			shouldFail = m.failPattern[m.failIndex]
			m.failIndex = (m.failIndex + 1) % len(m.failPattern)
		}
		m.mu.Unlock()

		if shouldFail {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "internal error"})
			return
		}

		// Check authorization
		authHeader := r.Header.Get("Authorization")
		if authHeader != m.accessToken {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid access token"})
			return
		}

		// Route handling
		path := r.URL.Path
		m.mu.RLock()
		response, exists := m.responses[path]
		m.mu.RUnlock()

		if exists {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
			return
		}

		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
	}))

	return m
}

func (m *MockTradierServer) SetResponse(path string, response interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responses[path] = response
}

func (m *MockTradierServer) SetHealthy(healthy bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.isHealthy = healthy
}

func (m *MockTradierServer) SetResponseDelay(delay time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responseDelay = delay
}

func (m *MockTradierServer) SetFailPattern(pattern []bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failPattern = pattern
	m.failIndex = 0
}

func (m *MockTradierServer) GetRequestCount() int64 {
	return atomic.LoadInt64(&m.requestCount)
}

// TestTradierAPIAuthentication tests Tradier OAuth token authentication
func TestTradierAPIAuthentication(t *testing.T) {
	server := NewMockTradierServer()
	defer server.Close()

	server.SetResponse("/v1/markets/quotes", TradierAPIResponse{
		Quotes: &TradierQuotes{
			Quote: &TradierQuote{
				Symbol: "AAPL",
				Last:   150.25,
			},
		},
	})

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{
			name:       "valid bearer token",
			authHeader: "Bearer valid-tradier-token",
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing authorization",
			authHeader: "",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid token",
			authHeader: "Bearer invalid-token",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong auth type",
			authHeader: "Basic dXNlcjpwYXNz",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", server.URL+"/v1/markets/quotes", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("got status %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

// TestTradierQuoteFetching tests stock quote fetching from Tradier
func TestTradierQuoteFetching(t *testing.T) {
	server := NewMockTradierServer()
	defer server.Close()

	server.SetResponse("/v1/markets/quotes", TradierAPIResponse{
		Quotes: &TradierQuotes{
			Quote: &TradierQuote{
				Symbol:           "AAPL",
				Description:      "Apple Inc",
				Last:             150.25,
				Change:           2.50,
				ChangePercentage: 1.69,
				Volume:           50000000,
				Bid:              150.20,
				Ask:              150.30,
			},
		},
	})

	req, _ := http.NewRequest("GET", server.URL+"/v1/markets/quotes?symbols=AAPL", nil)
	req.Header.Set("Authorization", "Bearer valid-tradier-token")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("got status %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var apiResp TradierAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if apiResp.Quotes == nil || apiResp.Quotes.Quote == nil {
		t.Fatal("expected quotes in response")
	}

	quote := apiResp.Quotes.Quote
	if quote.Symbol != "AAPL" {
		t.Errorf("got symbol %s, want AAPL", quote.Symbol)
	}
	if quote.Last != 150.25 {
		t.Errorf("got last %f, want 150.25", quote.Last)
	}
}

// TestTradierOptionsChainFetching tests options chain fetching
func TestTradierOptionsChainFetching(t *testing.T) {
	server := NewMockTradierServer()
	defer server.Close()

	server.SetResponse("/v1/markets/options/chains", TradierAPIResponse{
		Options: &TradierOptions{
			Option: []TradierOption{
				{
					Symbol:         "AAPL240216C00155000",
					Strike:         155.0,
					ExpirationDate: "2024-02-16",
					OptionType:     "call",
					Bid:            5.50,
					Ask:            5.70,
					Volume:         1000,
					OpenInterest:   5000,
				},
				{
					Symbol:         "AAPL240216P00145000",
					Strike:         145.0,
					ExpirationDate: "2024-02-16",
					OptionType:     "put",
					Bid:            3.20,
					Ask:            3.40,
					Volume:         800,
					OpenInterest:   3000,
				},
			},
		},
	})

	req, _ := http.NewRequest("GET", server.URL+"/v1/markets/options/chains?symbol=AAPL&expiration=2024-02-16", nil)
	req.Header.Set("Authorization", "Bearer valid-tradier-token")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("got status %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var apiResp TradierAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if apiResp.Options == nil {
		t.Fatal("expected options in response")
	}

	if len(apiResp.Options.Option) != 2 {
		t.Errorf("expected 2 options, got %d", len(apiResp.Options.Option))
	}
}

// DataProviderWithFallback represents a data provider with fallback capability
type DataProviderWithFallback struct {
	primary   *mocks.MockMarketDataProvider
	secondary *mocks.MockMarketDataProvider
	fallbackCount int64
}

func NewDataProviderWithFallback(primary, secondary *mocks.MockMarketDataProvider) *DataProviderWithFallback {
	return &DataProviderWithFallback{
		primary:   primary,
		secondary: secondary,
	}
}

func (d *DataProviderWithFallback) GetStockPrice(ctx context.Context, symbol string) (*types.StockPrice, error) {
	price, err := d.primary.GetStockPrice(ctx, symbol)
	if err == nil {
		return price, nil
	}

	// Fallback to secondary
	atomic.AddInt64(&d.fallbackCount, 1)
	return d.secondary.GetStockPrice(ctx, symbol)
}

func (d *DataProviderWithFallback) GetFallbackCount() int64 {
	return atomic.LoadInt64(&d.fallbackCount)
}

// TestTradierFallbackLogic tests failover from primary to secondary provider
func TestTradierFallbackLogic(t *testing.T) {
	// Create primary provider that fails
	primary := mocks.NewMockMarketDataProvider(
		mocks.WithDeterministicFailures([]bool{true, true, true}, mocks.ErrServiceUnavailable),
	)

	// Create secondary provider that succeeds
	secondary := mocks.NewMockMarketDataProvider()
	secondary.SetStockPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     150.25,
		Timestamp: time.Now(),
	})

	fallbackProvider := NewDataProviderWithFallback(primary, secondary)
	ctx := context.Background()

	// Request should failover to secondary
	price, err := fallbackProvider.GetStockPrice(ctx, "AAPL")
	if err != nil {
		t.Fatalf("expected fallback to succeed, got error: %v", err)
	}

	if price.Price != 150.25 {
		t.Errorf("got price %f, want 150.25", price.Price)
	}

	if fallbackProvider.GetFallbackCount() != 1 {
		t.Errorf("expected 1 fallback, got %d", fallbackProvider.GetFallbackCount())
	}
}

// TestTradierFallbackWithPrimaryRecovery tests recovery after primary comes back online
func TestTradierFallbackWithPrimaryRecovery(t *testing.T) {
	// Primary fails first, then succeeds
	primary := mocks.NewMockMarketDataProvider(
		mocks.WithDeterministicFailures([]bool{true, false}, mocks.ErrServiceUnavailable),
	)
	primary.SetStockPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     151.00, // Primary has different price
		Timestamp: time.Now(),
	})

	secondary := mocks.NewMockMarketDataProvider()
	secondary.SetStockPrice("AAPL", &types.StockPrice{
		Symbol:    "AAPL",
		Price:     150.25, // Secondary price
		Timestamp: time.Now(),
	})

	fallbackProvider := NewDataProviderWithFallback(primary, secondary)
	ctx := context.Background()

	// First request should failover
	price1, err := fallbackProvider.GetStockPrice(ctx, "AAPL")
	if err != nil {
		t.Fatalf("first request failed: %v", err)
	}
	if price1.Price != 150.25 {
		t.Errorf("first request: got price %f, want 150.25 (from secondary)", price1.Price)
	}

	// Second request should use primary (it's recovered)
	price2, err := fallbackProvider.GetStockPrice(ctx, "AAPL")
	if err != nil {
		t.Fatalf("second request failed: %v", err)
	}
	if price2.Price != 151.00 {
		t.Errorf("second request: got price %f, want 151.00 (from primary)", price2.Price)
	}

	if fallbackProvider.GetFallbackCount() != 1 {
		t.Errorf("expected 1 fallback, got %d", fallbackProvider.GetFallbackCount())
	}
}

// TestTradierBothProvidersFail tests behavior when all providers fail
func TestTradierBothProvidersFail(t *testing.T) {
	primary := mocks.NewMockMarketDataProvider(
		mocks.WithDeterministicFailures([]bool{true}, mocks.ErrServiceUnavailable),
	)

	secondary := mocks.NewMockMarketDataProvider(
		mocks.WithDeterministicFailures([]bool{true}, mocks.ErrNetworkFailure),
	)

	fallbackProvider := NewDataProviderWithFallback(primary, secondary)
	ctx := context.Background()

	_, err := fallbackProvider.GetStockPrice(ctx, "AAPL")
	if err == nil {
		t.Error("expected error when both providers fail")
	}

	if !errors.Is(err, mocks.ErrNetworkFailure) {
		t.Errorf("expected ErrNetworkFailure, got: %v", err)
	}
}

// TestTradierServiceUnavailableHandling tests handling of service unavailable responses
func TestTradierServiceUnavailableHandling(t *testing.T) {
	server := NewMockTradierServer()
	defer server.Close()

	// Set server as unhealthy
	server.SetHealthy(false)

	req, _ := http.NewRequest("GET", server.URL+"/v1/markets/quotes?symbols=AAPL", nil)
	req.Header.Set("Authorization", "Bearer valid-tradier-token")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("got status %d, want %d", resp.StatusCode, http.StatusServiceUnavailable)
	}
}

// TestTradierRetryWithFailPattern tests retry behavior with specific failure patterns
func TestTradierRetryWithFailPattern(t *testing.T) {
	server := NewMockTradierServer()
	defer server.Close()

	// Fail first two requests, third succeeds
	server.SetFailPattern([]bool{true, true, false})
	server.SetResponse("/v1/markets/quotes", TradierAPIResponse{
		Quotes: &TradierQuotes{
			Quote: &TradierQuote{Symbol: "AAPL", Last: 150.25},
		},
	})

	retryRequest := func() (*http.Response, error) {
		req, _ := http.NewRequest("GET", server.URL+"/v1/markets/quotes", nil)
		req.Header.Set("Authorization", "Bearer valid-tradier-token")
		return http.DefaultClient.Do(req)
	}

	// First attempt - should fail
	resp, _ := retryRequest()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("first attempt: got %d, want 500", resp.StatusCode)
	}
	resp.Body.Close()

	// Second attempt - should fail
	resp, _ = retryRequest()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("second attempt: got %d, want 500", resp.StatusCode)
	}
	resp.Body.Close()

	// Third attempt - should succeed
	resp, _ = retryRequest()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("third attempt: got %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()
}

// TestTradierTokenRefresh tests OAuth token refresh behavior
func TestTradierTokenRefresh(t *testing.T) {
	// This test verifies the pattern for token refresh
	// In production, you'd implement actual refresh logic

	type TokenStore struct {
		mu           sync.RWMutex
		accessToken  string
		refreshToken string
		expiresAt    time.Time
	}

	store := &TokenStore{
		accessToken:  "initial-token",
		refreshToken: "refresh-token",
		expiresAt:    time.Now().Add(-1 * time.Hour), // Already expired
	}

	isExpired := func() bool {
		store.mu.RLock()
		defer store.mu.RUnlock()
		return time.Now().After(store.expiresAt)
	}

	refreshToken := func() error {
		store.mu.Lock()
		defer store.mu.Unlock()
		// Simulate token refresh
		store.accessToken = "new-token"
		store.expiresAt = time.Now().Add(1 * time.Hour)
		return nil
	}

	// Token should be expired
	if !isExpired() {
		t.Error("token should be expired")
	}

	// Refresh token
	if err := refreshToken(); err != nil {
		t.Fatalf("token refresh failed: %v", err)
	}

	// Token should now be valid
	if isExpired() {
		t.Error("token should be valid after refresh")
	}

	store.mu.RLock()
	if store.accessToken != "new-token" {
		t.Errorf("expected new-token, got %s", store.accessToken)
	}
	store.mu.RUnlock()
}

// TestTradierRequestTimeout tests timeout handling for Tradier API
func TestTradierRequestTimeout(t *testing.T) {
	server := NewMockTradierServer()
	defer server.Close()

	server.SetResponseDelay(500 * time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, "GET", server.URL+"/v1/markets/quotes", nil)
	req.Header.Set("Authorization", "Bearer valid-tradier-token")

	_, err := http.DefaultClient.Do(req)
	if err == nil {
		t.Error("expected timeout error")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		// Check for network timeout as well
		if !isTimeoutError(err) && !containsTimeout(err) {
			t.Errorf("expected timeout error, got: %v", err)
		}
	}
}

// TestTradierConcurrentQuoteFetching tests concurrent quote fetching
func TestTradierConcurrentQuoteFetching(t *testing.T) {
	server := NewMockTradierServer()
	defer server.Close()

	symbols := []string{"AAPL", "GOOGL", "MSFT", "AMZN", "META"}
	for _, sym := range symbols {
		server.SetResponse("/v1/markets/quotes/"+sym, TradierAPIResponse{
			Quotes: &TradierQuotes{
				Quote: &TradierQuote{Symbol: sym, Last: 100.0},
			},
		})
	}

	var wg sync.WaitGroup
	results := make(chan string, len(symbols))
	errs := make(chan error, len(symbols))

	for _, sym := range symbols {
		wg.Add(1)
		go func(symbol string) {
			defer wg.Done()

			req, _ := http.NewRequest("GET", server.URL+"/v1/markets/quotes/"+symbol, nil)
			req.Header.Set("Authorization", "Bearer valid-tradier-token")

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				errs <- err
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				results <- symbol
			} else {
				errs <- errors.New("unexpected status: " + resp.Status)
			}
		}(sym)
	}

	wg.Wait()
	close(results)
	close(errs)

	successCount := 0
	for range results {
		successCount++
	}

	var errorsList []error
	for err := range errs {
		errorsList = append(errorsList, err)
	}

	if len(errorsList) > 0 {
		t.Errorf("unexpected errors: %v", errorsList)
	}

	if successCount != len(symbols) {
		t.Errorf("expected %d successful fetches, got %d", len(symbols), successCount)
	}
}
