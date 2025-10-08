# internal/storage/ Directory - Data Persistence & State Management

## Purpose & Responsibility

The `storage/` directory implements the **Data Persistence & State Management Layer**, responsible for reliably storing, retrieving, and managing all persistent data required by the Options Trading Bot. This includes trade logs, application state, performance metrics, and backup management. The layer ensures data integrity, provides efficient access patterns, and implements comprehensive backup and recovery strategies.

## Architecture Role

In Clean Architecture, this represents the **Frameworks & Drivers** layer for data persistence:

- **Data Persistence**: Long-term storage of trades, positions, and analytics
- **State Management**: Application state for recovery and continuity
- **Backup & Recovery**: Data protection and disaster recovery
- **Audit Trail**: Compliance and regulatory requirements

## Directory Structure

```
internal/storage/
├── logs/    # Trade logging and audit trail
├── state/   # Application state management
└── json/    # JSON file operations and utilities
```

## Component Architecture

### Data Flow Architecture

```
Application Data → storage/ → File System
       ↓              ↓           ↓
   Trade Events → logs/      → JSON Files
   State Changes → state/    → State Files
   Metrics       → json/     → Backup Files
   Analytics                   Archive Files
```

### Storage Strategy

```
Hot Data (Active) → Warm Data (Recent) → Cold Data (Archived)
       ↓                   ↓                    ↓
   RAM Cache     →    Local Files    →    Compressed Archives
   Real-time       Daily/Weekly         Monthly/Yearly
   Access          Backup               Long-term Storage
```

## logs/ Subdirectory - Trade Logging & Audit Trail

### Purpose
Implements comprehensive trade logging with real-time updates, backup management, and audit trail compliance for regulatory requirements.

### Core Components

#### 1. JSON Trade Logger

```go
type JSONTradeLogger struct {
    filePath       string
    backupDir      string
    mutex          sync.RWMutex
    autoBackup     bool
    maxBackups     int
    compressionEnabled bool
    encryptionKey  []byte
    auditLogger    *AuditLogger
}

type TradeLogData struct {
    Trades              map[string]*Trade        `json:"trades"`
    TotalProfit         *PortfolioStats          `json:"total_profit"`
    TotalTradesLeftOpen map[string]*Trade        `json:"total_trades_left_open"`
    Metadata            *LogMetadata             `json:"metadata"`
    LastUpdated         time.Time                `json:"last_updated"`
    Version             string                   `json:"version"`
    Checksum            string                   `json:"checksum"`
}

type LogMetadata struct {
    TotalTrades         int       `json:"total_trades"`
    OpenPositions       int       `json:"open_positions"`
    ClosedPositions     int       `json:"closed_positions"`
    FirstTradeDate      time.Time `json:"first_trade_date"`
    LastTradeDate       time.Time `json:"last_trade_date"`
    DataIntegrityHash   string    `json:"data_integrity_hash"`
    BackupGeneration    int       `json:"backup_generation"`
}

func (logger *JSONTradeLogger) LogTrade(ctx context.Context, trade *Trade) error {
    logger.mutex.Lock()
    defer logger.mutex.Unlock()

    // Load existing data with validation
    data, err := logger.loadDataWithValidation()
    if err != nil {
        return fmt.Errorf("failed to load existing data: %w", err)
    }

    // Create audit record
    auditRecord := &AuditRecord{
        Action:      "TRADE_LOGGED",
        TradeID:     trade.ID,
        Timestamp:   time.Now(),
        UserAgent:   "options-bot",
        Details:     trade.ToAuditString(),
        Checksum:    calculateTradeChecksum(trade),
    }

    // Add/update the trade
    if data.Trades == nil {
        data.Trades = make(map[string]*Trade)
    }
    data.Trades[trade.ID] = trade

    // Update open trades tracking
    if data.TotalTradesLeftOpen == nil {
        data.TotalTradesLeftOpen = make(map[string]*Trade)
    }

    if trade.Status == Open {
        data.TotalTradesLeftOpen[trade.ID] = trade
    } else {
        delete(data.TotalTradesLeftOpen, trade.ID)
    }

    // Update metadata
    logger.updateMetadata(data)

    // Calculate data integrity hash
    data.Checksum = logger.calculateDataChecksum(data)

    // Save with atomic write
    if err := logger.atomicSave(data); err != nil {
        return fmt.Errorf("failed to save trade data: %w", err)
    }

    // Log audit record
    logger.auditLogger.LogRecord(auditRecord)

    // Trigger backup if needed
    if logger.autoBackup && logger.shouldCreateBackup() {
        go logger.createBackup() // Async backup
    }

    log.Printf("Trade logged: %s %s %.2f %s @ $%.4f",
        trade.UnderlyingSymbol, trade.OptionType, trade.Strike,
        trade.Expiry.Format("01/02"), trade.PurchasePrice)

    return nil
}

func (logger *JSONTradeLogger) atomicSave(data *TradeLogData) error {
    // Marshal data to JSON with proper formatting
    jsonData, err := json.MarshalIndent(data, "", "  ")
    if err != nil {
        return fmt.Errorf("failed to marshal data: %w", err)
    }

    // Encrypt if encryption is enabled
    if len(logger.encryptionKey) > 0 {
        jsonData, err = logger.encrypt(jsonData)
        if err != nil {
            return fmt.Errorf("failed to encrypt data: %w", err)
        }
    }

    // Write to temporary file first (atomic operation)
    tempFile := logger.filePath + ".tmp." + generateRandomString(8)
    if err := os.WriteFile(tempFile, jsonData, 0600); err != nil {
        return fmt.Errorf("failed to write temp file: %w", err)
    }

    // Verify write integrity
    if err := logger.verifyFileIntegrity(tempFile, data.Checksum); err != nil {
        os.Remove(tempFile)
        return fmt.Errorf("file integrity check failed: %w", err)
    }

    // Atomic replace (rename is atomic on most filesystems)
    if err := os.Rename(tempFile, logger.filePath); err != nil {
        os.Remove(tempFile)
        return fmt.Errorf("failed to replace file: %w", err)
    }

    return nil
}
```

