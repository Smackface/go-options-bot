package server

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/options-bot/test/fixtures"
)

// WebSocketMockServer provides a realistic WebSocket mock for real-time market data
type WebSocketMockServer struct {
	server         *httptest.Server
	upgrader       websocket.Upgrader
	clients        map[*WebSocketClient]bool
	marketData     *fixtures.MarketDataFixtures
	config         *WebSocketServerConfig
	mu             sync.RWMutex
	broadcasting   bool
	broadcastTicker *time.Ticker
	stats          *ServerStats
}

// WebSocketServerConfig configures WebSocket server behavior
type WebSocketServerConfig struct {
	// Data publishing
	UpdateInterval      time.Duration
	PriceVolatility     float64
	VolumeVariability   float64

	// Connection management
	MaxConnections      int
	ConnectionTimeout   time.Duration
	HeartbeatInterval   time.Duration

	// Failure simulation
	DropConnectionRate  float64
	MessageDropRate     float64
	LatencyJitter       time.Duration

	// Subscription management
	MaxSubscriptionsPerClient int
}

// DefaultWebSocketConfig returns realistic WebSocket configuration
func DefaultWebSocketConfig() *WebSocketServerConfig {
	return &WebSocketServerConfig{
		UpdateInterval:           100 * time.Millisecond, // 10 updates per second
		PriceVolatility:         0.001,                   // 0.1% price volatility
		VolumeVariability:       0.05,                    // 5% volume variability
		MaxConnections:          100,
		ConnectionTimeout:       30 * time.Second,
		HeartbeatInterval:       30 * time.Second,
		DropConnectionRate:      0.001,                   // 0.1% chance per message
		MessageDropRate:         0.005,                   // 0.5% message drop rate
		LatencyJitter:          10 * time.Millisecond,
		MaxSubscriptionsPerClient: 50,
	}
}

// WebSocketClient represents a connected client
type WebSocketClient struct {
	conn          *websocket.Conn
	subscriptions map[string]bool
	lastPing      time.Time
	sendChan      chan []byte
	closeChan     chan bool
	mu            sync.RWMutex
}

// MarketDataMessage represents a real-time market data message
type MarketDataMessage struct {
	Type      string    `json:"type"`
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Change    float64   `json:"change"`
	Volume    int64     `json:"volume"`
	Timestamp int64     `json:"timestamp"`
	Bid       float64   `json:"bid,omitempty"`
	Ask       float64   `json:"ask,omitempty"`
	Size      int       `json:"size,omitempty"`
}

// SubscriptionMessage represents a subscription request
type SubscriptionMessage struct {
	Type    string   `json:"type"`
	Action  string   `json:"action"` // "subscribe" or "unsubscribe"
	Symbols []string `json:"symbols"`
}

// StatusMessage represents a status or error message
type StatusMessage struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Count   int    `json:"count,omitempty"`
}

// NewWebSocketMockServer creates a new WebSocket mock server
func NewWebSocketMockServer(config *WebSocketServerConfig, marketData *fixtures.MarketDataFixtures) *WebSocketMockServer {
	if config == nil {
		config = DefaultWebSocketConfig()
	}

	ws := &WebSocketMockServer{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for testing
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		clients:    make(map[*WebSocketClient]bool),
		marketData: marketData,
		config:     config,
		stats:      NewServerStats(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", ws.handleWebSocket)
	mux.HandleFunc("/stats", ws.handleStats)

	ws.server = httptest.NewServer(mux)
	ws.startBroadcasting()

	return ws
}

// handleWebSocket handles WebSocket connections
func (ws *WebSocketMockServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	ws.mu.Lock()
	if len(ws.clients) >= ws.config.MaxConnections {
		ws.mu.Unlock()
		http.Error(w, "Too many connections", http.StatusServiceUnavailable)
		return
	}
	ws.mu.Unlock()

	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &WebSocketClient{
		conn:          conn,
		subscriptions: make(map[string]bool),
		lastPing:      time.Now(),
		sendChan:      make(chan []byte, 100),
		closeChan:     make(chan bool),
	}

	ws.mu.Lock()
	ws.clients[client] = true
	ws.mu.Unlock()

	// Send welcome message
	welcome := StatusMessage{
		Type:    "status",
		Status:  "connected",
		Message: "WebSocket connection established",
	}
	client.sendMessage(welcome)

	// Start client handlers
	go ws.handleClientReads(client)
	go ws.handleClientWrites(client)

	// Wait for client to disconnect
	<-client.closeChan

	ws.removeClient(client)
}

// handleClientReads handles incoming messages from a client
func (ws *WebSocketMockServer) handleClientReads(client *WebSocketClient) {
	defer func() {
		client.closeChan <- true
	}()

	client.conn.SetReadDeadline(time.Now().Add(ws.config.ConnectionTimeout))
	client.conn.SetPongHandler(func(string) error {
		client.lastPing = time.Now()
		client.conn.SetReadDeadline(time.Now().Add(ws.config.ConnectionTimeout))
		return nil
	})

	for {
		_, message, err := client.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket read error: %v", err)
			}
			break
		}

		ws.handleClientMessage(client, message)
	}
}

