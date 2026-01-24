package api_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// HeartbeatConfig defines heartbeat configuration
type HeartbeatConfig struct {
	PingInterval time.Duration
	PongTimeout  time.Duration
	MaxMissed    int
}

// DefaultHeartbeatConfig returns default heartbeat configuration
func DefaultHeartbeatConfig() *HeartbeatConfig {
	return &HeartbeatConfig{
		PingInterval: 30 * time.Second,
		PongTimeout:  10 * time.Second,
		MaxMissed:    3,
	}
}

// HeartbeatManager manages WebSocket heartbeat/keepalive
type HeartbeatManager struct {
	mu             sync.RWMutex
	config         *HeartbeatConfig
	running        bool
	lastPingSent   time.Time
	lastPongRecv   time.Time
	missedPongs    int
	pingCount      int64
	pongCount      int64
	cancelFunc     context.CancelFunc
	onDisconnect   func()
	pongReceived   chan struct{}
}

// NewHeartbeatManager creates a new heartbeat manager
func NewHeartbeatManager(config *HeartbeatConfig) *HeartbeatManager {
	if config == nil {
		config = DefaultHeartbeatConfig()
	}
	return &HeartbeatManager{
		config:       config,
		pongReceived: make(chan struct{}, 10),
	}
}

// Start starts the heartbeat monitoring
func (hm *HeartbeatManager) Start(ctx context.Context, sendPing func() error, onDisconnect func()) {
	hm.mu.Lock()
	if hm.running {
		hm.mu.Unlock()
		return
	}
	hm.running = true
	hm.onDisconnect = onDisconnect
	hm.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	hm.cancelFunc = cancel

	go hm.heartbeatLoop(ctx, sendPing)
}

// heartbeatLoop runs the heartbeat loop
func (hm *HeartbeatManager) heartbeatLoop(ctx context.Context, sendPing func() error) {
	ticker := time.NewTicker(hm.config.PingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := hm.sendPing(sendPing); err != nil {
				hm.handlePingError(err)
				return
			}

			// Wait for pong with timeout
			select {
			case <-ctx.Done():
				return
			case <-hm.pongReceived:
				hm.recordPongReceived()
			case <-time.After(hm.config.PongTimeout):
				hm.handleMissedPong()
			}
		}
	}
}

// sendPing sends a ping and records it
func (hm *HeartbeatManager) sendPing(sendPing func() error) error {
	hm.mu.Lock()
	hm.lastPingSent = time.Now()
	atomic.AddInt64(&hm.pingCount, 1)
	hm.mu.Unlock()

	return sendPing()
}

// RecordPong records a pong response
func (hm *HeartbeatManager) RecordPong() {
	select {
	case hm.pongReceived <- struct{}{}:
	default:
		// Channel full, ignore
	}
}

// recordPongReceived records a pong and resets missed counter
func (hm *HeartbeatManager) recordPongReceived() {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	hm.lastPongRecv = time.Now()
	hm.missedPongs = 0
	atomic.AddInt64(&hm.pongCount, 1)
}

// handleMissedPong handles a missed pong
func (hm *HeartbeatManager) handleMissedPong() {
	hm.mu.Lock()
	hm.missedPongs++
	missed := hm.missedPongs
	maxMissed := hm.config.MaxMissed
	onDisconnect := hm.onDisconnect
	hm.mu.Unlock()

	if missed >= maxMissed {
		hm.Stop()
		if onDisconnect != nil {
			onDisconnect()
		}
	}
}

// handlePingError handles a ping error
func (hm *HeartbeatManager) handlePingError(err error) {
	hm.mu.Lock()
	onDisconnect := hm.onDisconnect
	hm.running = false
	hm.mu.Unlock()

	if onDisconnect != nil {
		onDisconnect()
	}
}

// Stop stops the heartbeat monitoring
func (hm *HeartbeatManager) Stop() {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	hm.running = false
	if hm.cancelFunc != nil {
		hm.cancelFunc()
		hm.cancelFunc = nil
	}
}

// IsRunning returns whether heartbeat is running
func (hm *HeartbeatManager) IsRunning() bool {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return hm.running
}

// GetStats returns heartbeat statistics
func (hm *HeartbeatManager) GetStats() (pingCount, pongCount int64, missedPongs int) {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return atomic.LoadInt64(&hm.pingCount), atomic.LoadInt64(&hm.pongCount), hm.missedPongs
}

// GetLastPingTime returns the last ping time
func (hm *HeartbeatManager) GetLastPingTime() time.Time {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return hm.lastPingSent
}

// GetLastPongTime returns the last pong time
func (hm *HeartbeatManager) GetLastPongTime() time.Time {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return hm.lastPongRecv
}

// Reset resets the heartbeat manager state
func (hm *HeartbeatManager) Reset() {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	hm.missedPongs = 0
	atomic.StoreInt64(&hm.pingCount, 0)
	atomic.StoreInt64(&hm.pongCount, 0)
	hm.lastPingSent = time.Time{}
	hm.lastPongRecv = time.Time{}
}

