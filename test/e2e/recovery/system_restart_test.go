// Package recovery provides end-to-end tests for error recovery scenarios.
// These tests validate system behavior during restarts, network failures,
// data feed interruptions, configuration errors, and resource exhaustion.
package recovery

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
)

// =============================================================================
// Test Data Structures
// =============================================================================

// PersistedState represents the state that should be persisted across restarts
type PersistedState struct {
	Portfolio    *types.Portfolio          `json:"portfolio"`
	OpenTrades   map[string]*types.Trade   `json:"open_trades"`
	ClosedTrades []*types.Trade            `json:"closed_trades"`
	Stats        *types.PortfolioStats     `json:"stats"`
	Version      string                    `json:"version"`
	Checksum     string                    `json:"checksum"`
	LastSaved    time.Time                 `json:"last_saved"`
}

// StateManager simulates a state persistence manager for testing
type StateManager struct {
	mu           sync.RWMutex
	filePath     string
	state        *PersistedState
	saveInterval time.Duration
	lastSave     time.Time
}

// NewStateManager creates a new state manager for testing
func NewStateManager(filePath string) *StateManager {
	return &StateManager{
		filePath:     filePath,
		saveInterval: 100 * time.Millisecond,
		state: &PersistedState{
			OpenTrades:   make(map[string]*types.Trade),
			ClosedTrades: make([]*types.Trade, 0),
			Version:      "1.0.0",
		},
	}
}

// SaveState persists the current state to disk
func (sm *StateManager) SaveState() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.state.LastSaved = time.Now()
	sm.lastSave = sm.state.LastSaved

	data, err := json.MarshalIndent(sm.state, "", "  ")
	if err != nil {
		return err
	}

	// Write to temp file first (atomic write)
	tempPath := sm.filePath + ".tmp"
	if err := os.WriteFile(tempPath, data, 0600); err != nil {
		return err
	}

	return os.Rename(tempPath, sm.filePath)
}

// LoadState loads state from disk
func (sm *StateManager) LoadState() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	data, err := os.ReadFile(sm.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Initialize with empty state
			sm.state = &PersistedState{
				OpenTrades:   make(map[string]*types.Trade),
				ClosedTrades: make([]*types.Trade, 0),
				Version:      "1.0.0",
			}
			return nil
		}
		return err
	}

	return json.Unmarshal(data, sm.state)
}

// SetPortfolio sets the portfolio state
func (sm *StateManager) SetPortfolio(p *types.Portfolio) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.state.Portfolio = p
}

// GetPortfolio gets the portfolio state
func (sm *StateManager) GetPortfolio() *types.Portfolio {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.state.Portfolio
}

// AddOpenTrade adds an open trade
func (sm *StateManager) AddOpenTrade(trade *types.Trade) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.state.OpenTrades[trade.ID] = trade
}

// GetOpenTrades returns all open trades
func (sm *StateManager) GetOpenTrades() map[string]*types.Trade {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	result := make(map[string]*types.Trade)
	for k, v := range sm.state.OpenTrades {
		result[k] = v
	}
	return result
}

// CloseTrade moves a trade from open to closed
func (sm *StateManager) CloseTrade(tradeID string, sellPrice float64, reason types.ExitReason) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	trade, ok := sm.state.OpenTrades[tradeID]
	if !ok {
		return nil // Trade not found
	}

	trade.Status = types.Closed
	trade.SellPrice = &sellPrice
	now := time.Now()
	trade.TimeSold = &now
	trade.ExitReason = &reason

	profitPct := (sellPrice - trade.PurchasePrice) / trade.PurchasePrice * 100
	trade.ProfitPercentage = &profitPct
	trade.ProfitLoss = (sellPrice - trade.PurchasePrice) * float64(trade.Quantity)

	delete(sm.state.OpenTrades, tradeID)
	sm.state.ClosedTrades = append(sm.state.ClosedTrades, trade)

	return nil
}

// GetStats returns portfolio stats
func (sm *StateManager) GetStats() *types.PortfolioStats {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.state.Stats
}

// SetStats sets portfolio stats
func (sm *StateManager) SetStats(stats *types.PortfolioStats) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.state.Stats = stats
}

// =============================================================================
// System Restart Tests
// =============================================================================

