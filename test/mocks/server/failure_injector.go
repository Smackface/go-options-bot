package server

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// FailureType represents different types of failures that can be injected
type FailureType int

const (
	FailureTypeNone FailureType = iota
	FailureTypeTimeout
	FailureTypeServerError
	FailureTypeServiceUnavailable
	FailureTypeNetworkError
	FailureTypeInvalidResponse
	FailureTypeRateLimitExceeded
)

// InjectedFailure represents a failure to be injected
type InjectedFailure struct {
	Type        FailureType
	Message     string
	Duration    time.Duration
	Probability float64
}

// FailureInjector manages failure injection for testing resilience
type FailureInjector struct {
	mu               sync.RWMutex
	failureRate      float64
	timeoutRate      float64
	failureCount     int64
	timeoutCount     int64
	circuitBreakerOpen bool
	consecutiveFailures int
	customFailures   map[string]*InjectedFailure
	globalFailures   []*InjectedFailure
}

// NewFailureInjector creates a new failure injector
func NewFailureInjector(failureRate, timeoutRate float64) *FailureInjector {
	return &FailureInjector{
		failureRate:     failureRate,
		timeoutRate:     timeoutRate,
		customFailures:  make(map[string]*InjectedFailure),
		globalFailures:  make([]*InjectedFailure, 0),
	}
}

// ShouldFail determines if a failure should be injected
func (fi *FailureInjector) ShouldFail() *InjectedFailure {
	fi.mu.Lock()
	defer fi.mu.Unlock()

	// Check if circuit breaker is open
	if fi.circuitBreakerOpen {
		return &InjectedFailure{
			Type:    FailureTypeServiceUnavailable,
			Message: "Circuit breaker is open",
		}
	}

	// Check global failures first
	for _, failure := range fi.globalFailures {
		if rand.Float64() < failure.Probability {
			fi.recordFailure(failure.Type)
			return failure
		}
	}

	// Check timeout failure
	if rand.Float64() < fi.timeoutRate {
		fi.timeoutCount++
		return &InjectedFailure{
			Type:     FailureTypeTimeout,
			Message:  "Request timeout",
			Duration: 30 * time.Second,
		}
	}

	// Check general failure
	if rand.Float64() < fi.failureRate {
		failureType := fi.selectRandomFailureType()
		fi.recordFailure(failureType)
		return &InjectedFailure{
			Type:    failureType,
			Message: fi.getFailureMessage(failureType),
		}
	}

	// Reset consecutive failures on success
	fi.consecutiveFailures = 0
	return nil
}

// recordFailure tracks failure counts and manages circuit breaker
func (fi *FailureInjector) recordFailure(failureType FailureType) {
	fi.failureCount++
	fi.consecutiveFailures++

	// Open circuit breaker after too many consecutive failures
	if fi.consecutiveFailures >= 5 {
		fi.circuitBreakerOpen = true
		// Auto-reset circuit breaker after 30 seconds
		go func() {
			time.Sleep(30 * time.Second)
			fi.mu.Lock()
			fi.circuitBreakerOpen = false
			fi.consecutiveFailures = 0
			fi.mu.Unlock()
		}()
	}
}

// selectRandomFailureType selects a random failure type
func (fi *FailureInjector) selectRandomFailureType() FailureType {
	failures := []FailureType{
		FailureTypeServerError,
		FailureTypeServiceUnavailable,
		FailureTypeNetworkError,
		FailureTypeInvalidResponse,
	}
	return failures[rand.Intn(len(failures))]
}

// getFailureMessage returns an appropriate error message for the failure type
func (fi *FailureInjector) getFailureMessage(failureType FailureType) string {
	switch failureType {
	case FailureTypeServerError:
		return "Internal server error"
	case FailureTypeServiceUnavailable:
		return "Service temporarily unavailable"
	case FailureTypeNetworkError:
		return "Network connection failed"
	case FailureTypeInvalidResponse:
		return "Invalid response format"
	case FailureTypeRateLimitExceeded:
		return "API rate limit exceeded"
	case FailureTypeTimeout:
		return "Request timeout"
	default:
		return "Unknown error"
	}
}

// InjectFailure adds a custom failure to be injected for specific endpoints
func (fi *FailureInjector) InjectFailure(endpoint string, failure *InjectedFailure) {
	fi.mu.Lock()
	defer fi.mu.Unlock()
	fi.customFailures[endpoint] = failure
}

