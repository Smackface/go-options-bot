package server

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MonitoringMockServer provides mock implementations for monitoring and alerting systems
type MonitoringMockServer struct {
	server          *httptest.Server
	mu              sync.RWMutex
	config          *MonitoringServerConfig
	metrics         map[string]*MetricSeries
	alerts          map[string]*AlertRule
	activeAlerts    map[string]*ActiveAlert
	healthChecks    map[string]*HealthCheck
	logs            []*LogEntry
	dashboards      map[string]*Dashboard
	serverStats     *ServerStats
	alertHistory    []*AlertEvent
	metricRetention time.Duration
	startTime       time.Time
}

// MonitoringServerConfig configures the mock monitoring server behavior
type MonitoringServerConfig struct {
	// Metrics configuration
	MetricScrapeInterval  time.Duration // How often metrics are "scraped"
	MetricRetentionPeriod time.Duration // How long to keep metrics
	MaxMetricsPerSeries   int           // Max data points per series

	// Alert configuration
	AlertEvaluationInterval time.Duration // How often alerts are evaluated
	MaxActiveAlerts         int           // Max concurrent active alerts
	AlertHistoryLimit       int           // Max alert events to store

	// Health check configuration
	HealthCheckInterval time.Duration // Health check frequency
	HealthCheckTimeout  time.Duration // Health check timeout

	// Logging configuration
	LogRetentionPeriod time.Duration // How long to keep logs
	MaxLogEntries      int           // Max log entries to store

	// Performance simulation
	QueryLatency time.Duration // Query response latency
	FailureRate  float64       // Failure simulation rate
}

// DefaultMonitoringConfig returns realistic configuration for monitoring systems
func DefaultMonitoringConfig() *MonitoringServerConfig {
	return &MonitoringServerConfig{
		MetricScrapeInterval:    15 * time.Second,   // Standard Prometheus interval
		MetricRetentionPeriod:   7 * 24 * time.Hour, // 7 days
		MaxMetricsPerSeries:     1000,
		AlertEvaluationInterval: 30 * time.Second,
		MaxActiveAlerts:         100,
		AlertHistoryLimit:       1000,
		HealthCheckInterval:     10 * time.Second,
		HealthCheckTimeout:      5 * time.Second,
		LogRetentionPeriod:      24 * time.Hour, // 1 day
		MaxLogEntries:           10000,
		QueryLatency:            50 * time.Millisecond,
		FailureRate:             0.001, // 0.1%
	}
}

// MetricSeries represents a time series of metric data
type MetricSeries struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"` // "counter", "gauge", "histogram"
	Help        string            `json:"help"`
	Labels      map[string]string `json:"labels"`
	DataPoints  []MetricPoint     `json:"data_points"`
	LastUpdated time.Time         `json:"last_updated"`
}

// MetricPoint represents a single metric measurement
type MetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

// AlertRule represents an alert configuration
type AlertRule struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Expression  string            `json:"expression"` // PromQL-like expression
	Threshold   float64           `json:"threshold"`
	Comparison  string            `json:"comparison"` // "gt", "lt", "eq"
	Duration    time.Duration     `json:"duration"`   // How long condition must persist
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	Severity    string            `json:"severity"` // "critical", "warning", "info"
	IsActive    bool              `json:"is_active"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// ActiveAlert represents a currently firing alert
type ActiveAlert struct {
	ID          string            `json:"id"`
	RuleID      string            `json:"rule_id"`
	RuleName    string            `json:"rule_name"`
	State       string            `json:"state"` // "pending", "firing", "resolved"
	Value       float64           `json:"value"`
	Threshold   float64           `json:"threshold"`
	StartsAt    time.Time         `json:"starts_at"`
	EndsAt      *time.Time        `json:"ends_at,omitempty"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	Severity    string            `json:"severity"`
	Fingerprint string            `json:"fingerprint"`
}

// AlertEvent represents an alert state change event
type AlertEvent struct {
	ID        string    `json:"id"`
	AlertID   string    `json:"alert_id"`
	RuleID    string    `json:"rule_id"`
	OldState  string    `json:"old_state"`
	NewState  string    `json:"new_state"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
}

// HealthCheck represents a system health check
type HealthCheck struct {
	Name        string            `json:"name"`
	Status      string            `json:"status"` // "healthy", "unhealthy", "unknown"
	Message     string            `json:"message"`
	LastChecked time.Time         `json:"last_checked"`
	Duration    time.Duration     `json:"duration"`
	Metadata    map[string]string `json:"metadata"`
}

// LogEntry represents a log message
type LogEntry struct {
	ID        string                 `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"` // "debug", "info", "warn", "error", "fatal"
	Source    string                 `json:"source"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields"`
}

