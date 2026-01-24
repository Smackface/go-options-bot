package recovery

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/options-bot/test/fixtures"
)

// =============================================================================
// Resource Pool Types
// =============================================================================

// ConnectionPool simulates a connection pool for testing
type ConnectionPool struct {
	mu          sync.Mutex
	maxSize     int
	active      int
	waiting     int
	connections chan *Connection
	closed      bool
	stats       *PoolStats
}

// Connection represents a mock connection
type Connection struct {
	ID        int
	CreatedAt time.Time
	InUse     bool
}

// PoolStats tracks pool statistics
type PoolStats struct {
	TotalAcquires  int64
	TotalReleases  int64
	TotalTimeouts  int64
	TotalCreated   int64
	PeakActive     int
	CurrentActive  int
	CurrentWaiting int
}

// NewConnectionPool creates a new connection pool
func NewConnectionPool(maxSize int) *ConnectionPool {
	pool := &ConnectionPool{
		maxSize:     maxSize,
		connections: make(chan *Connection, maxSize),
		stats:       &PoolStats{},
	}

	// Pre-create connections
	for i := 0; i < maxSize; i++ {
		pool.connections <- &Connection{
			ID:        i,
			CreatedAt: time.Now(),
			InUse:     false,
		}
		atomic.AddInt64(&pool.stats.TotalCreated, 1)
	}

	return pool
}

// Acquire gets a connection from the pool
func (p *ConnectionPool) Acquire(ctx context.Context) (*Connection, error) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, ErrPoolClosed
	}
	p.waiting++
	p.stats.CurrentWaiting = p.waiting
	p.mu.Unlock()

	select {
	case conn := <-p.connections:
		p.mu.Lock()
		p.waiting--
		p.active++
		if p.active > p.stats.PeakActive {
			p.stats.PeakActive = p.active
		}
		p.stats.CurrentActive = p.active
		p.stats.CurrentWaiting = p.waiting
		atomic.AddInt64(&p.stats.TotalAcquires, 1)
		p.mu.Unlock()

		conn.InUse = true
		return conn, nil

	case <-ctx.Done():
		p.mu.Lock()
		p.waiting--
		p.stats.CurrentWaiting = p.waiting
		atomic.AddInt64(&p.stats.TotalTimeouts, 1)
		p.mu.Unlock()
		return nil, ctx.Err()
	}
}

// Release returns a connection to the pool
func (p *ConnectionPool) Release(conn *Connection) {
	if conn == nil {
		return
	}

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.active--
	p.stats.CurrentActive = p.active
	atomic.AddInt64(&p.stats.TotalReleases, 1)
	p.mu.Unlock()

	conn.InUse = false
	select {
	case p.connections <- conn:
	default:
		// Pool is full, discard connection
	}
}

// Close closes the pool
func (p *ConnectionPool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	close(p.connections)
}

// GetStats returns pool statistics
func (p *ConnectionPool) GetStats() *PoolStats {
	p.mu.Lock()
	defer p.mu.Unlock()
	return &PoolStats{
		TotalAcquires:  atomic.LoadInt64(&p.stats.TotalAcquires),
		TotalReleases:  atomic.LoadInt64(&p.stats.TotalReleases),
		TotalTimeouts:  atomic.LoadInt64(&p.stats.TotalTimeouts),
		TotalCreated:   atomic.LoadInt64(&p.stats.TotalCreated),
		PeakActive:     p.stats.PeakActive,
		CurrentActive:  p.stats.CurrentActive,
		CurrentWaiting: p.stats.CurrentWaiting,
	}
}

var ErrPoolClosed = context.Canceled

// =============================================================================
// Goroutine Tracker
// =============================================================================

// GoroutineTracker tracks goroutine counts for leak detection
type GoroutineTracker struct {
	mu            sync.Mutex
	baselineCount int
	samples       []int
	maxDelta      int
	leakThreshold int
}

// NewGoroutineTracker creates a new goroutine tracker
func NewGoroutineTracker(leakThreshold int) *GoroutineTracker {
	return &GoroutineTracker{
		baselineCount: runtime.NumGoroutine(),
		samples:       make([]int, 0),
		leakThreshold: leakThreshold,
	}
}

// Sample records the current goroutine count
func (gt *GoroutineTracker) Sample() {
	gt.mu.Lock()
	defer gt.mu.Unlock()

	count := runtime.NumGoroutine()
	gt.samples = append(gt.samples, count)

	delta := count - gt.baselineCount
	if delta > gt.maxDelta {
		gt.maxDelta = delta
	}
}

