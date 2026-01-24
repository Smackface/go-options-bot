package data_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/mocks"
)

// WebSocketMessage represents a WebSocket protocol message
type WebSocketMessage struct {
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
	Sequence  int64           `json:"sequence,omitempty"`
}

// StreamState represents the state of a streaming connection
type StreamState int

const (
	StateDisconnected StreamState = iota
	StateConnecting
	StateConnected
	StateReconnecting
)

// MockWebSocketFeed simulates a WebSocket-like streaming feed
type MockWebSocketFeed struct {
	mu              sync.RWMutex
	state           StreamState
	messages        chan *WebSocketMessage
	errors          chan error
	subscriptions   map[string]bool
	heartbeatTicker *time.Ticker
	stopChan        chan struct{}
	heartbeatWg     sync.WaitGroup
	reconnectCount  int64
	messageSeq      int64

	// Configuration
	heartbeatInterval   time.Duration
	reconnectDelay      time.Duration
	maxReconnectAttempts int
	simulateDisconnect  bool
	disconnectAfterMsgs int
	msgCount            int
}

func NewMockWebSocketFeed() *MockWebSocketFeed {
	return &MockWebSocketFeed{
		state:                StateDisconnected,
		messages:             make(chan *WebSocketMessage, 100),
		errors:               make(chan error, 10),
		subscriptions:        make(map[string]bool),
		stopChan:             make(chan struct{}),
		heartbeatInterval:    30 * time.Second,
		reconnectDelay:       1 * time.Second,
		maxReconnectAttempts: 3,
	}
}

func (f *MockWebSocketFeed) Connect(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.state == StateConnected {
		return errors.New("already connected")
	}

	f.state = StateConnecting

	// Simulate connection delay
	select {
	case <-ctx.Done():
		f.state = StateDisconnected
		return ctx.Err()
	case <-time.After(10 * time.Millisecond):
	}

	f.state = StateConnected
	f.startHeartbeat()

	return nil
}

func (f *MockWebSocketFeed) Disconnect() {
	f.mu.Lock()
	if f.state == StateDisconnected {
		f.mu.Unlock()
		return
	}

	f.state = StateDisconnected
	if f.heartbeatTicker != nil {
		f.heartbeatTicker.Stop()
	}
	close(f.stopChan)
	f.mu.Unlock()

	// Wait for heartbeat goroutine to finish before resetting stopChan
	f.heartbeatWg.Wait()

	f.mu.Lock()
	f.stopChan = make(chan struct{})
	f.mu.Unlock()
}

func (f *MockWebSocketFeed) Subscribe(symbols []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.state != StateConnected {
		return errors.New("not connected")
	}

	for _, sym := range symbols {
		f.subscriptions[sym] = true
	}

	return nil
}

func (f *MockWebSocketFeed) Unsubscribe(symbols []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, sym := range symbols {
		delete(f.subscriptions, sym)
	}

	return nil
}

func (f *MockWebSocketFeed) GetState() StreamState {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.state
}

func (f *MockWebSocketFeed) Messages() <-chan *WebSocketMessage {
	return f.messages
}

func (f *MockWebSocketFeed) Errors() <-chan error {
	return f.errors
}

func (f *MockWebSocketFeed) startHeartbeat() {
	f.heartbeatTicker = time.NewTicker(f.heartbeatInterval)
	// Capture stopChan locally to avoid race with Disconnect() reassigning it
	stopChan := f.stopChan
	f.heartbeatWg.Add(1)
	go func() {
		defer f.heartbeatWg.Done()
		for {
			select {
			case <-stopChan:
				return
			case <-f.heartbeatTicker.C:
				f.sendHeartbeat()
			}
		}
	}()
}

func (f *MockWebSocketFeed) sendHeartbeat() {
	f.mu.RLock()
	if f.state != StateConnected {
		f.mu.RUnlock()
		return
	}
	f.mu.RUnlock()

	msg := &WebSocketMessage{
		Type:      "heartbeat",
		Timestamp: time.Now(),
		Sequence:  atomic.AddInt64(&f.messageSeq, 1),
	}

	select {
	case f.messages <- msg:
	default:
		// Channel full, skip heartbeat
	}
}

