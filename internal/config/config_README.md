# internal/config/ Directory - Configuration Management

## Purpose & Responsibility

The `config/` directory provides comprehensive configuration management for the Options Trading Bot. It implements a hierarchical configuration system that supports multiple sources, environment-specific overrides, validation, and hot-reloading capabilities. This centralized configuration approach ensures consistent behavior across different deployment environments while maintaining flexibility for operational adjustments.

## Architecture Role

In Clean Architecture, this represents part of the **Frameworks & Drivers** layer, specifically handling:

- **Configuration Loading**: From files, environment variables, and command-line arguments
- **Environment Management**: Different settings for dev/staging/production
- **Validation**: Ensuring configuration completeness and correctness
- **Security**: Safe handling of sensitive configuration data

## Configuration Architecture

### Hierarchical Configuration Loading

The system implements a waterfall configuration approach where each source can override previous values:

```
1. Default Values (hardcoded)
    ↓
2. Configuration File (YAML/JSON)
    ↓
3. Environment Variables
    ↓
4. Command Line Flags
    ↓
5. Runtime Updates (for supported settings)
```

### Configuration Structure

```go
type Config struct {
    App      AppConfig      // Application metadata and behavior
    Market   MarketConfig   // Market hours and trading calendar
    Trading  TradingConfig  // Trading strategy and execution settings
    Data     DataConfig     // Market data provider configuration
    Storage  StorageConfig  // Data persistence settings
    Logging  LoggingConfig  // Logging behavior and outputs
}
```

## Detailed Configuration Sections

### 1. Application Configuration (AppConfig)

Controls core application behavior and metadata:

```go
type AppConfig struct {
    Name        string        // Application identifier
    Version     string        // Current version for compatibility
    Environment string        // dev/staging/production
    Debug       bool          // Debug mode enablement
    Port        int           // HTTP server port (health checks, metrics)
    Timeout     time.Duration // Default operation timeout
}
```

**Key Use Cases:**
- **Environment Detection**: Different behavior per environment
- **Debug Controls**: Enhanced logging and validation in development
- **Service Discovery**: Application identification in monitoring systems
- **Performance Tuning**: Timeout adjustments for different environments

### 2. Market Configuration (MarketConfig)

Defines trading calendar and market hours awareness:

```go
type MarketConfig struct {
    Timezone        string    // Trading timezone (America/New_York)
    MarketOpen      time.Time // Regular trading hours start
    MarketClose     time.Time // Regular trading hours end
    PreMarketOpen   time.Time // Extended hours start
    PostMarketClose time.Time // Extended hours end
    TradingDays     []string  // Valid trading days
    Holidays        []string  // Market holidays (trading suspended)
}
```

**Critical Functions:**
- **Trading Schedule**: When the bot should be active vs dormant
- **Risk Management**: No trading outside valid market hours
- **Data Collection**: Different data strategies for different market periods
- **Compliance**: Adherence to market regulations and restrictions

### 3. Trading Configuration (TradingConfig)

Core trading strategy and execution parameters:

```go
type TradingConfig struct {
    PaperTrading   bool                  // Safety: paper vs live trading
    InitialBalance float64               // Starting portfolio value
    MaxPositions   int                   // Position limit for risk control
    PositionSizing PositionSizingConfig  // How much to trade per signal
    RiskManagement RiskManagementConfig  // Risk limits and controls
    Strategy       StrategyConfig        // Trading strategy parameters
    OptionsFilter  OptionsFilterConfig   // Options screening criteria
}
```

#### Position Sizing Configuration

```go
type PositionSizingConfig struct {
    DefaultQuantity    int     // Default contracts per trade
    MaxRiskPerTrade    float64 // Maximum portfolio % risk per trade
    MaxPortfolioRisk   float64 // Maximum total portfolio risk
    PositionSizeMethod string  // "fixed", "percentage", "kelly"
}
```

#### Risk Management Configuration

```go
type RiskManagementConfig struct {
    ProfitTargetMultiplier float64       // 2.0 = 100% profit target
    StopLossPercentage     float64       // 0.6 = 40% stop loss
    MaxDrawdown           float64       // Portfolio drawdown limit
    DailyLossLimit        float64       // Daily loss cutoff
    MaxHoldingPeriod      time.Duration // Max time to hold position
}
```

#### Strategy Configuration

```go
type StrategyConfig struct {
    Name                    string        // Strategy identifier
    StockMovementThreshold  float64       // Minimum stock movement (2%)
    FOTMThreshold          float64       // Far OTM definition (20%)
    MispricingConfidence   float64       // Minimum confidence level
    ScanInterval           time.Duration // How often to scan market
    AnalysisInterval       time.Duration // How often to analyze
    PositionMonitorInterval time.Duration // How often to check positions
}
```