#### 2. Advanced Backup Management

```go
type BackupManager struct {
    backupDir         string
    maxBackups        int
    compressionLevel  int
    encryptionEnabled bool
    retentionPolicy   *RetentionPolicy
    checksumValidator *ChecksumValidator
}

type RetentionPolicy struct {
    DailyBackups   int `json:"daily_backups"`   // Keep 30 daily backups
    WeeklyBackups  int `json:"weekly_backups"`  // Keep 12 weekly backups
    MonthlyBackups int `json:"monthly_backups"` // Keep 12 monthly backups
    YearlyBackups  int `json:"yearly_backups"`  // Keep 7 yearly backups
}

func (bm *BackupManager) CreateBackup(sourceFile string) (*BackupInfo, error) {
    timestamp := time.Now()
    backupInfo := &BackupInfo{
        SourceFile:    sourceFile,
        BackupTime:    timestamp,
        BackupType:    bm.determineBackupType(timestamp),
        Compressed:    true,
        Encrypted:     bm.encryptionEnabled,
    }

    // Generate backup filename
    backupInfo.BackupFile = bm.generateBackupFilename(sourceFile, timestamp, backupInfo.BackupType)

    // Read source file
    sourceData, err := os.ReadFile(sourceFile)
    if err != nil {
        return nil, fmt.Errorf("failed to read source file: %w", err)
    }

    // Calculate source checksum
    backupInfo.SourceChecksum = bm.checksumValidator.Calculate(sourceData)

    // Compress data
    compressedData, err := bm.compressData(sourceData)
    if err != nil {
        return nil, fmt.Errorf("failed to compress data: %w", err)
    }

    backupInfo.OriginalSize = int64(len(sourceData))
    backupInfo.CompressedSize = int64(len(compressedData))
    backupInfo.CompressionRatio = float64(backupInfo.CompressedSize) / float64(backupInfo.OriginalSize)

    // Encrypt if enabled
    finalData := compressedData
    if bm.encryptionEnabled {
        finalData, err = bm.encryptData(compressedData)
        if err != nil {
            return nil, fmt.Errorf("failed to encrypt backup: %w", err)
        }
        backupInfo.EncryptedSize = int64(len(finalData))
    }

    // Write backup file
    backupPath := filepath.Join(bm.backupDir, backupInfo.BackupFile)
    if err := os.WriteFile(backupPath, finalData, 0600); err != nil {
        return nil, fmt.Errorf("failed to write backup file: %w", err)
    }

    // Calculate backup checksum
    backupInfo.BackupChecksum = bm.checksumValidator.Calculate(finalData)

    // Save backup metadata
    if err := bm.saveBackupMetadata(backupInfo); err != nil {
        log.Printf("Warning: failed to save backup metadata: %v", err)
    }

    // Apply retention policy
    if err := bm.applyRetentionPolicy(); err != nil {
        log.Printf("Warning: failed to apply retention policy: %v", err)
    }

    log.Printf("Backup created: %s (%.2f%% compression)",
        backupInfo.BackupFile, (1-backupInfo.CompressionRatio)*100)

    return backupInfo, nil
}

func (bm *BackupManager) RestoreFromBackup(backupFile string, targetFile string) error {
    backupPath := filepath.Join(bm.backupDir, backupFile)

    // Read backup file
    backupData, err := os.ReadFile(backupPath)
    if err != nil {
        return fmt.Errorf("failed to read backup file: %w", err)
    }

    // Load backup metadata
    backupInfo, err := bm.loadBackupMetadata(backupFile)
    if err != nil {
        return fmt.Errorf("failed to load backup metadata: %w", err)
    }

    // Verify backup integrity
    calculatedChecksum := bm.checksumValidator.Calculate(backupData)
    if calculatedChecksum != backupInfo.BackupChecksum {
        return fmt.Errorf("backup file integrity check failed")
    }

    // Decrypt if needed
    if backupInfo.Encrypted {
        backupData, err = bm.decryptData(backupData)
        if err != nil {
            return fmt.Errorf("failed to decrypt backup: %w", err)
        }
    }

    // Decompress
    originalData, err := bm.decompressData(backupData)
    if err != nil {
        return fmt.Errorf("failed to decompress backup: %w", err)
    }

    // Verify original data integrity
    originalChecksum := bm.checksumValidator.Calculate(originalData)
    if originalChecksum != backupInfo.SourceChecksum {
        return fmt.Errorf("original data integrity check failed")
    }

    // Write restored file
    if err := os.WriteFile(targetFile, originalData, 0600); err != nil {
        return fmt.Errorf("failed to write restored file: %w", err)
    }

    log.Printf("Successfully restored from backup: %s -> %s", backupFile, targetFile)
    return nil
}
```

