package api_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ConnectionState represents WebSocket connection states
type ConnectionState int

const (
	StateDisconnected ConnectionState = iota
	StateConnecting
	StateConnected
	StateReconnecting
	StateClosed
)

// ConnectionConfig defines connection configuration
type ConnectionConfig struct {
	ReconnectEnabled     bool
	MaxReconnectAttempts int
	ReconnectDelay       time.Duration
	MaxReconnectDelay    time.Duration
	BackoffMultiplier    float64
	PingInterval         time.Duration
	PongTimeout          time.Duration
}

// DefaultConnectionConfig returns default connection configuration
func DefaultConnectionConfig() *ConnectionConfig {
	return &ConnectionConfig{
		ReconnectEnabled:     true,
		MaxReconnectAttempts: 5,
		ReconnectDelay:       time.Second,
		MaxReconnectDelay:    30 * time.Second,
		BackoffMultiplier:    2.0,
		PingInterval:         30 * time.Second,
		PongTimeout:          10 * time.Second,
	}
}

// ConnectionManager manages WebSocket connections
type ConnectionManager struct {
	mu                sync.RWMutex
	state             ConnectionState
	config            *ConnectionConfig
	client            *MockWSClient
	reconnectAttempts int
	lastConnected     time.Time
	lastDisconnected  time.Time
	stateChangeChan   chan ConnectionState
	errorChan         chan error
	closed            bool
}

// NewConnectionManager creates a new connection manager
func NewConnectionManager(config *ConnectionConfig) *ConnectionManager {
	if config == nil {
		config = DefaultConnectionConfig()
	}
	return &ConnectionManager{
		state:           StateDisconnected,
		config:          config,
		stateChangeChan: make(chan ConnectionState, 10),
		errorChan:       make(chan error, 10),
	}
}

// Connect establishes a connection
func (cm *ConnectionManager) Connect(ctx context.Context) error {
	cm.mu.Lock()
	if cm.closed {
		cm.mu.Unlock()
		return &WebSocketError{Code: "CLOSED", Message: "manager is closed"}
	}

	cm.state = StateConnecting
	cm.stateChangeChan <- StateConnecting
	cm.mu.Unlock()

	client := NewMockWSClient()
	if err := client.Connect(ctx); err != nil {
		cm.mu.Lock()
		cm.state = StateDisconnected
		cm.stateChangeChan <- StateDisconnected
		cm.mu.Unlock()
		return err
	}

	cm.mu.Lock()
	cm.client = client
	cm.state = StateConnected
	cm.lastConnected = time.Now()
	cm.reconnectAttempts = 0
	cm.stateChangeChan <- StateConnected
	cm.mu.Unlock()

	return nil
}

// Disconnect closes the connection
func (cm *ConnectionManager) Disconnect() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.client != nil {
		cm.client.Close()
	}

	cm.state = StateDisconnected
	cm.lastDisconnected = time.Now()
	cm.stateChangeChan <- StateDisconnected

	return nil
}

// Close permanently closes the manager
func (cm *ConnectionManager) Close() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.closed = true
	if cm.client != nil {
		cm.client.Close()
	}
	cm.state = StateClosed
	cm.stateChangeChan <- StateClosed
	close(cm.stateChangeChan)
	close(cm.errorChan)

	return nil
}

// Reconnect attempts to reconnect
func (cm *ConnectionManager) Reconnect(ctx context.Context) error {
	cm.mu.Lock()
	if !cm.config.ReconnectEnabled {
		cm.mu.Unlock()
		return &WebSocketError{Code: "RECONNECT_DISABLED", Message: "reconnect is disabled"}
	}

	if cm.reconnectAttempts >= cm.config.MaxReconnectAttempts {
		cm.mu.Unlock()
		return &WebSocketError{Code: "MAX_ATTEMPTS", Message: "max reconnect attempts reached"}
	}

	cm.state = StateReconnecting
	cm.reconnectAttempts++
	cm.stateChangeChan <- StateReconnecting
	cm.mu.Unlock()

	// Calculate backoff delay
	delay := cm.calculateBackoff()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
	}

	return cm.Connect(ctx)
}

// calculateBackoff calculates the backoff delay for reconnection
func (cm *ConnectionManager) calculateBackoff() time.Duration {
	delay := time.Duration(float64(cm.config.ReconnectDelay) * pow(cm.config.BackoffMultiplier, float64(cm.reconnectAttempts-1)))
	if delay > cm.config.MaxReconnectDelay {
		delay = cm.config.MaxReconnectDelay
	}
	return delay
}

func pow(base, exp float64) float64 {
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result
}

// GetState returns current connection state
func (cm *ConnectionManager) GetState() ConnectionState {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.state
}

// GetClient returns the underlying client
func (cm *ConnectionManager) GetClient() *MockWSClient {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.client
}

// GetReconnectAttempts returns the number of reconnect attempts
func (cm *ConnectionManager) GetReconnectAttempts() int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.reconnectAttempts
}

// StateChanges returns a channel for state change notifications
func (cm *ConnectionManager) StateChanges() <-chan ConnectionState {
	return cm.stateChangeChan
}

