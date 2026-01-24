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

// PolygonAPIResponse represents a typical Polygon.io API response structure
type PolygonAPIResponse struct {
	Status     string          `json:"status"`
	RequestID  string          `json:"request_id"`
	Results    json.RawMessage `json:"results,omitempty"`
	Error      string          `json:"error,omitempty"`
	Message    string          `json:"message,omitempty"`
	NextURL    string          `json:"next_url,omitempty"`
	Count      int             `json:"count,omitempty"`
}

// PolygonStockQuote represents Polygon's stock quote response
type PolygonStockQuote struct {
	Symbol string  `json:"T"`
	Price  float64 `json:"c"` // close price
	Open   float64 `json:"o"`
	High   float64 `json:"h"`
	Low    float64 `json:"l"`
	Volume int64   `json:"v"`
	Time   int64   `json:"t"` // Unix timestamp in milliseconds
}

// MockPolygonServer creates a test HTTP server that mimics Polygon.io API
type MockPolygonServer struct {
	*httptest.Server
	mu              sync.RWMutex
	responses       map[string]interface{}
	requestCount    int64
	rateLimitRemaining int
	authToken       string
	failNextRequest bool
	responseDelay   time.Duration
}

func NewMockPolygonServer() *MockPolygonServer {
	m := &MockPolygonServer{
		responses:          make(map[string]interface{}),
		rateLimitRemaining: 100,
		authToken:          "valid-test-api-key",
	}

	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&m.requestCount, 1)

		m.mu.RLock()
		delay := m.responseDelay
		failRequest := m.failNextRequest
		m.mu.RUnlock()

		// Simulate network delay
		if delay > 0 {
			time.Sleep(delay)
		}

		// Check authentication
		apiKey := r.URL.Query().Get("apiKey")
		authHeader := r.Header.Get("Authorization")
		if apiKey == "" && authHeader == "" {
			m.sendError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing API key")
			return
		}

		if apiKey != "" && apiKey != m.authToken {
			m.sendError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid API key")
			return
		}

		// Check rate limiting
		m.mu.Lock()
		if m.rateLimitRemaining <= 0 {
			m.mu.Unlock()
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set("X-RateLimit-Reset", "60")
			m.sendError(w, http.StatusTooManyRequests, "RATE_LIMIT", "Rate limit exceeded")
			return
		}
		m.rateLimitRemaining--
		remaining := m.rateLimitRemaining
		m.mu.Unlock()

		w.Header().Set("X-RateLimit-Remaining", string(rune('0'+remaining%10)))

		// Simulate failure if configured
		if failRequest {
			m.mu.Lock()
			m.failNextRequest = false
			m.mu.Unlock()
			m.sendError(w, http.StatusInternalServerError, "ERROR", "Internal server error")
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

		// Default response for unknown paths
		m.sendError(w, http.StatusNotFound, "NOT_FOUND", "Endpoint not found")
	}))

	return m
}

func (m *MockPolygonServer) sendError(w http.ResponseWriter, status int, errCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(PolygonAPIResponse{
		Status:  errCode,
		Error:   errCode,
		Message: message,
	})
}

func (m *MockPolygonServer) SetResponse(path string, response interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responses[path] = response
}

func (m *MockPolygonServer) SetRateLimit(remaining int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rateLimitRemaining = remaining
}

func (m *MockPolygonServer) SetFailNextRequest() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failNextRequest = true
}

func (m *MockPolygonServer) SetResponseDelay(delay time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responseDelay = delay
}

func (m *MockPolygonServer) GetRequestCount() int64 {
	return atomic.LoadInt64(&m.requestCount)
}

func (m *MockPolygonServer) ResetRequestCount() {
	atomic.StoreInt64(&m.requestCount, 0)
}