// HasLeak checks if there's a likely goroutine leak
func (gt *GoroutineTracker) HasLeak() bool {
	gt.mu.Lock()
	defer gt.mu.Unlock()

	if len(gt.samples) == 0 {
		return false
	}

	currentCount := runtime.NumGoroutine()
	delta := currentCount - gt.baselineCount

	return delta > gt.leakThreshold
}

// GetStats returns goroutine statistics
func (gt *GoroutineTracker) GetStats() (baseline, current, maxDelta int) {
	gt.mu.Lock()
	defer gt.mu.Unlock()

	return gt.baselineCount, runtime.NumGoroutine(), gt.maxDelta
}

// Reset resets the tracker with new baseline
func (gt *GoroutineTracker) Reset() {
	gt.mu.Lock()
	defer gt.mu.Unlock()

	gt.baselineCount = runtime.NumGoroutine()
	gt.samples = gt.samples[:0]
	gt.maxDelta = 0
}

// =============================================================================
// Memory Tracker
// =============================================================================

// MemoryTracker tracks memory usage
type MemoryTracker struct {
	mu              sync.Mutex
	baselineAlloc   uint64
	samples         []uint64
	peakAlloc       uint64
	gcCount         uint32
	pressureHandler func()
}

// NewMemoryTracker creates a new memory tracker
func NewMemoryTracker() *MemoryTracker {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return &MemoryTracker{
		baselineAlloc: m.Alloc,
		samples:       make([]uint64, 0),
		gcCount:       m.NumGC,
	}
}

// Sample records current memory usage
func (mt *MemoryTracker) Sample() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	mt.mu.Lock()
	defer mt.mu.Unlock()

	mt.samples = append(mt.samples, m.Alloc)
	if m.Alloc > mt.peakAlloc {
		mt.peakAlloc = m.Alloc
	}
}

// GetStats returns memory statistics
func (mt *MemoryTracker) GetStats() (baseline, current, peak uint64) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	mt.mu.Lock()
	defer mt.mu.Unlock()

	return mt.baselineAlloc, m.Alloc, mt.peakAlloc
}

// SetPressureHandler sets a callback for memory pressure
func (mt *MemoryTracker) SetPressureHandler(f func()) {
	mt.mu.Lock()
	defer mt.mu.Unlock()
	mt.pressureHandler = f
}

// ForceGC forces garbage collection
func (mt *MemoryTracker) ForceGC() {
	runtime.GC()
}

// =============================================================================
// Resource Exhaustion Tests
// =============================================================================

// TestMemoryPressureBehavior tests system behavior under memory pressure
func TestMemoryPressureBehavior(t *testing.T) {
	tracker := NewMemoryTracker()
	gen := fixtures.NewGenerator(42)

	baseline, _, _ := tracker.GetStats()
	t.Logf("Baseline memory: %d bytes", baseline)

	// Allocate some data
	data := make([]*fixtures.MispricingScenario, 0, 100)
	for i := 0; i < 100; i++ {
		scenario := gen.NewMispricingScenarioBuilder().
			BuildMispricingScenario("Call")
		data = append(data, scenario)
		tracker.Sample()
	}

	_, current, peak := tracker.GetStats()
	t.Logf("After allocations - Current: %d bytes, Peak: %d bytes", current, peak)

	// Verify allocations were tracked
	assert.Greater(t, current, baseline)

	// Clear data and force GC
	data = nil
	tracker.ForceGC()

	// Allow GC to complete
	time.Sleep(10 * time.Millisecond)

	_, afterGC, _ := tracker.GetStats()
	t.Logf("After GC: %d bytes", afterGC)

	// Memory should be reduced (though not necessarily to baseline)
	assert.Less(t, afterGC, peak)
}

// TestConnectionPoolExhaustionBehavior tests behavior when connection pool is exhausted
func TestConnectionPoolExhaustionBehavior(t *testing.T) {
	poolSize := 5
	pool := NewConnectionPool(poolSize)
	defer pool.Close()

	// Acquire all connections
	connections := make([]*Connection, poolSize)
	for i := 0; i < poolSize; i++ {
		ctx := context.Background()
		conn, err := pool.Acquire(ctx)
		require.NoError(t, err)
		connections[i] = conn
	}

	// Pool should be exhausted
	stats := pool.GetStats()
	assert.Equal(t, poolSize, stats.CurrentActive)
	assert.Equal(t, poolSize, stats.PeakActive)

	// Next acquire should timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := pool.Acquire(ctx)
	assert.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)

	// Check timeout was recorded
	stats = pool.GetStats()
	assert.Equal(t, int64(1), stats.TotalTimeouts)

	// Release one connection
	pool.Release(connections[0])

	// Now should be able to acquire
	ctx2 := context.Background()
	conn, err := pool.Acquire(ctx2)
	require.NoError(t, err)
	assert.NotNil(t, conn)

	// Cleanup
	pool.Release(conn)
	for i := 1; i < poolSize; i++ {
		pool.Release(connections[i])
	}
}

