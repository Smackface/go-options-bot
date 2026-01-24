package api_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// LoadTestConfig defines configuration for load testing
type LoadTestConfig struct {
	ConcurrentConnections int
	MessagesPerConnection int
	MessageInterval       time.Duration
	TestDuration          time.Duration
}

// DefaultLoadTestConfig returns default load test configuration
func DefaultLoadTestConfig() *LoadTestConfig {
	return &LoadTestConfig{
		ConcurrentConnections: 10,
		MessagesPerConnection: 100,
		MessageInterval:       10 * time.Millisecond,
		TestDuration:          5 * time.Second,
	}
}

// LoadTestResult contains results from load testing
type LoadTestResult struct {
	TotalConnections     int
	SuccessfulConnects   int
	FailedConnects       int
	TotalMessages        int64
	SuccessfulMessages   int64
	FailedMessages       int64
	TotalLatency         time.Duration
	MinLatency           time.Duration
	MaxLatency           time.Duration
	AverageLatency       time.Duration
	MessagesPerSecond    float64
	ConnectionsPerSecond float64
	Duration             time.Duration
}

// LoadTester performs WebSocket load testing
type LoadTester struct {
	mu      sync.Mutex
	config  *LoadTestConfig
	clients []*MockWSClient
	results *LoadTestResult
}

// NewLoadTester creates a new load tester
func NewLoadTester(config *LoadTestConfig) *LoadTester {
	if config == nil {
		config = DefaultLoadTestConfig()
	}
	return &LoadTester{
		config:  config,
		clients: make([]*MockWSClient, 0, config.ConcurrentConnections),
		results: &LoadTestResult{
			MinLatency: time.Hour, // Start with high value
		},
	}
}

// RunConnectionTest tests multiple concurrent connections
func (lt *LoadTester) RunConnectionTest(ctx context.Context) *LoadTestResult {
	startTime := time.Now()
	var wg sync.WaitGroup
	var successCount, failCount int32

	for i := 0; i < lt.config.ConcurrentConnections; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			client := NewMockWSClient()
			if err := client.Connect(ctx); err != nil {
				atomic.AddInt32(&failCount, 1)
				return
			}

			atomic.AddInt32(&successCount, 1)

			lt.mu.Lock()
			lt.clients = append(lt.clients, client)
			lt.mu.Unlock()
		}()
	}

	wg.Wait()

	lt.results.TotalConnections = lt.config.ConcurrentConnections
	lt.results.SuccessfulConnects = int(successCount)
	lt.results.FailedConnects = int(failCount)
	lt.results.Duration = time.Since(startTime)
	lt.results.ConnectionsPerSecond = float64(successCount) / lt.results.Duration.Seconds()

	return lt.results
}

// RunMessageThroughputTest tests message throughput
func (lt *LoadTester) RunMessageThroughputTest(ctx context.Context) *LoadTestResult {
	startTime := time.Now()
	var wg sync.WaitGroup
	var successCount, failCount int64
	var totalLatency int64

	// Ensure we have connections
	if len(lt.clients) == 0 {
		lt.RunConnectionTest(ctx)
	}

	for _, client := range lt.clients {
		wg.Add(1)
		go func(c *MockWSClient) {
			defer wg.Done()

			for i := 0; i < lt.config.MessagesPerConnection; i++ {
				select {
				case <-ctx.Done():
					return
				default:
				}

				msgStart := time.Now()
				err := c.SendMessage(&WSMessage{
					Type:      WSData,
					Channel:   "test",
					Data:      map[string]int{"seq": i},
					Timestamp: time.Now(),
				})
				latency := time.Since(msgStart)

				if err != nil {
					atomic.AddInt64(&failCount, 1)
				} else {
					atomic.AddInt64(&successCount, 1)
					atomic.AddInt64(&totalLatency, int64(latency))

					lt.mu.Lock()
					if latency < lt.results.MinLatency {
						lt.results.MinLatency = latency
					}
					if latency > lt.results.MaxLatency {
						lt.results.MaxLatency = latency
					}
					lt.mu.Unlock()
				}

				time.Sleep(lt.config.MessageInterval)
			}
		}(client)
	}

	wg.Wait()

	lt.results.TotalMessages = successCount + failCount
	lt.results.SuccessfulMessages = successCount
	lt.results.FailedMessages = failCount
	lt.results.TotalLatency = time.Duration(totalLatency)
	lt.results.Duration = time.Since(startTime)

	if successCount > 0 {
		lt.results.AverageLatency = time.Duration(totalLatency / successCount)
	}
	lt.results.MessagesPerSecond = float64(successCount) / lt.results.Duration.Seconds()

	return lt.results
}