#### 3. Audit Trail Implementation

```go
type AuditLogger struct {
    auditFile       string
    rotationSize    int64
    maxAuditFiles   int
    encryptionKey   []byte
    digitalSigning  bool
    mutex           sync.Mutex
}

type AuditRecord struct {
    ID          string                 `json:"id"`
    Timestamp   time.Time             `json:"timestamp"`
    Action      string                `json:"action"`
    TradeID     string                `json:"trade_id,omitempty"`
    UserAgent   string                `json:"user_agent"`
    IPAddress   string                `json:"ip_address,omitempty"`
    Details     string                `json:"details"`
    Checksum    string                `json:"checksum"`
    Signature   string                `json:"signature,omitempty"`
    Context     map[string]interface{} `json:"context,omitempty"`
}

func (al *AuditLogger) LogRecord(record *AuditRecord) error {
    al.mutex.Lock()
    defer al.mutex.Unlock()

    // Generate unique ID
    record.ID = generateAuditID()

    // Add digital signature if enabled
    if al.digitalSigning {
        signature, err := al.signRecord(record)
        if err != nil {
            return fmt.Errorf("failed to sign audit record: %w", err)
        }
        record.Signature = signature
    }

    // Serialize record
    recordJSON, err := json.Marshal(record)
    if err != nil {
        return fmt.Errorf("failed to marshal audit record: %w", err)
    }

    // Append to audit file
    file, err := os.OpenFile(al.auditFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
    if err != nil {
        return fmt.Errorf("failed to open audit file: %w", err)
    }
    defer file.Close()

    if _, err := file.Write(append(recordJSON, '\n')); err != nil {
        return fmt.Errorf("failed to write audit record: %w", err)
    }

    // Check if rotation is needed
    if err := al.checkRotation(); err != nil {
        log.Printf("Warning: audit file rotation failed: %v", err)
    }

    return nil
}

func (al *AuditLogger) QueryAuditTrail(criteria *AuditCriteria) ([]*AuditRecord, error) {
    records := []*AuditRecord{}

    // Read all audit files (current + rotated)
    auditFiles, err := al.getAuditFiles()
    if err != nil {
        return nil, fmt.Errorf("failed to get audit files: %w", err)
    }

    for _, filename := range auditFiles {
        fileRecords, err := al.readAuditFile(filename)
        if err != nil {
            log.Printf("Warning: failed to read audit file %s: %v", filename, err)
            continue
        }

        // Apply filters
        for _, record := range fileRecords {
            if al.matchesCriteria(record, criteria) {
                records = append(records, record)
            }
        }
    }

    // Sort by timestamp
    sort.Slice(records, func(i, j int) bool {
        return records[i].Timestamp.Before(records[j].Timestamp)
    })

    return records, nil
}
```