// TestGoroutineLeakDetection tests detection of goroutine leaks
func TestGoroutineLeakDetection(t *testing.T) {
	// Allow some goroutines for test infrastructure
	tracker := NewGoroutineTracker(20)

	baseline, _, _ := tracker.GetStats()
	t.Logf("Baseline goroutines: %d", baseline)

	// Start goroutines that properly terminate
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
		}()
	}

	tracker.Sample()
	_, during, _ := tracker.GetStats()
	t.Logf("During goroutines: %d", during)

	// Wait for completion
	wg.Wait()
	time.Sleep(50 * time.Millisecond) // Allow time for goroutines to exit

	tracker.Sample()
	_, after, maxDelta := tracker.GetStats()
	t.Logf("After goroutines: %d, max delta: %d", after, maxDelta)

	// Should not have a leak
	assert.False(t, tracker.HasLeak(), "Should not detect leak for properly terminated goroutines")
}

// TestGoroutineLeakWithLeakyCode tests detection of actual goroutine leaks
func TestGoroutineLeakWithLeakyCode(t *testing.T) {
	// This test intentionally creates a controlled leak scenario
	// to verify our detection works

	tracker := NewGoroutineTracker(5)
	tracker.Reset()

	baseline, _, _ := tracker.GetStats()

	// Create a leaky scenario with context to control cleanup
	ctx, cancel := context.WithCancel(context.Background())

	leakedCount := 10
	for i := 0; i < leakedCount; i++ {
		go func() {
			<-ctx.Done() // Will block until cancelled
		}()
	}

	time.Sleep(10 * time.Millisecond)
	tracker.Sample()

	_, during, _ := tracker.GetStats()
	delta := during - baseline

	t.Logf("Baseline: %d, During: %d, Delta: %d", baseline, during, delta)

	// Should detect the "leak"
	assert.GreaterOrEqual(t, delta, leakedCount-2, "Should detect goroutine increase")

	// Cleanup
	cancel()
	time.Sleep(50 * time.Millisecond)

	tracker.Sample()
	_, after, _ := tracker.GetStats()
	t.Logf("After cleanup: %d", after)
}

// TestConnectionPoolConcurrentAccess tests thread-safe pool access
func TestConnectionPoolConcurrentAccess(t *testing.T) {
	poolSize := 10
	pool := NewConnectionPool(poolSize)
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	numWorkers := 20
	operationsPerWorker := 50

	successCount := int64(0)
	errorCount := int64(0)

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for j := 0; j < operationsPerWorker; j++ {
				select {
				case <-ctx.Done():
					return
				default:
				}

				acquireCtx, acquireCancel := context.WithTimeout(ctx, 100*time.Millisecond)
				conn, err := pool.Acquire(acquireCtx)
				acquireCancel()

				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					continue
				}

				// Simulate work
				time.Sleep(1 * time.Millisecond)

				pool.Release(conn)
				atomic.AddInt64(&successCount, 1)
			}
		}()
	}

	wg.Wait()

	stats := pool.GetStats()
	t.Logf("Success: %d, Errors: %d, Peak Active: %d, Timeouts: %d",
		successCount, errorCount, stats.PeakActive, stats.TotalTimeouts)

	// Should have some successes
	assert.Greater(t, successCount, int64(0))

	// Peak active should not exceed pool size
	assert.LessOrEqual(t, stats.PeakActive, poolSize)

	// Final state should have no active connections
	assert.Equal(t, 0, stats.CurrentActive)
}

// TestResourceCleanupOnPanic tests that resources are cleaned up after panic
func TestResourceCleanupOnPanic(t *testing.T) {
	poolSize := 5
	pool := NewConnectionPool(poolSize)
	defer pool.Close()

	// Acquire a connection
	ctx := context.Background()
	conn, err := pool.Acquire(ctx)
	require.NoError(t, err)

	// Simulate panic with recovery
	func() {
		defer func() {
			if r := recover(); r != nil {
				// Cleanup on panic
				pool.Release(conn)
			}
		}()

		// Simulate panic
		panic("test panic")
	}()

	// Connection should be released
	stats := pool.GetStats()
	assert.Equal(t, 0, stats.CurrentActive)
	assert.Equal(t, int64(1), stats.TotalReleases)
}

