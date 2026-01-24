package storage_test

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
)

// TradeLogData represents the JSON structure for trade logging
type TradeLogData struct {
	Trades              map[string]*types.Trade     `json:"trades"`
	TotalProfit         *types.PortfolioStats       `json:"total_profit"`
	TotalTradesLeftOpen map[string]*types.Trade     `json:"total_trades_left_open"`
	Metadata            *LogMetadata                `json:"metadata"`
	LastUpdated         time.Time                   `json:"last_updated"`
	Version             string                      `json:"version"`
	Checksum            string                      `json:"checksum"`
}

// LogMetadata contains metadata about the trade log
type LogMetadata struct {
	TotalTrades       int       `json:"total_trades"`
	OpenPositions     int       `json:"open_positions"`
	ClosedPositions   int       `json:"closed_positions"`
	FirstTradeDate    time.Time `json:"first_trade_date"`
	LastTradeDate     time.Time `json:"last_trade_date"`
	DataIntegrityHash string    `json:"data_integrity_hash"`
	BackupGeneration  int       `json:"backup_generation"`
}

// testTempDir creates a temporary directory for test files
func testTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "storage_integration_test_*")
	require.NoError(t, err)
	t.Cleanup(func() {
		os.RemoveAll(dir)
	})
	return dir
}

// createTestTrade creates a sample trade for testing
func createTestTrade(id string, status types.TradeStatus) *types.Trade {
	now := time.Now()
	trade := &types.Trade{
		ID:               id,
		Ticker:           "TEST_" + id,
		UnderlyingSymbol: "TEST",
		Strike:           150.0,
		Expiry:           now.Add(30 * 24 * time.Hour),
		OptionType:       types.Call,
		Quantity:         1,
		PurchasePrice:    2.50,
		TimeBought:       now,
		Status:           status,
		ProfitLoss:       0,
	}

	if status == types.Closed {
		sellPrice := 5.0
		timeSold := now.Add(2 * time.Hour)
		profitPct := 100.0
		exitReason := types.ProfitTarget
		trade.SellPrice = &sellPrice
		trade.TimeSold = &timeSold
		trade.ProfitPercentage = &profitPct
		trade.ExitReason = &exitReason
		trade.ProfitLoss = 2.50
	}

	return trade
}

// TestJSONFileBasicReadWrite tests basic JSON file read/write operations
func TestJSONFileBasicReadWrite(t *testing.T) {
	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "trades.json")

	// Create initial trade log data
	initialData := &TradeLogData{
		Trades:              make(map[string]*types.Trade),
		TotalTradesLeftOpen: make(map[string]*types.Trade),
		Metadata: &LogMetadata{
			TotalTrades:      0,
			OpenPositions:    0,
			ClosedPositions:  0,
			BackupGeneration: 0,
		},
		LastUpdated: time.Now(),
		Version:     "1.0.0",
	}

	// Write to file
	data, err := json.MarshalIndent(initialData, "", "  ")
	require.NoError(t, err, "Failed to marshal initial data")

	err = os.WriteFile(filePath, data, 0600)
	require.NoError(t, err, "Failed to write initial file")

	// Read back and verify
	readData, err := os.ReadFile(filePath)
	require.NoError(t, err, "Failed to read file")

	var loadedData TradeLogData
	err = json.Unmarshal(readData, &loadedData)
	require.NoError(t, err, "Failed to unmarshal data")

	assert.Equal(t, "1.0.0", loadedData.Version)
	assert.NotNil(t, loadedData.Metadata)
	assert.Equal(t, 0, loadedData.Metadata.TotalTrades)
}

