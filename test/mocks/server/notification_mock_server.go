package server

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"
)

// NotificationMockServer provides mock implementations for notification services
type NotificationMockServer struct {
	server          *httptest.Server
	mu              sync.RWMutex
	config          *NotificationServerConfig
	discordStats    *NotificationStats
	slackStats      *NotificationStats
	serverStats     *ServerStats
	webhooks        map[string]*WebhookConfig
	messageHistory  []*NotificationMessage
	rateLimiters    map[string]*RateLimiter
	failureInjector *FailureInjector
}

// NotificationServerConfig configures the mock notification server behavior
type NotificationServerConfig struct {
	// Discord configuration
	DiscordRateLimit   int           // Messages per minute
	DiscordBurstLimit  int           // Burst allowance
	DiscordLatency     time.Duration // Response latency
	DiscordFailureRate float64       // Failure simulation rate

	// Slack configuration
	SlackRateLimit   int           // Messages per minute
	SlackBurstLimit  int           // Burst allowance
	SlackLatency     time.Duration // Response latency
	SlackFailureRate float64       // Failure simulation rate

	// General configuration
	MessageHistoryLimit  int  // Max messages to store
	EnableMessageHistory bool // Store sent messages
	ValidatePayloads     bool // Validate message formats

	// Failure injection
	NetworkFailureRate float64 // Network-level failures
	AuthFailureRate    float64 // Authentication failures
}

// DefaultNotificationConfig returns realistic configuration for notification services
func DefaultNotificationConfig() *NotificationServerConfig {
	return &NotificationServerConfig{
		// Discord webhook limits (stricter)
		DiscordRateLimit:   30, // 30 per minute (actual Discord limit)
		DiscordBurstLimit:  5,  // Small burst
		DiscordLatency:     200 * time.Millisecond,
		DiscordFailureRate: 0.002, // 0.2%

		// Slack webhook limits (more lenient)
		SlackRateLimit:   100, // 100 per minute (typical Slack limit)
		SlackBurstLimit:  10,  // Larger burst
		SlackLatency:     150 * time.Millisecond,
		SlackFailureRate: 0.001, // 0.1%

		// General settings
		MessageHistoryLimit:  1000,
		EnableMessageHistory: true,
		ValidatePayloads:     true,
		NetworkFailureRate:   0.001,  // 0.1%
		AuthFailureRate:      0.0005, // 0.05%
	}
}

// WebhookConfig represents a configured webhook endpoint
type WebhookConfig struct {
	ID           string                 `json:"id"`
	Type         string                 `json:"type"` // "discord" or "slack"
	URL          string                 `json:"url"`
	IsActive     bool                   `json:"is_active"`
	CreatedAt    time.Time              `json:"created_at"`
	LastUsed     *time.Time             `json:"last_used,omitempty"`
	MessageCount int64                  `json:"message_count"`
	Config       map[string]interface{} `json:"config"`
}

// NotificationMessage represents a sent notification
type NotificationMessage struct {
	ID           string                 `json:"id"`
	Type         string                 `json:"type"` // "discord" or "slack"
	WebhookID    string                 `json:"webhook_id"`
	Payload      map[string]interface{} `json:"payload"`
	SentAt       time.Time              `json:"sent_at"`
	StatusCode   int                    `json:"status_code"`
	ResponseTime time.Duration          `json:"response_time"`
	Error        string                 `json:"error,omitempty"`
}

// NotificationStats tracks notification service statistics
type NotificationStats struct {
	TotalMessages   int64     `json:"total_messages"`
	SuccessfulSends int64     `json:"successful_sends"`
	FailedSends     int64     `json:"failed_sends"`
	RateLimitHits   int64     `json:"rate_limit_hits"`
	LastSent        time.Time `json:"last_sent"`
	AverageLatency  float64   `json:"average_latency_ms"`
	TotalLatency    float64   `json:"total_latency_ms"`
}

// DiscordWebhookPayload represents Discord webhook message structure
type DiscordWebhookPayload struct {
	Content         string                 `json:"content,omitempty"`
	Username        string                 `json:"username,omitempty"`
	AvatarURL       string                 `json:"avatar_url,omitempty"`
	TTS             bool                   `json:"tts,omitempty"`
	Embeds          []DiscordEmbed         `json:"embeds,omitempty"`
	AllowedMentions map[string]interface{} `json:"allowed_mentions,omitempty"`
}

