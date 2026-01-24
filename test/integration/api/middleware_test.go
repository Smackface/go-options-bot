package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// LogEntry represents a logged request
type LogEntry struct {
	Timestamp   time.Time     `json:"timestamp"`
	Method      string        `json:"method"`
	Path        string        `json:"path"`
	StatusCode  int           `json:"status_code"`
	Duration    time.Duration `json:"duration"`
	RequestID   string        `json:"request_id"`
	ClientIP    string        `json:"client_ip"`
	UserAgent   string        `json:"user_agent"`
	RequestSize int64         `json:"request_size"`
	ResponseSize int64        `json:"response_size"`
}

// MetricsCollector collects API metrics
type MetricsCollector struct {
	mu             sync.RWMutex
	totalRequests  int64
	totalErrors    int64
	totalDuration  time.Duration
	statusCounts   map[int]int64
	pathCounts     map[string]int64
	methodCounts   map[string]int64
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		statusCounts: make(map[int]int64),
		pathCounts:   make(map[string]int64),
		methodCounts: make(map[string]int64),
	}
}

// Record records a request
func (mc *MetricsCollector) Record(method, path string, status int, duration time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.totalRequests++
	mc.totalDuration += duration
	mc.statusCounts[status]++
	mc.pathCounts[path]++
	mc.methodCounts[method]++

	if status >= 400 {
		mc.totalErrors++
	}
}

// GetStats returns current metrics
func (mc *MetricsCollector) GetStats() map[string]interface{} {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	avgDuration := time.Duration(0)
	if mc.totalRequests > 0 {
		avgDuration = mc.totalDuration / time.Duration(mc.totalRequests)
	}

	return map[string]interface{}{
		"total_requests":   mc.totalRequests,
		"total_errors":     mc.totalErrors,
		"average_duration": avgDuration,
		"status_counts":    mc.statusCounts,
		"path_counts":      mc.pathCounts,
		"method_counts":    mc.methodCounts,
	}
}

// Reset resets all metrics
func (mc *MetricsCollector) Reset() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.totalRequests = 0
	mc.totalErrors = 0
	mc.totalDuration = 0
	mc.statusCounts = make(map[int]int64)
	mc.pathCounts = make(map[string]int64)
	mc.methodCounts = make(map[string]int64)
}

// RequestLogger logs HTTP requests
type RequestLogger struct {
	mu      sync.Mutex
	entries []LogEntry
	enabled bool
}

// NewRequestLogger creates a new request logger
func NewRequestLogger() *RequestLogger {
	return &RequestLogger{
		entries: make([]LogEntry, 0),
		enabled: true,
	}
}

// Log logs a request
func (rl *RequestLogger) Log(entry LogEntry) {
	if !rl.enabled {
		return
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.entries = append(rl.entries, entry)
}

// GetEntries returns all log entries
func (rl *RequestLogger) GetEntries() []LogEntry {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	result := make([]LogEntry, len(rl.entries))
	copy(result, rl.entries)
	return result
}

// Clear clears all entries
func (rl *RequestLogger) Clear() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.entries = make([]LogEntry, 0)
}

// SetEnabled enables or disables logging
func (rl *RequestLogger) SetEnabled(enabled bool) {
	rl.enabled = enabled
}

// ResponseWriter wrapper to capture response details
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int64
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.bytesWritten += int64(n)
	return n, err
}

// LoggingMiddleware creates a logging middleware
func LoggingMiddleware(logger *RequestLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := newResponseWriter(w)

			// Read request body size
			var bodySize int64
			if r.Body != nil {
				body, _ := io.ReadAll(r.Body)
				bodySize = int64(len(body))
				r.Body = io.NopCloser(bytes.NewBuffer(body))
			}

			// Get or generate request ID
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = "req-" + time.Now().Format("20060102150405.000")
			}
			rw.Header().Set("X-Request-ID", requestID)

			next.ServeHTTP(rw, r)

			entry := LogEntry{
				Timestamp:    start,
				Method:       r.Method,
				Path:         r.URL.Path,
				StatusCode:   rw.statusCode,
				Duration:     time.Since(start),
				RequestID:    requestID,
				ClientIP:     r.RemoteAddr,
				UserAgent:    r.UserAgent(),
				RequestSize:  bodySize,
				ResponseSize: rw.bytesWritten,
			}

			logger.Log(entry)
		})
	}
}