## state/ Subdirectory - Application State Management

### Purpose
Manages application state persistence for graceful restarts, crash recovery, and operational continuity.

### Key Components

#### 1. State Manager

```go
type StateManager struct {
    stateFile     string
    backupDir     string
    autoSave      bool
    saveInterval  time.Duration
    encryption    *EncryptionConfig
    validator     *StateValidator
    mutex         sync.RWMutex
}

type AppState struct {
    Portfolio         *Portfolio             `json:"portfolio"`
    OpenTrades        map[string]*Position   `json:"open_trades"`
    ClosedTrades      []*ClosedPosition      `json:"closed_trades"`
    Configuration     map[string]interface{} `json:"configuration"`
    TradingSession    *TradingSession        `json:"trading_session"`
    PerformanceMetrics *PerformanceMetrics   `json:"performance_metrics"`
    LastRuntime       time.Time              `json:"last_runtime"`
    StateVersion      string                 `json:"state_version"`
    ApplicationVersion string                `json:"application_version"`
    Checksum          string                 `json:"checksum"`
}

type TradingSession struct {
    SessionID         string                 `json:"session_id"`
    StartTime         time.Time              `json:"start_time"`
    LastActivity      time.Time              `json:"last_activity"`
    MarketDataSession *MarketDataSession     `json:"market_data_session"`
    ActiveStrategies  []string               `json:"active_strategies"`
    SessionMetrics    *SessionMetrics        `json:"session_metrics"`
}

func (sm *StateManager) SaveState(ctx context.Context, state *AppState) error {
    sm.mutex.Lock()
    defer sm.mutex.Unlock()

    // Update timestamps
    state.LastRuntime = time.Now()

    // Validate state before saving
    if err := sm.validator.ValidateState(state); err != nil {
        return fmt.Errorf("state validation failed: %w", err)
    }

    // Calculate state checksum
    state.Checksum = sm.calculateStateChecksum(state)

    // Create backup of current state
    if err := sm.createStateBackup(); err != nil {
        log.Printf("Warning: failed to create state backup: %v", err)
    }

    // Serialize state
    stateData, err := json.MarshalIndent(state, "", "  ")
    if err != nil {
        return fmt.Errorf("failed to marshal state: %w", err)
    }

    // Encrypt if configured
    if sm.encryption.Enabled {
        stateData, err = sm.encryptState(stateData)
        if err != nil {
            return fmt.Errorf("failed to encrypt state: %w", err)
        }
    }

    // Atomic write
    tempFile := sm.stateFile + ".tmp"
    if err := os.WriteFile(tempFile, stateData, 0600); err != nil {
        return fmt.Errorf("failed to write temp state file: %w", err)
    }

    if err := os.Rename(tempFile, sm.stateFile); err != nil {
        os.Remove(tempFile)
        return fmt.Errorf("failed to replace state file: %w", err)
    }

    log.Printf("Application state saved successfully")
    return nil
}

func (sm *StateManager) LoadState(ctx context.Context) (*AppState, error) {
    sm.mutex.RLock()
    defer sm.mutex.RUnlock()

    // Check if state file exists
    if _, err := os.Stat(sm.stateFile); os.IsNotExist(err) {
        log.Printf("No existing state file found, starting with fresh state")
        return sm.createDefaultState(), nil
    }

    // Read state file
    stateData, err := os.ReadFile(sm.stateFile)
    if err != nil {
        return nil, fmt.Errorf("failed to read state file: %w", err)
    }

    // Decrypt if needed
    if sm.encryption.Enabled {
        stateData, err = sm.decryptState(stateData)
        if err != nil {
            log.Printf("State decryption failed, attempting recovery: %v", err)
            return sm.attemptStateRecovery()
        }
    }

    // Parse state
    var state AppState
    if err := json.Unmarshal(stateData, &state); err != nil {
        log.Printf("State parsing failed, attempting recovery: %v", err)
        return sm.attemptStateRecovery()
    }

    // Validate loaded state
    if err := sm.validator.ValidateState(&state); err != nil {
        log.Printf("State validation failed, attempting recovery: %v", err)
        return sm.attemptStateRecovery()
    }

    // Verify checksum
    expectedChecksum := state.Checksum
    state.Checksum = "" // Remove for calculation
    calculatedChecksum := sm.calculateStateChecksum(&state)
    state.Checksum = expectedChecksum

    if calculatedChecksum != expectedChecksum {
        log.Printf("State checksum mismatch, attempting recovery")
        return sm.attemptStateRecovery()
    }

    log.Printf("Application state loaded successfully (session: %s, last runtime: %s)",
        state.TradingSession.SessionID, state.LastRuntime.Format("2006-01-02 15:04:05"))

    return &state, nil
}

func (sm *StateManager) attemptStateRecovery() (*AppState, error) {
    log.Printf("Attempting state recovery from backups...")

    // Try to load from most recent backup
    backupFiles, err := sm.getStateBackups()
    if err != nil {
        log.Printf("No state backups available, starting fresh")
        return sm.createDefaultState(), nil
    }

    for _, backupFile := range backupFiles {
        state, err := sm.loadStateFromBackup(backupFile)
        if err != nil {
            log.Printf("Failed to recover from backup %s: %v", backupFile, err)
            continue
        }

        log.Printf("Successfully recovered state from backup: %s", backupFile)
        return state, nil
    }

    log.Printf("All recovery attempts failed, starting with fresh state")
    return sm.createDefaultState(), nil
}
```