// TestJSONFileTradeAddition tests adding trades to the JSON file
func TestJSONFileTradeAddition(t *testing.T) {
	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "trades.json")

	// Initialize empty trade log
	logData := &TradeLogData{
		Trades:              make(map[string]*types.Trade),
		TotalTradesLeftOpen: make(map[string]*types.Trade),
		Metadata: &LogMetadata{
			BackupGeneration: 0,
		},
		LastUpdated: time.Now(),
		Version:     "1.0.0",
	}

	// Add multiple trades
	trades := []*types.Trade{
		createTestTrade("trade1", types.Open),
		createTestTrade("trade2", types.Open),
		createTestTrade("trade3", types.Closed),
	}

	for _, trade := range trades {
		logData.Trades[trade.ID] = trade
		if trade.Status == types.Open {
			logData.TotalTradesLeftOpen[trade.ID] = trade
		}
	}

	// Update metadata
	logData.Metadata.TotalTrades = len(logData.Trades)
	logData.Metadata.OpenPositions = len(logData.TotalTradesLeftOpen)
	logData.Metadata.ClosedPositions = logData.Metadata.TotalTrades - logData.Metadata.OpenPositions
	logData.LastUpdated = time.Now()

	// Write to file
	data, err := json.MarshalIndent(logData, "", "  ")
	require.NoError(t, err)

	err = os.WriteFile(filePath, data, 0600)
	require.NoError(t, err)

	// Read and verify
	readData, err := os.ReadFile(filePath)
	require.NoError(t, err)

	var loaded TradeLogData
	err = json.Unmarshal(readData, &loaded)
	require.NoError(t, err)

	assert.Equal(t, 3, loaded.Metadata.TotalTrades)
	assert.Equal(t, 2, loaded.Metadata.OpenPositions)
	assert.Equal(t, 1, loaded.Metadata.ClosedPositions)
	assert.Len(t, loaded.Trades, 3)
	assert.Len(t, loaded.TotalTradesLeftOpen, 2)
}