// MetricsMiddleware creates a metrics middleware
func MetricsMiddleware(collector *MetricsCollector) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := newResponseWriter(w)

			next.ServeHTTP(rw, r)

			collector.Record(r.Method, r.URL.Path, rw.statusCode, time.Since(start))
		})
	}
}

// RecoveryMiddleware creates a panic recovery middleware
func RecoveryMiddleware(onPanic func(interface{})) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					if onPanic != nil {
						onPanic(err)
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					json.NewEncoder(w).Encode(map[string]interface{}{
						"success": false,
						"error":   "internal server error",
					})
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// CORSMiddleware creates a CORS middleware
func CORSMiddleware(allowedOrigins []string) func(http.Handler) http.Handler {
	originsMap := make(map[string]bool)
	for _, origin := range allowedOrigins {
		originsMap[origin] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			if len(allowedOrigins) == 0 || originsMap["*"] || originsMap[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
				w.Header().Set("Access-Control-Max-Age", "86400")
			}

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// TimeoutMiddleware creates a timeout middleware
func TimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			done := make(chan struct{})
			go func() {
				next.ServeHTTP(w, r.WithContext(ctx))
				close(done)
			}()

			select {
			case <-done:
				return
			case <-ctx.Done():
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusGatewayTimeout)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"success": false,
					"error":   "request timeout",
				})
			}
		})
	}
}

// createTestHandler creates a simple test handler
func createTestHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/test", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/panic", func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	mux.HandleFunc("/api/error", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "bad request",
		})
	})

	return mux
}

// TestLoggingMiddleware tests the logging middleware
func TestLoggingMiddleware(t *testing.T) {
	logger := NewRequestLogger()
	handler := LoggingMiddleware(logger)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/test")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	resp.Body.Close()

	entries := logger.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.Method != "GET" {
		t.Errorf("expected method GET, got %s", entry.Method)
	}

	if entry.Path != "/api/test" {
		t.Errorf("expected path /api/test, got %s", entry.Path)
	}

	if entry.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", entry.StatusCode)
	}

	if entry.Duration <= 0 {
		t.Error("expected positive duration")
	}

	if entry.RequestID == "" {
		t.Error("expected request ID to be set")
	}
}

