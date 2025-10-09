package testutils

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// LogLevel represents the severity level of a log message
type LogLevel int

const (
	TRACE LogLevel = iota
	DEBUG
	INFO
	WARN
	ERROR
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case TRACE:
		return "TRACE"
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// LogCategory represents different categories of logging
type LogCategory string

const (
	CategoryServer      LogCategory = "SERVER"
	CategoryRequest     LogCategory = "REQUEST"
	CategoryResponse    LogCategory = "RESPONSE"
	CategoryRateLimit   LogCategory = "RATE_LIMIT"
	CategoryFailure     LogCategory = "FAILURE"
	CategoryMarketData  LogCategory = "MARKET_DATA"
	CategoryStats       LogCategory = "STATS"
	CategoryIntegration LogCategory = "INTEGRATION"
	CategoryLifecycle   LogCategory = "LIFECYCLE"
	CategoryConfig      LogCategory = "CONFIG"
)

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp   time.Time              `json:"timestamp"`
	Level       string                 `json:"level"`
	Category    string                 `json:"category"`
	Component   string                 `json:"component"`
	Event       string                 `json:"event"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data,omitempty"`
	Duration    *time.Duration         `json:"duration,omitempty"`
	RequestID   string                 `json:"request_id,omitempty"`
	TraceID     string                 `json:"trace_id,omitempty"`
}

// InfrastructureLogger provides comprehensive logging for the test infrastructure
type InfrastructureLogger struct {
	mu              sync.RWMutex
	minLevel        LogLevel
	enabledCategories map[LogCategory]bool
	output          io.Writer
	jsonFormat      bool
	showTimestamp   bool
	showComponent   bool
	bufferSize      int
	buffer          []LogEntry
	stats           map[string]int64
}

// LoggerConfig configures the test logger behavior
type LoggerConfig struct {
	MinLevel          LogLevel
	EnabledCategories []LogCategory
	Output            io.Writer
	JSONFormat        bool
	ShowTimestamp     bool
	ShowComponent     bool
	BufferSize        int
}

// DefaultLoggerConfig returns a sensible default configuration
func DefaultLoggerConfig() *LoggerConfig {
	return &LoggerConfig{
		MinLevel: INFO,
		EnabledCategories: []LogCategory{
			CategoryServer,
			CategoryRequest,
			CategoryResponse,
			CategoryRateLimit,
			CategoryFailure,
			CategoryMarketData,
			CategoryStats,
			CategoryLifecycle,
		},
		Output:        os.Stdout,
		JSONFormat:    false, // Human readable by default
		ShowTimestamp: true,
		ShowComponent: true,
		BufferSize:    1000,
	}
}

// VerboseLoggerConfig returns a configuration for maximum visibility
func VerboseLoggerConfig() *LoggerConfig {
	return &LoggerConfig{
		MinLevel: TRACE,
		EnabledCategories: []LogCategory{
			CategoryServer,
			CategoryRequest,
			CategoryResponse,
			CategoryRateLimit,
			CategoryFailure,
			CategoryMarketData,
			CategoryStats,
			CategoryIntegration,
			CategoryLifecycle,
			CategoryConfig,
		},
		Output:        os.Stdout,
		JSONFormat:    false,
		ShowTimestamp: true,
		ShowComponent: true,
		BufferSize:    1000,
	}
}

// NewInfrastructureLogger creates a new infrastructure logger with the given configuration
func NewInfrastructureLogger(config *LoggerConfig) *InfrastructureLogger {
	if config == nil {
		config = DefaultLoggerConfig()
	}

	categories := make(map[LogCategory]bool)
	for _, cat := range config.EnabledCategories {
		categories[cat] = true
	}

	return &InfrastructureLogger{
		minLevel:          config.MinLevel,
		enabledCategories: categories,
		output:            config.Output,
		jsonFormat:        config.JSONFormat,
		showTimestamp:     config.ShowTimestamp,
		showComponent:     config.ShowComponent,
		bufferSize:        config.BufferSize,
		buffer:            make([]LogEntry, 0, config.BufferSize),
		stats:             make(map[string]int64),
	}
}

// Log logs a message with the specified level, category, and details
func (il *InfrastructureLogger) Log(level LogLevel, category LogCategory, component, event, message string, data map[string]interface{}) {
	if !il.shouldLog(level, category) {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now(),
		Level:     level.String(),
		Category:  string(category),
		Component: component,
		Event:     event,
		Message:   message,
		Data:      data,
	}

	il.writeEntry(entry)
	il.updateStats(level, category)
}

// LogWithDuration logs a message with timing information
func (il *InfrastructureLogger) LogWithDuration(level LogLevel, category LogCategory, component, event, message string, duration time.Duration, data map[string]interface{}) {
	if !il.shouldLog(level, category) {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now(),
		Level:     level.String(),
		Category:  string(category),
		Component: component,
		Event:     event,
		Message:   message,
		Data:      data,
		Duration:  &duration,
	}

	il.writeEntry(entry)
	il.updateStats(level, category)
}

