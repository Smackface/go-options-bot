package recovery

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
	"github.com/options-bot/test/mocks"
)

// =============================================================================
// Network Failure Simulation Types
// =============================================================================

var (
	ErrConnectionLost    = errors.New("connection lost")
	ErrConnectionRefused = errors.New("connection refused")
	ErrNetworkTimeout    = errors.New("network timeout")
	ErrPartialRead       = errors.New("partial read")
)

// ConnectionState represents the state of a network connection
type ConnectionState int

const (
	StateConnected ConnectionState = iota
	StateDisconnected
	StateReconnecting
	StateFailed
)

// NetworkSimulator simulates network behavior for testing
type NetworkSimulator struct {
	mu              sync.RWMutex
	state           ConnectionState
	failureCount    int
	reconnectCount  int
	maxReconnects   int
	reconnectDelay  time.Duration
	failAfter       int // Fail after N successful calls
	callCount       int
	lastError       error
	onReconnect     func()
	onDisconnect    func()
}

// NewNetworkSimulator creates a new network simulator
func NewNetworkSimulator() *NetworkSimulator {
	return &NetworkSimulator{
		state:          StateConnected,
		maxReconnects:  3,
		reconnectDelay: 10 * time.Millisecond,
	}
}

// SetState sets the connection state
func (ns *NetworkSimulator) SetState(state ConnectionState) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.state = state
}

// GetState gets the current connection state
func (ns *NetworkSimulator) GetState() ConnectionState {
	ns.mu.RLock()
	defer ns.mu.RUnlock()
	return ns.state
}

// SimulateFailure simulates a network failure
func (ns *NetworkSimulator) SimulateFailure(err error) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.state = StateDisconnected
	ns.lastError = err
	ns.failureCount++
	if ns.onDisconnect != nil {
		ns.onDisconnect()
	}
}

// AttemptReconnect attempts to reconnect
func (ns *NetworkSimulator) AttemptReconnect() bool {
	ns.mu.Lock()
	defer ns.mu.Unlock()

	if ns.reconnectCount >= ns.maxReconnects {
		ns.state = StateFailed
		return false
	}

	ns.state = StateReconnecting
	ns.reconnectCount++

	// Simulate reconnection delay
	time.Sleep(ns.reconnectDelay)

	ns.state = StateConnected
	if ns.onReconnect != nil {
		ns.onReconnect()
	}
	return true
}

// CanOperate checks if operations can proceed
func (ns *NetworkSimulator) CanOperate() error {
	ns.mu.Lock()
	defer ns.mu.Unlock()

	ns.callCount++
	if ns.failAfter > 0 && ns.callCount >= ns.failAfter {
		ns.state = StateDisconnected
		return ErrConnectionLost
	}

	switch ns.state {
	case StateConnected:
		return nil
	case StateDisconnected:
		return ErrConnectionLost
	case StateReconnecting:
		return ErrConnectionRefused
	case StateFailed:
		return ns.lastError
	default:
		return nil
	}
}

// Reset resets the simulator
func (ns *NetworkSimulator) Reset() {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.state = StateConnected
	ns.failureCount = 0
	ns.reconnectCount = 0
	ns.callCount = 0
	ns.lastError = nil
}

// GetStats returns failure statistics
func (ns *NetworkSimulator) GetStats() (failures, reconnects int) {
	ns.mu.RLock()
	defer ns.mu.RUnlock()
	return ns.failureCount, ns.reconnectCount
}

// =============================================================================
// Reconnection Handler
// =============================================================================

// ReconnectionHandler manages connection recovery
type ReconnectionHandler struct {
	mu              sync.Mutex
	network         *NetworkSimulator
	maxAttempts     int
	baseDelay       time.Duration
	maxDelay        time.Duration
	currentAttempts int
	isRecovering    bool
	onRecovered     func()
}

// NewReconnectionHandler creates a new reconnection handler
func NewReconnectionHandler(network *NetworkSimulator) *ReconnectionHandler {
	return &ReconnectionHandler{
		network:     network,
		maxAttempts: 5,
		baseDelay:   10 * time.Millisecond,
		maxDelay:    100 * time.Millisecond,
	}
}