#### 2. Auto-Save State Management

```go
type AutoSaveManager struct {
    stateManager   *StateManager
    saveInterval   time.Duration
    isDirty        bool
    lastSave       time.Time
    dirtyMutex     sync.RWMutex
    stopChannel    chan struct{}
    isRunning      bool
}

func (asm *AutoSaveManager) Start(ctx context.Context) error {
    asm.isRunning = true
    asm.stopChannel = make(chan struct{})

    ticker := time.NewTicker(asm.saveInterval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            asm.isRunning = false
            return ctx.Err()

        case <-asm.stopChannel:
            asm.isRunning = false
            return nil

        case <-ticker.C:
            if asm.shouldSave() {
                if err := asm.performAutoSave(); err != nil {
                    log.Printf("Auto-save failed: %v", err)
                }
            }
        }
    }
}

func (asm *AutoSaveManager) MarkDirty() {
    asm.dirtyMutex.Lock()
    defer asm.dirtyMutex.Unlock()
    asm.isDirty = true
}

func (asm *AutoSaveManager) shouldSave() bool {
    asm.dirtyMutex.RLock()
    defer asm.dirtyMutex.RUnlock()
    return asm.isDirty && time.Since(asm.lastSave) >= asm.saveInterval
}

func (asm *AutoSaveManager) performAutoSave() error {
    // Get current application state
    currentState := asm.getCurrentApplicationState()

    // Save state
    if err := asm.stateManager.SaveState(context.Background(), currentState); err != nil {
        return fmt.Errorf("auto-save failed: %w", err)
    }

    // Reset dirty flag
    asm.dirtyMutex.Lock()
    asm.isDirty = false
    asm.lastSave = time.Now()
    asm.dirtyMutex.Unlock()

    return nil
}
```