// handleClientWrites handles outgoing messages to a client
func (ws *WebSocketMockServer) handleClientWrites(client *WebSocketClient) {
	ticker := time.NewTicker(ws.config.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case message := <-client.sendChan:
			// Apply latency jitter
			if ws.config.LatencyJitter > 0 {
				jitter := time.Duration(rand.Float64() * float64(ws.config.LatencyJitter))
				time.Sleep(jitter)
			}

			// Simulate message drops
			if rand.Float64() < ws.config.MessageDropRate {
				continue // Drop this message
			}

			client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-client.closeChan:
			return
		}
	}
}

// handleClientMessage processes messages from clients
func (ws *WebSocketMockServer) handleClientMessage(client *WebSocketClient, message []byte) {
	var sub SubscriptionMessage
	if err := json.Unmarshal(message, &sub); err != nil {
		response := StatusMessage{
			Type:    "error",
			Status:  "error",
			Message: "Invalid message format",
		}
		client.sendMessage(response)
		return
	}

	switch sub.Type {
	case "subscribe":
		ws.handleSubscription(client, sub.Symbols, true)
	case "unsubscribe":
		ws.handleSubscription(client, sub.Symbols, false)
	default:
		response := StatusMessage{
			Type:    "error",
			Status:  "error",
			Message: "Unknown message type",
		}
		client.sendMessage(response)
	}
}

// handleSubscription manages symbol subscriptions
func (ws *WebSocketMockServer) handleSubscription(client *WebSocketClient, symbols []string, subscribe bool) {
	client.mu.Lock()
	defer client.mu.Unlock()

	if subscribe {
		// Check subscription limits
		if len(client.subscriptions)+len(symbols) > ws.config.MaxSubscriptionsPerClient {
			response := StatusMessage{
				Type:    "error",
				Status:  "error",
				Message: fmt.Sprintf("Too many subscriptions (max %d)", ws.config.MaxSubscriptionsPerClient),
			}
			client.sendMessage(response)
			return
		}

		for _, symbol := range symbols {
			client.subscriptions[strings.ToUpper(symbol)] = true
		}

		response := StatusMessage{
			Type:    "status",
			Status:  "subscribed",
			Message: fmt.Sprintf("Subscribed to %d symbols", len(symbols)),
			Count:   len(client.subscriptions),
		}
		client.sendMessage(response)

	} else {
		for _, symbol := range symbols {
			delete(client.subscriptions, strings.ToUpper(symbol))
		}

		response := StatusMessage{
			Type:    "status",
			Status:  "unsubscribed",
			Message: fmt.Sprintf("Unsubscribed from %d symbols", len(symbols)),
			Count:   len(client.subscriptions),
		}
		client.sendMessage(response)
	}
}

// sendMessage sends a message to a client
func (client *WebSocketClient) sendMessage(msg interface{}) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	select {
	case client.sendChan <- data:
	default:
		// Channel full, drop message
	}
}

// startBroadcasting starts the market data broadcasting loop
func (ws *WebSocketMockServer) startBroadcasting() {
	if ws.broadcasting {
		return
	}

	ws.broadcasting = true
	ws.broadcastTicker = time.NewTicker(ws.config.UpdateInterval)

	go func() {
		for range ws.broadcastTicker.C {
			ws.broadcastMarketData()

			// Simulate connection drops
			if rand.Float64() < ws.config.DropConnectionRate {
				ws.simulateConnectionDrop()
			}
		}
	}()
}