// RunSubscriptionLoadTest tests subscription operations under load
func (lt *LoadTester) RunSubscriptionLoadTest(ctx context.Context) *LoadTestResult {
	startTime := time.Now()
	var wg sync.WaitGroup
	var successCount, failCount int32

	symbols := []string{"AAPL", "GOOGL", "MSFT", "TSLA", "AMZN", "META", "NVDA", "AMD"}
	channels := []string{"quotes", "trades", "orderbook"}

	// Ensure we have connections
	if len(lt.clients) == 0 {
		lt.RunConnectionTest(ctx)
	}

	for _, client := range lt.clients {
		wg.Add(1)
		go func(c *MockWSClient) {
			defer wg.Done()

			for _, channel := range channels {
				for _, symbol := range symbols {
					select {
					case <-ctx.Done():
						return
					default:
					}

					if err := c.Subscribe(channel, []string{symbol}); err != nil {
						atomic.AddInt32(&failCount, 1)
					} else {
						atomic.AddInt32(&successCount, 1)
					}
				}
			}
		}(client)
	}

	wg.Wait()

	lt.results.SuccessfulMessages = int64(successCount)
	lt.results.FailedMessages = int64(failCount)
	lt.results.Duration = time.Since(startTime)

	return lt.results
}

// Cleanup closes all connections
func (lt *LoadTester) Cleanup() {
	lt.mu.Lock()
	defer lt.mu.Unlock()

	for _, client := range lt.clients {
		client.Close()
	}
	lt.clients = nil
}

// TestLoadConcurrentConnections tests many concurrent connections
func TestLoadConcurrentConnections(t *testing.T) {
	config := &LoadTestConfig{
		ConcurrentConnections: 50,
	}

	tester := NewLoadTester(config)
	ctx := context.Background()

	result := tester.RunConnectionTest(ctx)
	defer tester.Cleanup()

	if result.SuccessfulConnects != config.ConcurrentConnections {
		t.Errorf("expected %d successful connections, got %d",
			config.ConcurrentConnections, result.SuccessfulConnects)
	}

	if result.FailedConnects != 0 {
		t.Errorf("expected 0 failed connections, got %d", result.FailedConnects)
	}

	if result.ConnectionsPerSecond <= 0 {
		t.Error("expected positive connections per second")
	}

	t.Logf("Connected %d clients in %v (%.2f/sec)",
		result.SuccessfulConnects, result.Duration, result.ConnectionsPerSecond)
}

// TestLoadMessageThroughput tests message throughput
func TestLoadMessageThroughput(t *testing.T) {
	config := &LoadTestConfig{
		ConcurrentConnections: 10,
		MessagesPerConnection: 50,
		MessageInterval:       1 * time.Millisecond,
	}

	tester := NewLoadTester(config)
	ctx := context.Background()

	tester.RunConnectionTest(ctx)
	result := tester.RunMessageThroughputTest(ctx)
	defer tester.Cleanup()

	expectedMessages := int64(config.ConcurrentConnections * config.MessagesPerConnection)
	if result.SuccessfulMessages != expectedMessages {
		t.Errorf("expected %d successful messages, got %d",
			expectedMessages, result.SuccessfulMessages)
	}

	if result.FailedMessages != 0 {
		t.Errorf("expected 0 failed messages, got %d", result.FailedMessages)
	}

	if result.MessagesPerSecond <= 0 {
		t.Error("expected positive messages per second")
	}

	t.Logf("Sent %d messages in %v (%.2f/sec), avg latency: %v",
		result.SuccessfulMessages, result.Duration,
		result.MessagesPerSecond, result.AverageLatency)
}