// LogRequest logs an HTTP request with details
func (il *InfrastructureLogger) LogRequest(component, method, path, remoteAddr string, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["method"] = method
	data["path"] = path
	data["remote_addr"] = remoteAddr

	il.Log(INFO, CategoryRequest, component, "request_received",
		fmt.Sprintf("%s %s from %s", method, path, remoteAddr), data)
}

// LogResponse logs an HTTP response with details
func (il *InfrastructureLogger) LogResponse(component string, statusCode int, duration time.Duration, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["status_code"] = statusCode

	level := INFO
	if statusCode >= 400 {
		level = WARN
	}
	if statusCode >= 500 {
		level = ERROR
	}

	il.LogWithDuration(level, CategoryResponse, component, "response_sent",
		fmt.Sprintf("Response %d sent", statusCode), duration, data)
}

// LogServerStart logs when a mock server starts
func (il *InfrastructureLogger) LogServerStart(component, url string, config map[string]interface{}) {
	data := map[string]interface{}{
		"url": url,
		"config": config,
	}
	il.Log(INFO, CategoryLifecycle, component, "server_start",
		fmt.Sprintf("Mock server started at %s", url), data)
}

// LogServerStop logs when a mock server stops
func (il *InfrastructureLogger) LogServerStop(component string, stats map[string]interface{}) {
	il.Log(INFO, CategoryLifecycle, component, "server_stop",
		"Mock server stopped", stats)
}

// LogRateLimit logs rate limiting events
func (il *InfrastructureLogger) LogRateLimit(component string, allowed bool, remaining int, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["allowed"] = allowed
	data["remaining"] = remaining

	level := DEBUG
	event := "rate_limit_check"
	message := fmt.Sprintf("Rate limit check: allowed=%v, remaining=%d", allowed, remaining)

	if !allowed {
		level = WARN
		event = "rate_limit_exceeded"
		message = "Rate limit exceeded"
	}

	il.Log(level, CategoryRateLimit, component, event, message, data)
}

// LogFailureInjection logs when failures are injected
func (il *InfrastructureLogger) LogFailureInjection(component, failureType, reason string, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["failure_type"] = failureType
	data["reason"] = reason

	il.Log(WARN, CategoryFailure, component, "failure_injected",
		fmt.Sprintf("Failure injected: %s (%s)", failureType, reason), data)
}

// LogMarketData logs market data generation and updates
func (il *InfrastructureLogger) LogMarketData(component, symbol string, dataType string, value interface{}, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["symbol"] = symbol
	data["data_type"] = dataType
	data["value"] = value

	il.Log(DEBUG, CategoryMarketData, component, "data_generated",
		fmt.Sprintf("Market data: %s %s = %v", symbol, dataType, value), data)
}

// LogStats logs performance and operational statistics
func (il *InfrastructureLogger) LogStats(component string, stats map[string]interface{}) {
	il.Log(INFO, CategoryStats, component, "stats_report",
		"Performance statistics", stats)
}

// shouldLog determines if a message should be logged based on level and category
func (il *InfrastructureLogger) shouldLog(level LogLevel, category LogCategory) bool {
	il.mu.RLock()
	defer il.mu.RUnlock()

	if level < il.minLevel {
		return false
	}

	if !il.enabledCategories[category] {
		return false
	}

	return true
}

// writeEntry writes a log entry to the output
func (il *InfrastructureLogger) writeEntry(entry LogEntry) {
	il.mu.Lock()
	defer il.mu.Unlock()

	if il.jsonFormat {
		jsonData, _ := json.Marshal(entry)
		fmt.Fprintln(il.output, string(jsonData))
	} else {
		il.writeHumanReadable(entry)
	}

	// Buffer the entry for later analysis
	if len(il.buffer) >= il.bufferSize {
		il.buffer = il.buffer[1:] // Remove oldest entry
	}
	il.buffer = append(il.buffer, entry)
}

// writeHumanReadable writes a human-readable log entry
func (il *InfrastructureLogger) writeHumanReadable(entry LogEntry) {
	var parts []string

	if il.showTimestamp {
		parts = append(parts, entry.Timestamp.Format("15:04:05.000"))
	}

	parts = append(parts, fmt.Sprintf("[%s]", entry.Level))
	parts = append(parts, fmt.Sprintf("[%s]", entry.Category))

	if il.showComponent {
		parts = append(parts, fmt.Sprintf("[%s]", entry.Component))
	}

	parts = append(parts, entry.Message)

	line := fmt.Sprintf("%s", fmt.Sprintf("%s", fmt.Sprintf("%s", fmt.Sprintf("%s", fmt.Sprintf("%s", parts[0])))))
	if len(parts) > 1 {
		for i := 1; i < len(parts); i++ {
			line += " " + parts[i]
		}
	}

	// Add duration if present
	if entry.Duration != nil {
		line += fmt.Sprintf(" (took %v)", *entry.Duration)
	}

	// Add data if present and not too verbose
	if entry.Data != nil && len(entry.Data) > 0 && len(entry.Data) <= 3 {
		dataStr := ""
		for k, v := range entry.Data {
			if dataStr != "" {
				dataStr += ", "
			}
			dataStr += fmt.Sprintf("%s=%v", k, v)
		}
		line += fmt.Sprintf(" {%s}", dataStr)
	}

	fmt.Fprintln(il.output, line)
}