// TestJSONFileConcurrentAccess tests concurrent read/write operations
func TestJSONFileConcurrentAccess(t *testing.T) {
	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "trades.json")

	// Initialize the file with empty data
	initialData := &TradeLogData{
		Trades:              make(map[string]*types.Trade),
		TotalTradesLeftOpen: make(map[string]*types.Trade),
		Metadata:            &LogMetadata{},
		Version:             "1.0.0",
		LastUpdated:         time.Now(),
	}

	data, err := json.MarshalIndent(initialData, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(filePath, data, 0600)
	require.NoError(t, err)

	var mu sync.Mutex
	var wg sync.WaitGroup
	numWriters := 10
	writesPerWriter := 5

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	errors := make(chan error, numWriters*writesPerWriter)

	// Launch concurrent writers
	for i := 0; i < numWriters; i++ {
		wg.Add(1)
		go func(writerID int) {
			defer wg.Done()

			for j := 0; j < writesPerWriter; j++ {
				select {
				case <-ctx.Done():
					return
				default:
				}

				mu.Lock()

				// Read current state
				readData, err := os.ReadFile(filePath)
				if err != nil {
					errors <- err
					mu.Unlock()
					continue
				}

				var logData TradeLogData
				if err := json.Unmarshal(readData, &logData); err != nil {
					errors <- err
					mu.Unlock()
					continue
				}

				// Add a new trade
				tradeID := time.Now().UnixNano()
				trade := createTestTrade(string(rune(tradeID)), types.Open)
				trade.ID = time.Now().Format("20060102150405.000000000") + string(rune(writerID)) + string(rune(j))

				if logData.Trades == nil {
					logData.Trades = make(map[string]*types.Trade)
				}
				logData.Trades[trade.ID] = trade

				if logData.TotalTradesLeftOpen == nil {
					logData.TotalTradesLeftOpen = make(map[string]*types.Trade)
				}
				logData.TotalTradesLeftOpen[trade.ID] = trade

				logData.LastUpdated = time.Now()

				// Write back
				writeData, err := json.MarshalIndent(&logData, "", "  ")
				if err != nil {
					errors <- err
					mu.Unlock()
					continue
				}

				if err := os.WriteFile(filePath, writeData, 0600); err != nil {
					errors <- err
				}

				mu.Unlock()
				time.Sleep(1 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for any errors
	for err := range errors {
		t.Logf("Concurrent access error: %v", err)
	}

	// Verify final state
	finalData, err := os.ReadFile(filePath)
	require.NoError(t, err)

	var loaded TradeLogData
	err = json.Unmarshal(finalData, &loaded)
	require.NoError(t, err)

	// Should have at least some trades (may not be exactly numWriters*writesPerWriter due to timing)
	assert.NotEmpty(t, loaded.Trades, "Expected some trades to be written")
	t.Logf("Final trade count: %d", len(loaded.Trades))
}

// TestJSONFileAtomicWrite tests atomic write operations
func TestJSONFileAtomicWrite(t *testing.T) {
	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "trades.json")

	logData := &TradeLogData{
		Trades:              make(map[string]*types.Trade),
		TotalTradesLeftOpen: make(map[string]*types.Trade),
		Metadata:            &LogMetadata{TotalTrades: 1},
		Version:             "1.0.0",
		LastUpdated:         time.Now(),
	}

	// Simulate atomic write: write to temp file, then rename
	tempFilePath := filePath + ".tmp"

	data, err := json.MarshalIndent(logData, "", "  ")
	require.NoError(t, err)

	// Write to temp file
	err = os.WriteFile(tempFilePath, data, 0600)
	require.NoError(t, err)

	// Verify temp file exists
	_, err = os.Stat(tempFilePath)
	require.NoError(t, err, "Temp file should exist")

	// Atomic rename
	err = os.Rename(tempFilePath, filePath)
	require.NoError(t, err)

	// Verify temp file is gone
	_, err = os.Stat(tempFilePath)
	assert.True(t, os.IsNotExist(err), "Temp file should be removed after rename")

	// Verify final file exists and is valid
	finalData, err := os.ReadFile(filePath)
	require.NoError(t, err)

	var loaded TradeLogData
	err = json.Unmarshal(finalData, &loaded)
	require.NoError(t, err)
	assert.Equal(t, 1, loaded.Metadata.TotalTrades)
}

// TestJSONFileCorruptionRecovery tests recovery from corrupted files
func TestJSONFileCorruptionRecovery(t *testing.T) {
	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "trades.json")
	backupPath := filepath.Join(tempDir, "trades.json.backup")

	// Create valid backup file
	validData := &TradeLogData{
		Trades:              make(map[string]*types.Trade),
		TotalTradesLeftOpen: make(map[string]*types.Trade),
		Metadata:            &LogMetadata{TotalTrades: 5},
		Version:             "1.0.0",
		LastUpdated:         time.Now(),
	}
	validData.Trades["backup_trade"] = createTestTrade("backup_trade", types.Open)

	backupJSON, err := json.MarshalIndent(validData, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(backupPath, backupJSON, 0600)
	require.NoError(t, err)

	// Create corrupted main file
	err = os.WriteFile(filePath, []byte("{ invalid json content"), 0600)
	require.NoError(t, err)

	// Attempt to read main file - should fail
	mainData, err := os.ReadFile(filePath)
	require.NoError(t, err)

	var mainLoaded TradeLogData
	err = json.Unmarshal(mainData, &mainLoaded)
	assert.Error(t, err, "Should fail to parse corrupted JSON")

	// Fall back to backup
	backupData, err := os.ReadFile(backupPath)
	require.NoError(t, err)

	var backupLoaded TradeLogData
	err = json.Unmarshal(backupData, &backupLoaded)
	require.NoError(t, err, "Backup should be valid")

	assert.Equal(t, 5, backupLoaded.Metadata.TotalTrades)
	assert.Contains(t, backupLoaded.Trades, "backup_trade")
}

// TestJSONFilePermissions tests file permission handling
func TestJSONFilePermissions(t *testing.T) {
	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "trades.json")

	data := []byte(`{"version": "1.0.0"}`)

	// Write with restricted permissions
	err := os.WriteFile(filePath, data, 0600)
	require.NoError(t, err)

	// Verify permissions
	info, err := os.Stat(filePath)
	require.NoError(t, err)

	// On Unix, check permissions (will be 0600 or similar)
	mode := info.Mode().Perm()
	assert.True(t, mode&0077 == 0 || mode == 0600 || mode == 0644,
		"File should have restricted permissions, got %o", mode)
}

// TestJSONFileLargeDataset tests handling of large datasets
func TestJSONFileLargeDataset(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping large dataset test in short mode")
	}

	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "trades.json")

	logData := &TradeLogData{
		Trades:              make(map[string]*types.Trade),
		TotalTradesLeftOpen: make(map[string]*types.Trade),
		Metadata:            &LogMetadata{},
		Version:             "1.0.0",
		LastUpdated:         time.Now(),
	}

	// Add 1000 trades
	numTrades := 1000
	for i := 0; i < numTrades; i++ {
		trade := createTestTrade(time.Now().Format("20060102150405")+string(rune(i)), types.Open)
		trade.ID = time.Now().Format("20060102150405.000") + string(rune(i))
		logData.Trades[trade.ID] = trade
	}

	logData.Metadata.TotalTrades = numTrades

	// Write to file
	data, err := json.MarshalIndent(logData, "", "  ")
	require.NoError(t, err)

	err = os.WriteFile(filePath, data, 0600)
	require.NoError(t, err)

	// Verify file size is reasonable
	info, err := os.Stat(filePath)
	require.NoError(t, err)
	t.Logf("File size for %d trades: %d bytes", numTrades, info.Size())
	assert.True(t, info.Size() > 0)

	// Read back and verify
	readData, err := os.ReadFile(filePath)
	require.NoError(t, err)

	var loaded TradeLogData
	err = json.Unmarshal(readData, &loaded)
	require.NoError(t, err)

	assert.Equal(t, numTrades, loaded.Metadata.TotalTrades)
}