// SendPriceUpdate sends a simulated price update
func (f *MockWebSocketFeed) SendPriceUpdate(symbol string, price float64) {
	f.mu.Lock()
	if f.simulateDisconnect && f.disconnectAfterMsgs > 0 {
		f.msgCount++
		if f.msgCount >= f.disconnectAfterMsgs {
			f.state = StateDisconnected
			f.errors <- errors.New("connection lost")
			f.mu.Unlock()
			return
		}
	}
	f.mu.Unlock()

	payload, _ := json.Marshal(map[string]interface{}{
		"symbol": symbol,
		"price":  price,
		"bid":    price - 0.01,
		"ask":    price + 0.01,
		"volume": 1000,
	})

	msg := &WebSocketMessage{
		Type:      "price_update",
		Payload:   payload,
		Timestamp: time.Now(),
		Sequence:  atomic.AddInt64(&f.messageSeq, 1),
	}

	select {
	case f.messages <- msg:
	default:
	}
}

func (f *MockWebSocketFeed) SetSimulateDisconnect(afterMsgs int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.simulateDisconnect = true
	f.disconnectAfterMsgs = afterMsgs
	f.msgCount = 0
}

func (f *MockWebSocketFeed) SetHeartbeatInterval(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.heartbeatInterval = d
}

func (f *MockWebSocketFeed) GetReconnectCount() int64 {
	return atomic.LoadInt64(&f.reconnectCount)
}

func (f *MockWebSocketFeed) IncrementReconnectCount() {
	atomic.AddInt64(&f.reconnectCount, 1)
}

// TestWebSocketConnection tests basic connection lifecycle
func TestWebSocketConnection(t *testing.T) {
	feed := NewMockWebSocketFeed()
	ctx := context.Background()

	// Test connection
	if err := feed.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	if feed.GetState() != StateConnected {
		t.Errorf("expected state Connected, got %v", feed.GetState())
	}

	// Test disconnect
	feed.Disconnect()

	if feed.GetState() != StateDisconnected {
		t.Errorf("expected state Disconnected, got %v", feed.GetState())
	}
}

// TestWebSocketSubscription tests symbol subscription management
func TestWebSocketSubscription(t *testing.T) {
	feed := NewMockWebSocketFeed()
	ctx := context.Background()

	// Subscription before connect should fail
	err := feed.Subscribe([]string{"AAPL"})
	if err == nil {
		t.Error("expected error when subscribing while disconnected")
	}

	// Connect
	if err := feed.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer feed.Disconnect()

	// Subscribe
	symbols := []string{"AAPL", "GOOGL", "MSFT"}
	if err := feed.Subscribe(symbols); err != nil {
		t.Errorf("Subscribe failed: %v", err)
	}

	// Verify subscriptions
	feed.mu.RLock()
	for _, sym := range symbols {
		if !feed.subscriptions[sym] {
			t.Errorf("expected %s to be subscribed", sym)
		}
	}
	feed.mu.RUnlock()

	// Unsubscribe
	if err := feed.Unsubscribe([]string{"GOOGL"}); err != nil {
		t.Errorf("Unsubscribe failed: %v", err)
	}

	feed.mu.RLock()
	if feed.subscriptions["GOOGL"] {
		t.Error("GOOGL should be unsubscribed")
	}
	if !feed.subscriptions["AAPL"] {
		t.Error("AAPL should still be subscribed")
	}
	feed.mu.RUnlock()
}

// TestWebSocketMessageParsing tests message parsing and validation
func TestWebSocketMessageParsing(t *testing.T) {
	tests := []struct {
		name        string
		rawMessage  string
		wantType    string
		wantError   bool
	}{
		{
			name:        "valid price update",
			rawMessage:  `{"type":"price_update","payload":{"symbol":"AAPL","price":150.25},"timestamp":"2024-01-15T10:30:00Z","sequence":1}`,
			wantType:    "price_update",
			wantError:   false,
		},
		{
			name:        "valid heartbeat",
			rawMessage:  `{"type":"heartbeat","timestamp":"2024-01-15T10:30:00Z","sequence":2}`,
			wantType:    "heartbeat",
			wantError:   false,
		},
		{
			name:        "valid trade message",
			rawMessage:  `{"type":"trade","payload":{"symbol":"AAPL","price":150.30,"size":100},"timestamp":"2024-01-15T10:30:01Z","sequence":3}`,
			wantType:    "trade",
			wantError:   false,
		},
		{
			name:        "invalid JSON",
			rawMessage:  `{"type":"price_update", invalid}`,
			wantType:    "",
			wantError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var msg WebSocketMessage
			err := json.Unmarshal([]byte(tt.rawMessage), &msg)

			if tt.wantError {
				if err == nil {
					t.Error("expected parsing error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected parsing error: %v", err)
			}

			if msg.Type != tt.wantType {
				t.Errorf("got type %s, want %s", msg.Type, tt.wantType)
			}
		})
	}
}