// HandleDisconnection handles a disconnection with exponential backoff
func (rh *ReconnectionHandler) HandleDisconnection(ctx context.Context) error {
	rh.mu.Lock()
	if rh.isRecovering {
		rh.mu.Unlock()
		return errors.New("already recovering")
	}
	rh.isRecovering = true
	rh.currentAttempts = 0
	rh.mu.Unlock()

	defer func() {
		rh.mu.Lock()
		rh.isRecovering = false
		rh.mu.Unlock()
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		rh.mu.Lock()
		rh.currentAttempts++
		attempt := rh.currentAttempts
		rh.mu.Unlock()

		if attempt > rh.maxAttempts {
			return errors.New("max reconnection attempts exceeded")
		}

		if rh.network.AttemptReconnect() {
			if rh.onRecovered != nil {
				rh.onRecovered()
			}
			return nil
		}

		// Exponential backoff
		delay := rh.baseDelay * time.Duration(1<<uint(attempt-1))
		if delay > rh.maxDelay {
			delay = rh.maxDelay
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}

// =============================================================================
// Network Failure Tests
// =============================================================================

// TestConnectionLossAndReconnection tests handling of connection loss and reconnection
func TestConnectionLossAndReconnection(t *testing.T) {
	network := NewNetworkSimulator()
	handler := NewReconnectionHandler(network)

	reconnected := make(chan struct{})
	handler.onRecovered = func() {
		close(reconnected)
	}

	// Simulate connection loss
	network.SimulateFailure(ErrConnectionLost)

	// Verify disconnected state
	assert.Equal(t, StateDisconnected, network.GetState())
	err := network.CanOperate()
	assert.ErrorIs(t, err, ErrConnectionLost)

	// Handle reconnection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		err := handler.HandleDisconnection(ctx)
		assert.NoError(t, err)
	}()

	// Wait for reconnection
	select {
	case <-reconnected:
		// Success
	case <-time.After(2 * time.Second):
		t.Fatal("Reconnection timed out")
	}

	// Verify reconnected
	assert.Equal(t, StateConnected, network.GetState())
	err = network.CanOperate()
	assert.NoError(t, err)
}

// TestMultipleReconnectionAttempts tests multiple reconnection attempts with backoff
func TestMultipleReconnectionAttempts(t *testing.T) {
	network := NewNetworkSimulator()
	network.maxReconnects = 3

	handler := NewReconnectionHandler(network)
	handler.maxAttempts = 5
	handler.baseDelay = 5 * time.Millisecond

	// Simulate persistent failure (exhaust reconnects)
	for i := 0; i < 3; i++ {
		network.SimulateFailure(ErrConnectionLost)
		network.AttemptReconnect()
	}

	failures, reconnects := network.GetStats()
	assert.Equal(t, 3, failures)
	assert.Equal(t, 3, reconnects)
}

// TestReconnectionTimeout tests reconnection timeout handling
func TestReconnectionTimeout(t *testing.T) {
	network := NewNetworkSimulator()
	network.maxReconnects = 0 // Will fail immediately
	network.reconnectDelay = 100 * time.Millisecond

	handler := NewReconnectionHandler(network)
	handler.baseDelay = 5 * time.Millisecond
	handler.maxDelay = 10 * time.Millisecond

	network.SimulateFailure(ErrConnectionLost)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	err := handler.HandleDisconnection(ctx)
	assert.Error(t, err)
	// Should either timeout or exceed max attempts
}

// TestPartialMessageRecovery tests handling of partial messages during network issues
func TestPartialMessageRecovery(t *testing.T) {
	gen := fixtures.NewGenerator(42)

	// Create a message buffer that simulates partial delivery
	type Message struct {
		ID        string
		Data      []byte
		Complete  bool
		Timestamp time.Time
	}

	messageBuffer := make(map[string]*Message)
	var mu sync.Mutex

	// Simulate receiving partial message
	partialData := []byte(`{"symbol": "AAPL", "price":`)
	messageID := "msg_001"

	mu.Lock()
	messageBuffer[messageID] = &Message{
		ID:        messageID,
		Data:      partialData,
		Complete:  false,
		Timestamp: time.Now(),
	}
	mu.Unlock()

	// Verify partial message is tracked
	mu.Lock()
	msg := messageBuffer[messageID]
	mu.Unlock()

	assert.False(t, msg.Complete)
	assert.Len(t, msg.Data, len(partialData))

	// Simulate completing the message
	completeData := []byte(`{"symbol": "AAPL", "price": 175.50}`)
	mu.Lock()
	messageBuffer[messageID] = &Message{
		ID:        messageID,
		Data:      completeData,
		Complete:  true,
		Timestamp: time.Now(),
	}
	mu.Unlock()

	// Verify complete message
	mu.Lock()
	msg = messageBuffer[messageID]
	mu.Unlock()

	assert.True(t, msg.Complete)

	// Parse the complete message
	var priceData struct {
		Symbol string  `json:"symbol"`
		Price  float64 `json:"price"`
	}
	err := json.Unmarshal(msg.Data, &priceData)
	require.NoError(t, err)
	assert.Equal(t, "AAPL", priceData.Symbol)
	assert.Equal(t, 175.50, priceData.Price)

	// Test trade generation continues after recovery
	trade := gen.NewTradeBuilder().Build()
	assert.NotEmpty(t, trade.ID)
}

// TestTimeoutBehavior tests various timeout scenarios
func TestTimeoutBehavior(t *testing.T) {
	t.Run("ContextTimeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		// Simulate slow operation
		done := make(chan struct{})
		go func() {
			time.Sleep(200 * time.Millisecond)
			close(done)
		}()

		select {
		case <-ctx.Done():
			assert.ErrorIs(t, ctx.Err(), context.DeadlineExceeded)
		case <-done:
			t.Error("Should have timed out")
		}
	})

	t.Run("OperationTimeout", func(t *testing.T) {
		provider := mocks.NewMockMarketDataProvider(
			mocks.WithResponseDelay(200 * time.Millisecond),
		)

		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		_, err := provider.GetStockPrice(ctx, "AAPL")
		assert.Error(t, err)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("ReadTimeout", func(t *testing.T) {
		network := NewNetworkSimulator()

		// Simulate timeout after some calls
		network.failAfter = 3

		// First two calls should succeed
		for i := 0; i < 2; i++ {
			err := network.CanOperate()
			assert.NoError(t, err, "Call %d should succeed", i+1)
		}

		// Third call should fail
		err := network.CanOperate()
		assert.Error(t, err)
	})
}

// TestConnectionPoolExhaustion tests behavior when connection pool is exhausted
func TestConnectionPoolExhaustion(t *testing.T) {
	poolSize := 5
	activeConnections := int32(0)

	// Simulate connection pool
	acquire := func() bool {
		current := atomic.LoadInt32(&activeConnections)
		if current >= int32(poolSize) {
			return false
		}
		atomic.AddInt32(&activeConnections, 1)
		return true
	}

	release := func() {
		atomic.AddInt32(&activeConnections, -1)
	}

	// Exhaust the pool
	for i := 0; i < poolSize; i++ {
		ok := acquire()
		assert.True(t, ok, "Should acquire connection %d", i+1)
	}

	// Next acquisition should fail
	ok := acquire()
	assert.False(t, ok, "Pool should be exhausted")

	// Release one
	release()

	// Should be able to acquire again
	ok = acquire()
	assert.True(t, ok, "Should acquire after release")
}

// TestGracefulDegradation tests graceful degradation under network issues
func TestGracefulDegradation(t *testing.T) {
	gen := fixtures.NewGenerator(42)

	// Create provider with deterministic failure pattern (fail every 3rd request)
	provider := mocks.NewMockMarketDataProvider(
		mocks.WithDeterministicFailures(
			[]bool{false, false, true}, // 2 success, 1 failure pattern
			ErrConnectionLost,
		),
	)

	// Set up some data
	stockPrice := &types.StockPrice{
		Symbol:        "AAPL",
		Price:         175.0,
		Change:        2.5,
		ChangePercent: 1.45,
		Volume:        50000000,
		Timestamp:     time.Now(),
	}
	provider.SetStockPrice("AAPL", stockPrice)

	ctx := context.Background()
	successCount := 0
	failCount := 0

	// Make multiple requests
	for i := 0; i < 21; i++ {
		_, err := provider.GetStockPrice(ctx, "AAPL")
		if err != nil {
			failCount++
		} else {
			successCount++
		}
	}

	// Should have some successes and some failures (2:1 ratio)
	assert.Greater(t, successCount, 0, "Should have some successful requests")
	assert.Greater(t, failCount, 0, "Should have some failures")
	t.Logf("Success: %d, Failures: %d", successCount, failCount)

	// Test that we can still generate trades during degraded operation
	trade := gen.NewTradeBuilder().Build()
	assert.NotEmpty(t, trade.ID)
}

// TestRetryWithExponentialBackoff tests retry mechanism with exponential backoff
func TestRetryWithExponentialBackoff(t *testing.T) {
	attempts := 0
	maxAttempts := 5
	baseDelay := 10 * time.Millisecond

	operation := func() error {
		attempts++
		if attempts < 3 {
			return ErrConnectionLost
		}
		return nil
	}

	// Retry with backoff
	var lastErr error
	for i := 0; i < maxAttempts; i++ {
		if err := operation(); err != nil {
			lastErr = err
			delay := baseDelay * time.Duration(1<<uint(i))
			if delay > 100*time.Millisecond {
				delay = 100 * time.Millisecond
			}
			time.Sleep(delay)
			continue
		}
		lastErr = nil
		break
	}

	assert.NoError(t, lastErr, "Should eventually succeed")
	assert.Equal(t, 3, attempts, "Should have taken 3 attempts")
}

// TestStreamReconnection tests WebSocket/stream reconnection
func TestStreamReconnection(t *testing.T) {
	provider := mocks.NewMockMarketDataProvider()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Start stream
	symbols := []string{"AAPL", "GOOGL", "TSLA"}
	priceChan, err := provider.StreamPrices(ctx, symbols)
	require.NoError(t, err)
	require.NotNil(t, priceChan)

	// Send some updates
	updates := []string{"AAPL", "GOOGL", "TSLA"}
	for _, sym := range updates {
		update := &types.PriceUpdate{
			Symbol:    sym,
			Price:     100.0 + float64(len(sym)),
			Timestamp: time.Now(),
		}
		sent := provider.SendPriceUpdate(update)
		assert.True(t, sent, "Should send update for %s", sym)
	}

	// Receive updates
	received := 0
	timeout := time.After(500 * time.Millisecond)
receiveLoop:
	for {
		select {
		case update := <-priceChan:
			if update == nil {
				break receiveLoop
			}
			received++
			if received >= len(updates) {
				break receiveLoop
			}
		case <-timeout:
			break receiveLoop
		}
	}

	assert.Equal(t, len(updates), received, "Should receive all updates")

	// Close and verify
	provider.CloseStream()
}

// TestHeartbeatMissDetection tests detection of missed heartbeats
func TestHeartbeatMissDetection(t *testing.T) {
	heartbeatInterval := 50 * time.Millisecond
	missThreshold := 3

	lastHeartbeat := time.Now()
	missedCount := 0
	var mu sync.Mutex

	// Heartbeat checker
	checkHeartbeat := func() bool {
		mu.Lock()
		defer mu.Unlock()
		if time.Since(lastHeartbeat) > heartbeatInterval*2 {
			missedCount++
			return missedCount >= missThreshold
		}
		missedCount = 0
		return false
	}

	// Simulate normal heartbeats
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	// Start heartbeat sender
	heartbeatDone := make(chan struct{})
	go func() {
		defer close(heartbeatDone)
		ticker := time.NewTicker(heartbeatInterval)
		defer ticker.Stop()

		for i := 0; i < 3; i++ {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				mu.Lock()
				lastHeartbeat = time.Now()
				mu.Unlock()
			}
		}
		// Stop sending heartbeats to simulate failure
	}()

	// Monitor heartbeats
	monitorTicker := time.NewTicker(heartbeatInterval)
	defer monitorTicker.Stop()

	connectionLost := false
	for !connectionLost {
		select {
		case <-ctx.Done():
			return
		case <-monitorTicker.C:
			if checkHeartbeat() {
				connectionLost = true
			}
		}
	}

	assert.True(t, connectionLost, "Should detect connection loss")
	mu.Lock()
	assert.GreaterOrEqual(t, missedCount, missThreshold)
	mu.Unlock()
}

// TestCircuitBreakerPattern tests circuit breaker pattern for network failures
func TestCircuitBreakerPattern(t *testing.T) {
	type CircuitState int
	const (
		Closed CircuitState = iota
		Open
		HalfOpen
	)

	type CircuitBreaker struct {
		mu            sync.Mutex
		state         CircuitState
		failures      int
		threshold     int
		resetTimeout  time.Duration
		lastFailure   time.Time
	}

	cb := &CircuitBreaker{
		state:        Closed,
		threshold:    3,
		resetTimeout: 100 * time.Millisecond,
	}

	execute := func(shouldFail bool) error {
		cb.mu.Lock()
		defer cb.mu.Unlock()

		// Check if circuit is open
		if cb.state == Open {
			if time.Since(cb.lastFailure) > cb.resetTimeout {
				cb.state = HalfOpen
			} else {
				return errors.New("circuit open")
			}
		}

		if shouldFail {
			cb.failures++
			cb.lastFailure = time.Now()
			if cb.failures >= cb.threshold {
				cb.state = Open
			}
			return ErrConnectionLost
		}

		// Success - reset if half-open
		if cb.state == HalfOpen {
			cb.state = Closed
			cb.failures = 0
		}
		return nil
	}

	// Cause failures to open circuit
	for i := 0; i < 3; i++ {
		err := execute(true)
		assert.Error(t, err)
	}

	// Circuit should be open
	cb.mu.Lock()
	assert.Equal(t, Open, cb.state)
	cb.mu.Unlock()

	// Immediate call should fail fast
	err := execute(false)
	assert.Error(t, err)
	assert.Equal(t, "circuit open", err.Error())

	// Wait for reset timeout
	time.Sleep(150 * time.Millisecond)

	// Should be half-open and allow request
	err = execute(false)
	assert.NoError(t, err)

	// Should be closed again
	cb.mu.Lock()
	assert.Equal(t, Closed, cb.state)
	cb.mu.Unlock()
}