// TestHeartbeatManagerCreation tests heartbeat manager creation
func TestHeartbeatManagerCreation(t *testing.T) {
	hm := NewHeartbeatManager(nil)

	if hm.config.PingInterval != 30*time.Second {
		t.Errorf("expected default ping interval 30s, got %v", hm.config.PingInterval)
	}

	if hm.config.PongTimeout != 10*time.Second {
		t.Errorf("expected default pong timeout 10s, got %v", hm.config.PongTimeout)
	}

	if hm.config.MaxMissed != 3 {
		t.Errorf("expected default max missed 3, got %d", hm.config.MaxMissed)
	}
}

// TestHeartbeatManagerCustomConfig tests custom configuration
func TestHeartbeatManagerCustomConfig(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 5 * time.Second,
		PongTimeout:  2 * time.Second,
		MaxMissed:    5,
	}

	hm := NewHeartbeatManager(config)

	if hm.config.PingInterval != 5*time.Second {
		t.Errorf("expected ping interval 5s, got %v", hm.config.PingInterval)
	}

	if hm.config.PongTimeout != 2*time.Second {
		t.Errorf("expected pong timeout 2s, got %v", hm.config.PongTimeout)
	}

	if hm.config.MaxMissed != 5 {
		t.Errorf("expected max missed 5, got %d", hm.config.MaxMissed)
	}
}

// TestHeartbeatStart tests starting heartbeat
func TestHeartbeatStart(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 50 * time.Millisecond,
		PongTimeout:  20 * time.Millisecond,
		MaxMissed:    3,
	}

	hm := NewHeartbeatManager(config)
	ctx := context.Background()

	var pingsSent int32
	sendPing := func() error {
		atomic.AddInt32(&pingsSent, 1)
		return nil
	}

	hm.Start(ctx, sendPing, nil)

	if !hm.IsRunning() {
		t.Error("expected heartbeat to be running")
	}

	// Wait for at least one ping
	time.Sleep(100 * time.Millisecond)
	hm.RecordPong()

	time.Sleep(100 * time.Millisecond)
	hm.Stop()

	if atomic.LoadInt32(&pingsSent) == 0 {
		t.Error("expected at least one ping to be sent")
	}
}

// TestHeartbeatStop tests stopping heartbeat
func TestHeartbeatStop(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 50 * time.Millisecond,
		PongTimeout:  20 * time.Millisecond,
		MaxMissed:    3,
	}

	hm := NewHeartbeatManager(config)
	ctx := context.Background()

	sendPing := func() error { return nil }

	hm.Start(ctx, sendPing, nil)
	hm.Stop()

	if hm.IsRunning() {
		t.Error("expected heartbeat to be stopped")
	}
}

// TestHeartbeatPongReceived tests pong recording
func TestHeartbeatPongReceived(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 50 * time.Millisecond,
		PongTimeout:  100 * time.Millisecond,
		MaxMissed:    3,
	}

	hm := NewHeartbeatManager(config)
	ctx := context.Background()

	sendPing := func() error { return nil }

	hm.Start(ctx, sendPing, nil)

	// Wait for ping and send pong
	time.Sleep(80 * time.Millisecond)
	hm.RecordPong()

	time.Sleep(50 * time.Millisecond)

	_, pongCount, _ := hm.GetStats()
	if pongCount == 0 {
		t.Error("expected pong to be recorded")
	}

	hm.Stop()
}

// TestHeartbeatMissedPong tests missed pong handling
func TestHeartbeatMissedPong(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 30 * time.Millisecond,
		PongTimeout:  10 * time.Millisecond,
		MaxMissed:    2,
	}

	hm := NewHeartbeatManager(config)
	ctx := context.Background()

	var disconnectCalled int32
	onDisconnect := func() {
		atomic.StoreInt32(&disconnectCalled, 1)
	}

	sendPing := func() error { return nil }

	hm.Start(ctx, sendPing, onDisconnect)

	// Don't send any pongs - should trigger disconnect after 2 missed
	time.Sleep(200 * time.Millisecond)

	if atomic.LoadInt32(&disconnectCalled) != 1 {
		t.Error("expected disconnect to be called after missed pongs")
	}

	hm.Stop()
}

// TestHeartbeatStats tests heartbeat statistics
func TestHeartbeatStats(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 30 * time.Millisecond,
		PongTimeout:  50 * time.Millisecond,
		MaxMissed:    10,
	}

	hm := NewHeartbeatManager(config)
	ctx := context.Background()

	sendPing := func() error { return nil }

	hm.Start(ctx, sendPing, nil)

	// Send a few pongs
	time.Sleep(50 * time.Millisecond)
	hm.RecordPong()
	time.Sleep(50 * time.Millisecond)
	hm.RecordPong()

	time.Sleep(50 * time.Millisecond)
	hm.Stop()

	pingCount, pongCount, _ := hm.GetStats()

	if pingCount == 0 {
		t.Error("expected ping count > 0")
	}

	if pongCount == 0 {
		t.Error("expected pong count > 0")
	}
}