// DiscordEmbed represents Discord embed structure
type DiscordEmbed struct {
	Title       string                 `json:"title,omitempty"`
	Description string                 `json:"description,omitempty"`
	URL         string                 `json:"url,omitempty"`
	Color       int                    `json:"color,omitempty"`
	Timestamp   string                 `json:"timestamp,omitempty"`
	Footer      map[string]interface{} `json:"footer,omitempty"`
	Author      map[string]interface{} `json:"author,omitempty"`
	Fields      []DiscordEmbedField    `json:"fields,omitempty"`
}

// DiscordEmbedField represents Discord embed field
type DiscordEmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// SlackWebhookPayload represents Slack webhook message structure
type SlackWebhookPayload struct {
	Text        string                   `json:"text,omitempty"`
	Channel     string                   `json:"channel,omitempty"`
	Username    string                   `json:"username,omitempty"`
	IconURL     string                   `json:"icon_url,omitempty"`
	IconEmoji   string                   `json:"icon_emoji,omitempty"`
	Attachments []SlackAttachment        `json:"attachments,omitempty"`
	Blocks      []map[string]interface{} `json:"blocks,omitempty"`
}

// SlackAttachment represents Slack message attachment
type SlackAttachment struct {
	Color     string       `json:"color,omitempty"`
	Pretext   string       `json:"pretext,omitempty"`
	Title     string       `json:"title,omitempty"`
	TitleLink string       `json:"title_link,omitempty"`
	Text      string       `json:"text,omitempty"`
	Fields    []SlackField `json:"fields,omitempty"`
	Footer    string       `json:"footer,omitempty"`
	Timestamp int64        `json:"ts,omitempty"`
}

// SlackField represents Slack attachment field
type SlackField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short,omitempty"`
}

// NewNotificationMockServer creates a new notification mock server
func NewNotificationMockServer(config *NotificationServerConfig) *NotificationMockServer {
	if config == nil {
		config = DefaultNotificationConfig()
	}

	nms := &NotificationMockServer{
		config:          config,
		discordStats:    &NotificationStats{},
		slackStats:      &NotificationStats{},
		serverStats:     NewServerStats(),
		webhooks:        make(map[string]*WebhookConfig),
		messageHistory:  make([]*NotificationMessage, 0, config.MessageHistoryLimit),
		rateLimiters:    make(map[string]*RateLimiter),
		failureInjector: NewFailureInjector(config.NetworkFailureRate, 0.001),
	}

	// Initialize rate limiters
	nms.rateLimiters["discord"] = NewRateLimiter(config.DiscordRateLimit, config.DiscordBurstLimit)
	nms.rateLimiters["slack"] = NewRateLimiter(config.SlackRateLimit, config.SlackBurstLimit)

	// Initialize default webhooks
	nms.initializeDefaultWebhooks()

	// Create HTTP server
	mux := http.NewServeMux()

	// Discord webhook endpoints
	mux.HandleFunc("/discord/webhooks/", nms.handleDiscordWebhook)

	// Slack webhook endpoints
	mux.HandleFunc("/slack/webhooks/", nms.handleSlackWebhook)

	// Management endpoints
	mux.HandleFunc("/webhooks", nms.handleWebhookManagement)
	mux.HandleFunc("/stats", nms.handleStats)
	mux.HandleFunc("/messages", nms.handleMessageHistory)

	// Apply middleware
	handler := nms.applyMiddleware(mux)
	nms.server = httptest.NewServer(handler)

	return nms
}

// initializeDefaultWebhooks creates some default webhook configurations for testing
func (nms *NotificationMockServer) initializeDefaultWebhooks() {
	// Discord trading alerts webhook
	discordWebhook := &WebhookConfig{
		ID:           "discord-trading-alerts",
		Type:         "discord",
		URL:          "/discord/webhooks/trading-alerts/test-token",
		IsActive:     true,
		CreatedAt:    time.Now(),
		MessageCount: 0,
		Config: map[string]interface{}{
			"channel_name": "trading-alerts",
			"bot_name":     "Options Bot",
		},
	}
	nms.webhooks[discordWebhook.ID] = discordWebhook

	// Slack notifications webhook
	slackWebhook := &WebhookConfig{
		ID:           "slack-notifications",
		Type:         "slack",
		URL:          "/slack/webhooks/notifications/test-token",
		IsActive:     true,
		CreatedAt:    time.Now(),
		MessageCount: 0,
		Config: map[string]interface{}{
			"channel":  "#trading",
			"username": "Options Bot",
		},
	}
	nms.webhooks[slackWebhook.ID] = slackWebhook
}

