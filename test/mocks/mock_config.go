// Package mocks provides mock implementations for testing trading system components.
// It includes configurable delays, failure injection, and rate limiting simulation.
package mocks

import (
	"errors"
	"sync"
	"time"
)

// Common errors for mock services
var (
	ErrInjectedFailure = errors.New("injected failure for testing")
	ErrRateLimited     = errors.New("rate limit exceeded")
	ErrTimeout         = errors.New("request timed out")
	ErrNetworkFailure  = errors.New("network failure")
	ErrServiceUnavailable = errors.New("service unavailable")
)

// MockConfig provides common configuration options for all mock services.
// It supports configurable delays, failure injection, and rate limiting.
type MockConfig struct {
	// ResponseDelay adds a configurable delay to simulate network latency
	ResponseDelay time.Duration

	// FailureRate is the probability (0.0-1.0) that a call will fail
	FailureRate float64

	// FailureError is the error to return when failure is triggered
	FailureError error

	// RateLimitEnabled enables rate limiting simulation
	RateLimitEnabled bool

	// RateLimitPerSecond is the maximum number of requests per second
	RateLimitPerSecond int

	// RateLimitBurst is the burst capacity for rate limiting
	RateLimitBurst int

	// TimeoutDuration causes requests to timeout after this duration
	// Zero means no timeout
	TimeoutDuration time.Duration
}

// DefaultMockConfig returns a MockConfig with sensible defaults for testing
func DefaultMockConfig() *MockConfig {
	return &MockConfig{
		ResponseDelay:      0,
		FailureRate:        0,
		FailureError:       ErrInjectedFailure,
		RateLimitEnabled:   false,
		RateLimitPerSecond: 100,
		RateLimitBurst:     10,
		TimeoutDuration:    0,
	}
}

// RateLimiter provides a simple token bucket rate limiter for mock services
type RateLimiter struct {
	mu           sync.Mutex
	tokens       int
	maxTokens    int
	refillRate   int
	lastRefill   time.Time
}

// NewRateLimiter creates a new rate limiter with the specified parameters
func NewRateLimiter(ratePerSecond, burst int) *RateLimiter {
	return &RateLimiter{
		tokens:     burst,
		maxTokens:  burst,
		refillRate: ratePerSecond,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed under the rate limit
func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Refill tokens based on elapsed time
	now := time.Now()
	elapsed := now.Sub(r.lastRefill)
	tokensToAdd := int(elapsed.Seconds() * float64(r.refillRate))

	if tokensToAdd > 0 {
		r.tokens += tokensToAdd
		if r.tokens > r.maxTokens {
			r.tokens = r.maxTokens
		}
		r.lastRefill = now
	}

	// Check if we have tokens available
	if r.tokens > 0 {
		r.tokens--
		return true
	}
	return false
}

// Reset resets the rate limiter to its initial state
func (r *RateLimiter) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tokens = r.maxTokens
	r.lastRefill = time.Now()
}

// FailureInjector manages failure injection for testing circuit breakers and error handling
type FailureInjector struct {
	mu              sync.Mutex
	failureRate     float64
	failureError    error
	failureCount    int
	requestCount    int
	consecutiveFails int
	maxConsecutive  int
	deterministicMode bool
	deterministicPattern []bool
	patternIndex    int
}

// NewFailureInjector creates a new failure injector with the specified failure rate
func NewFailureInjector(failureRate float64, failureError error) *FailureInjector {
	if failureError == nil {
		failureError = ErrInjectedFailure
	}
	return &FailureInjector{
		failureRate:  failureRate,
		failureError: failureError,
	}
}

// NewDeterministicFailureInjector creates a failure injector with a deterministic pattern
// pattern is a slice of bools where true means the request should fail
func NewDeterministicFailureInjector(pattern []bool, failureError error) *FailureInjector {
	if failureError == nil {
		failureError = ErrInjectedFailure
	}
	return &FailureInjector{
		failureError:         failureError,
		deterministicMode:    true,
		deterministicPattern: pattern,
	}
}

// ShouldFail returns true if the next request should fail
func (f *FailureInjector) ShouldFail() bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.requestCount++

	if f.deterministicMode {
		if len(f.deterministicPattern) == 0 {
			return false
		}
		shouldFail := f.deterministicPattern[f.patternIndex]
		f.patternIndex = (f.patternIndex + 1) % len(f.deterministicPattern)
		if shouldFail {
			f.failureCount++
			f.consecutiveFails++
		} else {
			f.consecutiveFails = 0
		}
		return shouldFail
	}

	// Probabilistic mode - use a simple deterministic approach for testing
	// In production mocks, you might use rand, but for testing we use a predictable pattern
	shouldFail := f.failureRate > 0 && float64(f.requestCount%100)/100.0 < f.failureRate

	if shouldFail {
		f.failureCount++
		f.consecutiveFails++
	} else {
		f.consecutiveFails = 0
	}

	return shouldFail
}

// GetError returns the failure error
func (f *FailureInjector) GetError() error {
	return f.failureError
}

// Stats returns the current failure statistics
func (f *FailureInjector) Stats() (requestCount, failureCount, consecutiveFails int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requestCount, f.failureCount, f.consecutiveFails
}

// Reset resets the failure injector statistics
func (f *FailureInjector) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requestCount = 0
	f.failureCount = 0
	f.consecutiveFails = 0
	f.patternIndex = 0
}

// SetFailureRate updates the failure rate
func (f *FailureInjector) SetFailureRate(rate float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failureRate = rate
}

// CallStats tracks call statistics for mock services
type CallStats struct {
	mu         sync.Mutex
	calls      map[string]int
	lastCalled map[string]time.Time
	callArgs   map[string][]interface{}
}

// NewCallStats creates a new call statistics tracker
func NewCallStats() *CallStats {
	return &CallStats{
		calls:      make(map[string]int),
		lastCalled: make(map[string]time.Time),
		callArgs:   make(map[string][]interface{}),
	}
}

// Record records a method call with optional arguments
func (c *CallStats) Record(method string, args ...interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls[method]++
	c.lastCalled[method] = time.Now()
	if len(args) > 0 {
		c.callArgs[method] = args
	}
}

// GetCallCount returns the number of times a method was called
func (c *CallStats) GetCallCount(method string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls[method]
}

// GetLastCalled returns the time a method was last called
func (c *CallStats) GetLastCalled(method string) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastCalled[method]
}

// GetLastArgs returns the last arguments passed to a method
func (c *CallStats) GetLastArgs(method string) []interface{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.callArgs[method]
}

// GetTotalCalls returns the total number of calls across all methods
func (c *CallStats) GetTotalCalls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	total := 0
	for _, count := range c.calls {
		total += count
	}
	return total
}

// Reset resets all call statistics
func (c *CallStats) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = make(map[string]int)
	c.lastCalled = make(map[string]time.Time)
	c.callArgs = make(map[string][]interface{})
}
