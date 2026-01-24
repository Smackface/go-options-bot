package storage_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/options-bot/pkg/types"
)

// StateData represents persisted application state
type StateData struct {
	Portfolio          *types.Portfolio           `json:"portfolio"`
	OpenTrades         map[string]*types.Position `json:"open_trades"`
	ClosedTrades       []*types.ClosedPosition    `json:"closed_trades"`
	TradingSession     *TradingSession            `json:"trading_session"`
	PerformanceMetrics *PerformanceMetrics        `json:"performance_metrics"`
	LastRuntime        time.Time                  `json:"last_runtime"`
	StateVersion       string                     `json:"state_version"`
	AppVersion         string                     `json:"app_version"`
	Checksum           string                     `json:"checksum"`
}

// TradingSession contains current trading session info
type TradingSession struct {
	SessionID        string    `json:"session_id"`
	StartTime        time.Time `json:"start_time"`
	LastActivity     time.Time `json:"last_activity"`
	ActiveStrategies []string  `json:"active_strategies"`
	IsActive         bool      `json:"is_active"`
}

// PerformanceMetrics contains performance tracking data
type PerformanceMetrics struct {
	TotalTrades    int     `json:"total_trades"`
	WinRate        float64 `json:"win_rate"`
	TotalProfitPct float64 `json:"total_profit_pct"`
	MaxDrawdown    float64 `json:"max_drawdown"`
}

// calculateChecksum computes a SHA256 checksum for state data
func calculateChecksum(state *StateData) string {
	// Clear checksum before calculation
	originalChecksum := state.Checksum
	state.Checksum = ""

	data, _ := json.Marshal(state)
	hash := sha256.Sum256(data)
	checksum := hex.EncodeToString(hash[:])

	state.Checksum = originalChecksum
	return checksum
}

// createTestPosition creates a sample position for testing
func createTestPosition(id string, status types.PositionStatus) *types.Position {
	now := time.Now()
	return &types.Position{
		ID:               id,
		Symbol:           "TEST_" + id,
		UnderlyingSymbol: "TEST",
		Strike:           150.0,
		Expiry:           now.Add(30 * 24 * time.Hour),
		OptionType:       types.Call,
		Quantity:         1,
		EntryPrice:       2.50,
		CurrentPrice:     3.00,
		ProfitLoss:       0.50,
		ProfitLossPercent: 20.0,
		Status:           status,
		OpenedAt:         now,
		LastUpdated:      now,
		ProfitTarget:     5.00,
		StopLoss:         1.00,
	}
}

// createTestPortfolio creates a sample portfolio for testing
func createTestPortfolio() *types.Portfolio {
	now := time.Now()
	return &types.Portfolio{
		Balance:        10000.0,
		InitialBalance: 10000.0,
		Positions:      []*types.Position{},
		TotalValue:     10000.0,
		TotalPL:        0,
		TotalPLPercent: 0,
		LastUpdated:    now,
	}
}

// TestStateSaveAndLoad tests basic state save and load operations
func TestStateSaveAndLoad(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")

	// Create test state
	state := &StateData{
		Portfolio:  createTestPortfolio(),
		OpenTrades: make(map[string]*types.Position),
		TradingSession: &TradingSession{
			SessionID:        "session_001",
			StartTime:        time.Now(),
			LastActivity:     time.Now(),
			ActiveStrategies: []string{"fotm_mispricing"},
			IsActive:         true,
		},
		PerformanceMetrics: &PerformanceMetrics{
			TotalTrades:    10,
			WinRate:        0.6,
			TotalProfitPct: 15.5,
			MaxDrawdown:    0.05,
		},
		LastRuntime:  time.Now(),
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}

	// Calculate and set checksum
	state.Checksum = calculateChecksum(state)

	// Save state
	data, err := json.MarshalIndent(state, "", "  ")
	require.NoError(t, err)

	err = os.WriteFile(stateFile, data, 0600)
	require.NoError(t, err)

	// Load state
	loadedData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var loaded StateData
	err = json.Unmarshal(loadedData, &loaded)
	require.NoError(t, err)

	// Verify loaded state
	assert.Equal(t, state.StateVersion, loaded.StateVersion)
	assert.Equal(t, state.AppVersion, loaded.AppVersion)
	assert.NotNil(t, loaded.Portfolio)
	assert.Equal(t, 10000.0, loaded.Portfolio.Balance)
	assert.NotNil(t, loaded.TradingSession)
	assert.Equal(t, "session_001", loaded.TradingSession.SessionID)
	assert.NotNil(t, loaded.PerformanceMetrics)
	assert.Equal(t, 10, loaded.PerformanceMetrics.TotalTrades)
}