// TestPolygonAPIAuthentication tests API key authentication handling
func TestPolygonAPIAuthentication(t *testing.T) {
	server := NewMockPolygonServer()
	defer server.Close()

	tests := []struct {
		name       string
		apiKey     string
		wantStatus int
		wantError  bool
	}{
		{
			name:       "valid API key in query param",
			apiKey:     "valid-test-api-key",
			wantStatus: http.StatusNotFound, // Valid auth, but endpoint returns 404
			wantError:  false,
		},
		{
			name:       "missing API key",
			apiKey:     "",
			wantStatus: http.StatusUnauthorized,
			wantError:  true,
		},
		{
			name:       "invalid API key",
			apiKey:     "invalid-key",
			wantStatus: http.StatusUnauthorized,
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := server.URL + "/v2/aggs/ticker/AAPL/prev"
			if tt.apiKey != "" {
				url += "?apiKey=" + tt.apiKey
			}

			resp, err := http.Get(url)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("got status %d, want %d", resp.StatusCode, tt.wantStatus)
			}

			var apiResp PolygonAPIResponse
			json.NewDecoder(resp.Body).Decode(&apiResp)

			if tt.wantError && apiResp.Error == "" {
				t.Error("expected error response, got none")
			}
		})
	}
}

// TestPolygonAPIRateLimiting tests rate limiting behavior
func TestPolygonAPIRateLimiting(t *testing.T) {
	server := NewMockPolygonServer()
	defer server.Close()

	// Set up a valid response endpoint
	server.SetResponse("/v2/aggs/ticker/AAPL/prev", PolygonAPIResponse{
		Status: "OK",
	})

	// Set rate limit to 3 requests
	server.SetRateLimit(3)

	// Make requests until rate limited
	url := server.URL + "/v2/aggs/ticker/AAPL/prev?apiKey=valid-test-api-key"

	for i := 0; i < 4; i++ {
		resp, err := http.Get(url)
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}

		if i < 3 {
			if resp.StatusCode != http.StatusOK {
				t.Errorf("request %d: got status %d, want %d", i, resp.StatusCode, http.StatusOK)
			}
		} else {
			// Fourth request should be rate limited
			if resp.StatusCode != http.StatusTooManyRequests {
				t.Errorf("request %d: got status %d, want %d", i, resp.StatusCode, http.StatusTooManyRequests)
			}

			// Check rate limit headers
			remaining := resp.Header.Get("X-RateLimit-Remaining")
			if remaining != "0" {
				t.Errorf("expected X-RateLimit-Remaining=0, got %s", remaining)
			}
		}
		resp.Body.Close()
	}
}

// TestPolygonStockQuoteFetching tests stock quote data fetching
func TestPolygonStockQuoteFetching(t *testing.T) {
	server := NewMockPolygonServer()
	defer server.Close()

	// Set up mock response for stock quote
	quoteResponse := PolygonAPIResponse{
		Status:    "OK",
		RequestID: "test-req-123",
		Results:   json.RawMessage(`{"T":"AAPL","c":150.25,"o":148.50,"h":151.00,"l":148.00,"v":50000000,"t":1704067200000}`),
	}
	server.SetResponse("/v2/aggs/ticker/AAPL/prev", quoteResponse)

	// Fetch the quote
	url := server.URL + "/v2/aggs/ticker/AAPL/prev?apiKey=valid-test-api-key"
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("got status %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var apiResp PolygonAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if apiResp.Status != "OK" {
		t.Errorf("got status %s, want OK", apiResp.Status)
	}

	var quote PolygonStockQuote
	if err := json.Unmarshal(apiResp.Results, &quote); err != nil {
		t.Fatalf("failed to unmarshal results: %v", err)
	}

	if quote.Symbol != "AAPL" {
		t.Errorf("got symbol %s, want AAPL", quote.Symbol)
	}
	if quote.Price != 150.25 {
		t.Errorf("got price %f, want 150.25", quote.Price)
	}
}

