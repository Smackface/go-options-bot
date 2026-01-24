package storage_test

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/options-bot/pkg/types"
)

// BackupInfo contains metadata about a backup
type BackupInfo struct {
	SourceFile       string    `json:"source_file"`
	BackupFile       string    `json:"backup_file"`
	BackupTime       time.Time `json:"backup_time"`
	BackupType       string    `json:"backup_type"` // daily, weekly, monthly
	SourceChecksum   string    `json:"source_checksum"`
	BackupChecksum   string    `json:"backup_checksum"`
	OriginalSize     int64     `json:"original_size"`
	CompressedSize   int64     `json:"compressed_size"`
	CompressionRatio float64   `json:"compression_ratio"`
	Compressed       bool      `json:"compressed"`
	Encrypted        bool      `json:"encrypted"`
}

// RetentionPolicy defines backup retention rules
type RetentionPolicy struct {
	DailyBackups   int `json:"daily_backups"`
	WeeklyBackups  int `json:"weekly_backups"`
	MonthlyBackups int `json:"monthly_backups"`
}

// compressData compresses data using gzip
func compressData(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(data); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// decompressData decompresses gzip data
func decompressData(data []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	return io.ReadAll(gz)
}

// calculateFileChecksum calculates SHA256 checksum of file data
func calculateFileChecksum(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// TestBackupCreation tests basic backup file creation
func TestBackupCreation(t *testing.T) {
	tempDir := testTempDir(t)
	sourceFile := filepath.Join(tempDir, "trades.json")
	backupDir := filepath.Join(tempDir, "backups")

	err := os.MkdirAll(backupDir, 0755)
	require.NoError(t, err)

	// Create source file with test data
	testData := &TradeLogData{
		Trades:              make(map[string]*types.Trade),
		TotalTradesLeftOpen: make(map[string]*types.Trade),
		Metadata:            &LogMetadata{TotalTrades: 10},
		Version:             "1.0.0",
		LastUpdated:         time.Now(),
	}
	testData.Trades["trade1"] = createTestTrade("trade1", types.Closed)

	sourceData, err := json.MarshalIndent(testData, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(sourceFile, sourceData, 0600)
	require.NoError(t, err)

	// Create backup
	timestamp := time.Now()
	backupName := timestamp.Format("20060102_150405") + "_trades.json.gz"
	backupPath := filepath.Join(backupDir, backupName)

	// Read source
	originalData, err := os.ReadFile(sourceFile)
	require.NoError(t, err)

	// Compress
	compressedData, err := compressData(originalData)
	require.NoError(t, err)

	// Write backup
	err = os.WriteFile(backupPath, compressedData, 0600)
	require.NoError(t, err)

	// Create backup info
	backupInfo := &BackupInfo{
		SourceFile:       sourceFile,
		BackupFile:       backupName,
		BackupTime:       timestamp,
		BackupType:       "daily",
		SourceChecksum:   calculateFileChecksum(originalData),
		BackupChecksum:   calculateFileChecksum(compressedData),
		OriginalSize:     int64(len(originalData)),
		CompressedSize:   int64(len(compressedData)),
		CompressionRatio: float64(len(compressedData)) / float64(len(originalData)),
		Compressed:       true,
		Encrypted:        false,
	}

	// Verify backup exists
	_, err = os.Stat(backupPath)
	require.NoError(t, err)

	// Verify compression achieved size reduction
	assert.Less(t, backupInfo.CompressedSize, backupInfo.OriginalSize)
	assert.Less(t, backupInfo.CompressionRatio, 1.0)

	t.Logf("Original: %d bytes, Compressed: %d bytes, Ratio: %.2f%%",
		backupInfo.OriginalSize, backupInfo.CompressedSize, backupInfo.CompressionRatio*100)
}

// TestBackupRestore tests restoring from a backup
func TestBackupRestore(t *testing.T) {
	tempDir := testTempDir(t)
	backupDir := filepath.Join(tempDir, "backups")
	restoredFile := filepath.Join(tempDir, "trades_restored.json")

	err := os.MkdirAll(backupDir, 0755)
	require.NoError(t, err)

	// Create source file
	testData := &TradeLogData{
		Trades:              make(map[string]*types.Trade),
		TotalTradesLeftOpen: make(map[string]*types.Trade),
		Metadata:            &LogMetadata{TotalTrades: 5},
		Version:             "1.0.0",
		LastUpdated:         time.Now(),
	}
	testData.Trades["restore_test"] = createTestTrade("restore_test", types.Open)

	sourceData, err := json.MarshalIndent(testData, "", "  ")
	require.NoError(t, err)
	sourceChecksum := calculateFileChecksum(sourceData)

	// Create compressed backup
	compressedData, err := compressData(sourceData)
	require.NoError(t, err)

	backupPath := filepath.Join(backupDir, "backup.json.gz")
	err = os.WriteFile(backupPath, compressedData, 0600)
	require.NoError(t, err)

	// Restore from backup
	backupData, err := os.ReadFile(backupPath)
	require.NoError(t, err)

	decompressedData, err := decompressData(backupData)
	require.NoError(t, err)

	err = os.WriteFile(restoredFile, decompressedData, 0600)
	require.NoError(t, err)

	// Verify restored data
	restoredData, err := os.ReadFile(restoredFile)
	require.NoError(t, err)

	restoredChecksum := calculateFileChecksum(restoredData)
	assert.Equal(t, sourceChecksum, restoredChecksum, "Restored data should match original")

	// Parse and verify content
	var restored TradeLogData
	err = json.Unmarshal(restoredData, &restored)
	require.NoError(t, err)

	assert.Equal(t, 5, restored.Metadata.TotalTrades)
	assert.Contains(t, restored.Trades, "restore_test")
}

// TestBackupIntegrityVerification tests backup integrity checking
func TestBackupIntegrityVerification(t *testing.T) {
	tempDir := testTempDir(t)
	backupDir := filepath.Join(tempDir, "backups")
	metadataFile := filepath.Join(backupDir, "backup_metadata.json")

	err := os.MkdirAll(backupDir, 0755)
	require.NoError(t, err)

	// Create test data
	testData := []byte(`{"test": "data", "value": 123}`)
	checksum := calculateFileChecksum(testData)

	// Create compressed backup
	compressedData, err := compressData(testData)
	require.NoError(t, err)

	backupPath := filepath.Join(backupDir, "integrity_test.json.gz")
	err = os.WriteFile(backupPath, compressedData, 0600)
	require.NoError(t, err)

	// Store metadata
	backupInfo := &BackupInfo{
		BackupFile:     "integrity_test.json.gz",
		BackupTime:     time.Now(),
		SourceChecksum: checksum,
		BackupChecksum: calculateFileChecksum(compressedData),
		Compressed:     true,
	}

	metadataJSON, err := json.MarshalIndent(backupInfo, "", "  ")
	require.NoError(t, err)
	err = os.WriteFile(metadataFile, metadataJSON, 0600)
	require.NoError(t, err)

	// Verify integrity
	storedBackup, err := os.ReadFile(backupPath)
	require.NoError(t, err)

	// Load metadata
	metadataData, err := os.ReadFile(metadataFile)
	require.NoError(t, err)

	var loadedInfo BackupInfo
	err = json.Unmarshal(metadataData, &loadedInfo)
	require.NoError(t, err)

	// Verify backup checksum
	calculatedBackupChecksum := calculateFileChecksum(storedBackup)
	assert.Equal(t, loadedInfo.BackupChecksum, calculatedBackupChecksum, "Backup file integrity check passed")

	// Decompress and verify source checksum
	decompressed, err := decompressData(storedBackup)
	require.NoError(t, err)

	calculatedSourceChecksum := calculateFileChecksum(decompressed)
	assert.Equal(t, loadedInfo.SourceChecksum, calculatedSourceChecksum, "Source data integrity check passed")
}

// TestBackupCorruptionDetection tests detection of corrupted backups
func TestBackupCorruptionDetection(t *testing.T) {
	tempDir := testTempDir(t)
	backupDir := filepath.Join(tempDir, "backups")

	err := os.MkdirAll(backupDir, 0755)
	require.NoError(t, err)

	// Create valid backup
	testData := []byte(`{"valid": "data"}`)
	compressedData, err := compressData(testData)
	require.NoError(t, err)

	originalChecksum := calculateFileChecksum(compressedData)

	backupPath := filepath.Join(backupDir, "corrupted_test.json.gz")
	err = os.WriteFile(backupPath, compressedData, 0600)
	require.NoError(t, err)

	// Corrupt the backup by modifying bytes
	corruptedData := append([]byte{}, compressedData...)
	if len(corruptedData) > 10 {
		corruptedData[10] ^= 0xFF // Flip bits
	}

	corruptedPath := filepath.Join(backupDir, "corrupted_backup.json.gz")
	err = os.WriteFile(corruptedPath, corruptedData, 0600)
	require.NoError(t, err)

	// Read and verify corruption is detected
	readCorrupted, err := os.ReadFile(corruptedPath)
	require.NoError(t, err)

	calculatedChecksum := calculateFileChecksum(readCorrupted)
	assert.NotEqual(t, originalChecksum, calculatedChecksum, "Corrupted file should have different checksum")

	// Attempt to decompress - should fail or produce invalid data
	_, err = decompressData(readCorrupted)
	assert.Error(t, err, "Decompressing corrupted data should fail")
}

// TestBackupRetentionPolicy tests retention policy enforcement
func TestBackupRetentionPolicy(t *testing.T) {
	tempDir := testTempDir(t)
	backupDir := filepath.Join(tempDir, "backups")

	err := os.MkdirAll(backupDir, 0755)
	require.NoError(t, err)

	policy := &RetentionPolicy{
		DailyBackups:   7,
		WeeklyBackups:  4,
		MonthlyBackups: 12,
	}

	// Create more backups than the retention policy allows
	numDailyBackups := 10
	baseTime := time.Now()

	var createdBackups []string
	for i := 0; i < numDailyBackups; i++ {
		backupTime := baseTime.Add(-time.Duration(i) * 24 * time.Hour)
		backupName := "daily_" + backupTime.Format("20060102") + "_backup.json.gz"
		backupPath := filepath.Join(backupDir, backupName)

		testData := []byte(`{"backup": "` + backupName + `"}`)
		compressedData, _ := compressData(testData)
		os.WriteFile(backupPath, compressedData, 0600)
		createdBackups = append(createdBackups, backupName)
	}

	// Apply retention policy - keep only most recent
	files, err := os.ReadDir(backupDir)
	require.NoError(t, err)

	var dailyBackups []string
	for _, f := range files {
		if strings.HasPrefix(f.Name(), "daily_") {
			dailyBackups = append(dailyBackups, f.Name())
		}
	}

	// Sort by date (newest first)
	sort.Sort(sort.Reverse(sort.StringSlice(dailyBackups)))

	// Delete old backups exceeding retention
	if len(dailyBackups) > policy.DailyBackups {
		for _, old := range dailyBackups[policy.DailyBackups:] {
			os.Remove(filepath.Join(backupDir, old))
		}
	}

	// Verify retention
	remainingFiles, err := os.ReadDir(backupDir)
	require.NoError(t, err)

	var remainingDaily []string
	for _, f := range remainingFiles {
		if strings.HasPrefix(f.Name(), "daily_") {
			remainingDaily = append(remainingDaily, f.Name())
		}
	}

	assert.LessOrEqual(t, len(remainingDaily), policy.DailyBackups,
		"Should have at most %d daily backups", policy.DailyBackups)

	t.Logf("Retained %d of %d daily backups", len(remainingDaily), numDailyBackups)
}

// TestBackupRotation tests backup rotation functionality
func TestBackupRotation(t *testing.T) {
	tempDir := testTempDir(t)
	backupDir := filepath.Join(tempDir, "backups")

	err := os.MkdirAll(backupDir, 0755)
	require.NoError(t, err)

	maxBackups := 5

	// Create backups with different timestamps
	for i := 0; i < maxBackups+3; i++ {
		timestamp := time.Now().Add(-time.Duration(i) * time.Hour)
		backupName := timestamp.Format("20060102_150405") + "_backup.json.gz"
		backupPath := filepath.Join(backupDir, backupName)

		testData := []byte(`{"index": ` + string(rune('0'+i)) + `}`)
		compressedData, _ := compressData(testData)
		os.WriteFile(backupPath, compressedData, 0600)

		// Apply rotation after each backup
		files, _ := os.ReadDir(backupDir)
		var backups []string
		for _, f := range files {
			if strings.HasSuffix(f.Name(), "_backup.json.gz") {
				backups = append(backups, f.Name())
			}
		}

		// Sort oldest first
		sort.Strings(backups)

		// Remove oldest if exceeding max
		for len(backups) > maxBackups {
			os.Remove(filepath.Join(backupDir, backups[0]))
			backups = backups[1:]
		}
	}

	// Verify only maxBackups remain
	finalFiles, err := os.ReadDir(backupDir)
	require.NoError(t, err)

	assert.Len(t, finalFiles, maxBackups, "Should have exactly %d backups after rotation", maxBackups)
}

// TestBackupWithMultipleTypes tests different backup types (daily, weekly, monthly)
func TestBackupWithMultipleTypes(t *testing.T) {
	tempDir := testTempDir(t)
	backupDir := filepath.Join(tempDir, "backups")

	err := os.MkdirAll(backupDir, 0755)
	require.NoError(t, err)

	determineBackupType := func(t time.Time) string {
		if t.Day() == 1 {
			return "monthly"
		}
		if t.Weekday() == time.Sunday {
			return "weekly"
		}
		return "daily"
	}

	// Create different types of backups
	testDates := []time.Time{
		time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),  // Monthly
		time.Date(2024, 1, 7, 12, 0, 0, 0, time.UTC),  // Weekly (Sunday)
		time.Date(2024, 1, 8, 12, 0, 0, 0, time.UTC),  // Daily
		time.Date(2024, 2, 1, 12, 0, 0, 0, time.UTC),  // Monthly
		time.Date(2024, 2, 4, 12, 0, 0, 0, time.UTC),  // Weekly (Sunday)
	}

	backupInfos := make(map[string][]*BackupInfo)

	for _, date := range testDates {
		backupType := determineBackupType(date)
		backupName := backupType + "_" + date.Format("20060102") + "_backup.json.gz"
		backupPath := filepath.Join(backupDir, backupName)

		testData := []byte(`{"date": "` + date.Format("2006-01-02") + `"}`)
		compressedData, _ := compressData(testData)
		os.WriteFile(backupPath, compressedData, 0600)

		info := &BackupInfo{
			BackupFile: backupName,
			BackupTime: date,
			BackupType: backupType,
		}
		backupInfos[backupType] = append(backupInfos[backupType], info)
	}

	// Verify we have different types
	assert.Len(t, backupInfos["monthly"], 2, "Should have 2 monthly backups")
	assert.Len(t, backupInfos["weekly"], 2, "Should have 2 weekly backups")
	assert.Len(t, backupInfos["daily"], 1, "Should have 1 daily backup")

	// Verify files exist
	files, err := os.ReadDir(backupDir)
	require.NoError(t, err)
	assert.Len(t, files, 5, "Should have 5 backup files")
}

// TestBackupRestoreToSpecificPoint tests point-in-time restore
func TestBackupRestoreToSpecificPoint(t *testing.T) {
	tempDir := testTempDir(t)
	backupDir := filepath.Join(tempDir, "backups")
	metadataDir := filepath.Join(backupDir, "metadata")

	err := os.MkdirAll(metadataDir, 0755)
	require.NoError(t, err)

	// Create backups at different points in time
	type BackupWithMetadata struct {
		Path     string
		Time     time.Time
		Checksum string
	}

	var backups []BackupWithMetadata

	for i := 0; i < 5; i++ {
		backupTime := time.Now().Add(-time.Duration(i) * time.Hour)
		tradeCount := 10 + i

		testData := &TradeLogData{
			Trades:   make(map[string]*types.Trade),
			Metadata: &LogMetadata{TotalTrades: tradeCount},
			Version:  "1.0.0",
		}

		sourceData, _ := json.MarshalIndent(testData, "", "  ")
		compressedData, _ := compressData(sourceData)

		backupName := backupTime.Format("20060102_150405") + "_backup.json.gz"
		backupPath := filepath.Join(backupDir, backupName)
		os.WriteFile(backupPath, compressedData, 0600)

		backups = append(backups, BackupWithMetadata{
			Path:     backupName,
			Time:     backupTime,
			Checksum: calculateFileChecksum(sourceData),
		})
	}

	// Find backup closest to target time
	targetTime := time.Now().Add(-2 * time.Hour)

	var closestBackup *BackupWithMetadata
	var minDiff time.Duration = time.Hour * 24

	for i := range backups {
		diff := backups[i].Time.Sub(targetTime)
		if diff < 0 {
			diff = -diff
		}
		if diff < minDiff {
			minDiff = diff
			closestBackup = &backups[i]
		}
	}

	require.NotNil(t, closestBackup)

	// Restore from closest backup
	backupPath := filepath.Join(backupDir, closestBackup.Path)
	backupData, err := os.ReadFile(backupPath)
	require.NoError(t, err)

	decompressed, err := decompressData(backupData)
	require.NoError(t, err)

	// Verify checksum
	calculatedChecksum := calculateFileChecksum(decompressed)
	assert.Equal(t, closestBackup.Checksum, calculatedChecksum)

	t.Logf("Restored to point: %s (target was %s, diff: %v)",
		closestBackup.Time.Format(time.RFC3339),
		targetTime.Format(time.RFC3339),
		minDiff)
}

// TestBackupDiskSpaceEstimation tests disk space requirements estimation
func TestBackupDiskSpaceEstimation(t *testing.T) {
	tempDir := testTempDir(t)

	// Generate test data of known size
	testData := &TradeLogData{
		Trades:   make(map[string]*types.Trade),
		Metadata: &LogMetadata{},
		Version:  "1.0.0",
	}

	// Add 100 trades
	for i := 0; i < 100; i++ {
		trade := createTestTrade(time.Now().Format("20060102150405")+string(rune(i)), types.Open)
		trade.ID = time.Now().Format("20060102150405.000") + string(rune(i))
		testData.Trades[trade.ID] = trade
	}

	sourceData, err := json.MarshalIndent(testData, "", "  ")
	require.NoError(t, err)

	compressedData, err := compressData(sourceData)
	require.NoError(t, err)

	originalSize := int64(len(sourceData))
	compressedSize := int64(len(compressedData))
	compressionRatio := float64(compressedSize) / float64(originalSize)

	// Estimate disk space for N backups
	numBackups := 30
	estimatedSpace := int64(float64(numBackups) * float64(compressedSize))

	t.Logf("Original size: %d bytes", originalSize)
	t.Logf("Compressed size: %d bytes", compressedSize)
	t.Logf("Compression ratio: %.2f%%", compressionRatio*100)
	t.Logf("Estimated space for %d backups: %d bytes (%.2f MB)",
		numBackups, estimatedSpace, float64(estimatedSpace)/(1024*1024))

	// Verify estimation is reasonable
	assert.True(t, compressionRatio < 0.5, "JSON should compress well")

	// Create a test file to verify actual disk usage
	testFile := filepath.Join(tempDir, "test_backup.json.gz")
	err = os.WriteFile(testFile, compressedData, 0600)
	require.NoError(t, err)

	info, err := os.Stat(testFile)
	require.NoError(t, err)

	assert.Equal(t, compressedSize, info.Size(), "Actual file size should match calculated size")
}

// TestBackupConcurrentAccess tests backup operations under concurrent access
func TestBackupConcurrentAccess(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping concurrent backup test in short mode")
	}

	tempDir := testTempDir(t)
	backupDir := filepath.Join(tempDir, "backups")

	err := os.MkdirAll(backupDir, 0755)
	require.NoError(t, err)

	// Simulate concurrent backup read/write operations
	done := make(chan bool)
	errors := make(chan error, 10)

	// Writer goroutine
	go func() {
		for i := 0; i < 10; i++ {
			backupName := time.Now().Format("20060102_150405.000000") + "_backup.json.gz"
			backupPath := filepath.Join(backupDir, backupName)

			testData := []byte(`{"iteration": ` + string(rune('0'+i)) + `}`)
			compressedData, err := compressData(testData)
			if err != nil {
				errors <- err
				continue
			}

			if err := os.WriteFile(backupPath, compressedData, 0600); err != nil {
				errors <- err
			}

			time.Sleep(10 * time.Millisecond)
		}
		done <- true
	}()

	// Reader goroutine
	go func() {
		for i := 0; i < 10; i++ {
			files, _ := os.ReadDir(backupDir)
			for _, f := range files {
				path := filepath.Join(backupDir, f.Name())
				data, err := os.ReadFile(path)
				if err != nil {
					// File might have been deleted, ignore
					continue
				}
				if _, err := decompressData(data); err != nil {
					// Might be partially written, ignore
					continue
				}
			}
			time.Sleep(5 * time.Millisecond)
		}
		done <- true
	}()

	// Wait for both goroutines
	<-done
	<-done
	close(errors)

	// Check for critical errors
	for err := range errors {
		t.Logf("Non-critical error during concurrent access: %v", err)
	}

	// Verify at least some backups were created
	files, err := os.ReadDir(backupDir)
	require.NoError(t, err)
	assert.NotEmpty(t, files, "Should have created some backups")
}