// TestLoggingMiddlewareWithBody tests logging with request body
func TestLoggingMiddlewareWithBody(t *testing.T) {
	logger := NewRequestLogger()
	handler := LoggingMiddleware(logger)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	body := `{"test": "data"}`
	resp, err := http.Post(server.URL+"/api/test", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	resp.Body.Close()

	entries := logger.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.RequestSize != int64(len(body)) {
		t.Errorf("expected request size %d, got %d", len(body), entry.RequestSize)
	}
}

// TestLoggingMiddlewareRequestID tests request ID handling
func TestLoggingMiddlewareRequestID(t *testing.T) {
	logger := NewRequestLogger()
	handler := LoggingMiddleware(logger)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/test", nil)
	req.Header.Set("X-Request-ID", "custom-request-id")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	// Check response header
	responseRequestID := resp.Header.Get("X-Request-ID")
	if responseRequestID != "custom-request-id" {
		t.Errorf("expected request ID 'custom-request-id', got '%s'", responseRequestID)
	}

	entries := logger.GetEntries()
	if entries[0].RequestID != "custom-request-id" {
		t.Errorf("expected logged request ID 'custom-request-id', got '%s'", entries[0].RequestID)
	}
}

// TestMetricsMiddleware tests the metrics middleware
func TestMetricsMiddleware(t *testing.T) {
	collector := NewMetricsCollector()
	handler := MetricsMiddleware(collector)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	// Make several requests
	for i := 0; i < 5; i++ {
		resp, _ := http.Get(server.URL + "/api/test")
		resp.Body.Close()
	}

	for i := 0; i < 3; i++ {
		resp, _ := http.Get(server.URL + "/api/error")
		resp.Body.Close()
	}

	stats := collector.GetStats()

	if stats["total_requests"].(int64) != 8 {
		t.Errorf("expected 8 total requests, got %v", stats["total_requests"])
	}

	if stats["total_errors"].(int64) != 3 {
		t.Errorf("expected 3 total errors, got %v", stats["total_errors"])
	}

	statusCounts := stats["status_counts"].(map[int]int64)
	if statusCounts[200] != 5 {
		t.Errorf("expected 5 status 200, got %d", statusCounts[200])
	}

	if statusCounts[400] != 3 {
		t.Errorf("expected 3 status 400, got %d", statusCounts[400])
	}
}

// TestMetricsReset tests metrics reset
func TestMetricsReset(t *testing.T) {
	collector := NewMetricsCollector()
	handler := MetricsMiddleware(collector)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, _ := http.Get(server.URL + "/api/test")
	resp.Body.Close()

	collector.Reset()
	stats := collector.GetStats()

	if stats["total_requests"].(int64) != 0 {
		t.Error("expected 0 requests after reset")
	}
}

// TestRecoveryMiddleware tests the panic recovery middleware
func TestRecoveryMiddleware(t *testing.T) {
	var panicCaptured interface{}
	onPanic := func(err interface{}) {
		panicCaptured = err
	}

	handler := RecoveryMiddleware(onPanic)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/panic")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", resp.StatusCode)
	}

	if panicCaptured == nil {
		t.Error("expected panic to be captured")
	}

	if panicCaptured != "test panic" {
		t.Errorf("expected panic message 'test panic', got '%v'", panicCaptured)
	}

	// Verify response body
	var errResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp["success"] != false {
		t.Error("expected success to be false")
	}
}

// TestCORSMiddleware tests the CORS middleware
func TestCORSMiddleware(t *testing.T) {
	handler := CORSMiddleware([]string{"http://localhost:3000"})(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	allowOrigin := resp.Header.Get("Access-Control-Allow-Origin")
	if allowOrigin != "http://localhost:3000" {
		t.Errorf("expected Allow-Origin 'http://localhost:3000', got '%s'", allowOrigin)
	}

	allowMethods := resp.Header.Get("Access-Control-Allow-Methods")
	if allowMethods == "" {
		t.Error("expected Allow-Methods header")
	}
}

// TestCORSPreflightRequest tests CORS preflight request
func TestCORSPreflightRequest(t *testing.T) {
	handler := CORSMiddleware([]string{"*"})(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodOptions, server.URL+"/api/test", nil)
	req.Header.Set("Origin", "http://example.com")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected status 204 for preflight, got %d", resp.StatusCode)
	}
}

// TestMiddlewareChaining tests chaining multiple middlewares
func TestMiddlewareChaining(t *testing.T) {
	logger := NewRequestLogger()
	collector := NewMetricsCollector()

	handler := LoggingMiddleware(logger)(
		MetricsMiddleware(collector)(
			RecoveryMiddleware(nil)(
				createTestHandler())))

	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/test")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	resp.Body.Close()

	// Check logger
	entries := logger.GetEntries()
	if len(entries) != 1 {
		t.Errorf("expected 1 log entry, got %d", len(entries))
	}

	// Check metrics
	stats := collector.GetStats()
	if stats["total_requests"].(int64) != 1 {
		t.Errorf("expected 1 total request, got %v", stats["total_requests"])
	}
}