// applyMiddleware applies rate limiting, failure injection, and latency simulation
func (nms *NotificationMockServer) applyMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Apply network-level failure injection
		if err := nms.failureInjector.ShouldFail(); err != nil {
			nms.serverStats.RecordRequest(r.URL.Path, 0, true)
			switch err.Type {
			case FailureTypeTimeout:
				time.Sleep(30 * time.Second)
				return
			case FailureTypeServerError:
				http.Error(w, `{"error":"Service temporarily unavailable"}`, http.StatusServiceUnavailable)
				return
			}
		}

		// Set common headers
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Mock-Server", "notification-service")

		handler.ServeHTTP(w, r)
		nms.serverStats.RecordRequest(r.URL.Path, time.Since(start), false)
	})
}

// handleDiscordWebhook handles Discord webhook requests
func (nms *NotificationMockServer) handleDiscordWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	// Apply Discord rate limiting
	if !nms.rateLimiters["discord"].Allow() {
		nms.discordStats.RateLimitHits++
		nms.serverStats.RecordRateLimit()
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(nms.config.DiscordRateLimit))
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("Retry-After", "60") // Discord returns retry-after in seconds
		http.Error(w, `{"message":"You are being rate limited.","retry_after":60}`, http.StatusTooManyRequests)
		return
	}

	// Simulate authentication failure
	if rand.Float64() < nms.config.AuthFailureRate {
		http.Error(w, `{"message":"Invalid webhook token","code":50027}`, http.StatusUnauthorized)
		return
	}

	// Simulate Discord-specific failure
	if rand.Float64() < nms.config.DiscordFailureRate {
		http.Error(w, `{"message":"Internal Server Error","code":0}`, http.StatusInternalServerError)
		return
	}

	// Apply Discord latency
	time.Sleep(nms.config.DiscordLatency)

	// Parse Discord webhook payload
	var payload DiscordWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, `{"message":"Invalid JSON body","code":50109}`, http.StatusBadRequest)
		return
	}

	// Validate Discord payload
	if nms.config.ValidatePayloads {
		if err := nms.validateDiscordPayload(&payload); err != nil {
			http.Error(w, fmt.Sprintf(`{"message":"%s","code":50035}`, err.Error()), http.StatusBadRequest)
			return
		}
	}

	// Record successful message
	msgID := fmt.Sprintf("discord_%d", time.Now().UnixNano())
	responseTime := time.Since(time.Now().Add(-nms.config.DiscordLatency))

	nms.recordMessage(&NotificationMessage{
		ID:           msgID,
		Type:         "discord",
		WebhookID:    nms.extractWebhookID(r.URL.Path),
		Payload:      map[string]interface{}{"content": payload.Content, "embeds": payload.Embeds},
		SentAt:       time.Now(),
		StatusCode:   http.StatusNoContent,
		ResponseTime: responseTime,
	})

	nms.updateDiscordStats(responseTime, true)

	// Set Discord-specific headers
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(nms.config.DiscordRateLimit))
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(nms.rateLimiters["discord"].Remaining()))
	w.Header().Set("X-RateLimit-Reset-After", "60")

	// Discord webhooks return 204 No Content on success
	w.WriteHeader(http.StatusNoContent)
}

// handleSlackWebhook handles Slack webhook requests
func (nms *NotificationMockServer) handleSlackWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	// Apply Slack rate limiting
	if !nms.rateLimiters["slack"].Allow() {
		nms.slackStats.RateLimitHits++
		nms.serverStats.RecordRateLimit()
		w.Header().Set("Retry-After", "60")
		http.Error(w, `{"ok":false,"error":"rate_limited"}`, http.StatusTooManyRequests)
		return
	}

	// Simulate authentication failure
	if rand.Float64() < nms.config.AuthFailureRate {
		http.Error(w, `{"ok":false,"error":"invalid_token"}`, http.StatusUnauthorized)
		return
	}

	// Simulate Slack-specific failure
	if rand.Float64() < nms.config.SlackFailureRate {
		http.Error(w, `{"ok":false,"error":"internal_error"}`, http.StatusInternalServerError)
		return
	}

	// Apply Slack latency
	time.Sleep(nms.config.SlackLatency)

	// Parse Slack webhook payload
	var payload SlackWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, `{"ok":false,"error":"invalid_payload"}`, http.StatusBadRequest)
		return
	}

	// Validate Slack payload
	if nms.config.ValidatePayloads {
		if err := nms.validateSlackPayload(&payload); err != nil {
			http.Error(w, fmt.Sprintf(`{"ok":false,"error":"invalid_payload","details":"%s"}`, err.Error()), http.StatusBadRequest)
			return
		}
	}

	// Record successful message
	msgID := fmt.Sprintf("slack_%d", time.Now().UnixNano())
	responseTime := time.Since(time.Now().Add(-nms.config.SlackLatency))

	nms.recordMessage(&NotificationMessage{
		ID:           msgID,
		Type:         "slack",
		WebhookID:    nms.extractWebhookID(r.URL.Path),
		Payload:      map[string]interface{}{"text": payload.Text, "attachments": payload.Attachments},
		SentAt:       time.Now(),
		StatusCode:   http.StatusOK,
		ResponseTime: responseTime,
	})

	nms.updateSlackStats(responseTime, true)

	// Slack webhooks return 200 OK with "ok" response
	response := map[string]interface{}{
		"ok": true,
	}
	json.NewEncoder(w).Encode(response)
}