## json/ Subdirectory - JSON Operations & Utilities

### Purpose
Provides specialized JSON handling utilities, schema validation, and file operations optimized for trading data.

### Key Components

#### 1. JSON File Manager

```go
type JSONFileManager struct {
    baseDir           string
    compressionEnabled bool
    encryptionKey     []byte
    validator         *JSONValidator
    schemaRegistry    *SchemaRegistry
}

type JSONOperationConfig struct {
    PrettyPrint     bool   `json:"pretty_print"`
    Compression     bool   `json:"compression"`
    Encryption      bool   `json:"encryption"`
    Schema          string `json:"schema"`
    BackupOnWrite   bool   `json:"backup_on_write"`
    AtomicWrite     bool   `json:"atomic_write"`
}

func (jfm *JSONFileManager) WriteJSON(filename string, data interface{}, config *JSONOperationConfig) error {
    // Validate against schema if specified
    if config.Schema != "" {
        schema := jfm.schemaRegistry.GetSchema(config.Schema)
        if schema != nil {
            if err := jfm.validator.ValidateAgainstSchema(data, schema); err != nil {
                return fmt.Errorf("schema validation failed: %w", err)
            }
        }
    }

    // Serialize to JSON
    var jsonData []byte
    var err error

    if config.PrettyPrint {
        jsonData, err = json.MarshalIndent(data, "", "  ")
    } else {
        jsonData, err = json.Marshal(data)
    }

    if err != nil {
        return fmt.Errorf("JSON marshalling failed: %w", err)
    }

    // Compress if enabled
    if config.Compression {
        jsonData, err = jfm.compressJSON(jsonData)
        if err != nil {
            return fmt.Errorf("compression failed: %w", err)
        }
    }

    // Encrypt if enabled
    if config.Encryption && len(jfm.encryptionKey) > 0 {
        jsonData, err = jfm.encryptJSON(jsonData)
        if err != nil {
            return fmt.Errorf("encryption failed: %w", err)
        }
    }

    // Create backup if requested
    if config.BackupOnWrite {
        if err := jfm.createBackup(filename); err != nil {
            log.Printf("Warning: backup creation failed: %v", err)
        }
    }

    // Write file
    filePath := filepath.Join(jfm.baseDir, filename)
    if config.AtomicWrite {
        return jfm.atomicWrite(filePath, jsonData)
    } else {
        return os.WriteFile(filePath, jsonData, 0600)
    }
}

func (jfm *JSONFileManager) ReadJSON(filename string, target interface{}, config *JSONOperationConfig) error {
    filePath := filepath.Join(jfm.baseDir, filename)

    // Read file
    jsonData, err := os.ReadFile(filePath)
    if err != nil {
        return fmt.Errorf("failed to read file: %w", err)
    }

    // Decrypt if needed
    if config.Encryption && len(jfm.encryptionKey) > 0 {
        jsonData, err = jfm.decryptJSON(jsonData)
        if err != nil {
            return fmt.Errorf("decryption failed: %w", err)
        }
    }

    // Decompress if needed
    if config.Compression {
        jsonData, err = jfm.decompressJSON(jsonData)
        if err != nil {
            return fmt.Errorf("decompression failed: %w", err)
        }
    }

    // Parse JSON
    if err := json.Unmarshal(jsonData, target); err != nil {
        return fmt.Errorf("JSON parsing failed: %w", err)
    }

    // Validate against schema if specified
    if config.Schema != "" {
        schema := jfm.schemaRegistry.GetSchema(config.Schema)
        if schema != nil {
            if err := jfm.validator.ValidateAgainstSchema(target, schema); err != nil {
                return fmt.Errorf("schema validation failed: %w", err)
            }
        }
    }

    return nil
}
```

#### 2. JSON Schema Validation

