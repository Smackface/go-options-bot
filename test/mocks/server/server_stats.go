package server

import (
	"sync"
	"time"
)

// ServerStats represents statistics for mock servers
type ServerStats struct {
	mu               sync.RWMutex
	RequestCount     int64         `json:"request_count"`
	RateLimitHits    int64         `json:"rate_limit_hits"`
	FailureCount     int64         `json:"failure_count"`
	TimeoutCount     int64         `json:"timeout_count"`
	AverageLatency   time.Duration `json:"average_latency"`
	StartTime        time.Time     `json:"start_time"`
	LastRequestTime  time.Time     `json:"last_request_time"`
	EndpointStats    map[string]*EndpointStats `json:"endpoint_stats"`
}

// EndpointStats represents statistics for individual endpoints
type EndpointStats struct {
	RequestCount   int64         `json:"request_count"`
	FailureCount   int64         `json:"failure_count"`
	AverageLatency time.Duration `json:"average_latency"`
	LastAccessed   time.Time     `json:"last_accessed"`
}

// NewServerStats creates a new server stats instance
func NewServerStats() *ServerStats {
	return &ServerStats{
		StartTime:     time.Now(),
		EndpointStats: make(map[string]*EndpointStats),
	}
}

// RecordRequest records a request to the specified endpoint
func (ss *ServerStats) RecordRequest(endpoint string, latency time.Duration, failed bool) {
	ss.mu.Lock()
	defer ss.mu.Unlock()

	ss.RequestCount++
	ss.LastRequestTime = time.Now()

	// Update endpoint stats
	if _, exists := ss.EndpointStats[endpoint]; !exists {
		ss.EndpointStats[endpoint] = &EndpointStats{}
	}

	endpointStats := ss.EndpointStats[endpoint]
	endpointStats.RequestCount++
	endpointStats.LastAccessed = time.Now()

	// Update latency (simple moving average)
	if endpointStats.RequestCount == 1 {
		endpointStats.AverageLatency = latency
	} else {
		// Exponential moving average
		alpha := 0.1
		endpointStats.AverageLatency = time.Duration(
			alpha*float64(latency) + (1-alpha)*float64(endpointStats.AverageLatency),
		)
	}

	if failed {
		ss.FailureCount++
		endpointStats.FailureCount++
	}
}

// RecordRateLimit records a rate limit hit
func (ss *ServerStats) RecordRateLimit() {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.RateLimitHits++
}

// RecordTimeout records a timeout
func (ss *ServerStats) RecordTimeout() {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.TimeoutCount++
}

// GetStats returns a copy of the current statistics
func (ss *ServerStats) GetStats() *ServerStats {
	ss.mu.RLock()
	defer ss.mu.RUnlock()

	// Create a deep copy
	stats := &ServerStats{
		RequestCount:    ss.RequestCount,
		RateLimitHits:   ss.RateLimitHits,
		FailureCount:    ss.FailureCount,
		TimeoutCount:    ss.TimeoutCount,
		AverageLatency:  ss.AverageLatency,
		StartTime:       ss.StartTime,
		LastRequestTime: ss.LastRequestTime,
		EndpointStats:   make(map[string]*EndpointStats),
	}

	for endpoint, endpointStats := range ss.EndpointStats {
		stats.EndpointStats[endpoint] = &EndpointStats{
			RequestCount:   endpointStats.RequestCount,
			FailureCount:   endpointStats.FailureCount,
			AverageLatency: endpointStats.AverageLatency,
			LastAccessed:   endpointStats.LastAccessed,
		}
	}

	return stats
}

// Reset resets all statistics
func (ss *ServerStats) Reset() {
	ss.mu.Lock()
	defer ss.mu.Unlock()

	ss.RequestCount = 0
	ss.RateLimitHits = 0
	ss.FailureCount = 0
	ss.TimeoutCount = 0
	ss.AverageLatency = 0
	ss.StartTime = time.Now()
	ss.LastRequestTime = time.Time{}
	ss.EndpointStats = make(map[string]*EndpointStats)
}

// Uptime returns how long the server has been running
func (ss *ServerStats) Uptime() time.Duration {
	ss.mu.RLock()
	defer ss.mu.RUnlock()
	return time.Since(ss.StartTime)
}

// RequestRate returns requests per second
func (ss *ServerStats) RequestRate() float64 {
	ss.mu.RLock()
	defer ss.mu.RUnlock()

	uptime := time.Since(ss.StartTime)
	if uptime == 0 {
		return 0
	}

	return float64(ss.RequestCount) / uptime.Seconds()
}

// FailureRate returns the failure rate as a percentage
func (ss *ServerStats) FailureRate() float64 {
	ss.mu.RLock()
	defer ss.mu.RUnlock()

	if ss.RequestCount == 0 {
		return 0
	}

	return float64(ss.FailureCount) / float64(ss.RequestCount) * 100
}

// Summary returns a summary of server statistics
func (ss *ServerStats) Summary() map[string]interface{} {
	ss.mu.RLock()
	defer ss.mu.RUnlock()

	return map[string]interface{}{
		"uptime":           ss.Uptime().String(),
		"request_count":    ss.RequestCount,
		"request_rate":     ss.RequestRate(),
		"failure_count":    ss.FailureCount,
		"failure_rate":     ss.FailureRate(),
		"rate_limit_hits":  ss.RateLimitHits,
		"timeout_count":    ss.TimeoutCount,
		"average_latency":  ss.AverageLatency.String(),
		"endpoint_count":   len(ss.EndpointStats),
		"last_request":     ss.LastRequestTime.Format(time.RFC3339),
	}
}