// TestPositionRecoveryAfterRestart tests that positions are recovered after system restart
func TestPositionRecoveryAfterRestart(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "state.json")

	gen := fixtures.NewGenerator(42)

	// Phase 1: Create state and save it
	sm1 := NewStateManager(filePath)

	// Create portfolio with positions
	portfolio := gen.NewPortfolioBuilder().
		WithBalance(10000).
		WithInitialBalance(10000).
		Build()
	sm1.SetPortfolio(portfolio)

	// Add multiple open trades
	for i := 0; i < 5; i++ {
		trade := gen.NewTradeBuilder().
			WithPurchasePrice(2.50 + float64(i)*0.5).
			Build()
		sm1.AddOpenTrade(trade)
	}

	// Save state
	err := sm1.SaveState()
	require.NoError(t, err, "Failed to save state before restart")

	// Phase 2: Simulate restart - create new state manager and load
	sm2 := NewStateManager(filePath)
	err = sm2.LoadState()
	require.NoError(t, err, "Failed to load state after restart")

	// Verify positions recovered
	recoveredTrades := sm2.GetOpenTrades()
	assert.Len(t, recoveredTrades, 5, "Expected 5 trades to be recovered")

	// Verify portfolio recovered
	recoveredPortfolio := sm2.GetPortfolio()
	require.NotNil(t, recoveredPortfolio)
	assert.Equal(t, 10000.0, recoveredPortfolio.Balance)
	assert.Equal(t, 10000.0, recoveredPortfolio.InitialBalance)
}

// TestPortfolioStateRestoration tests complete portfolio state restoration
func TestPortfolioStateRestoration(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "state.json")

	gen := fixtures.NewGenerator(42)

	// Phase 1: Create complex portfolio state
	sm1 := NewStateManager(filePath)

	// Create positions with various P&L
	positions := []*types.Position{
		gen.NewPositionBuilder().
			WithSymbol("AAPL240315C00200000").
			WithEntryPrice(3.00).
			WithCurrentPrice(5.50). // profit
			Build(),
		gen.NewPositionBuilder().
			WithSymbol("TSLA240315P00180000").
			WithEntryPrice(4.00).
			WithCurrentPrice(2.00). // loss
			Build(),
		gen.NewPositionBuilder().
			WithSymbol("NVDA240315C00500000").
			WithEntryPrice(2.00).
			WithCurrentPrice(2.00). // break-even
			Build(),
	}

	portfolio := gen.NewPortfolioBuilder().
		WithBalance(8500).
		WithInitialBalance(10000).
		WithPositions(positions).
		Build()
	sm1.SetPortfolio(portfolio)

	// Add corresponding trades
	for i, pos := range positions {
		trade := &types.Trade{
			ID:               pos.ID,
			Ticker:           pos.Symbol,
			UnderlyingSymbol: pos.UnderlyingSymbol,
			Strike:           pos.Strike,
			Expiry:           pos.Expiry,
			OptionType:       pos.OptionType,
			Quantity:         pos.Quantity,
			PurchasePrice:    pos.EntryPrice,
			TimeBought:       pos.OpenedAt,
			Status:           types.Open,
		}
		trade.ID = trade.ID + "_" + string(rune('A'+i))
		sm1.AddOpenTrade(trade)
	}

	// Add portfolio stats
	stats := gen.NewPortfolioStatsBuilder().
		WithTrades(10, 6, 4).
		WithProfitsAndLosses(1200.0, 700.0).
		WithInvestment(10000, 10500).
		Build()
	sm1.SetStats(stats)

	// Save state
	err := sm1.SaveState()
	require.NoError(t, err)

	// Phase 2: Restore and verify
	sm2 := NewStateManager(filePath)
	err = sm2.LoadState()
	require.NoError(t, err)

	// Verify portfolio
	restoredPortfolio := sm2.GetPortfolio()
	require.NotNil(t, restoredPortfolio)
	assert.Equal(t, 8500.0, restoredPortfolio.Balance)
	assert.Equal(t, 10000.0, restoredPortfolio.InitialBalance)
	assert.Len(t, restoredPortfolio.Positions, 3)

	// Verify stats
	restoredStats := sm2.GetStats()
	require.NotNil(t, restoredStats)
	assert.Equal(t, 10, restoredStats.TotalTrades)
	assert.Equal(t, 6, restoredStats.WinningTrades)
	assert.Equal(t, 4, restoredStats.LosingTrades)

	// Verify open trades
	restoredTrades := sm2.GetOpenTrades()
	assert.Len(t, restoredTrades, 3)
}