```go
type SchemaRegistry struct {
    schemas map[string]*JSONSchema
    mutex   sync.RWMutex
}

type JSONSchema struct {
    Name        string                 `json:"name"`
    Version     string                 `json:"version"`
    Schema      map[string]interface{} `json:"schema"`
    Description string                 `json:"description"`
}

func (sr *SchemaRegistry) RegisterSchema(name string, schema *JSONSchema) error {
    sr.mutex.Lock()
    defer sr.mutex.Unlock()

    if sr.schemas == nil {
        sr.schemas = make(map[string]*JSONSchema)
    }

    sr.schemas[name] = schema
    return nil
}

func (sr *SchemaRegistry) LoadSchemasFromDirectory(dir string) error {
    files, err := filepath.Glob(filepath.Join(dir, "*.json"))
    if err != nil {
        return fmt.Errorf("failed to find schema files: %w", err)
    }

    for _, file := range files {
        if err := sr.loadSchemaFromFile(file); err != nil {
            log.Printf("Warning: failed to load schema from %s: %v", file, err)
        }
    }

    return nil
}
```

#### 3. Performance Optimized JSON Operations

```go
type JSONStreamProcessor struct {
    bufferSize     int
    workerPool     *WorkerPool
    encoder        *json.Encoder
    decoder        *json.Decoder
    compressionLevel int
}

func (jsp *JSONStreamProcessor) ProcessLargeJSONFile(inputFile, outputFile string, processor func(interface{}) interface{}) error {
    input, err := os.Open(inputFile)
    if err != nil {
        return fmt.Errorf("failed to open input file: %w", err)
    }
    defer input.Close()

    output, err := os.Create(outputFile)
    if err != nil {
        return fmt.Errorf("failed to create output file: %w", err)
    }
    defer output.Close()

    // Use buffered I/O for better performance
    bufferedInput := bufio.NewReaderSize(input, jsp.bufferSize)
    bufferedOutput := bufio.NewWriterSize(output, jsp.bufferSize)
    defer bufferedOutput.Flush()

    decoder := json.NewDecoder(bufferedInput)
    encoder := json.NewEncoder(bufferedOutput)

    // Process JSON objects in streaming fashion
    for decoder.More() {
        var obj interface{}
        if err := decoder.Decode(&obj); err != nil {
            return fmt.Errorf("JSON decode error: %w", err)
        }

        // Process object
        processedObj := processor(obj)

        // Encode result
        if err := encoder.Encode(processedObj); err != nil {
            return fmt.Errorf("JSON encode error: %w", err)
        }
    }

    return nil
}
```

## Data Integrity & Security

### 1. Checksum Validation

```go
type ChecksumValidator struct {
    algorithm string // SHA256, MD5, etc.
}

func (cv *ChecksumValidator) Calculate(data []byte) string {
    switch cv.algorithm {
    case "SHA256":
        hash := sha256.Sum256(data)
        return hex.EncodeToString(hash[:])
    case "MD5":
        hash := md5.Sum(data)
        return hex.EncodeToString(hash[:])
    default:
        // Default to SHA256
        hash := sha256.Sum256(data)
        return hex.EncodeToString(hash[:])
    }
}

func (cv *ChecksumValidator) Verify(data []byte, expectedChecksum string) bool {
    calculatedChecksum := cv.Calculate(data)
    return calculatedChecksum == expectedChecksum
}
```

### 2. Encryption & Compression

```go
type DataProtection struct {
    encryptionKey   []byte
    compressionAlgo string
}

func (dp *DataProtection) EncryptAndCompress(data []byte) ([]byte, error) {
    // Compress first
    compressed, err := dp.compress(data)
    if err != nil {
        return nil, fmt.Errorf("compression failed: %w", err)
    }

    // Then encrypt
    encrypted, err := dp.encrypt(compressed)
    if err != nil {
        return nil, fmt.Errorf("encryption failed: %w", err)
    }

    return encrypted, nil
}

func (dp *DataProtection) DecryptAndDecompress(data []byte) ([]byte, error) {
    // Decrypt first
    decrypted, err := dp.decrypt(data)
    if err != nil {
        return nil, fmt.Errorf("decryption failed: %w", err)
    }

    // Then decompress
    decompressed, err := dp.decompress(decrypted)
    if err != nil {
        return nil, fmt.Errorf("decompression failed: %w", err)
    }

    return decompressed, nil
}
```

This comprehensive storage layer ensures that all critical trading data is reliably persisted, recoverable, and maintained with the highest standards of data integrity and security required for financial applications.