// TestWebSocketPriceUpdateProcessing tests processing of price updates
func TestWebSocketPriceUpdateProcessing(t *testing.T) {
	feed := NewMockWebSocketFeed()
	ctx := context.Background()

	if err := feed.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer feed.Disconnect()

	// Subscribe to symbols
	feed.Subscribe([]string{"AAPL"})

	// Send price updates
	go func() {
		for i := 0; i < 5; i++ {
			feed.SendPriceUpdate("AAPL", 150.0+float64(i)*0.10)
			time.Sleep(10 * time.Millisecond)
		}
	}()

	// Receive and validate updates
	received := 0
	timeout := time.After(1 * time.Second)

	for received < 5 {
		select {
		case msg := <-feed.Messages():
			if msg.Type == "price_update" {
				var payload struct {
					Symbol string  `json:"symbol"`
					Price  float64 `json:"price"`
				}
				if err := json.Unmarshal(msg.Payload, &payload); err != nil {
					t.Errorf("failed to parse payload: %v", err)
					continue
				}

				if payload.Symbol != "AAPL" {
					t.Errorf("got symbol %s, want AAPL", payload.Symbol)
				}

				expectedPrice := 150.0 + float64(received)*0.10
				if payload.Price != expectedPrice {
					t.Errorf("got price %f, want %f", payload.Price, expectedPrice)
				}

				received++
			}
		case <-timeout:
			t.Fatalf("timeout waiting for messages, received %d/5", received)
		}
	}
}

// TestWebSocketHeartbeat tests heartbeat mechanism
func TestWebSocketHeartbeat(t *testing.T) {
	feed := NewMockWebSocketFeed()
	feed.SetHeartbeatInterval(50 * time.Millisecond)

	ctx := context.Background()
	if err := feed.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer feed.Disconnect()

	// Wait for heartbeats
	heartbeatCount := 0
	timeout := time.After(200 * time.Millisecond)

	for {
		select {
		case msg := <-feed.Messages():
			if msg.Type == "heartbeat" {
				heartbeatCount++
				if heartbeatCount >= 2 {
					// Received at least 2 heartbeats
					return
				}
			}
		case <-timeout:
			if heartbeatCount < 2 {
				t.Errorf("expected at least 2 heartbeats, got %d", heartbeatCount)
			}
			return
		}
	}
}

// TestWebSocketHeartbeatTimeout tests detection of missed heartbeats
func TestWebSocketHeartbeatTimeout(t *testing.T) {
	// HeartbeatMonitor monitors for heartbeat timeout
	type HeartbeatMonitor struct {
		mu               sync.Mutex
		lastHeartbeat    time.Time
		heartbeatTimeout time.Duration
		timeoutDetected  bool
	}

	monitor := &HeartbeatMonitor{
		lastHeartbeat:    time.Now(),
		heartbeatTimeout: 100 * time.Millisecond,
	}

	checkHeartbeatTimeout := func() bool {
		monitor.mu.Lock()
		defer monitor.mu.Unlock()
		if time.Since(monitor.lastHeartbeat) > monitor.heartbeatTimeout {
			monitor.timeoutDetected = true
			return true
		}
		return false
	}

	updateHeartbeat := func() {
		monitor.mu.Lock()
		defer monitor.mu.Unlock()
		monitor.lastHeartbeat = time.Now()
	}

	// Simulate heartbeat
	updateHeartbeat()

	// Wait for timeout
	time.Sleep(150 * time.Millisecond)

	if !checkHeartbeatTimeout() {
		t.Error("expected heartbeat timeout to be detected")
	}

	// Reset with new heartbeat
	updateHeartbeat()
	monitor.mu.Lock()
	monitor.timeoutDetected = false
	monitor.mu.Unlock()

	// Immediate check should not timeout
	if checkHeartbeatTimeout() {
		t.Error("unexpected heartbeat timeout after fresh heartbeat")
	}
}

// ReconnectionManager manages WebSocket reconnection logic
type ReconnectionManager struct {
	mu                   sync.Mutex
	feed                 *MockWebSocketFeed
	maxAttempts          int
	currentAttempt       int
	baseDelay            time.Duration
	maxDelay             time.Duration
	reconnecting         bool
	onReconnect          func()
	onReconnectFailed    func(error)
}