// validateDiscordPayload validates Discord webhook payload format
func (nms *NotificationMockServer) validateDiscordPayload(payload *DiscordWebhookPayload) error {
	// Discord requires content or embeds
	if payload.Content == "" && len(payload.Embeds) == 0 {
		return fmt.Errorf("Must provide content, embeds, or attachments")
	}

	// Validate content length (Discord limit: 2000 characters)
	if len(payload.Content) > 2000 {
		return fmt.Errorf("Content exceeds 2000 character limit")
	}

	// Validate embeds
	if len(payload.Embeds) > 10 {
		return fmt.Errorf("Cannot exceed 10 embeds")
	}

	for _, embed := range payload.Embeds {
		if len(embed.Title) > 256 {
			return fmt.Errorf("Embed title exceeds 256 character limit")
		}
		if len(embed.Description) > 4096 {
			return fmt.Errorf("Embed description exceeds 4096 character limit")
		}
		if len(embed.Fields) > 25 {
			return fmt.Errorf("Embed cannot exceed 25 fields")
		}
	}

	return nil
}

// validateSlackPayload validates Slack webhook payload format
func (nms *NotificationMockServer) validateSlackPayload(payload *SlackWebhookPayload) error {
	// Slack requires text, attachments, or blocks
	if payload.Text == "" && len(payload.Attachments) == 0 && len(payload.Blocks) == 0 {
		return fmt.Errorf("Must provide text, attachments, or blocks")
	}

	// Validate text length (Slack limit: 3000 characters for webhooks)
	if len(payload.Text) > 3000 {
		return fmt.Errorf("Text exceeds 3000 character limit")
	}

	// Validate channel format
	if payload.Channel != "" && !strings.HasPrefix(payload.Channel, "#") && !strings.HasPrefix(payload.Channel, "@") {
		return fmt.Errorf("Channel must start with # or @")
	}

	return nil
}

// recordMessage stores a notification message in history
func (nms *NotificationMockServer) recordMessage(message *NotificationMessage) {
	if !nms.config.EnableMessageHistory {
		return
	}

	nms.mu.Lock()
	defer nms.mu.Unlock()

	// Add to history
	nms.messageHistory = append(nms.messageHistory, message)

	// Trim if exceeding limit
	if len(nms.messageHistory) > nms.config.MessageHistoryLimit {
		nms.messageHistory = nms.messageHistory[len(nms.messageHistory)-nms.config.MessageHistoryLimit:]
	}

	// Update webhook stats
	if webhook, exists := nms.webhooks[message.WebhookID]; exists {
		webhook.MessageCount++
		now := time.Now()
		webhook.LastUsed = &now
	}
}

// updateDiscordStats updates Discord notification statistics
func (nms *NotificationMockServer) updateDiscordStats(responseTime time.Duration, success bool) {
	nms.mu.Lock()
	defer nms.mu.Unlock()

	nms.discordStats.TotalMessages++
	if success {
		nms.discordStats.SuccessfulSends++
	} else {
		nms.discordStats.FailedSends++
	}
	nms.discordStats.LastSent = time.Now()

	// Update average latency
	nms.discordStats.TotalLatency += float64(responseTime.Nanoseconds()) / 1e6 // Convert to ms
	nms.discordStats.AverageLatency = nms.discordStats.TotalLatency / float64(nms.discordStats.TotalMessages)
}