// TestTradeLogConsistencyAfterRestart tests that trade log remains consistent after restart
func TestTradeLogConsistencyAfterRestart(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "state.json")

	gen := fixtures.NewGenerator(42)

	// Phase 1: Create trades and perform operations
	sm1 := NewStateManager(filePath)

	// Add trades
	tradeIDs := make([]string, 5)
	for i := 0; i < 5; i++ {
		trade := gen.NewTradeBuilder().
			WithPurchasePrice(2.00 + float64(i)*0.25).
			Build()
		tradeIDs[i] = trade.ID
		sm1.AddOpenTrade(trade)
	}

	// Close some trades
	err := sm1.CloseTrade(tradeIDs[0], 4.00, types.ProfitTarget) // profit
	require.NoError(t, err)
	err = sm1.CloseTrade(tradeIDs[2], 0.80, types.StopLoss) // loss
	require.NoError(t, err)

	// Save state
	err = sm1.SaveState()
	require.NoError(t, err)

	// Phase 2: Verify consistency after restart
	sm2 := NewStateManager(filePath)
	err = sm2.LoadState()
	require.NoError(t, err)

	// Verify open trades count (5 - 2 closed = 3 open)
	openTrades := sm2.GetOpenTrades()
	assert.Len(t, openTrades, 3)

	// Verify closed trades not in open
	for _, id := range []string{tradeIDs[0], tradeIDs[2]} {
		_, found := openTrades[id]
		assert.False(t, found, "Closed trade %s should not be in open trades", id)
	}

	// Verify remaining trades are in open
	for _, id := range []string{tradeIDs[1], tradeIDs[3], tradeIDs[4]} {
		_, found := openTrades[id]
		assert.True(t, found, "Trade %s should still be open", id)
	}
}

// TestCrashDuringWriteRecovery tests recovery when crash occurs during write
func TestCrashDuringWriteRecovery(t *testing.T) {
	tempDir := t.TempDir()
	mainPath := filepath.Join(tempDir, "state.json")
	backupPath := filepath.Join(tempDir, "state.json.backup")

	gen := fixtures.NewGenerator(42)

	// Create valid backup file (simulating last known good state)
	backupState := &PersistedState{
		Portfolio: gen.NewPortfolioBuilder().
			WithBalance(10000).
			WithInitialBalance(10000).
			Build(),
		OpenTrades: make(map[string]*types.Trade),
		Version:    "1.0.0",
		LastSaved:  time.Now().Add(-1 * time.Hour),
	}

	// Add a known trade to backup
	backupTrade := gen.NewTradeBuilder().Build()
	backupTrade.ID = "backup_trade_001"
	backupState.OpenTrades[backupTrade.ID] = backupTrade

	backupData, err := json.MarshalIndent(backupState, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(backupPath, backupData, 0600)
	require.NoError(t, err)

	// Simulate corrupted main file (crash during write)
	err = os.WriteFile(mainPath, []byte("{ corrupted json"), 0600)
	require.NoError(t, err)

	// Attempt to load main file - should fail
	mainData, err := os.ReadFile(mainPath)
	require.NoError(t, err)

	var mainState PersistedState
	err = json.Unmarshal(mainData, &mainState)
	assert.Error(t, err, "Main file should be corrupted")

	// Fall back to backup
	backupData, err = os.ReadFile(backupPath)
	require.NoError(t, err)

	var recoveredState PersistedState
	err = json.Unmarshal(backupData, &recoveredState)
	require.NoError(t, err, "Backup should be valid")

	// Verify backup data
	assert.NotNil(t, recoveredState.Portfolio)
	assert.Equal(t, 10000.0, recoveredState.Portfolio.Balance)
	assert.Contains(t, recoveredState.OpenTrades, "backup_trade_001")
}

// TestStateVersionMigration tests handling of state version changes
func TestStateVersionMigration(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "state.json")

	// Create old version state
	oldState := map[string]interface{}{
		"version": "0.9.0",
		"portfolio": map[string]interface{}{
			"balance":         10000.0,
			"initial_balance": 10000.0,
		},
		"open_trades": map[string]interface{}{},
		"last_saved":  time.Now().Format(time.RFC3339),
	}

	data, err := json.MarshalIndent(oldState, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(filePath, data, 0600)
	require.NoError(t, err)

	// Load and detect version
	rawData, err := os.ReadFile(filePath)
	require.NoError(t, err)

	var versionCheck struct {
		Version string `json:"version"`
	}
	err = json.Unmarshal(rawData, &versionCheck)
	require.NoError(t, err)

	assert.Equal(t, "0.9.0", versionCheck.Version)

	// In a real scenario, migration logic would be applied here
	// For the test, we verify that old data can still be read
	var state PersistedState
	err = json.Unmarshal(rawData, &state)
	require.NoError(t, err)

	assert.NotNil(t, state.Portfolio)
	assert.Equal(t, 10000.0, state.Portfolio.Balance)
}

// TestConcurrentStateAccess tests thread-safe state access during recovery
func TestConcurrentStateAccess(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "state.json")

	initGen := fixtures.NewGenerator(42)
	sm := NewStateManager(filePath)

	// Initialize with portfolio
	portfolio := initGen.NewPortfolioBuilder().
		WithBalance(10000).
		WithInitialBalance(10000).
		Build()
	sm.SetPortfolio(portfolio)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	errors := make(chan error, 100)

	// Concurrent writers
	for i := 0; i < 10; i++ {
		wg.Add(1)
		workerID := i
		go func(id int) {
			defer wg.Done()
			// Each goroutine gets its own generator (rand.Rand is not thread-safe)
			gen := fixtures.NewGenerator(int64(42 + id))
			for j := 0; j < 10; j++ {
				select {
				case <-ctx.Done():
					return
				default:
				}

				trade := gen.NewTradeBuilder().
					WithPurchasePrice(float64(id) + float64(j)*0.1).
					Build()
				trade.ID = trade.ID + "_" + string(rune('A'+id)) + string(rune('0'+j))
				sm.AddOpenTrade(trade)

				if err := sm.SaveState(); err != nil {
					errors <- err
				}
				time.Sleep(1 * time.Millisecond)
			}
		}(workerID)
	}

	// Concurrent readers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				_ = sm.GetOpenTrades()
				_ = sm.GetPortfolio()
				time.Sleep(500 * time.Microsecond)
			}
		}()
	}

	wg.Wait()
	close(errors)

	// Check for errors
	var errs []error
	for err := range errors {
		errs = append(errs, err)
	}

	assert.Empty(t, errs, "No errors expected during concurrent access")

	// Verify final state is consistent
	err := sm.LoadState()
	require.NoError(t, err)

	trades := sm.GetOpenTrades()
	assert.NotEmpty(t, trades, "Should have some trades saved")
}