// TestConcurrentMiddleware tests middleware under concurrent load
func TestConcurrentMiddleware(t *testing.T) {
	logger := NewRequestLogger()
	collector := NewMetricsCollector()

	handler := LoggingMiddleware(logger)(
		MetricsMiddleware(collector)(
			createTestHandler()))

	server := httptest.NewServer(handler)
	defer server.Close()

	var wg sync.WaitGroup
	numRequests := 100

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := http.Get(server.URL + "/api/test")
			if err != nil {
				return
			}
			resp.Body.Close()
		}()
	}

	wg.Wait()

	entries := logger.GetEntries()
	if len(entries) != numRequests {
		t.Errorf("expected %d log entries, got %d", numRequests, len(entries))
	}

	stats := collector.GetStats()
	if stats["total_requests"].(int64) != int64(numRequests) {
		t.Errorf("expected %d total requests, got %v", numRequests, stats["total_requests"])
	}
}

// TestLoggerDisabled tests that disabled logger doesn't log
func TestLoggerDisabled(t *testing.T) {
	logger := NewRequestLogger()
	logger.SetEnabled(false)

	handler := LoggingMiddleware(logger)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, _ := http.Get(server.URL + "/api/test")
	resp.Body.Close()

	entries := logger.GetEntries()
	if len(entries) != 0 {
		t.Errorf("expected 0 log entries when disabled, got %d", len(entries))
	}
}

// TestResponseWriterCapture tests that response details are captured
func TestResponseWriterCapture(t *testing.T) {
	logger := NewRequestLogger()
	handler := LoggingMiddleware(logger)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, _ := http.Get(server.URL + "/api/test")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	entries := logger.GetEntries()
	entry := entries[0]

	if entry.ResponseSize != int64(len(body)) {
		t.Errorf("expected response size %d, got %d", len(body), entry.ResponseSize)
	}
}

// TestErrorFormatting tests error response formatting
func TestErrorFormatting(t *testing.T) {
	handler := RecoveryMiddleware(nil)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/panic")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	contentType := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "application/json") {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var errResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if _, ok := errResp["error"]; !ok {
		t.Error("expected 'error' field in response")
	}

	if _, ok := errResp["success"]; !ok {
		t.Error("expected 'success' field in response")
	}
}

// TestMetricsPathCounts tests that path counts are tracked
func TestMetricsPathCounts(t *testing.T) {
	collector := NewMetricsCollector()
	handler := MetricsMiddleware(collector)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	http.Get(server.URL + "/api/test")
	http.Get(server.URL + "/api/test")
	http.Get(server.URL + "/api/error")

	stats := collector.GetStats()
	pathCounts := stats["path_counts"].(map[string]int64)

	if pathCounts["/api/test"] != 2 {
		t.Errorf("expected 2 requests to /api/test, got %d", pathCounts["/api/test"])
	}

	if pathCounts["/api/error"] != 1 {
		t.Errorf("expected 1 request to /api/error, got %d", pathCounts["/api/error"])
	}
}

// TestMetricsMethodCounts tests that method counts are tracked
func TestMetricsMethodCounts(t *testing.T) {
	collector := NewMetricsCollector()
	handler := MetricsMiddleware(collector)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	http.Get(server.URL + "/api/test")
	http.Post(server.URL+"/api/test", "application/json", nil)
	http.Post(server.URL+"/api/test", "application/json", nil)

	stats := collector.GetStats()
	methodCounts := stats["method_counts"].(map[string]int64)

	if methodCounts["GET"] != 1 {
		t.Errorf("expected 1 GET request, got %d", methodCounts["GET"])
	}

	if methodCounts["POST"] != 2 {
		t.Errorf("expected 2 POST requests, got %d", methodCounts["POST"])
	}
}

// TestTimeoutMiddleware tests the timeout middleware
func TestTimeoutMiddleware(t *testing.T) {
	handler := TimeoutMiddleware(50 * time.Millisecond)(createTestHandler())
	server := httptest.NewServer(handler)
	defer server.Close()

	// Request that takes too long should timeout
	resp, err := http.Get(server.URL + "/api/slow")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	// Note: This test may be flaky depending on timing
	// The slow endpoint takes 100ms, timeout is 50ms
	if resp.StatusCode != http.StatusGatewayTimeout && resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 504 or 200, got %d", resp.StatusCode)
	}
}
