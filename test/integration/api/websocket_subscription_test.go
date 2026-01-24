package api_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"
)

// WSMessageType represents WebSocket message types
type WSMessageType string

const (
	WSSubscribe     WSMessageType = "subscribe"
	WSUnsubscribe   WSMessageType = "unsubscribe"
	WSData          WSMessageType = "data"
	WSErrorMsg      WSMessageType = "error"
	WSAck           WSMessageType = "ack"
	WSHeartbeat     WSMessageType = "heartbeat"
	WSReconnect     WSMessageType = "reconnect"
)

// WSMessage represents a WebSocket message
type WSMessage struct {
	Type      WSMessageType          `json:"type"`
	Channel   string                 `json:"channel,omitempty"`
	Symbols   []string               `json:"symbols,omitempty"`
	Data      interface{}            `json:"data,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	ID        string                 `json:"id,omitempty"`
	Meta      map[string]interface{} `json:"meta,omitempty"`
}

// Subscription represents an active subscription
type Subscription struct {
	Channel   string
	Symbols   []string
	CreatedAt time.Time
	Active    bool
}

// MockWSClient simulates a WebSocket client for testing
type MockWSClient struct {
	mu            sync.Mutex
	wg            sync.WaitGroup
	connected     bool
	subscriptions map[string]*Subscription
	messageQueue  chan *WSMessage
	errorQueue    chan error
	closed        bool
}

// NewMockWSClient creates a new mock WebSocket client
func NewMockWSClient() *MockWSClient {
	return &MockWSClient{
		subscriptions: make(map[string]*Subscription),
		messageQueue:  make(chan *WSMessage, 100),
		errorQueue:    make(chan error, 10),
	}
}

// Connect simulates connecting to WebSocket server
func (c *MockWSClient) Connect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.connected = true
	return nil
}

// Close closes the connection
func (c *MockWSClient) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}

	c.connected = false
	c.closed = true
	c.mu.Unlock()

	// Wait for pending goroutines before closing channel
	c.wg.Wait()

	// Now safe to close the channel
	close(c.messageQueue)
	return nil
}

// IsConnected returns connection status
func (c *MockWSClient) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connected
}

// Subscribe subscribes to a channel
func (c *MockWSClient) Subscribe(channel string, symbols []string) error {
	c.mu.Lock()

	if !c.connected {
		c.mu.Unlock()
		return &WebSocketError{Code: "NOT_CONNECTED", Message: "client not connected"}
	}

	key := channel + "_" + joinSymbols(symbols)
	c.subscriptions[key] = &Subscription{
		Channel:   channel,
		Symbols:   symbols,
		CreatedAt: time.Now(),
		Active:    true,
	}

	// Capture state before releasing lock to avoid race
	msgQueue := c.messageQueue
	isClosed := c.closed

	// Track goroutine if we're going to spawn one
	if !isClosed {
		c.wg.Add(1)
	}
	c.mu.Unlock()

	// Send acknowledgment safely outside the lock
	if !isClosed {
		go func() {
			defer c.wg.Done()
			defer func() { recover() }() // Catch panic from closed channel
			select {
			case msgQueue <- &WSMessage{
				Type:      WSAck,
				Channel:   channel,
				Symbols:   symbols,
				Timestamp: time.Now(),
				Meta: map[string]interface{}{
					"action": "subscribed",
				},
			}:
			default:
			}
		}()
	}

	return nil
}

// Unsubscribe unsubscribes from a channel
func (c *MockWSClient) Unsubscribe(channel string, symbols []string) error {
	c.mu.Lock()

	if !c.connected {
		c.mu.Unlock()
		return &WebSocketError{Code: "NOT_CONNECTED", Message: "client not connected"}
	}

	key := channel + "_" + joinSymbols(symbols)
	if sub, ok := c.subscriptions[key]; ok {
		sub.Active = false
		delete(c.subscriptions, key)
	}

	// Capture state before releasing lock to avoid race
	msgQueue := c.messageQueue
	isClosed := c.closed

	// Track goroutine if we're going to spawn one
	if !isClosed {
		c.wg.Add(1)
	}
	c.mu.Unlock()

	// Send acknowledgment safely outside the lock
	if !isClosed {
		go func() {
			defer c.wg.Done()
			defer func() { recover() }() // Catch panic from closed channel
			select {
			case msgQueue <- &WSMessage{
				Type:      WSAck,
				Channel:   channel,
				Symbols:   symbols,
				Timestamp: time.Now(),
				Meta: map[string]interface{}{
					"action": "unsubscribed",
				},
			}:
			default:
			}
		}()
	}

	return nil
}

// GetSubscriptions returns active subscriptions
func (c *MockWSClient) GetSubscriptions() []*Subscription {
	c.mu.Lock()
	defer c.mu.Unlock()

	subs := make([]*Subscription, 0, len(c.subscriptions))
	for _, sub := range c.subscriptions {
		if sub.Active {
			subs = append(subs, sub)
		}
	}
	return subs
}

// SendMessage sends a message (for testing)
func (c *MockWSClient) SendMessage(msg *WSMessage) error {
	c.mu.Lock()
	if !c.connected || c.closed {
		c.mu.Unlock()
		return &WebSocketError{Code: "NOT_CONNECTED", Message: "client not connected"}
	}
	msgQueue := c.messageQueue
	c.mu.Unlock()

	// Send outside lock to avoid blocking while holding lock
	select {
	case msgQueue <- msg:
		return nil
	default:
		return &WebSocketError{Code: "QUEUE_FULL", Message: "message queue full"}
	}
}

// ReceiveMessage receives a message (blocking)
func (c *MockWSClient) ReceiveMessage(ctx context.Context) (*WSMessage, error) {
	select {
	case msg, ok := <-c.messageQueue:
		if !ok {
			return nil, &WebSocketError{Code: "CLOSED", Message: "connection closed"}
		}
		return msg, nil
	case err := <-c.errorQueue:
		return nil, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// WebSocketError represents a WebSocket error
type WebSocketError struct {
	Code    string
	Message string
}

func (e *WebSocketError) Error() string {
	return e.Code + ": " + e.Message
}

func joinSymbols(symbols []string) string {
	if len(symbols) == 0 {
		return ""
	}
	result := symbols[0]
	for i := 1; i < len(symbols); i++ {
		result += "," + symbols[i]
	}
	return result
}

// TestWSSubscribeSingleSymbol tests subscribing to a single symbol
func TestWSSubscribeSingleSymbol(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	err := client.Subscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	// Wait for acknowledgment
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	msg, err := client.ReceiveMessage(ctx)
	if err != nil {
		t.Fatalf("failed to receive ack: %v", err)
	}

	if msg.Type != WSAck {
		t.Errorf("expected ack message, got %s", msg.Type)
	}

	if msg.Channel != "quotes" {
		t.Errorf("expected channel 'quotes', got %s", msg.Channel)
	}

	subs := client.GetSubscriptions()
	if len(subs) != 1 {
		t.Errorf("expected 1 subscription, got %d", len(subs))
	}
}

// TestWSSubscribeMultipleSymbols tests subscribing to multiple symbols
func TestWSSubscribeMultipleSymbols(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	symbols := []string{"AAPL", "GOOGL", "MSFT", "TSLA"}
	err := client.Subscribe("quotes", symbols)
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	msg, err := client.ReceiveMessage(ctx)
	if err != nil {
		t.Fatalf("failed to receive ack: %v", err)
	}

	if len(msg.Symbols) != 4 {
		t.Errorf("expected 4 symbols in ack, got %d", len(msg.Symbols))
	}
}

// TestWSSubscribeMultipleChannels tests subscribing to multiple channels
func TestWSSubscribeMultipleChannels(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	channels := []string{"quotes", "trades", "orderbook"}
	for _, channel := range channels {
		err := client.Subscribe(channel, []string{"AAPL"})
		if err != nil {
			t.Fatalf("failed to subscribe to %s: %v", channel, err)
		}
	}

	// Drain acknowledgments
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	for range channels {
		_, err := client.ReceiveMessage(ctx)
		if err != nil {
			t.Fatalf("failed to receive ack: %v", err)
		}
	}

	subs := client.GetSubscriptions()
	if len(subs) != 3 {
		t.Errorf("expected 3 subscriptions, got %d", len(subs))
	}
}

// TestWSUnsubscribe tests unsubscribing from a channel
func TestWSUnsubscribe(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	// Subscribe first
	err := client.Subscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	// Receive subscribe ack
	_, _ = client.ReceiveMessage(ctx)

	// Unsubscribe
	err = client.Unsubscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to unsubscribe: %v", err)
	}

	// Receive unsubscribe ack
	msg, err := client.ReceiveMessage(ctx)
	if err != nil {
		t.Fatalf("failed to receive ack: %v", err)
	}

	if msg.Meta["action"] != "unsubscribed" {
		t.Error("expected unsubscribed action in ack")
	}

	subs := client.GetSubscriptions()
	if len(subs) != 0 {
		t.Errorf("expected 0 subscriptions after unsubscribe, got %d", len(subs))
	}
}

// TestWSUnsubscribePartial tests partial unsubscribe
func TestWSUnsubscribePartial(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	// Subscribe to multiple symbols
	err := client.Subscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	err = client.Subscribe("quotes", []string{"GOOGL"})
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	// Drain subscribe acks
	_, _ = client.ReceiveMessage(ctx)
	_, _ = client.ReceiveMessage(ctx)

	// Unsubscribe from one symbol only
	err = client.Unsubscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to unsubscribe: %v", err)
	}

	// Should still have one subscription
	subs := client.GetSubscriptions()
	if len(subs) != 1 {
		t.Errorf("expected 1 subscription remaining, got %d", len(subs))
	}
}

// TestWSSubscribeWithoutConnect tests subscribing without connection
func TestWSSubscribeWithoutConnect(t *testing.T) {
	client := NewMockWSClient()

	err := client.Subscribe("quotes", []string{"AAPL"})
	if err == nil {
		t.Error("expected error when subscribing without connection")
	}

	wsErr, ok := err.(*WebSocketError)
	if !ok {
		t.Fatalf("expected WebSocketError, got %T", err)
	}

	if wsErr.Code != "NOT_CONNECTED" {
		t.Errorf("expected NOT_CONNECTED error, got %s", wsErr.Code)
	}
}

// TestWSSubscriptionPersistence tests that subscriptions persist
func TestWSSubscriptionPersistence(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	// Subscribe
	err := client.Subscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	// Verify subscription exists
	subs := client.GetSubscriptions()
	if len(subs) != 1 {
		t.Fatalf("expected 1 subscription, got %d", len(subs))
	}

	if subs[0].Channel != "quotes" {
		t.Errorf("expected channel 'quotes', got %s", subs[0].Channel)
	}

	if !subs[0].Active {
		t.Error("expected subscription to be active")
	}

	if subs[0].CreatedAt.IsZero() {
		t.Error("expected subscription to have creation time")
	}
}

// TestWSReceiveDataAfterSubscribe tests receiving data after subscribing
func TestWSReceiveDataAfterSubscribe(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	err := client.Subscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	// Receive ack
	_, _ = client.ReceiveMessage(ctx)

	// Simulate incoming data
	client.SendMessage(&WSMessage{
		Type:    WSData,
		Channel: "quotes",
		Symbols: []string{"AAPL"},
		Data: map[string]interface{}{
			"price":  150.25,
			"volume": 1000000,
		},
		Timestamp: time.Now(),
	})

	// Receive data
	msg, err := client.ReceiveMessage(ctx)
	if err != nil {
		t.Fatalf("failed to receive data: %v", err)
	}

	if msg.Type != WSData {
		t.Errorf("expected data message, got %s", msg.Type)
	}

	if msg.Channel != "quotes" {
		t.Errorf("expected channel 'quotes', got %s", msg.Channel)
	}

	data, ok := msg.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be a map")
	}

	if data["price"] != 150.25 {
		t.Errorf("expected price 150.25, got %v", data["price"])
	}
}

// TestWSConcurrentSubscriptions tests concurrent subscription operations
func TestWSConcurrentSubscriptions(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	var wg sync.WaitGroup
	symbols := []string{"AAPL", "GOOGL", "MSFT", "TSLA", "AMZN", "META", "NVDA", "AMD"}

	for _, symbol := range symbols {
		wg.Add(1)
		go func(s string) {
			defer wg.Done()
			err := client.Subscribe("quotes", []string{s})
			if err != nil {
				t.Errorf("failed to subscribe to %s: %v", s, err)
			}
		}(symbol)
	}

	wg.Wait()

	subs := client.GetSubscriptions()
	if len(subs) != len(symbols) {
		t.Errorf("expected %d subscriptions, got %d", len(symbols), len(subs))
	}
}

// TestWSSubscriptionAckTimeout tests subscription acknowledgment timeout
func TestWSSubscriptionAckTimeout(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	err := client.Subscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	// Create a very short timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()

	// Receive ack (should succeed since our mock sends ack immediately)
	msg, err := client.ReceiveMessage(ctx)
	if err != nil {
		// This is OK if timeout happens first
		if err != context.DeadlineExceeded {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}

	if msg.Type != WSAck {
		t.Errorf("expected ack message, got %s", msg.Type)
	}
}

// TestWSResubscribeAfterUnsubscribe tests resubscribing after unsubscribing
func TestWSResubscribeAfterUnsubscribe(t *testing.T) {
	client := NewMockWSClient()
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	// Subscribe
	err := client.Subscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	// Drain ack
	_, _ = client.ReceiveMessage(ctx)

	// Unsubscribe
	err = client.Unsubscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to unsubscribe: %v", err)
	}

	// Drain ack
	_, _ = client.ReceiveMessage(ctx)

	// Resubscribe
	err = client.Subscribe("quotes", []string{"AAPL"})
	if err != nil {
		t.Fatalf("failed to resubscribe: %v", err)
	}

	subs := client.GetSubscriptions()
	if len(subs) != 1 {
		t.Errorf("expected 1 subscription after resubscribe, got %d", len(subs))
	}
}

// TestWSSubscriptionMessageFormat tests subscription message format
func TestWSSubscriptionMessageFormat(t *testing.T) {
	msg := WSMessage{
		Type:      WSSubscribe,
		Channel:   "quotes",
		Symbols:   []string{"AAPL", "GOOGL"},
		Timestamp: time.Now(),
		ID:        "msg-123",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal message: %v", err)
	}

	var decoded WSMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal message: %v", err)
	}

	if decoded.Type != WSSubscribe {
		t.Errorf("expected type %s, got %s", WSSubscribe, decoded.Type)
	}

	if decoded.Channel != "quotes" {
		t.Errorf("expected channel 'quotes', got %s", decoded.Channel)
	}

	if len(decoded.Symbols) != 2 {
		t.Errorf("expected 2 symbols, got %d", len(decoded.Symbols))
	}

	if decoded.ID != "msg-123" {
		t.Errorf("expected ID 'msg-123', got %s", decoded.ID)
	}
}