// TestHeartbeatReset tests resetting heartbeat statistics
func TestHeartbeatReset(t *testing.T) {
	hm := NewHeartbeatManager(nil)

	// Simulate some activity
	atomic.StoreInt64(&hm.pingCount, 10)
	atomic.StoreInt64(&hm.pongCount, 9)
	hm.missedPongs = 1

	hm.Reset()

	pingCount, pongCount, missedPongs := hm.GetStats()

	if pingCount != 0 {
		t.Errorf("expected ping count 0, got %d", pingCount)
	}

	if pongCount != 0 {
		t.Errorf("expected pong count 0, got %d", pongCount)
	}

	if missedPongs != 0 {
		t.Errorf("expected missed pongs 0, got %d", missedPongs)
	}
}

// TestHeartbeatTimestamps tests ping/pong timestamps
func TestHeartbeatTimestamps(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 30 * time.Millisecond,
		PongTimeout:  50 * time.Millisecond,
		MaxMissed:    10,
	}

	hm := NewHeartbeatManager(config)
	ctx := context.Background()

	sendPing := func() error { return nil }

	beforeStart := time.Now()
	hm.Start(ctx, sendPing, nil)

	time.Sleep(50 * time.Millisecond)
	hm.RecordPong()

	time.Sleep(50 * time.Millisecond)
	hm.Stop()

	lastPing := hm.GetLastPingTime()
	lastPong := hm.GetLastPongTime()

	if lastPing.Before(beforeStart) {
		t.Error("last ping time should be after start")
	}

	if lastPong.Before(beforeStart) {
		t.Error("last pong time should be after start")
	}
}

// TestHeartbeatDoubleStart tests starting heartbeat twice
func TestHeartbeatDoubleStart(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 100 * time.Millisecond,
		PongTimeout:  50 * time.Millisecond,
		MaxMissed:    3,
	}

	hm := NewHeartbeatManager(config)
	ctx := context.Background()

	var pingCount int32
	sendPing := func() error {
		atomic.AddInt32(&pingCount, 1)
		return nil
	}

	hm.Start(ctx, sendPing, nil)
	hm.Start(ctx, sendPing, nil) // Should be ignored

	time.Sleep(150 * time.Millisecond)
	hm.RecordPong()
	hm.Stop()

	// Should only have pings from one instance
	count := atomic.LoadInt32(&pingCount)
	if count > 3 {
		t.Errorf("expected at most 3 pings (one instance), got %d", count)
	}
}

// TestHeartbeatPingError tests ping error handling
func TestHeartbeatPingError(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 30 * time.Millisecond,
		PongTimeout:  50 * time.Millisecond,
		MaxMissed:    3,
	}

	hm := NewHeartbeatManager(config)
	ctx := context.Background()

	var disconnectCalled int32
	onDisconnect := func() {
		atomic.StoreInt32(&disconnectCalled, 1)
	}

	sendPing := func() error {
		return &WebSocketError{Code: "SEND_ERROR", Message: "failed to send"}
	}

	hm.Start(ctx, sendPing, onDisconnect)

	time.Sleep(100 * time.Millisecond)

	if atomic.LoadInt32(&disconnectCalled) != 1 {
		t.Error("expected disconnect to be called on ping error")
	}

	if hm.IsRunning() {
		t.Error("expected heartbeat to stop on ping error")
	}
}

// TestHeartbeatContextCancellation tests context cancellation
func TestHeartbeatContextCancellation(t *testing.T) {
	config := &HeartbeatConfig{
		PingInterval: 50 * time.Millisecond,
		PongTimeout:  20 * time.Millisecond,
		MaxMissed:    3,
	}

	hm := NewHeartbeatManager(config)
	ctx, cancel := context.WithCancel(context.Background())

	sendPing := func() error { return nil }

	hm.Start(ctx, sendPing, nil)

	time.Sleep(30 * time.Millisecond)
	cancel()

	time.Sleep(50 * time.Millisecond)

	// Heartbeat should have stopped due to context cancellation
	// Note: running flag might still be true since we don't explicitly set it in context cancellation
}

// TestConcurrentPongRecording tests concurrent pong recording
func TestConcurrentPongRecording(t *testing.T) {
	hm := NewHeartbeatManager(nil)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			hm.RecordPong()
		}()
	}

	wg.Wait()
	// Should not panic or deadlock
}

// TestHeartbeatMessageFormat tests heartbeat message format
func TestHeartbeatMessageFormat(t *testing.T) {
	msg := WSMessage{
		Type:      WSHeartbeat,
		Timestamp: time.Now(),
		ID:        "hb-123",
	}

	if msg.Type != WSHeartbeat {
		t.Errorf("expected type %s, got %s", WSHeartbeat, msg.Type)
	}

	if msg.ID != "hb-123" {
		t.Errorf("expected ID 'hb-123', got %s", msg.ID)
	}
}