// TestLoadSubscriptionStorm tests rapid subscription operations
func TestLoadSubscriptionStorm(t *testing.T) {
	config := &LoadTestConfig{
		ConcurrentConnections: 20,
	}

	tester := NewLoadTester(config)
	ctx := context.Background()

	tester.RunConnectionTest(ctx)
	result := tester.RunSubscriptionLoadTest(ctx)
	defer tester.Cleanup()

	// 8 symbols * 3 channels * 20 connections = 480 subscriptions
	expectedSubs := int64(8 * 3 * config.ConcurrentConnections)
	if result.SuccessfulMessages != expectedSubs {
		t.Errorf("expected %d successful subscriptions, got %d",
			expectedSubs, result.SuccessfulMessages)
	}

	t.Logf("Processed %d subscriptions in %v",
		result.SuccessfulMessages, result.Duration)
}

// TestLoadLatencyDistribution tests latency under load
func TestLoadLatencyDistribution(t *testing.T) {
	config := &LoadTestConfig{
		ConcurrentConnections: 5,
		MessagesPerConnection: 100,
		MessageInterval:       0, // No delay between messages
	}

	tester := NewLoadTester(config)
	ctx := context.Background()

	tester.RunConnectionTest(ctx)
	result := tester.RunMessageThroughputTest(ctx)
	defer tester.Cleanup()

	if result.MinLatency <= 0 {
		t.Error("expected positive min latency")
	}

	if result.MaxLatency < result.MinLatency {
		t.Error("max latency should be >= min latency")
	}

	if result.AverageLatency <= 0 {
		t.Error("expected positive average latency")
	}

	t.Logf("Latency - Min: %v, Max: %v, Avg: %v",
		result.MinLatency, result.MaxLatency, result.AverageLatency)
}

// TestLoadConnectionChurn tests rapid connect/disconnect cycles
func TestLoadConnectionChurn(t *testing.T) {
	ctx := context.Background()
	churnCycles := 20

	var successCount int32
	var wg sync.WaitGroup

	for i := 0; i < churnCycles; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			client := NewMockWSClient()
			if err := client.Connect(ctx); err != nil {
				return
			}

			// Brief activity
			client.Subscribe("quotes", []string{"AAPL"})
			time.Sleep(10 * time.Millisecond)

			client.Close()
			atomic.AddInt32(&successCount, 1)
		}()
	}

	wg.Wait()

	if int(successCount) != churnCycles {
		t.Errorf("expected %d successful churn cycles, got %d", churnCycles, successCount)
	}

	t.Logf("Completed %d connect/disconnect cycles", successCount)
}

// TestLoadMixedOperations tests mixed operations under load
func TestLoadMixedOperations(t *testing.T) {
	ctx := context.Background()
	numClients := 10

	var wg sync.WaitGroup
	var opsCount int64

	for i := 0; i < numClients; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()

			client := NewMockWSClient()
			if err := client.Connect(ctx); err != nil {
				return
			}
			defer client.Close()

			// Mix of operations
			for j := 0; j < 20; j++ {
				switch j % 4 {
				case 0:
					client.Subscribe("quotes", []string{"AAPL"})
				case 1:
					client.SendMessage(&WSMessage{Type: WSData, Data: "test"})
				case 2:
					client.Unsubscribe("quotes", []string{"AAPL"})
				case 3:
					client.Subscribe("trades", []string{"GOOGL"})
				}
				atomic.AddInt64(&opsCount, 1)
			}
		}(i)
	}

	wg.Wait()

	expectedOps := int64(numClients * 20)
	if opsCount != expectedOps {
		t.Errorf("expected %d operations, got %d", expectedOps, opsCount)
	}

	t.Logf("Completed %d mixed operations", opsCount)
}

// TestLoadWithTimeout tests operations with context timeout
func TestLoadWithTimeout(t *testing.T) {
	config := &LoadTestConfig{
		ConcurrentConnections: 50,
		TestDuration:          100 * time.Millisecond,
	}

	tester := NewLoadTester(config)
	ctx, cancel := context.WithTimeout(context.Background(), config.TestDuration)
	defer cancel()

	result := tester.RunConnectionTest(ctx)
	defer tester.Cleanup()

	// Should complete within timeout
	if result.Duration > config.TestDuration*2 {
		t.Errorf("test took too long: %v", result.Duration)
	}
}