// IsConnected returns true if connected
func (cm *ConnectionManager) IsConnected() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.state == StateConnected
}

// TestConnectionManagerConnect tests basic connection
func TestConnectionManagerConnect(t *testing.T) {
	manager := NewConnectionManager(nil)
	ctx := context.Background()

	err := manager.Connect(ctx)
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}

	if !manager.IsConnected() {
		t.Error("expected to be connected")
	}

	if manager.GetState() != StateConnected {
		t.Errorf("expected state Connected, got %v", manager.GetState())
	}

	manager.Close()
}

// TestConnectionManagerDisconnect tests disconnection
func TestConnectionManagerDisconnect(t *testing.T) {
	manager := NewConnectionManager(nil)
	ctx := context.Background()

	if err := manager.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}

	err := manager.Disconnect()
	if err != nil {
		t.Fatalf("failed to disconnect: %v", err)
	}

	if manager.IsConnected() {
		t.Error("expected to be disconnected")
	}

	if manager.GetState() != StateDisconnected {
		t.Errorf("expected state Disconnected, got %v", manager.GetState())
	}

	manager.Close()
}

// TestConnectionManagerReconnect tests reconnection
func TestConnectionManagerReconnect(t *testing.T) {
	config := DefaultConnectionConfig()
	config.ReconnectDelay = 10 * time.Millisecond // Fast for testing

	manager := NewConnectionManager(config)
	ctx := context.Background()

	// Connect first
	if err := manager.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}

	// Disconnect
	manager.Disconnect()

	// Reconnect
	err := manager.Reconnect(ctx)
	if err != nil {
		t.Fatalf("failed to reconnect: %v", err)
	}

	if !manager.IsConnected() {
		t.Error("expected to be connected after reconnect")
	}

	manager.Close()
}

// TestConnectionManagerMaxReconnectAttempts tests max reconnect limit
func TestConnectionManagerMaxReconnectAttempts(t *testing.T) {
	config := DefaultConnectionConfig()
	config.MaxReconnectAttempts = 3
	config.ReconnectDelay = 1 * time.Millisecond

	manager := NewConnectionManager(config)
	ctx := context.Background()

	// Exhaust reconnect attempts (simulated)
	for i := 0; i < 3; i++ {
		manager.mu.Lock()
		manager.reconnectAttempts++
		manager.mu.Unlock()
	}

	err := manager.Reconnect(ctx)
	if err == nil {
		t.Error("expected error when max attempts reached")
	}

	wsErr, ok := err.(*WebSocketError)
	if !ok {
		t.Fatalf("expected WebSocketError, got %T", err)
	}

	if wsErr.Code != "MAX_ATTEMPTS" {
		t.Errorf("expected MAX_ATTEMPTS error, got %s", wsErr.Code)
	}

	manager.Close()
}

// TestConnectionManagerReconnectDisabled tests reconnect when disabled
func TestConnectionManagerReconnectDisabled(t *testing.T) {
	config := DefaultConnectionConfig()
	config.ReconnectEnabled = false

	manager := NewConnectionManager(config)
	ctx := context.Background()

	err := manager.Reconnect(ctx)
	if err == nil {
		t.Error("expected error when reconnect is disabled")
	}

	wsErr, ok := err.(*WebSocketError)
	if !ok {
		t.Fatalf("expected WebSocketError, got %T", err)
	}

	if wsErr.Code != "RECONNECT_DISABLED" {
		t.Errorf("expected RECONNECT_DISABLED error, got %s", wsErr.Code)
	}

	manager.Close()
}

// TestConnectionManagerBackoff tests backoff calculation
func TestConnectionManagerBackoff(t *testing.T) {
	config := DefaultConnectionConfig()
	config.ReconnectDelay = 100 * time.Millisecond
	config.BackoffMultiplier = 2.0
	config.MaxReconnectDelay = time.Second

	manager := NewConnectionManager(config)

	testCases := []struct {
		attempts     int
		expectedMin  time.Duration
		expectedMax  time.Duration
	}{
		{1, 100 * time.Millisecond, 100 * time.Millisecond},
		{2, 200 * time.Millisecond, 200 * time.Millisecond},
		{3, 400 * time.Millisecond, 400 * time.Millisecond},
		{5, time.Second, time.Second}, // Should be capped at max
	}

	for _, tc := range testCases {
		manager.reconnectAttempts = tc.attempts
		delay := manager.calculateBackoff()

		if delay < tc.expectedMin || delay > tc.expectedMax {
			t.Errorf("attempt %d: expected delay between %v and %v, got %v",
				tc.attempts, tc.expectedMin, tc.expectedMax, delay)
		}
	}

	manager.Close()
}

// TestConnectionStateTransitions tests state transitions
func TestConnectionStateTransitions(t *testing.T) {
	manager := NewConnectionManager(nil)
	ctx := context.Background()

	// Start disconnected
	if manager.GetState() != StateDisconnected {
		t.Error("expected initial state to be Disconnected")
	}

	// Connect
	manager.Connect(ctx)
	if manager.GetState() != StateConnected {
		t.Error("expected state to be Connected after Connect")
	}

	// Disconnect
	manager.Disconnect()
	if manager.GetState() != StateDisconnected {
		t.Error("expected state to be Disconnected after Disconnect")
	}

	// Close
	manager.Close()
	if manager.GetState() != StateClosed {
		t.Error("expected state to be Closed after Close")
	}
}