// TestPolygonOptionsChainFetching tests options chain data fetching
func TestPolygonOptionsChainFetching(t *testing.T) {
	server := NewMockPolygonServer()
	defer server.Close()

	// Set up mock response for options chain
	optionsResponse := PolygonAPIResponse{
		Status:    "OK",
		RequestID: "test-req-456",
		Results:   json.RawMessage(`[{"contract_type":"call","strike_price":155.0,"expiration_date":"2024-02-16"}]`),
		Count:     1,
	}
	server.SetResponse("/v3/reference/options/contracts", optionsResponse)

	// Fetch options chain
	url := server.URL + "/v3/reference/options/contracts?underlying_ticker=AAPL&apiKey=valid-test-api-key"
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("got status %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var apiResp PolygonAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if apiResp.Status != "OK" {
		t.Errorf("got status %s, want OK", apiResp.Status)
	}

	if apiResp.Count != 1 {
		t.Errorf("got count %d, want 1", apiResp.Count)
	}
}

// TestPolygonAPIBackoffStrategy tests exponential backoff on rate limiting
func TestPolygonAPIBackoffStrategy(t *testing.T) {
	server := NewMockPolygonServer()
	defer server.Close()

	// Configure rate limit exhaustion
	server.SetRateLimit(0)

	// Implement backoff strategy
	backoff := NewExponentialBackoff(100*time.Millisecond, 1*time.Second, 3)

	url := server.URL + "/v2/aggs/ticker/AAPL/prev?apiKey=valid-test-api-key"

	var lastBackoffDuration time.Duration
	attempts := 0

	for attempts < backoff.MaxRetries {
		resp, err := http.Get(url)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			attempts++
			currentBackoff := backoff.NextBackoff()

			// Verify backoff increases
			if lastBackoffDuration > 0 && currentBackoff <= lastBackoffDuration {
				t.Errorf("backoff should increase: got %v, previous was %v", currentBackoff, lastBackoffDuration)
			}
			lastBackoffDuration = currentBackoff

			// Don't actually sleep in tests, just verify the logic
			resp.Body.Close()
			continue
		}

		resp.Body.Close()
		break
	}

	if attempts != backoff.MaxRetries {
		t.Errorf("expected %d retry attempts, got %d", backoff.MaxRetries, attempts)
	}
}

// TestPolygonAPITimeout tests request timeout handling
func TestPolygonAPITimeout(t *testing.T) {
	server := NewMockPolygonServer()
	defer server.Close()

	// Set a response delay longer than client timeout
	server.SetResponseDelay(500 * time.Millisecond)

	// Create client with short timeout
	client := &http.Client{
		Timeout: 100 * time.Millisecond,
	}

	url := server.URL + "/v2/aggs/ticker/AAPL/prev?apiKey=valid-test-api-key"

	_, err := client.Get(url)
	if err == nil {
		t.Error("expected timeout error, got nil")
	}

	// Verify it's a timeout error
	if !errors.Is(err, context.DeadlineExceeded) && !isTimeoutError(err) {
		// Accept any timeout-related error
		if err.Error() == "" || !containsTimeout(err) {
			t.Errorf("expected timeout error, got: %v", err)
		}
	}
}