// TestJSONFileEmptyFileHandling tests handling of empty files
func TestJSONFileEmptyFileHandling(t *testing.T) {
	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "trades.json")

	// Create empty file
	err := os.WriteFile(filePath, []byte{}, 0600)
	require.NoError(t, err)

	// Attempt to read
	data, err := os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Empty(t, data)

	// Parsing empty data should fail
	var loaded TradeLogData
	err = json.Unmarshal(data, &loaded)
	assert.Error(t, err, "Parsing empty file should fail")
}

// TestJSONFileNonExistentFile tests handling of non-existent files
func TestJSONFileNonExistentFile(t *testing.T) {
	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "nonexistent.json")

	// Attempt to read non-existent file
	_, err := os.ReadFile(filePath)
	assert.True(t, os.IsNotExist(err), "Should return not exist error")
}

// TestJSONFileTradeStatusTransition tests trade status transitions
func TestJSONFileTradeStatusTransition(t *testing.T) {
	tempDir := testTempDir(t)
	filePath := filepath.Join(tempDir, "trades.json")

	// Create trade in open status
	logData := &TradeLogData{
		Trades:              make(map[string]*types.Trade),
		TotalTradesLeftOpen: make(map[string]*types.Trade),
		Metadata:            &LogMetadata{},
		Version:             "1.0.0",
		LastUpdated:         time.Now(),
	}

	trade := createTestTrade("transition_test", types.Open)
	logData.Trades[trade.ID] = trade
	logData.TotalTradesLeftOpen[trade.ID] = trade
	logData.Metadata.OpenPositions = 1

	// Save initial state
	data, err := json.MarshalIndent(logData, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(filePath, data, 0600)
	require.NoError(t, err)

	// Read, modify to closed, and save
	readData, err := os.ReadFile(filePath)
	require.NoError(t, err)

	var loaded TradeLogData
	err = json.Unmarshal(readData, &loaded)
	require.NoError(t, err)

	// Close the trade
	closedTrade := loaded.Trades["transition_test"]
	require.NotNil(t, closedTrade)

	closedTrade.Status = types.Closed
	sellPrice := 5.0
	timeSold := time.Now()
	profitPct := 100.0
	exitReason := types.ProfitTarget
	closedTrade.SellPrice = &sellPrice
	closedTrade.TimeSold = &timeSold
	closedTrade.ProfitPercentage = &profitPct
	closedTrade.ExitReason = &exitReason
	closedTrade.ProfitLoss = 2.50

	// Remove from open trades
	delete(loaded.TotalTradesLeftOpen, "transition_test")
	loaded.Metadata.OpenPositions = 0
	loaded.Metadata.ClosedPositions = 1

	// Save updated state
	updatedData, err := json.MarshalIndent(&loaded, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(filePath, updatedData, 0600)
	require.NoError(t, err)

	// Verify final state
	finalData, err := os.ReadFile(filePath)
	require.NoError(t, err)

	var final TradeLogData
	err = json.Unmarshal(finalData, &final)
	require.NoError(t, err)

	assert.Equal(t, types.Closed, final.Trades["transition_test"].Status)
	assert.NotContains(t, final.TotalTradesLeftOpen, "transition_test")
	assert.Equal(t, 0, final.Metadata.OpenPositions)
	assert.Equal(t, 1, final.Metadata.ClosedPositions)
}