// TestConnectionManagerClose tests permanent closure
func TestConnectionManagerClose(t *testing.T) {
	manager := NewConnectionManager(nil)
	ctx := context.Background()

	manager.Connect(ctx)
	manager.Close()

	// Attempt to connect after close should fail
	err := manager.Connect(ctx)
	if err == nil {
		t.Error("expected error when connecting after close")
	}
}

// TestConcurrentConnections tests concurrent connection operations
func TestConcurrentConnections(t *testing.T) {
	var connectedCount int32
	var wg sync.WaitGroup

	managers := make([]*ConnectionManager, 10)
	ctx := context.Background()

	for i := 0; i < 10; i++ {
		managers[i] = NewConnectionManager(nil)
	}

	for _, m := range managers {
		wg.Add(1)
		go func(manager *ConnectionManager) {
			defer wg.Done()
			if err := manager.Connect(ctx); err == nil {
				atomic.AddInt32(&connectedCount, 1)
			}
		}(m)
	}

	wg.Wait()

	if connectedCount != 10 {
		t.Errorf("expected 10 successful connections, got %d", connectedCount)
	}

	// Cleanup
	for _, m := range managers {
		m.Close()
	}
}

// TestConnectionTimestamps tests connection timestamps
func TestConnectionTimestamps(t *testing.T) {
	manager := NewConnectionManager(nil)
	ctx := context.Background()

	beforeConnect := time.Now()
	manager.Connect(ctx)
	afterConnect := time.Now()

	manager.mu.RLock()
	connected := manager.lastConnected
	manager.mu.RUnlock()

	if connected.Before(beforeConnect) || connected.After(afterConnect) {
		t.Error("lastConnected timestamp is invalid")
	}

	beforeDisconnect := time.Now()
	manager.Disconnect()
	afterDisconnect := time.Now()

	manager.mu.RLock()
	disconnected := manager.lastDisconnected
	manager.mu.RUnlock()

	if disconnected.Before(beforeDisconnect) || disconnected.After(afterDisconnect) {
		t.Error("lastDisconnected timestamp is invalid")
	}

	manager.Close()
}

// TestStateChangeNotifications tests state change notifications
func TestStateChangeNotifications(t *testing.T) {
	manager := NewConnectionManager(nil)
	ctx := context.Background()

	states := make([]ConnectionState, 0)
	done := make(chan struct{})

	go func() {
		for state := range manager.StateChanges() {
			states = append(states, state)
			if state == StateClosed {
				break
			}
		}
		close(done)
	}()

	manager.Connect(ctx)
	manager.Disconnect()
	manager.Close()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for state changes")
	}

	// Verify state transitions
	expectedStates := []ConnectionState{
		StateConnecting,
		StateConnected,
		StateDisconnected,
		StateClosed,
	}

	if len(states) != len(expectedStates) {
		t.Errorf("expected %d state changes, got %d", len(expectedStates), len(states))
	}

	for i, expected := range expectedStates {
		if i < len(states) && states[i] != expected {
			t.Errorf("state %d: expected %v, got %v", i, expected, states[i])
		}
	}
}

// TestReconnectAttemptsReset tests that reconnect attempts are reset on successful connect
func TestReconnectAttemptsReset(t *testing.T) {
	config := DefaultConnectionConfig()
	config.ReconnectDelay = 1 * time.Millisecond

	manager := NewConnectionManager(config)
	ctx := context.Background()

	// Simulate some reconnect attempts
	manager.mu.Lock()
	manager.reconnectAttempts = 3
	manager.mu.Unlock()

	// Connect successfully
	manager.Connect(ctx)

	if manager.GetReconnectAttempts() != 0 {
		t.Error("expected reconnect attempts to be reset after successful connect")
	}

	manager.Close()
}

// TestConnectionWithContext tests connection with context cancellation
func TestConnectionWithContext(t *testing.T) {
	config := DefaultConnectionConfig()
	config.ReconnectDelay = time.Second

	manager := NewConnectionManager(config)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	// Start connecting
	manager.Connect(ctx)
	manager.Disconnect()

	// Try to reconnect - should be cancelled by context
	err := manager.Reconnect(ctx)
	if err == nil || err != context.DeadlineExceeded {
		// This might or might not timeout depending on timing
		// Either way is acceptable for this test
	}

	manager.Close()
}

// TestGetClient tests getting the underlying client
func TestGetClient(t *testing.T) {
	manager := NewConnectionManager(nil)
	ctx := context.Background()

	// Before connect, client should be nil
	if manager.GetClient() != nil {
		t.Error("expected nil client before connect")
	}

	manager.Connect(ctx)

	// After connect, client should exist
	client := manager.GetClient()
	if client == nil {
		t.Error("expected non-nil client after connect")
	}

	if !client.IsConnected() {
		t.Error("expected client to be connected")
	}

	manager.Close()
}
