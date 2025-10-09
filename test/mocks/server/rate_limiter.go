package server

import (
	"sync"
	"time"

	"github.com/options-bot/test/utils"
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
	logger         *testutils.InfrastructureLogger
	name           string // identifier for this rate limiter
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerMinute, burstLimit int) *RateLimiter {
	return NewRateLimiterWithName("default", requestsPerMinute, burstLimit)
}

// NewRateLimiterWithName creates a new rate limiter with a specific name for logging
func NewRateLimiterWithName(name string, requestsPerMinute, burstLimit int) *RateLimiter {
	rl := &RateLimiter{
		tokens:     burstLimit,
		maxTokens:  burstLimit,
		refillRate: requestsPerMinute,
		lastRefill: time.Now(),
		logger:     testutils.GetGlobalLogger(),
		name:       name,
	}

	// Log rate limiter creation
	rl.logger.Log(testutils.INFO, testutils.CategoryRateLimit, "RateLimiter", "rate_limiter_created",
		"Rate limiter created", map[string]interface{}{
			"name":                name,
			"requests_per_minute": requestsPerMinute,
			"burst_limit":         burstLimit,
			"initial_tokens":      burstLimit,
		})

	return rl
}

// Allow checks if a request should be allowed through the rate limiter
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	tokensBeforeRefill := rl.tokens
	rl.refill()
	tokensAfterRefill := rl.tokens
	rl.requestCount++

	// Log token refill if it occurred
	if tokensAfterRefill > tokensBeforeRefill {
		rl.logger.Log(testutils.DEBUG, testutils.CategoryRateLimit, "RateLimiter", "tokens_refilled",
			"Tokens refilled", map[string]interface{}{
				"name":          rl.name,
				"tokens_before": tokensBeforeRefill,
				"tokens_after":  tokensAfterRefill,
				"tokens_added":  tokensAfterRefill - tokensBeforeRefill,
			})
	}

	if rl.tokens > 0 {
		rl.tokens--
		// Log successful request
		rl.logger.LogRateLimit("RateLimiter", true, rl.tokens, map[string]interface{}{
			"name":          rl.name,
			"request_count": rl.requestCount,
			"tokens_used":   1,
		})
		return true
	}

	rl.rateLimitHits++
	// Log rate limit hit
	rl.logger.LogRateLimit("RateLimiter", false, 0, map[string]interface{}{
		"name":            rl.name,
		"request_count":   rl.requestCount,
		"rate_limit_hits": rl.rateLimitHits,
		"refill_rate":     rl.refillRate,
	})
	return false
}

// refill adds tokens back to the bucket based on elapsed time
func (rl *RateLimiter) refill() {
	now := time.Now()
	elapsed := now.Sub(rl.lastRefill)

	// Calculate tokens to add based on elapsed time
	tokensToAdd := int(elapsed.Minutes() * float64(rl.refillRate))

	if tokensToAdd > 0 {
		oldTokens := rl.tokens
		rl.tokens += tokensToAdd
		cappedTokens := false
		if rl.tokens > rl.maxTokens {
			rl.tokens = rl.maxTokens
			cappedTokens = true
		}
		rl.lastRefill = now

		// Log detailed refill information
		rl.logger.Log(testutils.TRACE, testutils.CategoryRateLimit, "RateLimiter", "refill_calculation",
			"Token refill calculation", map[string]interface{}{
				"name":               rl.name,
				"elapsed_minutes":    elapsed.Minutes(),
				"refill_rate":        rl.refillRate,
				"tokens_to_add":      tokensToAdd,
				"tokens_before":      oldTokens,
				"tokens_after":       rl.tokens,
				"max_tokens":         rl.maxTokens,
				"capped":             cappedTokens,
			})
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

	oldRequestCount := rl.requestCount
	oldRateLimitHits := rl.rateLimitHits

	rl.tokens = rl.maxTokens
	rl.requestCount = 0
	rl.rateLimitHits = 0
	rl.lastRefill = time.Now()

	// Log reset operation
	rl.logger.Log(testutils.INFO, testutils.CategoryRateLimit, "RateLimiter", "rate_limiter_reset",
		"Rate limiter reset", map[string]interface{}{
			"name":                rl.name,
			"previous_requests":   oldRequestCount,
			"previous_rate_hits":  oldRateLimitHits,
			"tokens_reset_to":     rl.maxTokens,
		})
}