// TestMemoryPressureGracefulDegradation tests graceful degradation under memory pressure
func TestMemoryPressureGracefulDegradation(t *testing.T) {
	gen := fixtures.NewGenerator(42)
	tracker := NewMemoryTracker()

	// Simulate memory pressure detection
	tracker.SetPressureHandler(func() {
		// Handler would be called under memory pressure
		t.Log("Memory pressure detected")
	})

	// Generate some data (controlled allocation)
	portfolios := make([]*fixtures.PortfolioBuilder, 0)
	for i := 0; i < 50; i++ {
		portfolio := gen.NewPortfolioBuilder().
			WithBalance(10000.0 + float64(i)*100).
			WithInitialBalance(10000.0)

		portfolios = append(portfolios, portfolio)
		tracker.Sample()
	}

	_, current, peak := tracker.GetStats()
	t.Logf("Allocated %d portfolios, current: %d bytes, peak: %d bytes",
		len(portfolios), current, peak)

	// Verify system is still operational
	trade := gen.NewTradeBuilder().Build()
	assert.NotEmpty(t, trade.ID)

	// Clear data
	portfolios = nil
	tracker.ForceGC()
}

// TestResourceLimitsEnforcement tests enforcement of resource limits
func TestResourceLimitsEnforcement(t *testing.T) {
	type ResourceLimits struct {
		MaxConnections   int
		MaxGoroutines    int
		MaxMemoryMB      int
		MaxQueueDepth    int
	}

	limits := &ResourceLimits{
		MaxConnections: 10,
		MaxGoroutines:  100,
		MaxMemoryMB:    512,
		MaxQueueDepth:  1000,
	}

	// Test connection limit
	pool := NewConnectionPool(limits.MaxConnections)
	defer pool.Close()

	// Should be able to acquire up to limit
	conns := make([]*Connection, 0)
	ctx := context.Background()
	for i := 0; i < limits.MaxConnections; i++ {
		conn, err := pool.Acquire(ctx)
		require.NoError(t, err)
		conns = append(conns, conn)
	}

	// Should timeout on over-limit
	ctx2, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := pool.Acquire(ctx2)
	assert.Error(t, err)

	// Cleanup
	for _, conn := range conns {
		pool.Release(conn)
	}

	// Verify queue depth limit
	queue := make(chan struct{}, limits.MaxQueueDepth)
	for i := 0; i < limits.MaxQueueDepth; i++ {
		select {
		case queue <- struct{}{}:
		default:
			t.Fatal("Queue should accept up to MaxQueueDepth items")
		}
	}

	// Queue is full
	select {
	case queue <- struct{}{}:
		t.Fatal("Queue should be full")
	default:
		// Expected
	}
}

// TestResourceExhaustionRecovery tests recovery from resource exhaustion
func TestResourceExhaustionRecovery(t *testing.T) {
	poolSize := 5
	pool := NewConnectionPool(poolSize)
	defer pool.Close()

	// Exhaust the pool
	conns := make([]*Connection, poolSize)
	for i := 0; i < poolSize; i++ {
		ctx := context.Background()
		conn, err := pool.Acquire(ctx)
		require.NoError(t, err)
		conns[i] = conn
	}

	// Verify exhausted
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	_, err := pool.Acquire(ctx)
	cancel()
	assert.Error(t, err)

	// Simulate recovery (release all connections)
	for _, conn := range conns {
		pool.Release(conn)
	}

	// Should be able to acquire again
	conn, err := pool.Acquire(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, conn)
	pool.Release(conn)

	// Verify pool stats
	stats := pool.GetStats()
	assert.Equal(t, 0, stats.CurrentActive)
	assert.Equal(t, poolSize, stats.PeakActive)
}

// TestHighThroughputUnderResourceConstraints tests system under high load with limited resources
func TestHighThroughputUnderResourceConstraints(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping high throughput test in short mode")
	}

	poolSize := 5
	pool := NewConnectionPool(poolSize)
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	processedCount := int64(0)
	errorCount := int64(0)

	// High throughput workers
	numWorkers := 50
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		// Create a separate generator for each worker with unique seed to avoid data race
		workerID := i
		go func() {
			defer wg.Done()
			// Each goroutine gets its own generator (rand.Rand is not thread-safe)
			gen := fixtures.NewGenerator(int64(42 + workerID))

			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				// Try to acquire connection with short timeout
				acquireCtx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
				conn, err := pool.Acquire(acquireCtx)
				cancel()

				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					continue
				}

				// Simulate work
				_ = gen.NewTradeBuilder().Build()

				pool.Release(conn)
				atomic.AddInt64(&processedCount, 1)
			}
		}()
	}

	wg.Wait()

	stats := pool.GetStats()
	t.Logf("Processed: %d, Errors: %d, Peak: %d, Timeouts: %d",
		processedCount, errorCount, stats.PeakActive, stats.TotalTimeouts)

	// Should have processed some work
	assert.Greater(t, processedCount, int64(100))

	// Should not exceed pool size
	assert.LessOrEqual(t, stats.PeakActive, poolSize)
}