// updateSlackStats updates Slack notification statistics
func (nms *NotificationMockServer) updateSlackStats(responseTime time.Duration, success bool) {
	nms.mu.Lock()
	defer nms.mu.Unlock()

	nms.slackStats.TotalMessages++
	if success {
		nms.slackStats.SuccessfulSends++
	} else {
		nms.slackStats.FailedSends++
	}
	nms.slackStats.LastSent = time.Now()

	// Update average latency
	nms.slackStats.TotalLatency += float64(responseTime.Nanoseconds()) / 1e6 // Convert to ms
	nms.slackStats.AverageLatency = nms.slackStats.TotalLatency / float64(nms.slackStats.TotalMessages)
}

// extractWebhookID extracts webhook ID from URL path
func (nms *NotificationMockServer) extractWebhookID(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 4 {
		return parts[3] // Extract webhook ID from path
	}
	return "unknown"
}

// handleWebhookManagement handles webhook configuration endpoints
func (nms *NotificationMockServer) handleWebhookManagement(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		nms.mu.RLock()
		webhooks := make([]*WebhookConfig, 0, len(nms.webhooks))
		for _, webhook := range nms.webhooks {
			webhooks = append(webhooks, webhook)
		}
		nms.mu.RUnlock()

		response := map[string]interface{}{
			"webhooks": webhooks,
		}
		json.NewEncoder(w).Encode(response)

	case http.MethodPost:
		var webhook WebhookConfig
		if err := json.NewDecoder(r.Body).Decode(&webhook); err != nil {
			http.Error(w, `{"error":"Invalid webhook configuration"}`, http.StatusBadRequest)
			return
		}

		webhook.CreatedAt = time.Now()
		webhook.IsActive = true
		webhook.MessageCount = 0

		nms.mu.Lock()
		nms.webhooks[webhook.ID] = &webhook
		nms.mu.Unlock()

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(webhook)

	default:
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

// handleStats returns notification service statistics
func (nms *NotificationMockServer) handleStats(w http.ResponseWriter, r *http.Request) {
	nms.mu.RLock()
	defer nms.mu.RUnlock()

	stats := map[string]interface{}{
		"discord":         nms.discordStats,
		"slack":           nms.slackStats,
		"server":          nms.serverStats.GetStats(),
		"webhooks_count":  len(nms.webhooks),
		"messages_stored": len(nms.messageHistory),
	}

	json.NewEncoder(w).Encode(stats)
}

// handleMessageHistory returns recent notification message history
func (nms *NotificationMockServer) handleMessageHistory(w http.ResponseWriter, r *http.Request) {
	nms.mu.RLock()
	defer nms.mu.RUnlock()

	// Apply filters if provided
	messageType := r.URL.Query().Get("type")
	webhookID := r.URL.Query().Get("webhook_id")
	limitStr := r.URL.Query().Get("limit")

	var filteredMessages []*NotificationMessage
	for _, msg := range nms.messageHistory {
		// Apply type filter
		if messageType != "" && msg.Type != messageType {
			continue
		}

		// Apply webhook filter
		if webhookID != "" && msg.WebhookID != webhookID {
			continue
		}

		filteredMessages = append(filteredMessages, msg)
	}

	// Apply limit
	if limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit < len(filteredMessages) {
			filteredMessages = filteredMessages[len(filteredMessages)-limit:]
		}
	}

	response := map[string]interface{}{
		"messages": filteredMessages,
		"total":    len(filteredMessages),
	}

	json.NewEncoder(w).Encode(response)
}

// URL returns the mock server's URL
func (nms *NotificationMockServer) URL() string {
	return nms.server.URL
}

// Close shuts down the mock server
func (nms *NotificationMockServer) Close() {
	nms.server.Close()
}

// GetStats returns server statistics
func (nms *NotificationMockServer) GetStats() (*NotificationStats, *NotificationStats) {
	nms.mu.RLock()
	defer nms.mu.RUnlock()
	return nms.discordStats, nms.slackStats
}

// GetWebhooks returns all configured webhooks
func (nms *NotificationMockServer) GetWebhooks() map[string]*WebhookConfig {
	nms.mu.RLock()
	defer nms.mu.RUnlock()

	webhooks := make(map[string]*WebhookConfig)
	for id, webhook := range nms.webhooks {
		webhooks[id] = webhook
	}
	return webhooks
}

// GetMessageHistory returns recent notification messages
func (nms *NotificationMockServer) GetMessageHistory(limit int) []*NotificationMessage {
	nms.mu.RLock()
	defer nms.mu.RUnlock()

	if limit <= 0 || limit >= len(nms.messageHistory) {
		return nms.messageHistory
	}

	return nms.messageHistory[len(nms.messageHistory)-limit:]
}