// broadcastMarketData sends market data updates to subscribed clients
func (ws *WebSocketMockServer) broadcastMarketData() {
	ws.mu.RLock()
	clientCount := len(ws.clients)
	ws.mu.RUnlock()

	if clientCount == 0 {
		return
	}

	// Get all available symbols
	symbols := ws.marketData.GetAllSymbols()
	if len(symbols) == 0 {
		return
	}

	// Select a random symbol to update
	symbol := symbols[rand.Intn(len(symbols))]
	stockData, exists := ws.marketData.GetStockPrice(symbol)
	if !exists {
		return
	}

	// Generate realistic price movement
	priceChange := (rand.Float64() - 0.5) * 2 * ws.config.PriceVolatility
	newPrice := stockData.Price * (1 + priceChange)

	volumeChange := (rand.Float64() - 0.5) * 2 * ws.config.VolumeVariability
	newVolume := int64(float64(stockData.Volume) * (1 + volumeChange))

	// Create market data message
	message := MarketDataMessage{
		Type:      "quote",
		Symbol:    symbol,
		Price:     newPrice,
		Change:    newPrice - stockData.Price,
		Volume:    newVolume,
		Timestamp: time.Now().UnixNano() / int64(time.Millisecond),
	}

	// Broadcast to subscribed clients
	ws.mu.RLock()
	for client := range ws.clients {
		client.mu.RLock()
		subscribed := client.subscriptions[symbol]
		client.mu.RUnlock()

		if subscribed {
			client.sendMessage(message)
		}
	}
	ws.mu.RUnlock()

	ws.stats.RecordRequest("broadcast", 0, false)
}

// simulateConnectionDrop randomly drops a client connection
func (ws *WebSocketMockServer) simulateConnectionDrop() {
	ws.mu.RLock()
	if len(ws.clients) == 0 {
		ws.mu.RUnlock()
		return
	}

	// Convert map to slice to pick random client
	clients := make([]*WebSocketClient, 0, len(ws.clients))
	for client := range ws.clients {
		clients = append(clients, client)
	}
	ws.mu.RUnlock()

	if len(clients) > 0 {
		randomClient := clients[rand.Intn(len(clients))]
		randomClient.conn.Close()
	}
}

// removeClient removes a client from the server
func (ws *WebSocketMockServer) removeClient(client *WebSocketClient) {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	delete(ws.clients, client)
	client.conn.Close()
}

// handleStats returns server statistics
func (ws *WebSocketMockServer) handleStats(w http.ResponseWriter, r *http.Request) {
	ws.mu.RLock()
	clientCount := len(ws.clients)
	totalSubscriptions := 0
	for client := range ws.clients {
		client.mu.RLock()
		totalSubscriptions += len(client.subscriptions)
		client.mu.RUnlock()
	}
	ws.mu.RUnlock()

	stats := map[string]interface{}{
		"connected_clients":    clientCount,
		"total_subscriptions":  totalSubscriptions,
		"broadcasting":         ws.broadcasting,
		"update_interval":      ws.config.UpdateInterval.String(),
		"max_connections":      ws.config.MaxConnections,
		"server_stats":         ws.stats.Summary(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// URL returns the WebSocket server URL
func (ws *WebSocketMockServer) URL() string {
	return strings.Replace(ws.server.URL, "http://", "ws://", 1)
}

// Close shuts down the WebSocket server
func (ws *WebSocketMockServer) Close() {
	if ws.broadcastTicker != nil {
		ws.broadcastTicker.Stop()
	}
	ws.broadcasting = false

	ws.mu.Lock()
	for client := range ws.clients {
		client.conn.Close()
	}
	ws.mu.Unlock()

	ws.server.Close()
}

// GetStats returns server statistics
func (ws *WebSocketMockServer) GetStats() *ServerStats {
	return ws.stats.GetStats()
}

// GetClientCount returns the number of connected clients
func (ws *WebSocketMockServer) GetClientCount() int {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return len(ws.clients)
}

// BroadcastCustomMessage broadcasts a custom message to all clients
func (ws *WebSocketMockServer) BroadcastCustomMessage(message interface{}) {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	for client := range ws.clients {
		client.sendMessage(message)
	}
}