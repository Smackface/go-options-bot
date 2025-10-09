package server

import (
	"sync"
	"time"
)

// RateLimiter implements a token bucket rate limiter for mock servers
type RateLimiter struct {
	mu             sync.Mutex
	tokens         int
	maxTokens      int
	refillRate     int // tokens per minute
	lastRefill     time.Time
	requestCount   int64
	rateLimitHits  int64
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerMinute, burstLimit int) *RateLimiter {
	return &RateLimiter{
		tokens:     burstLimit,
		maxTokens:  burstLimit,
		refillRate: requestsPerMinute,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request should be allowed through the rate limiter
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.refill()
	rl.requestCount++

	if rl.tokens > 0 {
		rl.tokens--
		return true
	}

	rl.rateLimitHits++
	return false
}

// refill adds tokens back to the bucket based on elapsed time
func (rl *RateLimiter) refill() {
	now := time.Now()
	elapsed := now.Sub(rl.lastRefill)

	// Calculate tokens to add based on elapsed time
	tokensToAdd := int(elapsed.Minutes() * float64(rl.refillRate))

	if tokensToAdd > 0 {
		rl.tokens += tokensToAdd
		if rl.tokens > rl.maxTokens {
			rl.tokens = rl.maxTokens
		}
		rl.lastRefill = now
	}
}

// Remaining returns the number of tokens remaining
func (rl *RateLimiter) Remaining() int {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.refill()
	return rl.tokens
}

// RequestCount returns the total number of requests processed
func (rl *RateLimiter) RequestCount() int64 {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return rl.requestCount
}

// RateLimitHits returns the number of requests that were rate limited
func (rl *RateLimiter) RateLimitHits() int64 {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return rl.rateLimitHits
}

// Reset resets the rate limiter state
func (rl *RateLimiter) Reset() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.tokens = rl.maxTokens
	rl.requestCount = 0
	rl.rateLimitHits = 0
	rl.lastRefill = time.Now()
}