### 4. Data Provider Configuration (DataConfig)

Market data source configuration with fallback capabilities:

```go
type DataConfig struct {
    Primary   DataProviderConfig // Primary data source
    Secondary DataProviderConfig // Fallback data source
    Cache     CacheConfig        // Data caching settings
}

type DataProviderConfig struct {
    Name        string            // Provider identifier (polygon, tradier)
    APIKey      string            // Authentication credential
    APISecret   string            // Additional authentication
    BaseURL     string            // API endpoint base URL
    RateLimit   int               // Requests per second limit
    Timeout     time.Duration     // Request timeout
    RetryCount  int               // Failed request retry attempts
    RetryDelay  time.Duration     // Delay between retries
    Endpoints   map[string]string // Specific API endpoint mappings
}
```

**Resilience Features:**
- **Primary/Secondary Providers**: Automatic failover
- **Rate Limiting**: Respect API usage limits
- **Retry Logic**: Handle transient failures
- **Circuit Breaker**: Prevent cascade failures

### 5. Storage Configuration (StorageConfig)

Data persistence and backup settings:

```go
type StorageConfig struct {
    DataDir       string        // Base directory for data files
    LogsDir       string        // Directory for log files
    TradeLogFile  string        // Trade history filename
    StateFile     string        // Application state filename
    BackupEnabled bool          // Automatic backup enablement
    BackupInterval time.Duration // How often to backup
    MaxBackups    int           // Maximum backup files to retain
}
```

### 6. Logging Configuration (LoggingConfig)

Comprehensive logging behavior control:

```go
type LoggingConfig struct {
    Level      string // debug/info/warn/error
    Format     string // json/text
    Output     string // stdout/file/both
    File       string // Log file path
    MaxSize    int    // Max log file size (MB)
    MaxBackups int    // Max log file backups
    MaxAge     int    // Max log file age (days)
    Compress   bool   // Compress old log files
}
```

## Configuration Loading Strategy

### Multi-Source Loading

```go
func LoadConfig() (*Config, error) {
    // 1. Start with defaults
    cfg := DefaultConfig()

    // 2. Load from configuration file
    if configFile := os.Getenv("CONFIG_FILE"); configFile != "" {
        if err := loadFromFile(cfg, configFile); err != nil {
            return nil, fmt.Errorf("failed to load config file: %w", err)
        }
    }

    // 3. Override with environment variables
    loadFromEnvironment(cfg)

    // 4. Apply command line flags
    loadFromFlags(cfg)

    // 5. Validate final configuration
    if err := validateConfig(cfg); err != nil {
        return nil, fmt.Errorf("configuration validation failed: %w", err)
    }

    return cfg, nil
}
```

### Environment Variable Mapping

```go
// Environment variables follow a hierarchical naming convention:
// APP_NAME -> app.name
// TRADING_PAPER_TRADING -> trading.paper_trading
// DATA_PRIMARY_API_KEY -> data.primary.api_key
// MARKET_TIMEZONE -> market.timezone

func loadFromEnvironment(cfg *Config) {
    if val := os.Getenv("APP_NAME"); val != "" {
        cfg.App.Name = val
    }
    if val := os.Getenv("TRADING_PAPER_TRADING"); val != "" {
        cfg.Trading.PaperTrading = parseBool(val)
    }
    if val := os.Getenv("DATA_PRIMARY_API_KEY"); val != "" {
        cfg.Data.Primary.APIKey = val
    }
    // ... additional mappings
}
```

## Configuration Validation

### Comprehensive Validation Rules

```go
func validateConfig(cfg *Config) error {
    var errors []error

    // Required fields validation
    if cfg.Data.Primary.APIKey == "" {
        errors = append(errors, fmt.Errorf("primary API key is required"))
    }

    // Range validation
    if cfg.Trading.Strategy.StockMovementThreshold < 0.01 ||
       cfg.Trading.Strategy.StockMovementThreshold > 0.50 {
        errors = append(errors, fmt.Errorf("stock movement threshold must be between 1%% and 50%%"))
    }

    // Dependency validation
    if cfg.Trading.RiskManagement.ProfitTargetMultiplier <= 1.0 {
        errors = append(errors, fmt.Errorf("profit target must be greater than 1.0"))
    }

    // Environment-specific validation
    if cfg.App.Environment == "production" && cfg.Trading.PaperTrading {
        log.Warn("Paper trading enabled in production environment")
    }

    if len(errors) > 0 {
        return fmt.Errorf("configuration validation failed: %v", errors)
    }

    return nil
}
```