// AddGlobalFailure adds a failure that can occur on any endpoint
func (fi *FailureInjector) AddGlobalFailure(failure *InjectedFailure) {
	fi.mu.Lock()
	defer fi.mu.Unlock()
	fi.globalFailures = append(fi.globalFailures, failure)
}

// RemoveFailure removes a custom failure injection
func (fi *FailureInjector) RemoveFailure(endpoint string) {
	fi.mu.Lock()
	defer fi.mu.Unlock()
	delete(fi.customFailures, endpoint)
}

// ClearAllFailures removes all failure injections
func (fi *FailureInjector) ClearAllFailures() {
	fi.mu.Lock()
	defer fi.mu.Unlock()
	fi.customFailures = make(map[string]*InjectedFailure)
	fi.globalFailures = make([]*InjectedFailure, 0)
}

// SetFailureRate adjusts the global failure rate
func (fi *FailureInjector) SetFailureRate(rate float64) {
	fi.mu.Lock()
	defer fi.mu.Unlock()
	fi.failureRate = rate
}

// SetTimeoutRate adjusts the timeout failure rate
func (fi *FailureInjector) SetTimeoutRate(rate float64) {
	fi.mu.Lock()
	defer fi.mu.Unlock()
	fi.timeoutRate = rate
}

// OpenCircuitBreaker manually opens the circuit breaker
func (fi *FailureInjector) OpenCircuitBreaker() {
	fi.mu.Lock()
	defer fi.mu.Unlock()
	fi.circuitBreakerOpen = true
}

// CloseCircuitBreaker manually closes the circuit breaker
func (fi *FailureInjector) CloseCircuitBreaker() {
	fi.mu.Lock()
	defer fi.mu.Unlock()
	fi.circuitBreakerOpen = false
	fi.consecutiveFailures = 0
}

// IsCircuitBreakerOpen returns whether the circuit breaker is open
func (fi *FailureInjector) IsCircuitBreakerOpen() bool {
	fi.mu.RLock()
	defer fi.mu.RUnlock()
	return fi.circuitBreakerOpen
}

// FailureCount returns the total number of failures injected
func (fi *FailureInjector) FailureCount() int64 {
	fi.mu.RLock()
	defer fi.mu.RUnlock()
	return fi.failureCount
}

// TimeoutCount returns the number of timeout failures injected
func (fi *FailureInjector) TimeoutCount() int64 {
	fi.mu.RLock()
	defer fi.mu.RUnlock()
	return fi.timeoutCount
}

// GetStats returns failure injection statistics
func (fi *FailureInjector) GetStats() map[string]interface{} {
	fi.mu.RLock()
	defer fi.mu.RUnlock()

	return map[string]interface{}{
		"failure_count":         fi.failureCount,
		"timeout_count":         fi.timeoutCount,
		"consecutive_failures":  fi.consecutiveFailures,
		"circuit_breaker_open":  fi.circuitBreakerOpen,
		"custom_failures":       len(fi.customFailures),
		"global_failures":       len(fi.globalFailures),
		"failure_rate":          fi.failureRate,
		"timeout_rate":          fi.timeoutRate,
	}
}

// Reset resets all failure injection state
func (fi *FailureInjector) Reset() {
	fi.mu.Lock()
	defer fi.mu.Unlock()

	fi.failureCount = 0
	fi.timeoutCount = 0
	fi.consecutiveFailures = 0
	fi.circuitBreakerOpen = false
	fi.customFailures = make(map[string]*InjectedFailure)
	fi.globalFailures = make([]*InjectedFailure, 0)
}

// SimulateHighFailureRate temporarily increases failure rate for testing
func (fi *FailureInjector) SimulateHighFailureRate(rate float64, duration time.Duration) {
	fi.mu.Lock()
	originalRate := fi.failureRate
	fi.failureRate = rate
	fi.mu.Unlock()

	// Reset after duration
	go func() {
		time.Sleep(duration)
		fi.mu.Lock()
		fi.failureRate = originalRate
		fi.mu.Unlock()
	}()
}

// (FailureType) String returns a string representation of the failure type
func (ft FailureType) String() string {
	switch ft {
	case FailureTypeNone:
		return "none"
	case FailureTypeTimeout:
		return "timeout"
	case FailureTypeServerError:
		return "server_error"
	case FailureTypeServiceUnavailable:
		return "service_unavailable"
	case FailureTypeNetworkError:
		return "network_error"
	case FailureTypeInvalidResponse:
		return "invalid_response"
	case FailureTypeRateLimitExceeded:
		return "rate_limit_exceeded"
	default:
		return fmt.Sprintf("unknown(%d)", int(ft))
	}
}