package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// RateLimitConfig defines rate limiting configuration
type RateLimitConfig struct {
	RequestsPerSecond int
	BurstSize         int
	WindowDuration    time.Duration
}

// RateLimitInfo represents rate limit headers returned to clients
type RateLimitInfo struct {
	Limit     int   `json:"limit"`
	Remaining int   `json:"remaining"`
	Reset     int64 `json:"reset"`
}

// APIRateLimiter implements rate limiting for API endpoints
type APIRateLimiter struct {
	mu            sync.Mutex
	config        *RateLimitConfig
	tokens        map[string]int
	lastRefill    map[string]time.Time
	requestCounts map[string][]time.Time
}

// NewAPIRateLimiter creates a new API rate limiter
func NewAPIRateLimiter(config *RateLimitConfig) *APIRateLimiter {
	return &APIRateLimiter{
		config:        config,
		tokens:        make(map[string]int),
		lastRefill:    make(map[string]time.Time),
		requestCounts: make(map[string][]time.Time),
	}
}

// Allow checks if a request from the given client is allowed
func (r *APIRateLimiter) Allow(clientID string) (bool, *RateLimitInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()

	// Initialize tokens for new clients
	if _, ok := r.tokens[clientID]; !ok {
		r.tokens[clientID] = r.config.BurstSize
		r.lastRefill[clientID] = now
	}

	// Refill tokens based on elapsed time
	elapsed := now.Sub(r.lastRefill[clientID])
	tokensToAdd := int(elapsed.Seconds() * float64(r.config.RequestsPerSecond))

	if tokensToAdd > 0 {
		r.tokens[clientID] += tokensToAdd
		if r.tokens[clientID] > r.config.BurstSize {
			r.tokens[clientID] = r.config.BurstSize
		}
		r.lastRefill[clientID] = now
	}

	// Calculate reset time
	resetTime := now.Add(r.config.WindowDuration).Unix()

	info := &RateLimitInfo{
		Limit:     r.config.RequestsPerSecond,
		Remaining: r.tokens[clientID],
		Reset:     resetTime,
	}

	// Check if we have tokens available
	if r.tokens[clientID] > 0 {
		r.tokens[clientID]--
		info.Remaining = r.tokens[clientID]
		return true, info
	}

	return false, info
}

// Reset resets the rate limiter for a specific client
func (r *APIRateLimiter) Reset(clientID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.tokens, clientID)
	delete(r.lastRefill, clientID)
	delete(r.requestCounts, clientID)
}

// ResetAll resets the rate limiter for all clients
func (r *APIRateLimiter) ResetAll() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.tokens = make(map[string]int)
	r.lastRefill = make(map[string]time.Time)
	r.requestCounts = make(map[string][]time.Time)
}

// RateLimitMiddleware wraps an HTTP handler with rate limiting
func RateLimitMiddleware(limiter *APIRateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Use API key or IP as client identifier
		clientID := r.Header.Get("X-API-Key")
		if clientID == "" {
			clientID = r.RemoteAddr
		}

		allowed, info := limiter.Allow(clientID)

		// Set rate limit headers
		w.Header().Set("X-RateLimit-Limit", intToStr(info.Limit))
		w.Header().Set("X-RateLimit-Remaining", intToStr(info.Remaining))
		w.Header().Set("X-RateLimit-Reset", int64ToStr(info.Reset))

		if !allowed {
			w.Header().Set("Retry-After", "1")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":      "rate limit exceeded",
				"limit":      info.Limit,
				"reset":      info.Reset,
				"retry_after": 1,
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func intToStr(i int) string {
	return fmt.Sprintf("%d", i)
}

func int64ToStr(i int64) string {
	return fmt.Sprintf("%d", i)
}

// createRateLimitedHandler creates a rate-limited HTTP handler
func createRateLimitedHandler(limiter *APIRateLimiter) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	return RateLimitMiddleware(limiter, mux)
}

// TestRateLimitAllowsBurst tests that burst requests are allowed
func TestRateLimitAllowsBurst(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         5,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)
	handler := createRateLimitedHandler(limiter)
	server := httptest.NewServer(handler)
	defer server.Close()

	// First 5 requests should succeed (burst)
	for i := 0; i < 5; i++ {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
		req.Header.Set("X-API-Key", "test-client")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}

		if resp.StatusCode != http.StatusOK {
			t.Errorf("request %d: expected status 200, got %d", i, resp.StatusCode)
		}
		resp.Body.Close()
	}
}