// Dashboard represents a monitoring dashboard configuration
type Dashboard struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Tags        []string          `json:"tags"`
	Panels      []DashboardPanel  `json:"panels"`
	Variables   map[string]string `json:"variables"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// DashboardPanel represents a single panel in a dashboard
type DashboardPanel struct {
	ID         string                 `json:"id"`
	Title      string                 `json:"title"`
	Type       string                 `json:"type"` // "graph", "stat", "table", "logs"
	Query      string                 `json:"query"`
	Datasource string                 `json:"datasource"`
	Options    map[string]interface{} `json:"options"`
	Position   PanelPosition          `json:"position"`
}

// PanelPosition represents panel layout position
type PanelPosition struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// NewMonitoringMockServer creates a new monitoring mock server
func NewMonitoringMockServer(config *MonitoringServerConfig) *MonitoringMockServer {
	if config == nil {
		config = DefaultMonitoringConfig()
	}

	mms := &MonitoringMockServer{
		config:          config,
		metrics:         make(map[string]*MetricSeries),
		alerts:          make(map[string]*AlertRule),
		activeAlerts:    make(map[string]*ActiveAlert),
		healthChecks:    make(map[string]*HealthCheck),
		logs:            make([]*LogEntry, 0, config.MaxLogEntries),
		dashboards:      make(map[string]*Dashboard),
		serverStats:     NewServerStats(),
		alertHistory:    make([]*AlertEvent, 0, config.AlertHistoryLimit),
		metricRetention: config.MetricRetentionPeriod,
		startTime:       time.Now(),
	}

	// Initialize with default metrics, alerts, and health checks
	mms.initializeDefaultConfiguration()

	// Create HTTP server
	mux := http.NewServeMux()

	// Prometheus-compatible metrics endpoints
	mux.HandleFunc("/metrics", mms.handleMetrics)
	mux.HandleFunc("/api/v1/query", mms.handlePromQuery)
	mux.HandleFunc("/api/v1/query_range", mms.handlePromQueryRange)
	mux.HandleFunc("/api/v1/labels", mms.handlePromLabels)

	// AlertManager-compatible endpoints
	mux.HandleFunc("/api/v1/alerts", mms.handleAlerts)
	mux.HandleFunc("/api/v1/alerts/groups", mms.handleAlertGroups)
	mux.HandleFunc("/api/v1/silences", mms.handleSilences)

	// Health check endpoints
	mux.HandleFunc("/health", mms.handleHealth)
	mux.HandleFunc("/health/", mms.handleSpecificHealth)

	// Logging endpoints
	mux.HandleFunc("/logs", mms.handleLogs)
	mux.HandleFunc("/logs/search", mms.handleLogSearch)

	// Dashboard endpoints
	mux.HandleFunc("/dashboards", mms.handleDashboards)
	mux.HandleFunc("/dashboards/", mms.handleSpecificDashboard)

	// System stats and configuration
	mux.HandleFunc("/stats", mms.handleSystemStats)
	mux.HandleFunc("/config", mms.handleConfiguration)

	// Apply middleware
	handler := mms.applyMiddleware(mux)
	mms.server = httptest.NewServer(handler)

	// Start background processes
	go mms.startMetricGeneration()
	go mms.startAlertEvaluation()
	go mms.startHealthChecks()
	go mms.startLogGeneration()

	return mms
}

// initializeDefaultConfiguration sets up default metrics, alerts, and health checks
func (mms *MonitoringMockServer) initializeDefaultConfiguration() {
	// Initialize trading system metrics
	mms.addMetricSeries("trading_signals_total", "counter", "Total number of trading signals generated", nil)
	mms.addMetricSeries("trading_positions_active", "gauge", "Number of active trading positions", nil)
	mms.addMetricSeries("trading_pnl_total", "gauge", "Total profit/loss in dollars", nil)
	mms.addMetricSeries("market_data_requests_total", "counter", "Total market data API requests", map[string]string{"provider": "polygon"})
	mms.addMetricSeries("api_request_duration_seconds", "histogram", "API request duration in seconds", nil)
	mms.addMetricSeries("system_memory_usage_bytes", "gauge", "System memory usage in bytes", nil)
	mms.addMetricSeries("system_cpu_usage_percent", "gauge", "System CPU usage percentage", nil)

	// Initialize alert rules
	mms.addAlertRule("high_memory_usage", "High Memory Usage", "system_memory_usage_bytes", 1024*1024*1024, "gt", 5*time.Minute, "warning")
	mms.addAlertRule("trading_loss_threshold", "Trading Loss Threshold", "trading_pnl_total", -1000.0, "lt", 1*time.Minute, "critical")
	mms.addAlertRule("api_error_rate", "High API Error Rate", "api_errors_total", 10, "gt", 2*time.Minute, "warning")
	mms.addAlertRule("no_market_data", "Market Data Feed Down", "market_data_requests_total", 0, "eq", 5*time.Minute, "critical")

	// Initialize health checks
	mms.addHealthCheck("trading_engine", "Trading Engine", "healthy")
	mms.addHealthCheck("market_data_feed", "Market Data Feed", "healthy")
	mms.addHealthCheck("database", "Database Connection", "healthy")
	mms.addHealthCheck("external_apis", "External API Connectivity", "healthy")

	// Initialize sample dashboard
	mms.addSampleDashboard()
}

// startMetricGeneration simulates realistic metric data generation
func (mms *MonitoringMockServer) startMetricGeneration() {
	ticker := time.NewTicker(mms.config.MetricScrapeInterval)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()

		// Generate realistic trading metrics
		mms.addMetricPoint("trading_signals_total", now, float64(rand.Intn(5)))     // 0-5 signals per interval
		mms.addMetricPoint("trading_positions_active", now, float64(rand.Intn(10))) // 0-10 positions
		mms.addMetricPoint("trading_pnl_total", now, -500.0+rand.Float64()*2000.0)  // -500 to +1500 P&L

		// Generate system metrics
		mms.addMetricPoint("system_memory_usage_bytes", now, 512*1024*1024+rand.Float64()*512*1024*1024) // 512MB-1GB
		mms.addMetricPoint("system_cpu_usage_percent", now, 10.0+rand.Float64()*40.0)                    // 10-50% CPU

		// Generate API metrics
		mms.addMetricPoint("market_data_requests_total", now, float64(rand.Intn(20)))   // 0-20 requests
		mms.addMetricPoint("api_request_duration_seconds", now, 0.1+rand.Float64()*0.5) // 100-600ms

		// Clean up old metrics
		mms.cleanupOldMetrics(now)
	}
}

// startAlertEvaluation simulates alert rule evaluation
func (mms *MonitoringMockServer) startAlertEvaluation() {
	ticker := time.NewTicker(mms.config.AlertEvaluationInterval)
	defer ticker.Stop()

	for range ticker.C {
		mms.evaluateAlertRules()
	}
}

// startHealthChecks simulates periodic health check execution
func (mms *MonitoringMockServer) startHealthChecks() {
	ticker := time.NewTicker(mms.config.HealthCheckInterval)
	defer ticker.Stop()

	for range ticker.C {
		mms.performHealthChecks()
	}
}

// startLogGeneration simulates realistic log message generation
func (mms *MonitoringMockServer) startLogGeneration() {
	ticker := time.NewTicker(5 * time.Second) // Generate logs every 5 seconds
	defer ticker.Stop()

	logSources := []string{"trading-engine", "market-data", "api-server", "risk-manager"}
	logLevels := []string{"debug", "info", "warn", "error"}
	logMessages := []string{
		"Processing market data update",
		"Trading signal generated",
		"Position opened successfully",
		"API request completed",
		"Risk check passed",
		"Market data connection established",
		"Alert threshold checked",
		"System health check completed",
	}

	for range ticker.C {
		// Generate 1-3 log entries per interval
		numLogs := 1 + rand.Intn(3)
		for i := 0; i < numLogs; i++ {
			source := logSources[rand.Intn(len(logSources))]
			level := logLevels[rand.Intn(len(logLevels))]
			message := logMessages[rand.Intn(len(logMessages))]

			mms.addLogEntry(source, level, message, map[string]interface{}{
				"component":  source,
				"request_id": fmt.Sprintf("req_%d", rand.Intn(10000)),
			})
		}
	}
}

// applyMiddleware applies latency simulation and failure injection
func (mms *MonitoringMockServer) applyMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Apply latency
		time.Sleep(mms.config.QueryLatency)

		// Apply failure injection
		if rand.Float64() < mms.config.FailureRate {
			mms.serverStats.RecordRequest(r.URL.Path, 0, true)
			http.Error(w, `{"error":"Monitoring service temporarily unavailable"}`, http.StatusServiceUnavailable)
			return
		}

		// Set monitoring-specific headers
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Monitoring-Server", "mock")
		w.Header().Set("X-Query-Time", fmt.Sprintf("%.3fms", float64(mms.config.QueryLatency.Nanoseconds())/1e6))

		handler.ServeHTTP(w, r)
		mms.serverStats.RecordRequest(r.URL.Path, time.Since(start), false)
	})
}

// handleMetrics returns Prometheus-format metrics
func (mms *MonitoringMockServer) handleMetrics(w http.ResponseWriter, r *http.Request) {
	mms.mu.RLock()
	defer mms.mu.RUnlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

	// Generate Prometheus format output
	for name, series := range mms.metrics {
		// Write metric header
		fmt.Fprintf(w, "# HELP %s %s\n", name, series.Help)
		fmt.Fprintf(w, "# TYPE %s %s\n", name, series.Type)

		// Write latest value
		if len(series.DataPoints) > 0 {
			latest := series.DataPoints[len(series.DataPoints)-1]
			labelsStr := mms.formatPromLabels(series.Labels)
			fmt.Fprintf(w, "%s%s %f %d\n", name, labelsStr, latest.Value, latest.Timestamp.UnixMilli())
		}
	}
}

// handlePromQuery handles Prometheus-style instant queries
func (mms *MonitoringMockServer) handlePromQuery(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		http.Error(w, `{"status":"error","error":"Missing query parameter"}`, http.StatusBadRequest)
		return
	}

	// Simulate query processing
	result := mms.processPromQuery(query)

	response := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"resultType": "vector",
			"result":     result,
		},
	}

	json.NewEncoder(w).Encode(response)
}

// handlePromQueryRange handles Prometheus-style range queries
func (mms *MonitoringMockServer) handlePromQueryRange(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	step := r.URL.Query().Get("step")

	if query == "" {
		http.Error(w, `{"status":"error","error":"Missing query parameter"}`, http.StatusBadRequest)
		return
	}

	// Parse time parameters (simplified)
	startTime, _ := time.Parse(time.RFC3339, start)
	endTime, _ := time.Parse(time.RFC3339, end)
	if startTime.IsZero() {
		startTime = time.Now().Add(-1 * time.Hour)
	}
	if endTime.IsZero() {
		endTime = time.Now()
	}

	result := mms.processPromRangeQuery(query, startTime, endTime, step)

	response := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"resultType": "matrix",
			"result":     result,
		},
	}

	json.NewEncoder(w).Encode(response)
}

// handleAlerts returns current active alerts
func (mms *MonitoringMockServer) handleAlerts(w http.ResponseWriter, r *http.Request) {
	mms.mu.RLock()
	defer mms.mu.RUnlock()

	alerts := make([]*ActiveAlert, 0, len(mms.activeAlerts))
	for _, alert := range mms.activeAlerts {
		alerts = append(alerts, alert)
	}

	response := map[string]interface{}{
		"status": "success",
		"data":   alerts,
	}

	json.NewEncoder(w).Encode(response)
}

// handleHealth returns overall system health
func (mms *MonitoringMockServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	mms.mu.RLock()
	defer mms.mu.RUnlock()

	overallStatus := "healthy"
	healthChecks := make([]*HealthCheck, 0, len(mms.healthChecks))

	for _, check := range mms.healthChecks {
		healthChecks = append(healthChecks, check)
		if check.Status != "healthy" {
			overallStatus = "unhealthy"
		}
	}

	response := map[string]interface{}{
		"status":        overallStatus,
		"timestamp":     time.Now().Format(time.RFC3339),
		"uptime":        time.Since(mms.startTime).String(),
		"health_checks": healthChecks,
	}

	if overallStatus != "healthy" {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	json.NewEncoder(w).Encode(response)
}

// handleLogs returns recent log entries
func (mms *MonitoringMockServer) handleLogs(w http.ResponseWriter, r *http.Request) {
	mms.mu.RLock()
	defer mms.mu.RUnlock()

	// Apply filters
	level := r.URL.Query().Get("level")
	source := r.URL.Query().Get("source")
	limitStr := r.URL.Query().Get("limit")

	var filteredLogs []*LogEntry
	for _, log := range mms.logs {
		if level != "" && log.Level != level {
			continue
		}
		if source != "" && log.Source != source {
			continue
		}
		filteredLogs = append(filteredLogs, log)
	}

	// Apply limit
	if limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit < len(filteredLogs) {
			filteredLogs = filteredLogs[len(filteredLogs)-limit:]
		}
	}

	response := map[string]interface{}{
		"logs":  filteredLogs,
		"total": len(filteredLogs),
	}

	json.NewEncoder(w).Encode(response)
}

// Helper methods for metric management
func (mms *MonitoringMockServer) addMetricSeries(name, metricType, help string, labels map[string]string) {
	mms.mu.Lock()
	defer mms.mu.Unlock()

	mms.metrics[name] = &MetricSeries{
		Name:        name,
		Type:        metricType,
		Help:        help,
		Labels:      labels,
		DataPoints:  make([]MetricPoint, 0, mms.config.MaxMetricsPerSeries),
		LastUpdated: time.Now(),
	}
}

func (mms *MonitoringMockServer) addMetricPoint(name string, timestamp time.Time, value float64) {
	mms.mu.Lock()
	defer mms.mu.Unlock()

	if series, exists := mms.metrics[name]; exists {
		point := MetricPoint{
			Timestamp: timestamp,
			Value:     value,
		}

		series.DataPoints = append(series.DataPoints, point)
		series.LastUpdated = timestamp

		// Trim if exceeding max points
		if len(series.DataPoints) > mms.config.MaxMetricsPerSeries {
			series.DataPoints = series.DataPoints[1:]
		}
	}
}

func (mms *MonitoringMockServer) addAlertRule(id, name, expression string, threshold float64, comparison string, duration time.Duration, severity string) {
	mms.mu.Lock()
	defer mms.mu.Unlock()

	rule := &AlertRule{
		ID:          id,
		Name:        name,
		Expression:  expression,
		Threshold:   threshold,
		Comparison:  comparison,
		Duration:    duration,
		Severity:    severity,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Labels:      make(map[string]string),
		Annotations: make(map[string]string),
	}

	rule.Labels["severity"] = severity
	rule.Annotations["description"] = name

	mms.alerts[id] = rule
}

func (mms *MonitoringMockServer) addHealthCheck(name, description, status string) {
	mms.mu.Lock()
	defer mms.mu.Unlock()

	mms.healthChecks[name] = &HealthCheck{
		Name:        name,
		Status:      status,
		Message:     description,
		LastChecked: time.Now(),
		Duration:    time.Duration(rand.Intn(100)) * time.Millisecond,
		Metadata:    make(map[string]string),
	}
}

func (mms *MonitoringMockServer) addLogEntry(source, level, message string, fields map[string]interface{}) {
	mms.mu.Lock()
	defer mms.mu.Unlock()

	entry := &LogEntry{
		ID:        fmt.Sprintf("log_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
		Level:     level,
		Source:    source,
		Message:   message,
		Fields:    fields,
	}

	mms.logs = append(mms.logs, entry)

	// Trim if exceeding limit
	if len(mms.logs) > mms.config.MaxLogEntries {
		mms.logs = mms.logs[1:]
	}
}

// URL returns the mock server's URL
func (mms *MonitoringMockServer) URL() string {
	return mms.server.URL
}

// Close shuts down the mock server
func (mms *MonitoringMockServer) Close() {
	mms.server.Close()
}

// handlePromLabels returns available metric labels
func (mms *MonitoringMockServer) handlePromLabels(w http.ResponseWriter, r *http.Request) {
	mms.mu.RLock()
	defer mms.mu.RUnlock()

	labelSet := make(map[string]struct{})
	for _, series := range mms.metrics {
		for label := range series.Labels {
			labelSet[label] = struct{}{}
		}
	}

	labels := make([]string, 0, len(labelSet))
	for label := range labelSet {
		labels = append(labels, label)
	}

	response := map[string]interface{}{
		"status": "success",
		"data":   labels,
	}
	json.NewEncoder(w).Encode(response)
}

// handleAlertGroups returns alert groups
func (mms *MonitoringMockServer) handleAlertGroups(w http.ResponseWriter, r *http.Request) {
	mms.mu.RLock()
	defer mms.mu.RUnlock()

	groups := make([]map[string]interface{}, 0)
	if len(mms.activeAlerts) > 0 {
		group := map[string]interface{}{
			"name":   "trading.rules",
			"file":   "trading.yml",
			"rules":  []string{},
			"alerts": make([]*ActiveAlert, 0, len(mms.activeAlerts)),
		}
		for _, alert := range mms.activeAlerts {
			group["alerts"] = append(group["alerts"].([]*ActiveAlert), alert)
		}
		groups = append(groups, group)
	}

	response := map[string]interface{}{
		"status": "success",
		"data":   map[string]interface{}{"groups": groups},
	}
	json.NewEncoder(w).Encode(response)
}

// handleSilences returns alert silences (mock implementation)
func (mms *MonitoringMockServer) handleSilences(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status": "success",
		"data":   []interface{}{}, // No silences in mock
	}
	json.NewEncoder(w).Encode(response)
}

// handleSpecificHealth returns health status for specific component
func (mms *MonitoringMockServer) handleSpecificHealth(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	componentName := strings.TrimPrefix(path, "/health/")

	mms.mu.RLock()
	check, exists := mms.healthChecks[componentName]
	mms.mu.RUnlock()

	if !exists {
		http.Error(w, `{"error":"Health check not found"}`, http.StatusNotFound)
		return
	}

	response := map[string]interface{}{
		"component": componentName,
		"status":    check.Status,
		"message":   check.Message,
		"timestamp": check.LastChecked.Format(time.RFC3339),
		"duration":  check.Duration.String(),
	}

	if check.Status != "healthy" {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	json.NewEncoder(w).Encode(response)
}

// handleLogSearch performs log searching with filters
func (mms *MonitoringMockServer) handleLogSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	level := r.URL.Query().Get("level")
	source := r.URL.Query().Get("source")
	since := r.URL.Query().Get("since")

	mms.mu.RLock()
	defer mms.mu.RUnlock()

	var filteredLogs []*LogEntry
	for _, log := range mms.logs {
		// Apply query filter (simple substring match)
		if query != "" && !strings.Contains(log.Message, query) {
			continue
		}
		// Apply level filter
		if level != "" && log.Level != level {
			continue
		}
		// Apply source filter
		if source != "" && log.Source != source {
			continue
		}
		// Apply time filter
		if since != "" {
			if sinceTime, err := time.Parse(time.RFC3339, since); err == nil {
				if log.Timestamp.Before(sinceTime) {
					continue
				}
			}
		}
		filteredLogs = append(filteredLogs, log)
	}

	response := map[string]interface{}{
		"logs":  filteredLogs,
		"total": len(filteredLogs),
		"query": map[string]string{
			"query":  query,
			"level":  level,
			"source": source,
			"since":  since,
		},
	}

	json.NewEncoder(w).Encode(response)
}

// handleDashboards returns available dashboards
func (mms *MonitoringMockServer) handleDashboards(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		mms.mu.RLock()
		dashboards := make([]*Dashboard, 0, len(mms.dashboards))
		for _, dashboard := range mms.dashboards {
			dashboards = append(dashboards, dashboard)
		}
		mms.mu.RUnlock()

		response := map[string]interface{}{
			"dashboards": dashboards,
		}
		json.NewEncoder(w).Encode(response)
	} else {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

// handleSpecificDashboard returns specific dashboard by ID
func (mms *MonitoringMockServer) handleSpecificDashboard(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	dashboardID := strings.TrimPrefix(path, "/dashboards/")

	mms.mu.RLock()
	dashboard, exists := mms.dashboards[dashboardID]
	mms.mu.RUnlock()

	if !exists {
		http.Error(w, `{"error":"Dashboard not found"}`, http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(dashboard)
}

// handleSystemStats returns system statistics
func (mms *MonitoringMockServer) handleSystemStats(w http.ResponseWriter, r *http.Request) {
	mms.mu.RLock()
	defer mms.mu.RUnlock()

	stats := map[string]interface{}{
		"uptime":         time.Since(mms.startTime).String(),
		"metrics_count":  len(mms.metrics),
		"alerts_count":   len(mms.alerts),
		"active_alerts":  len(mms.activeAlerts),
		"health_checks":  len(mms.healthChecks),
		"log_entries":    len(mms.logs),
		"dashboards":     len(mms.dashboards),
		"server_stats":   mms.serverStats.GetStats(),
	}

	json.NewEncoder(w).Encode(stats)
}

// handleConfiguration returns monitoring system configuration
func (mms *MonitoringMockServer) handleConfiguration(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"config": map[string]interface{}{
			"metric_scrape_interval":    mms.config.MetricScrapeInterval.String(),
			"metric_retention_period":   mms.config.MetricRetentionPeriod.String(),
			"max_metrics_per_series":    mms.config.MaxMetricsPerSeries,
			"alert_evaluation_interval": mms.config.AlertEvaluationInterval.String(),
			"max_active_alerts":         mms.config.MaxActiveAlerts,
			"health_check_interval":     mms.config.HealthCheckInterval.String(),
			"log_retention_period":      mms.config.LogRetentionPeriod.String(),
			"max_log_entries":           mms.config.MaxLogEntries,
		},
	}

	json.NewEncoder(w).Encode(response)
}

// addSampleDashboard initializes a sample trading dashboard
func (mms *MonitoringMockServer) addSampleDashboard() {
	dashboard := &Dashboard{
		ID:          "trading-overview",
		Title:       "Trading System Overview",
		Description: "Main dashboard for options trading bot monitoring",
		Tags:        []string{"trading", "options", "monitoring"},
		Variables:   map[string]string{"environment": "test"},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Panels: []DashboardPanel{
			{
				ID:         "trading-signals",
				Title:      "Trading Signals",
				Type:       "graph",
				Query:      "trading_signals_total",
				Datasource: "prometheus",
				Options:    map[string]interface{}{"unit": "signals"},
				Position:   PanelPosition{X: 0, Y: 0, Width: 6, Height: 4},
			},
			{
				ID:         "active-positions",
				Title:      "Active Positions",
				Type:       "stat",
				Query:      "trading_positions_active",
				Datasource: "prometheus",
				Options:    map[string]interface{}{"unit": "positions"},
				Position:   PanelPosition{X: 6, Y: 0, Width: 6, Height: 4},
			},
			{
				ID:         "pnl-chart",
				Title:      "Profit & Loss",
				Type:       "graph",
				Query:      "trading_pnl_total",
				Datasource: "prometheus",
				Options:    map[string]interface{}{"unit": "currency"},
				Position:   PanelPosition{X: 0, Y: 4, Width: 12, Height: 6},
			},
		},
	}

	mms.mu.Lock()
	mms.dashboards[dashboard.ID] = dashboard
	mms.mu.Unlock()
}

// processPromQuery processes Prometheus-style instant queries
func (mms *MonitoringMockServer) processPromQuery(query string) []map[string]interface{} {
	mms.mu.RLock()
	defer mms.mu.RUnlock()

	// Simple query processing - in real implementation this would be a proper PromQL parser
	results := make([]map[string]interface{}, 0)

	for name, series := range mms.metrics {
		if strings.Contains(query, name) && len(series.DataPoints) > 0 {
			latest := series.DataPoints[len(series.DataPoints)-1]
			result := map[string]interface{}{
				"metric": map[string]interface{}{
					"__name__": name,
				},
				"value": []interface{}{
					latest.Timestamp.Unix(),
					fmt.Sprintf("%f", latest.Value),
				},
			}

			// Add labels
			for k, v := range series.Labels {
				result["metric"].(map[string]interface{})[k] = v
			}

			results = append(results, result)
		}
	}

	return results
}

// processPromRangeQuery processes Prometheus-style range queries
func (mms *MonitoringMockServer) processPromRangeQuery(query string, startTime, endTime time.Time, step string) []map[string]interface{} {
	mms.mu.RLock()
	defer mms.mu.RUnlock()

	results := make([]map[string]interface{}, 0)

	for name, series := range mms.metrics {
		if strings.Contains(query, name) {
			values := make([][]interface{}, 0)

			for _, point := range series.DataPoints {
				if point.Timestamp.After(startTime) && point.Timestamp.Before(endTime) {
					values = append(values, []interface{}{
						point.Timestamp.Unix(),
						fmt.Sprintf("%f", point.Value),
					})
				}
			}

			if len(values) > 0 {
				result := map[string]interface{}{
					"metric": map[string]interface{}{
						"__name__": name,
					},
					"values": values,
				}

				// Add labels
				for k, v := range series.Labels {
					result["metric"].(map[string]interface{})[k] = v
				}

				results = append(results, result)
			}
		}
	}

	return results
}

// evaluateAlertRules evaluates all alert rules against current metrics
func (mms *MonitoringMockServer) evaluateAlertRules() {
	mms.mu.Lock()
	defer mms.mu.Unlock()

	for _, rule := range mms.alerts {
		if !rule.IsActive {
			continue
		}

		// Simple evaluation - check if metric exists and compare with threshold
		if series, exists := mms.metrics[rule.Expression]; exists && len(series.DataPoints) > 0 {
			latest := series.DataPoints[len(series.DataPoints)-1]
			shouldFire := false

			switch rule.Comparison {
			case "gt":
				shouldFire = latest.Value > rule.Threshold
			case "lt":
				shouldFire = latest.Value < rule.Threshold
			case "eq":
				shouldFire = latest.Value == rule.Threshold
			}

			alertID := fmt.Sprintf("%s_%d", rule.ID, latest.Timestamp.Unix())
			fingerprint := fmt.Sprintf("%s=%s", rule.ID, rule.Expression)

			if shouldFire {
				if _, exists := mms.activeAlerts[alertID]; !exists {
					alert := &ActiveAlert{
						ID:          alertID,
						RuleID:      rule.ID,
						RuleName:    rule.Name,
						State:       "firing",
						Value:       latest.Value,
						Threshold:   rule.Threshold,
						StartsAt:    time.Now(),
						Labels:      rule.Labels,
						Annotations: rule.Annotations,
						Severity:    rule.Severity,
						Fingerprint: fingerprint,
					}
					mms.activeAlerts[alertID] = alert

					// Record alert event
					event := &AlertEvent{
						ID:        fmt.Sprintf("event_%d", time.Now().UnixNano()),
						AlertID:   alertID,
						RuleID:    rule.ID,
						OldState:  "normal",
						NewState:  "firing",
						Timestamp: time.Now(),
						Message:   fmt.Sprintf("Alert %s started firing", rule.Name),
					}
					mms.alertHistory = append(mms.alertHistory, event)

					// Trim alert history if needed
					if len(mms.alertHistory) > mms.config.AlertHistoryLimit {
						mms.alertHistory = mms.alertHistory[1:]
					}
				}
			} else {
				// Resolve alert if it exists
				if alert, exists := mms.activeAlerts[alertID]; exists {
					endTime := time.Now()
					alert.State = "resolved"
					alert.EndsAt = &endTime
					delete(mms.activeAlerts, alertID)

					// Record resolution event
					event := &AlertEvent{
						ID:        fmt.Sprintf("event_%d", time.Now().UnixNano()),
						AlertID:   alertID,
						RuleID:    rule.ID,
						OldState:  "firing",
						NewState:  "resolved",
						Timestamp: time.Now(),
						Message:   fmt.Sprintf("Alert %s resolved", rule.Name),
					}
					mms.alertHistory = append(mms.alertHistory, event)
				}
			}
		}
	}
}

// performHealthChecks simulates health check execution
func (mms *MonitoringMockServer) performHealthChecks() {
	mms.mu.Lock()
	defer mms.mu.Unlock()

	for name, check := range mms.healthChecks {
		startTime := time.Now()

		// Simulate occasional health check failures
		if rand.Float64() < 0.05 { // 5% chance of failure
			check.Status = "unhealthy"
			check.Message = fmt.Sprintf("%s health check failed", name)
		} else {
			check.Status = "healthy"
			check.Message = fmt.Sprintf("%s is operating normally", name)
		}

		check.LastChecked = time.Now()
		check.Duration = time.Since(startTime)
	}
}

// cleanupOldMetrics removes metric data points older than retention period
func (mms *MonitoringMockServer) cleanupOldMetrics(now time.Time) {
	cutoffTime := now.Add(-mms.metricRetention)

	for _, series := range mms.metrics {
		// Remove old data points
		var newPoints []MetricPoint
		for _, point := range series.DataPoints {
			if point.Timestamp.After(cutoffTime) {
				newPoints = append(newPoints, point)
			}
		}
		series.DataPoints = newPoints
	}
}

// formatPromLabels formats labels for Prometheus output
func (mms *MonitoringMockServer) formatPromLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}

	var labelPairs []string
	for k, v := range labels {
		labelPairs = append(labelPairs, fmt.Sprintf(`%s="%s"`, k, v))
	}

	sort.Strings(labelPairs)
	return "{" + strings.Join(labelPairs, ",") + "}"
}