## Hot Configuration Reloading

### Supported Hot-Reload Settings

Some configuration changes can be applied without application restart:

```go
type HotReloadableConfig struct {
    TradingParameters  bool // Strategy thresholds and intervals
    RiskLimits        bool // Stop-loss and profit targets
    LoggingLevel      bool // Debug/info/warn/error levels
    ScanningIntervals bool // Market scanning frequencies
}

func (cfg *Config) UpdateHotReloadable(updates map[string]interface{}) error {
    for key, value := range updates {
        switch key {
        case "trading.strategy.stock_movement_threshold":
            if threshold, ok := value.(float64); ok && threshold > 0 && threshold < 1 {
                cfg.Trading.Strategy.StockMovementThreshold = threshold
                log.Printf("Updated stock movement threshold to %.2f%%", threshold*100)
            }
        case "trading.risk_management.stop_loss_percentage":
            if stopLoss, ok := value.(float64); ok && stopLoss > 0 && stopLoss < 1 {
                cfg.Trading.RiskManagement.StopLossPercentage = stopLoss
                log.Printf("Updated stop loss to %.0f%%", stopLoss*100)
            }
        case "logging.level":
            if level, ok := value.(string); ok {
                cfg.Logging.Level = level
                log.Printf("Updated logging level to %s", level)
            }
        }
    }
    return nil
}
```

## Security & Secrets Management

### Secure Credential Handling

```go
// API keys and secrets are handled securely:
func loadSecrets(cfg *Config) error {
    // 1. Never log or print sensitive values
    // 2. Load from environment variables (not files)
    // 3. Validate presence but not content
    // 4. Clear from memory when no longer needed

    if apiKey := os.Getenv("PRIMARY_API_KEY"); apiKey != "" {
        cfg.Data.Primary.APIKey = apiKey
        // Never log the actual key value
        log.Printf("Loaded primary API key (length: %d)", len(apiKey))
    }

    return nil
}
```

### Secrets in Different Environments

- **Development**: API keys in `.env` file (gitignored)
- **Staging**: Environment variables in container/VM
- **Production**: Secrets management system (AWS Secrets Manager, HashiCorp Vault)

## Configuration File Formats

### YAML Configuration (Recommended)

```yaml
# config.yaml
app:
  name: "options-bot"
  version: "1.0.0"
  environment: "production"

trading:
  paper_trading: false
  strategy:
    stock_movement_threshold: 0.02
    fotm_threshold: 0.20

data:
  primary:
    name: "polygon"
    api_key: "${PRIMARY_API_KEY}"
```

### JSON Configuration (Alternative)

```json
{
  "app": {
    "name": "options-bot",
    "version": "1.0.0",
    "environment": "production"
  },
  "trading": {
    "paper_trading": false,
    "strategy": {
      "stock_movement_threshold": 0.02,
      "fotm_threshold": 0.20
    }
  }
}
```

## Environment-Specific Configurations

### Development Configuration

```yaml
app:
  debug: true
  environment: "development"

trading:
  paper_trading: true
  initial_balance: 10000

logging:
  level: "debug"
  format: "text"
  output: "stdout"

data:
  cache:
    enabled: true
    ttl: "1m"  # Shorter cache for development
```

### Production Configuration

```yaml
app:
  debug: false
  environment: "production"

trading:
  paper_trading: false
  initial_balance: 50000

logging:
  level: "info"
  format: "json"
  output: "both"

data:
  cache:
    enabled: true
    ttl: "5m"  # Longer cache for production efficiency
```

## Monitoring & Observability

### Configuration Metrics

```go
type ConfigMetrics struct {
    LoadTime        time.Duration // Time to load configuration
    ValidationTime  time.Duration // Time to validate
    HotReloads      int64         // Number of hot reloads
    ValidationErrors int64        // Validation failure count
}
```

### Configuration Health Checks

```go
func (cfg *Config) HealthCheck() ConfigHealth {
    return ConfigHealth{
        ValidConfiguration: cfg.isValid(),
        SecretsLoaded:     cfg.hasRequiredSecrets(),
        EnvironmentMatch:  cfg.App.Environment == detectEnvironment(),
        LastUpdated:       cfg.lastUpdateTime,
    }
}
```

This comprehensive configuration management system ensures the Options Trading Bot can be deployed and operated reliably across different environments while maintaining security, flexibility, and operational control.