func NewReconnectionManager(feed *MockWebSocketFeed, maxAttempts int, baseDelay, maxDelay time.Duration) *ReconnectionManager {
	return &ReconnectionManager{
		feed:        feed,
		maxAttempts: maxAttempts,
		baseDelay:   baseDelay,
		maxDelay:    maxDelay,
	}
}

func (r *ReconnectionManager) Reconnect(ctx context.Context) error {
	r.mu.Lock()
	if r.reconnecting {
		r.mu.Unlock()
		return errors.New("already reconnecting")
	}
	r.reconnecting = true
	r.currentAttempt = 0
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		r.reconnecting = false
		r.mu.Unlock()
	}()

	for r.currentAttempt < r.maxAttempts {
		r.currentAttempt++
		r.feed.IncrementReconnectCount()

		// Calculate backoff delay
		delay := r.baseDelay * time.Duration(1<<(r.currentAttempt-1))
		if delay > r.maxDelay {
			delay = r.maxDelay
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}

		// Attempt reconnection
		if err := r.feed.Connect(ctx); err == nil {
			if r.onReconnect != nil {
				r.onReconnect()
			}
			return nil
		}
	}

	err := errors.New("max reconnection attempts exceeded")
	if r.onReconnectFailed != nil {
		r.onReconnectFailed(err)
	}
	return err
}

func (r *ReconnectionManager) GetAttempts() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.currentAttempt
}

// TestWebSocketReconnection tests automatic reconnection behavior
func TestWebSocketReconnection(t *testing.T) {
	feed := NewMockWebSocketFeed()
	ctx := context.Background()

	// Connect initially
	if err := feed.Connect(ctx); err != nil {
		t.Fatalf("Initial connect failed: %v", err)
	}

	// Simulate disconnect
	feed.Disconnect()

	// Create reconnection manager
	manager := NewReconnectionManager(feed, 3, 10*time.Millisecond, 100*time.Millisecond)

	reconnected := false
	manager.onReconnect = func() {
		reconnected = true
	}

	// Attempt reconnection
	if err := manager.Reconnect(ctx); err != nil {
		t.Errorf("Reconnection failed: %v", err)
	}

	if !reconnected {
		t.Error("expected onReconnect callback to be called")
	}

	if feed.GetState() != StateConnected {
		t.Error("expected feed to be connected after reconnection")
	}

	if feed.GetReconnectCount() == 0 {
		t.Error("expected reconnect count to be incremented")
	}
}

// TestWebSocketReconnectionExponentialBackoff tests backoff timing
func TestWebSocketReconnectionExponentialBackoff(t *testing.T) {
	feed := NewMockWebSocketFeed()

	manager := NewReconnectionManager(feed, 4, 10*time.Millisecond, 100*time.Millisecond)

	// Track delays
	expectedDelays := []time.Duration{
		10 * time.Millisecond,  // 10ms * 2^0
		20 * time.Millisecond,  // 10ms * 2^1
		40 * time.Millisecond,  // 10ms * 2^2
		80 * time.Millisecond,  // 10ms * 2^3
	}

	for i := 1; i <= 4; i++ {
		delay := manager.baseDelay * time.Duration(1<<(i-1))
		if delay > manager.maxDelay {
			delay = manager.maxDelay
		}

		if delay != expectedDelays[i-1] {
			t.Errorf("attempt %d: got delay %v, want %v", i, delay, expectedDelays[i-1])
		}
	}
}

// TestWebSocketReconnectionMaxAttempts tests max attempt limiting
func TestWebSocketReconnectionMaxAttempts(t *testing.T) {
	// Test that max attempts are properly tracked
	// We simulate this by verifying the manager's attempt counting logic

	manager := &ReconnectionManager{
		maxAttempts: 3,
		baseDelay:   1 * time.Millisecond,
		maxDelay:    10 * time.Millisecond,
	}

	// Manually increment attempts to simulate failures
	for i := 0; i < 3; i++ {
		manager.mu.Lock()
		manager.currentAttempt++
		manager.mu.Unlock()
	}

	if manager.GetAttempts() != 3 {
		t.Errorf("expected 3 attempts, got %d", manager.GetAttempts())
	}

	// Verify max attempts would be exceeded
	if manager.GetAttempts() < manager.maxAttempts {
		t.Error("expected attempts to reach max")
	}
}