// TestLoadResourceCleanup tests that resources are properly cleaned up
func TestLoadResourceCleanup(t *testing.T) {
	config := &LoadTestConfig{
		ConcurrentConnections: 20,
		MessagesPerConnection: 10,
		MessageInterval:       1 * time.Millisecond,
	}

	tester := NewLoadTester(config)
	ctx := context.Background()

	tester.RunConnectionTest(ctx)
	tester.RunMessageThroughputTest(ctx)

	// Get client count before cleanup
	tester.mu.Lock()
	clientCount := len(tester.clients)
	tester.mu.Unlock()

	if clientCount != config.ConcurrentConnections {
		t.Errorf("expected %d clients before cleanup, got %d",
			config.ConcurrentConnections, clientCount)
	}

	tester.Cleanup()

	tester.mu.Lock()
	clientCountAfter := len(tester.clients)
	tester.mu.Unlock()

	if clientCountAfter != 0 {
		t.Errorf("expected 0 clients after cleanup, got %d", clientCountAfter)
	}
}

// TestLoadStressTest performs a stress test
func TestLoadStressTest(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress test in short mode")
	}

	config := &LoadTestConfig{
		ConcurrentConnections: 100,
		MessagesPerConnection: 100,
		MessageInterval:       0,
	}

	tester := NewLoadTester(config)
	ctx := context.Background()

	result := tester.RunConnectionTest(ctx)
	if result.FailedConnects > 0 {
		t.Errorf("had %d failed connections", result.FailedConnects)
	}

	result = tester.RunMessageThroughputTest(ctx)
	defer tester.Cleanup()

	if result.FailedMessages > 0 {
		t.Errorf("had %d failed messages", result.FailedMessages)
	}

	t.Logf("Stress test: %d connections, %d messages, %.2f msg/sec",
		result.SuccessfulConnects, result.SuccessfulMessages, result.MessagesPerSecond)
}

// TestLoadConcurrentReads tests concurrent read operations
func TestLoadConcurrentReads(t *testing.T) {
	ctx := context.Background()
	numReaders := 20
	messagesPerReader := 50

	client := NewMockWSClient()
	if err := client.Connect(ctx); err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer client.Close()

	// Start sending messages
	go func() {
		for i := 0; i < numReaders*messagesPerReader; i++ {
			client.SendMessage(&WSMessage{
				Type: WSData,
				Data: map[string]int{"seq": i},
			})
			time.Sleep(time.Microsecond)
		}
	}()

	var wg sync.WaitGroup
	var receivedCount int64

	for i := 0; i < numReaders; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			readCtx, cancel := context.WithTimeout(ctx, time.Second)
			defer cancel()

			for j := 0; j < messagesPerReader; j++ {
				_, err := client.ReceiveMessage(readCtx)
				if err != nil {
					return
				}
				atomic.AddInt64(&receivedCount, 1)
			}
		}()
	}

	wg.Wait()

	t.Logf("Received %d messages across %d readers", receivedCount, numReaders)
}

// BenchmarkConnectionSetup benchmarks connection setup time
func BenchmarkConnectionSetup(b *testing.B) {
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client := NewMockWSClient()
		client.Connect(ctx)
		client.Close()
	}
}

// BenchmarkMessageSend benchmarks message sending
func BenchmarkMessageSend(b *testing.B) {
	ctx := context.Background()
	client := NewMockWSClient()
	client.Connect(ctx)
	defer client.Close()

	msg := &WSMessage{
		Type:    WSData,
		Channel: "test",
		Data:    map[string]string{"test": "data"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client.SendMessage(msg)
	}
}

// BenchmarkSubscription benchmarks subscription operations
func BenchmarkSubscription(b *testing.B) {
	ctx := context.Background()
	client := NewMockWSClient()
	client.Connect(ctx)
	defer client.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client.Subscribe("quotes", []string{"AAPL"})
		client.Unsubscribe("quotes", []string{"AAPL"})
	}
}