// TestRateLimitExceeded tests that requests are blocked after limit is exceeded
func TestRateLimitExceeded(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         3,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)
	handler := createRateLimitedHandler(limiter)
	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{}

	// Exhaust the burst limit
	for i := 0; i < 3; i++ {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
		req.Header.Set("X-API-Key", "test-client")
		resp, _ := client.Do(req)
		resp.Body.Close()
	}

	// Next request should be rate limited
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
	req.Header.Set("X-API-Key", "test-client")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("expected status 429, got %d", resp.StatusCode)
	}

	// Check for Retry-After header
	retryAfter := resp.Header.Get("Retry-After")
	if retryAfter == "" {
		t.Error("expected Retry-After header")
	}
}

// TestRateLimitHeaders tests that rate limit headers are set correctly
func TestRateLimitHeaders(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         5,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)
	handler := createRateLimitedHandler(limiter)
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
	req.Header.Set("X-API-Key", "test-client")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	// Check rate limit headers
	limit := resp.Header.Get("X-RateLimit-Limit")
	remaining := resp.Header.Get("X-RateLimit-Remaining")
	reset := resp.Header.Get("X-RateLimit-Reset")

	if limit == "" {
		t.Error("expected X-RateLimit-Limit header")
	}

	if remaining == "" {
		t.Error("expected X-RateLimit-Remaining header")
	}

	if reset == "" {
		t.Error("expected X-RateLimit-Reset header")
	}
}

// TestRateLimitRefill tests that tokens refill over time
func TestRateLimitRefill(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 100, // High rate for faster test
		BurstSize:         2,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)
	handler := createRateLimitedHandler(limiter)
	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{}

	// Exhaust the burst limit
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
		req.Header.Set("X-API-Key", "test-client")
		resp, _ := client.Do(req)
		resp.Body.Close()
	}

	// Wait for tokens to refill
	time.Sleep(100 * time.Millisecond)

	// Request should now succeed
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
	req.Header.Set("X-API-Key", "test-client")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 after token refill, got %d", resp.StatusCode)
	}
}

// TestRateLimitPerClient tests that rate limits are applied per client
func TestRateLimitPerClient(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         2,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)
	handler := createRateLimitedHandler(limiter)
	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{}

	// Exhaust rate limit for client1
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
		req.Header.Set("X-API-Key", "client1")
		resp, _ := client.Do(req)
		resp.Body.Close()
	}

	// Client1 should be rate limited
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
	req.Header.Set("X-API-Key", "client1")
	resp1, _ := client.Do(req)
	defer resp1.Body.Close()

	if resp1.StatusCode != http.StatusTooManyRequests {
		t.Error("expected client1 to be rate limited")
	}

	// Client2 should still be able to make requests
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
	req.Header.Set("X-API-Key", "client2")
	resp2, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusOK {
		t.Errorf("expected client2 to not be rate limited, got %d", resp2.StatusCode)
	}
}

// TestRateLimitConcurrent tests rate limiting under concurrent requests
func TestRateLimitConcurrent(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         10,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)
	handler := createRateLimitedHandler(limiter)
	server := httptest.NewServer(handler)
	defer server.Close()

	var successCount int32
	var rateLimitedCount int32
	var wg sync.WaitGroup

	// Make 20 concurrent requests from the same client
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
			req.Header.Set("X-API-Key", "concurrent-client")

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				atomic.AddInt32(&successCount, 1)
			} else if resp.StatusCode == http.StatusTooManyRequests {
				atomic.AddInt32(&rateLimitedCount, 1)
			}
		}()
	}

	wg.Wait()

	// Should have 10 successful and 10 rate limited (burst size is 10)
	if successCount > 10 {
		t.Errorf("expected at most 10 successful requests, got %d", successCount)
	}

	if rateLimitedCount == 0 {
		t.Error("expected some requests to be rate limited")
	}
}