// updateStats updates internal logging statistics
func (il *InfrastructureLogger) updateStats(level LogLevel, category LogCategory) {
	il.mu.Lock()
	defer il.mu.Unlock()

	il.stats["total_logs"]++
	il.stats[fmt.Sprintf("level_%s", level.String())]++
	il.stats[fmt.Sprintf("category_%s", string(category))]++
}

// GetStats returns current logging statistics
func (il *InfrastructureLogger) GetStats() map[string]int64 {
	il.mu.RLock()
	defer il.mu.RUnlock()

	stats := make(map[string]int64)
	for k, v := range il.stats {
		stats[k] = v
	}
	return stats
}

// GetBufferedLogs returns the most recent log entries
func (il *InfrastructureLogger) GetBufferedLogs(limit int) []LogEntry {
	il.mu.RLock()
	defer il.mu.RUnlock()

	if limit <= 0 || limit >= len(il.buffer) {
		logs := make([]LogEntry, len(il.buffer))
		copy(logs, il.buffer)
		return logs
	}

	logs := make([]LogEntry, limit)
	copy(logs, il.buffer[len(il.buffer)-limit:])
	return logs
}

// SetLevel changes the minimum log level
func (il *InfrastructureLogger) SetLevel(level LogLevel) {
	il.mu.Lock()
	defer il.mu.Unlock()
	il.minLevel = level
}

// EnableCategory enables logging for a specific category
func (il *InfrastructureLogger) EnableCategory(category LogCategory) {
	il.mu.Lock()
	defer il.mu.Unlock()
	il.enabledCategories[category] = true
}

// DisableCategory disables logging for a specific category
func (il *InfrastructureLogger) DisableCategory(category LogCategory) {
	il.mu.Lock()
	defer il.mu.Unlock()
	il.enabledCategories[category] = false
}

// Global logger instance for easy access
var globalLogger *InfrastructureLogger
var loggerOnce sync.Once

// GetGlobalLogger returns the global infrastructure logger instance
func GetGlobalLogger() *InfrastructureLogger {
	loggerOnce.Do(func() {
		globalLogger = NewInfrastructureLogger(DefaultLoggerConfig())
	})
	return globalLogger
}

// SetGlobalLogger sets the global infrastructure logger
func SetGlobalLogger(logger *InfrastructureLogger) {
	globalLogger = logger
}

// Convenience functions for common logging patterns
func LogInfo(category LogCategory, component, message string, data map[string]interface{}) {
	GetGlobalLogger().Log(INFO, category, component, "info", message, data)
}

func LogDebug(category LogCategory, component, message string, data map[string]interface{}) {
	GetGlobalLogger().Log(DEBUG, category, component, "debug", message, data)
}

func LogWarn(category LogCategory, component, message string, data map[string]interface{}) {
	GetGlobalLogger().Log(WARN, category, component, "warning", message, data)
}

func LogError(category LogCategory, component, message string, data map[string]interface{}) {
	GetGlobalLogger().Log(ERROR, category, component, "error", message, data)
}

// TraceLogger provides method-level tracing
type TraceLogger struct {
	logger    *InfrastructureLogger
	component string
	method    string
	startTime time.Time
	data      map[string]interface{}
}

// StartTrace begins tracing a method or operation
func StartTrace(component, method string, data map[string]interface{}) *TraceLogger {
	tl := &TraceLogger{
		logger:    GetGlobalLogger(),
		component: component,
		method:    method,
		startTime: time.Now(),
		data:      data,
	}

	tl.logger.Log(TRACE, CategoryIntegration, component, "trace_start",
		fmt.Sprintf("Starting %s", method), data)

	return tl
}

// End completes the trace and logs the duration
func (tl *TraceLogger) End(result string, resultData map[string]interface{}) {
	duration := time.Since(tl.startTime)

	if resultData == nil {
		resultData = make(map[string]interface{})
	}
	resultData["result"] = result
	for k, v := range tl.data {
		if _, exists := resultData[k]; !exists {
			resultData[k] = v
		}
	}

	tl.logger.LogWithDuration(TRACE, CategoryIntegration, tl.component, "trace_end",
		fmt.Sprintf("Completed %s: %s", tl.method, result), duration, resultData)
}

// EndWithError completes the trace with an error
func (tl *TraceLogger) EndWithError(err error, resultData map[string]interface{}) {
	duration := time.Since(tl.startTime)

	if resultData == nil {
		resultData = make(map[string]interface{})
	}
	resultData["error"] = err.Error()
	for k, v := range tl.data {
		if _, exists := resultData[k]; !exists {
			resultData[k] = v
		}
	}

	tl.logger.LogWithDuration(ERROR, CategoryIntegration, tl.component, "trace_error",
		fmt.Sprintf("Failed %s: %v", tl.method, err), duration, resultData)
}