// TestStateWithOpenPositions tests state persistence with open positions
func TestStateWithOpenPositions(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")

	portfolio := createTestPortfolio()
	positions := []*types.Position{
		createTestPosition("pos1", types.PositionOpen),
		createTestPosition("pos2", types.PositionOpen),
	}
	portfolio.Positions = positions
	portfolio.TotalValue = 10005.0
	portfolio.TotalPL = 5.0
	portfolio.TotalPLPercent = 0.05

	state := &StateData{
		Portfolio:  portfolio,
		OpenTrades: make(map[string]*types.Position),
		TradingSession: &TradingSession{
			SessionID: "session_002",
			IsActive:  true,
		},
		LastRuntime:  time.Now(),
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}

	for _, pos := range positions {
		state.OpenTrades[pos.ID] = pos
	}

	state.Checksum = calculateChecksum(state)

	// Save
	data, err := json.MarshalIndent(state, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(stateFile, data, 0600)
	require.NoError(t, err)

	// Load and verify
	loadedData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var loaded StateData
	err = json.Unmarshal(loadedData, &loaded)
	require.NoError(t, err)

	assert.Len(t, loaded.OpenTrades, 2)
	assert.Contains(t, loaded.OpenTrades, "pos1")
	assert.Contains(t, loaded.OpenTrades, "pos2")
	assert.Len(t, loaded.Portfolio.Positions, 2)
}

// TestStateWithClosedTrades tests state persistence with closed trades
func TestStateWithClosedTrades(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")

	closedPos := createTestPosition("closed1", types.PositionClosed)
	closedTrade := &types.ClosedPosition{
		Position:       closedPos,
		ExitPrice:      5.0,
		ExitReason:     types.ProfitTarget,
		ClosedAt:       time.Now(),
		FinalPL:        2.50,
		FinalPLPercent: 100.0,
	}

	state := &StateData{
		Portfolio:    createTestPortfolio(),
		OpenTrades:   make(map[string]*types.Position),
		ClosedTrades: []*types.ClosedPosition{closedTrade},
		TradingSession: &TradingSession{
			SessionID: "session_003",
			IsActive:  true,
		},
		LastRuntime:  time.Now(),
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}

	state.Portfolio.Balance = 10002.50
	state.Portfolio.TotalPL = 2.50
	state.Checksum = calculateChecksum(state)

	// Save
	data, err := json.MarshalIndent(state, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(stateFile, data, 0600)
	require.NoError(t, err)

	// Load and verify
	loadedData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var loaded StateData
	err = json.Unmarshal(loadedData, &loaded)
	require.NoError(t, err)

	require.Len(t, loaded.ClosedTrades, 1)
	assert.Equal(t, "closed1", loaded.ClosedTrades[0].Position.ID)
	assert.Equal(t, 5.0, loaded.ClosedTrades[0].ExitPrice)
	assert.Equal(t, types.ProfitTarget, loaded.ClosedTrades[0].ExitReason)
	assert.Equal(t, 100.0, loaded.ClosedTrades[0].FinalPLPercent)
}

// TestStateChecksumValidation tests checksum validation for integrity
func TestStateChecksumValidation(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")

	state := &StateData{
		Portfolio:  createTestPortfolio(),
		OpenTrades: make(map[string]*types.Position),
		TradingSession: &TradingSession{
			SessionID: "session_004",
			IsActive:  true,
		},
		LastRuntime:  time.Now(),
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}

	state.Checksum = calculateChecksum(state)

	// Save
	data, err := json.MarshalIndent(state, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(stateFile, data, 0600)
	require.NoError(t, err)

	// Load and verify checksum
	loadedData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var loaded StateData
	err = json.Unmarshal(loadedData, &loaded)
	require.NoError(t, err)

	// Verify checksum matches
	expectedChecksum := loaded.Checksum
	calculatedChecksum := calculateChecksum(&loaded)
	assert.Equal(t, expectedChecksum, calculatedChecksum, "Checksum should match")
}

// TestStateChecksumTamperDetection tests that tampering is detected
func TestStateChecksumTamperDetection(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")

	state := &StateData{
		Portfolio:  createTestPortfolio(),
		OpenTrades: make(map[string]*types.Position),
		TradingSession: &TradingSession{
			SessionID: "session_005",
			IsActive:  true,
		},
		LastRuntime:  time.Now(),
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}

	state.Checksum = calculateChecksum(state)

	// Save
	data, err := json.MarshalIndent(state, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(stateFile, data, 0600)
	require.NoError(t, err)

	// Load, modify, and check checksum
	loadedData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var loaded StateData
	err = json.Unmarshal(loadedData, &loaded)
	require.NoError(t, err)

	// Tamper with data
	loaded.Portfolio.Balance = 999999.99

	// Checksum should no longer match
	originalChecksum := loaded.Checksum
	calculatedChecksum := calculateChecksum(&loaded)
	assert.NotEqual(t, originalChecksum, calculatedChecksum, "Checksum should not match after tampering")
}

// TestStateRecoveryFromBackup tests state recovery from backup
func TestStateRecoveryFromBackup(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")
	backupFile := filepath.Join(tempDir, "state.json.backup")

	// Create valid backup
	backupState := &StateData{
		Portfolio:  createTestPortfolio(),
		OpenTrades: make(map[string]*types.Position),
		TradingSession: &TradingSession{
			SessionID: "backup_session",
			IsActive:  false,
		},
		LastRuntime:  time.Now().Add(-1 * time.Hour),
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}
	backupState.Portfolio.Balance = 9500.0
	backupState.Checksum = calculateChecksum(backupState)

	backupData, err := json.MarshalIndent(backupState, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(backupFile, backupData, 0600)
	require.NoError(t, err)

	// Create corrupted main state file
	err = os.WriteFile(stateFile, []byte("corrupted data {{{"), 0600)
	require.NoError(t, err)

	// Attempt to load main state - should fail
	mainData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var mainState StateData
	err = json.Unmarshal(mainData, &mainState)
	assert.Error(t, err, "Main state should fail to parse")

	// Load backup instead
	backupLoadData, err := os.ReadFile(backupFile)
	require.NoError(t, err)

	var recoveredState StateData
	err = json.Unmarshal(backupLoadData, &recoveredState)
	require.NoError(t, err, "Backup should parse successfully")

	// Verify backup content
	assert.Equal(t, "backup_session", recoveredState.TradingSession.SessionID)
	assert.Equal(t, 9500.0, recoveredState.Portfolio.Balance)
}

// TestStateConcurrentUpdates tests concurrent state updates
func TestStateConcurrentUpdates(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")

	// Initialize state
	initialState := &StateData{
		Portfolio:  createTestPortfolio(),
		OpenTrades: make(map[string]*types.Position),
		TradingSession: &TradingSession{
			SessionID: "concurrent_test",
			IsActive:  true,
		},
		LastRuntime:  time.Now(),
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}
	initialState.Checksum = calculateChecksum(initialState)

	initialData, err := json.MarshalIndent(initialState, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(stateFile, initialData, 0600)
	require.NoError(t, err)

	var mu sync.Mutex
	var wg sync.WaitGroup
	numUpdaters := 5
	updatesPerRoutine := 10

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for i := 0; i < numUpdaters; i++ {
		wg.Add(1)
		go func(updaterID int) {
			defer wg.Done()

			for j := 0; j < updatesPerRoutine; j++ {
				select {
				case <-ctx.Done():
					return
				default:
				}

				mu.Lock()

				// Read current state
				data, err := os.ReadFile(stateFile)
				if err != nil {
					mu.Unlock()
					continue
				}

				var state StateData
				if err := json.Unmarshal(data, &state); err != nil {
					mu.Unlock()
					continue
				}

				// Update state
				state.LastRuntime = time.Now()
				if state.PerformanceMetrics == nil {
					state.PerformanceMetrics = &PerformanceMetrics{}
				}
				state.PerformanceMetrics.TotalTrades++
				state.Checksum = calculateChecksum(&state)

				// Write back
				updatedData, err := json.MarshalIndent(&state, "", "  ")
				if err != nil {
					mu.Unlock()
					continue
				}

				os.WriteFile(stateFile, updatedData, 0600)
				mu.Unlock()

				time.Sleep(1 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()

	// Verify final state is valid
	finalData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var finalState StateData
	err = json.Unmarshal(finalData, &finalState)
	require.NoError(t, err)

	// Verify checksum
	expectedChecksum := finalState.Checksum
	calculatedChecksum := calculateChecksum(&finalState)
	assert.Equal(t, expectedChecksum, calculatedChecksum)

	t.Logf("Final trade count: %d", finalState.PerformanceMetrics.TotalTrades)
}

// TestStateVersionMigration tests state version handling
func TestStateVersionMigration(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")

	// Create old version state
	oldState := &StateData{
		Portfolio:  createTestPortfolio(),
		OpenTrades: make(map[string]*types.Position),
		TradingSession: &TradingSession{
			SessionID: "old_session",
		},
		StateVersion: "0.9.0",
		AppVersion:   "0.9.0",
	}
	oldState.Checksum = calculateChecksum(oldState)

	data, err := json.MarshalIndent(oldState, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(stateFile, data, 0600)
	require.NoError(t, err)

	// Load state
	loadedData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var loaded StateData
	err = json.Unmarshal(loadedData, &loaded)
	require.NoError(t, err)

	// Check version and decide if migration is needed
	if loaded.StateVersion != "1.0.0" {
		// Simulate migration
		loaded.StateVersion = "1.0.0"
		loaded.AppVersion = "1.0.0"
		loaded.Checksum = calculateChecksum(&loaded)

		migratedData, err := json.MarshalIndent(&loaded, "", "  ")
		require.NoError(t, err)
		err = os.WriteFile(stateFile, migratedData, 0600)
		require.NoError(t, err)
	}

	// Verify migrated state
	verifyData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var verifyState StateData
	err = json.Unmarshal(verifyData, &verifyState)
	require.NoError(t, err)

	assert.Equal(t, "1.0.0", verifyState.StateVersion)
}

// TestStateAutoSaveInterval tests periodic state saving
func TestStateAutoSaveInterval(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping auto-save test in short mode")
	}

	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")

	state := &StateData{
		Portfolio:  createTestPortfolio(),
		OpenTrades: make(map[string]*types.Position),
		TradingSession: &TradingSession{
			SessionID: "autosave_test",
			IsActive:  true,
		},
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	saveCount := 0
	var mu sync.Mutex

	// Simulate auto-save goroutine
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				mu.Lock()
				state.LastRuntime = time.Now()
				state.Checksum = calculateChecksum(state)

				data, _ := json.MarshalIndent(state, "", "  ")
				os.WriteFile(stateFile, data, 0600)
				saveCount++
				mu.Unlock()
			}
		}
	}()

	// Simulate activity
	for i := 0; i < 5; i++ {
		mu.Lock()
		state.PerformanceMetrics = &PerformanceMetrics{
			TotalTrades: i + 1,
		}
		mu.Unlock()
		time.Sleep(300 * time.Millisecond)
	}

	cancel()
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	finalCount := saveCount
	mu.Unlock()

	assert.True(t, finalCount >= 2, "Should have saved at least twice, got %d", finalCount)
	t.Logf("Auto-saved %d times", finalCount)
}

// TestStateEmptyPortfolio tests handling of empty portfolio state
func TestStateEmptyPortfolio(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "state.json")

	state := &StateData{
		Portfolio: &types.Portfolio{
			Balance:        0,
			InitialBalance: 0,
			Positions:      []*types.Position{},
			TotalValue:     0,
			LastUpdated:    time.Now(),
		},
		OpenTrades:   make(map[string]*types.Position),
		ClosedTrades: []*types.ClosedPosition{},
		TradingSession: &TradingSession{
			SessionID: "empty_test",
			IsActive:  false,
		},
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}
	state.Checksum = calculateChecksum(state)

	data, err := json.MarshalIndent(state, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(stateFile, data, 0600)
	require.NoError(t, err)

	// Load and verify
	loadedData, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var loaded StateData
	err = json.Unmarshal(loadedData, &loaded)
	require.NoError(t, err)

	assert.Equal(t, 0.0, loaded.Portfolio.Balance)
	assert.Empty(t, loaded.OpenTrades)
	assert.Empty(t, loaded.ClosedTrades)
}

// TestStateFileNotFound tests handling of missing state file
func TestStateFileNotFound(t *testing.T) {
	tempDir := testTempDir(t)
	stateFile := filepath.Join(tempDir, "nonexistent_state.json")

	_, err := os.ReadFile(stateFile)
	assert.True(t, os.IsNotExist(err), "Should return not exist error")

	// Default state should be created
	defaultState := &StateData{
		Portfolio:    createTestPortfolio(),
		OpenTrades:   make(map[string]*types.Position),
		ClosedTrades: []*types.ClosedPosition{},
		TradingSession: &TradingSession{
			SessionID: time.Now().Format("20060102150405"),
			StartTime: time.Now(),
			IsActive:  true,
		},
		StateVersion: "1.0.0",
		AppVersion:   "1.0.0",
	}
	defaultState.Checksum = calculateChecksum(defaultState)

	data, err := json.MarshalIndent(defaultState, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(stateFile, data, 0600)
	require.NoError(t, err)

	// Verify file now exists
	_, err = os.Stat(stateFile)
	assert.NoError(t, err)
}