// TestPolygonAPIRetryOnTransientError tests retry behavior on transient errors
func TestPolygonAPIRetryOnTransientError(t *testing.T) {
	server := NewMockPolygonServer()
	defer server.Close()

	// Configure to fail first request
	server.SetFailNextRequest()
	server.SetResponse("/v2/aggs/ticker/AAPL/prev", PolygonAPIResponse{Status: "OK"})

	url := server.URL + "/v2/aggs/ticker/AAPL/prev?apiKey=valid-test-api-key"

	// First request should fail
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("first request: got status %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
	resp.Body.Close()

	// Retry should succeed
	resp, err = http.Get(url)
	if err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("retry: got status %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

// TestPolygonAPIConcurrentRequests tests concurrent request handling
func TestPolygonAPIConcurrentRequests(t *testing.T) {
	server := NewMockPolygonServer()
	defer server.Close()

	// Set high rate limit for concurrent test
	server.SetRateLimit(100)
	server.SetResponse("/v2/aggs/ticker/AAPL/prev", PolygonAPIResponse{Status: "OK"})

	numRequests := 10
	var wg sync.WaitGroup
	results := make(chan int, numRequests)

	url := server.URL + "/v2/aggs/ticker/AAPL/prev?apiKey=valid-test-api-key"

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := http.Get(url)
			if err != nil {
				results <- -1
				return
			}
			defer resp.Body.Close()
			results <- resp.StatusCode
		}()
	}

	wg.Wait()
	close(results)

	successCount := 0
	for status := range results {
		if status == http.StatusOK {
			successCount++
		}
	}

	if successCount != numRequests {
		t.Errorf("expected %d successful requests, got %d", numRequests, successCount)
	}

	// Verify all requests were received
	if server.GetRequestCount() != int64(numRequests) {
		t.Errorf("expected %d requests, server received %d", numRequests, server.GetRequestCount())
	}
}

// TestPolygonWithMockMarketDataProvider tests integration with mock infrastructure
func TestPolygonWithMockMarketDataProvider(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider(
		mocks.WithRateLimiting(5, 2),
		mocks.WithResponseDelay(10*time.Millisecond),
	)

	// Set up mock stock price
	provider.SetStockPrice("AAPL", &types.StockPrice{
		Symbol:        "AAPL",
		Price:         150.25,
		Change:        2.50,
		ChangePercent: 1.69,
		Volume:        50000000,
		Timestamp:     time.Now(),
	})

	ctx := context.Background()

	// Test successful fetch
	price, err := provider.GetStockPrice(ctx, "AAPL")
	if err != nil {
		t.Fatalf("GetStockPrice failed: %v", err)
	}

	if price.Price != 150.25 {
		t.Errorf("got price %f, want 150.25", price.Price)
	}

	// Verify call stats
	callCount := provider.GetCallStats().GetCallCount("GetStockPrice")
	if callCount != 1 {
		t.Errorf("expected 1 call to GetStockPrice, got %d", callCount)
	}
}

// TestPolygonRateLimitWithMock tests rate limiting using mock infrastructure
func TestPolygonRateLimitWithMock(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider(
		mocks.WithRateLimiting(2, 2), // 2 requests per second, burst of 2
	)

	ctx := context.Background()

	// First two requests should succeed (burst capacity)
	for i := 0; i < 2; i++ {
		_, err := provider.GetStockPrice(ctx, "AAPL")
		if err != nil {
			t.Errorf("request %d failed unexpectedly: %v", i, err)
		}
	}

	// Third request should be rate limited
	_, err := provider.GetStockPrice(ctx, "AAPL")
	if !errors.Is(err, mocks.ErrRateLimited) {
		t.Errorf("expected ErrRateLimited, got: %v", err)
	}
}

// Helper types and functions

// ExponentialBackoff implements an exponential backoff strategy
type ExponentialBackoff struct {
	InitialDelay time.Duration
	MaxDelay     time.Duration
	MaxRetries   int
	attempt      int
}

func NewExponentialBackoff(initial, max time.Duration, maxRetries int) *ExponentialBackoff {
	return &ExponentialBackoff{
		InitialDelay: initial,
		MaxDelay:     max,
		MaxRetries:   maxRetries,
	}
}

func (b *ExponentialBackoff) NextBackoff() time.Duration {
	b.attempt++
	delay := b.InitialDelay * time.Duration(1<<(b.attempt-1))
	if delay > b.MaxDelay {
		delay = b.MaxDelay
	}
	return delay
}

func (b *ExponentialBackoff) Reset() {
	b.attempt = 0
}

func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	var netErr interface{ Timeout() bool }
	return errors.As(err, &netErr) && netErr.Timeout()
}

func containsTimeout(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return len(errStr) > 0 && (containsStr(errStr, "timeout") || containsStr(errStr, "deadline"))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