// TestIncrementalStateRecovery tests recovery of incrementally saved state
func TestIncrementalStateRecovery(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "state.json")

	gen := fixtures.NewGenerator(42)
	sm := NewStateManager(filePath)

	// Initialize
	portfolio := gen.NewPortfolioBuilder().
		WithBalance(10000).
		WithInitialBalance(10000).
		Build()
	sm.SetPortfolio(portfolio)

	// Add trades incrementally with saves
	addedTrades := make([]string, 0)

	for i := 0; i < 5; i++ {
		trade := gen.NewTradeBuilder().Build()
		trade.ID = "incremental_" + string(rune('A'+i))
		sm.AddOpenTrade(trade)
		addedTrades = append(addedTrades, trade.ID)

		err := sm.SaveState()
		require.NoError(t, err)

		// Close one trade every other iteration
		if i%2 == 1 && i > 0 {
			err = sm.CloseTrade(addedTrades[i-1], 4.0, types.ProfitTarget)
			require.NoError(t, err)
			err = sm.SaveState()
			require.NoError(t, err)
		}
	}

	// Recover and verify
	sm2 := NewStateManager(filePath)
	err := sm2.LoadState()
	require.NoError(t, err)

	openTrades := sm2.GetOpenTrades()
	// 5 total, 2 closed = 3 open
	assert.Len(t, openTrades, 3)
}

// TestEmptyStateRecovery tests recovery with no prior state
func TestEmptyStateRecovery(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "nonexistent_state.json")

	sm := NewStateManager(filePath)
	err := sm.LoadState()
	require.NoError(t, err, "Loading non-existent state should not error")

	// Verify empty state is initialized
	portfolio := sm.GetPortfolio()
	assert.Nil(t, portfolio, "Portfolio should be nil for new state")

	trades := sm.GetOpenTrades()
	assert.Empty(t, trades, "No trades should exist")
}

// TestLargeStateRecovery tests recovery of large state files
func TestLargeStateRecovery(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping large state recovery test in short mode")
	}

	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "state.json")

	gen := fixtures.NewGenerator(42)
	sm := NewStateManager(filePath)

	// Create large state
	numTrades := 1000
	for i := 0; i < numTrades; i++ {
		trade := gen.NewTradeBuilder().Build()
		trade.ID = "large_state_trade_" + string(rune(i))
		sm.AddOpenTrade(trade)
	}

	// Save large state
	start := time.Now()
	err := sm.SaveState()
	require.NoError(t, err)
	saveTime := time.Since(start)

	// Verify file size
	info, err := os.Stat(filePath)
	require.NoError(t, err)
	t.Logf("State file size: %d bytes, save time: %v", info.Size(), saveTime)

	// Recovery time
	sm2 := NewStateManager(filePath)
	start = time.Now()
	err = sm2.LoadState()
	require.NoError(t, err)
	loadTime := time.Since(start)

	t.Logf("Load time: %v", loadTime)

	// Verify all trades recovered
	trades := sm2.GetOpenTrades()
	assert.Len(t, trades, numTrades)
}