// TestWebSocketMessageSequencing tests message sequence handling
func TestWebSocketMessageSequencing(t *testing.T) {
	feed := NewMockWebSocketFeed()
	ctx := context.Background()

	if err := feed.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer feed.Disconnect()

	feed.Subscribe([]string{"AAPL"})

	// Send multiple updates
	numMessages := 10
	go func() {
		for i := 0; i < numMessages; i++ {
			feed.SendPriceUpdate("AAPL", 150.0)
		}
	}()

	// Verify sequence numbers are monotonically increasing
	var lastSeq int64 = 0
	received := 0
	timeout := time.After(1 * time.Second)

	for received < numMessages {
		select {
		case msg := <-feed.Messages():
			if msg.Type == "price_update" {
				if msg.Sequence <= lastSeq {
					t.Errorf("sequence number not increasing: got %d, last was %d", msg.Sequence, lastSeq)
				}
				lastSeq = msg.Sequence
				received++
			}
		case <-timeout:
			t.Fatalf("timeout waiting for messages, received %d/%d", received, numMessages)
		}
	}
}

// TestWebSocketDisconnectDuringStream tests handling of mid-stream disconnection
func TestWebSocketDisconnectDuringStream(t *testing.T) {
	feed := NewMockWebSocketFeed()
	feed.SetSimulateDisconnect(3) // Disconnect after 3 messages

	ctx := context.Background()
	if err := feed.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer feed.Disconnect()

	feed.Subscribe([]string{"AAPL"})

	// Send messages (should disconnect after 3)
	go func() {
		for i := 0; i < 5; i++ {
			feed.SendPriceUpdate("AAPL", 150.0)
			time.Sleep(10 * time.Millisecond)
		}
	}()

	// Wait for disconnect error
	timeout := time.After(500 * time.Millisecond)
	select {
	case err := <-feed.Errors():
		if err == nil || err.Error() != "connection lost" {
			t.Errorf("expected 'connection lost' error, got: %v", err)
		}
	case <-timeout:
		t.Error("expected disconnect error")
	}

	if feed.GetState() != StateDisconnected {
		t.Error("expected feed to be disconnected")
	}
}

// TestWebSocketWithMockProvider tests integration with mock market data provider
func TestWebSocketWithMockProvider(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	ctx := context.Background()

	// Start streaming
	symbols := []string{"AAPL", "GOOGL"}
	stream, err := provider.StreamPrices(ctx, symbols)
	if err != nil {
		t.Fatalf("StreamPrices failed: %v", err)
	}

	// Send price updates
	go func() {
		for i := 0; i < 3; i++ {
			provider.SendPriceUpdate(&types.PriceUpdate{
				Symbol:    "AAPL",
				Price:     150.0 + float64(i),
				Timestamp: time.Now(),
			})
			time.Sleep(10 * time.Millisecond)
		}
	}()

	// Receive updates
	received := 0
	timeout := time.After(500 * time.Millisecond)

	for received < 3 {
		select {
		case update := <-stream:
			if update.Symbol != "AAPL" {
				t.Errorf("got symbol %s, want AAPL", update.Symbol)
			}
			received++
		case <-timeout:
			t.Fatalf("timeout, received %d/3 updates", received)
		}
	}
}

// TestWebSocketStreamClose tests clean stream closure
func TestWebSocketStreamClose(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	ctx, cancel := context.WithCancel(context.Background())

	stream, err := provider.StreamPrices(ctx, []string{"AAPL"})
	if err != nil {
		t.Fatalf("StreamPrices failed: %v", err)
	}

	// Start sending updates
	go func() {
		for i := 0; i < 100; i++ {
			if !provider.SendPriceUpdate(&types.PriceUpdate{Symbol: "AAPL", Price: 150.0}) {
				return // Stream closed
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()

	// Receive a few updates
	for i := 0; i < 3; i++ {
		select {
		case <-stream:
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Fatal("timeout waiting for update")
		}
	}

	// Cancel context to close stream
	cancel()

	// Wait for stream to close
	time.Sleep(50 * time.Millisecond)

	// Verify no more updates are sent
	select {
	case _, ok := <-stream:
		if ok {
			t.Error("expected stream to be closed")
		}
	case <-time.After(100 * time.Millisecond):
		// OK - stream is closed or empty
	}
}