// TestRateLimitReset tests resetting rate limits
func TestRateLimitReset(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         2,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)
	handler := createRateLimitedHandler(limiter)
	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{}

	// Exhaust rate limit
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
		req.Header.Set("X-API-Key", "reset-client")
		resp, _ := client.Do(req)
		resp.Body.Close()
	}

	// Verify rate limited
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
	req.Header.Set("X-API-Key", "reset-client")
	resp, _ := client.Do(req)
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Error("expected to be rate limited before reset")
	}
	resp.Body.Close()

	// Reset the client's rate limit
	limiter.Reset("reset-client")

	// Should be able to make requests again
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
	req.Header.Set("X-API-Key", "reset-client")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 after reset, got %d", resp.StatusCode)
	}
}

// TestRateLimitResponseBody tests the rate limit error response body
func TestRateLimitResponseBody(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         1,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)
	handler := createRateLimitedHandler(limiter)
	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{}

	// Exhaust rate limit
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
	req.Header.Set("X-API-Key", "body-test-client")
	resp, _ := client.Do(req)
	resp.Body.Close()

	// Get rate limited response
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
	req.Header.Set("X-API-Key", "body-test-client")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected status 429, got %d", resp.StatusCode)
	}

	var errResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if _, ok := errResp["error"]; !ok {
		t.Error("expected 'error' field in response")
	}

	if _, ok := errResp["retry_after"]; !ok {
		t.Error("expected 'retry_after' field in response")
	}
}

// TestRateLimitNoAPIKey tests rate limiting by IP when no API key is provided
func TestRateLimitNoAPIKey(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         2,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)

	// Manually test the limiter without going through HTTP (which has different remote addresses)
	allowed1, _ := limiter.Allow("127.0.0.1:12345")
	allowed2, _ := limiter.Allow("127.0.0.1:12345")
	allowed3, _ := limiter.Allow("127.0.0.1:12345")

	if !allowed1 {
		t.Error("expected first request to be allowed")
	}

	if !allowed2 {
		t.Error("expected second request to be allowed")
	}

	if allowed3 {
		t.Error("expected third request to be rate limited")
	}
}

// TestRateLimitMultipleEndpoints tests that rate limiting applies across endpoints
func TestRateLimitMultipleEndpoints(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         2,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/endpoint1", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"endpoint": "1"})
	})
	mux.HandleFunc("/api/endpoint2", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"endpoint": "2"})
	})

	handler := RateLimitMiddleware(limiter, mux)
	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{}

	// Make request to endpoint1
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/endpoint1", nil)
	req.Header.Set("X-API-Key", "multi-endpoint-client")
	resp, _ := client.Do(req)
	resp.Body.Close()

	// Make request to endpoint2
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/endpoint2", nil)
	req.Header.Set("X-API-Key", "multi-endpoint-client")
	resp, _ = client.Do(req)
	resp.Body.Close()

	// Third request to any endpoint should be rate limited
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/endpoint1", nil)
	req.Header.Set("X-API-Key", "multi-endpoint-client")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("expected status 429, got %d", resp.StatusCode)
	}
}

// TestRateLimitResetAll tests resetting all client rate limits
func TestRateLimitResetAll(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         1,
		WindowDuration:    time.Second,
	}

	limiter := NewAPIRateLimiter(config)
	handler := createRateLimitedHandler(limiter)
	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{}

	// Exhaust rate limit for multiple clients
	clients := []string{"client1", "client2", "client3"}
	for _, clientID := range clients {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
		req.Header.Set("X-API-Key", clientID)
		resp, _ := client.Do(req)
		resp.Body.Close()
	}

	// Verify all clients are rate limited
	for _, clientID := range clients {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
		req.Header.Set("X-API-Key", clientID)
		resp, _ := client.Do(req)
		if resp.StatusCode != http.StatusTooManyRequests {
			t.Errorf("expected %s to be rate limited", clientID)
		}
		resp.Body.Close()
	}

	// Reset all
	limiter.ResetAll()

	// All clients should be able to make requests again
	for _, clientID := range clients {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/data", nil)
		req.Header.Set("X-API-Key", clientID)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected %s to not be rate limited after reset", clientID)
		}
		resp.Body.Close()
	}
}
