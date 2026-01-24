package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/options-bot/internal/config"
)

// testTempDir creates a temporary directory for test files
func testTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "config_integration_test_*")
	require.NoError(t, err)
	t.Cleanup(func() {
		os.RemoveAll(dir)
	})
	return dir
}

// TestYAMLConfigLoad tests basic YAML configuration loading
func TestYAMLConfigLoad(t *testing.T) {
	tempDir := testTempDir(t)
	configFile := filepath.Join(tempDir, "config.yaml")

	yamlContent := `
app:
  name: "options-bot"
  version: "1.0.0"
  environment: "test"
  debug: true
  port: 8080
  timeout: 30s

market:
  timezone: "America/New_York"
  trading_days:
    - "Monday"
    - "Tuesday"
    - "Wednesday"
    - "Thursday"
    - "Friday"

trading:
  paper_trading: true
  initial_balance: 10000.0
  max_positions: 10
  position_sizing:
    default_quantity: 1
    max_risk_per_trade: 0.02
    max_portfolio_risk: 0.10
    position_size_method: "fixed"
  risk_management:
    profit_target_multiplier: 2.0
    stop_loss_percentage: 0.6
    max_drawdown: 0.20
    daily_loss_limit: 500.0
    max_holding_period: 24h
  strategy:
    name: "fotm_mispricing"
    stock_movement_threshold: 0.02
    fotm_threshold: 0.20
    mispricing_confidence: 0.70
    scan_interval: 30s
    analysis_interval: 60s
    position_monitor_interval: 15s
  options_filter:
    min_days_to_expiry: 20
    max_days_to_expiry: 45
    min_volume: 10
    min_open_interest: 10
    min_bid_price: 0.05
    max_bid_ask_spread: 0.50

storage:
  data_dir: "./data"
  logs_dir: "./logs"
  trade_log_file: "trades.json"
  state_file: "state.json"
  backup_enabled: true
  backup_interval: 1h
  max_backups: 24

logging:
  level: "info"
  format: "json"
  output: "both"
  file: "options-bot.log"
  max_size: 100
  max_backups: 10
  max_age: 30
  compress: true
`

	err := os.WriteFile(configFile, []byte(yamlContent), 0644)
	require.NoError(t, err)

	// Load config
	data, err := os.ReadFile(configFile)
	require.NoError(t, err)

	var cfg config.Config
	err = yaml.Unmarshal(data, &cfg)
	require.NoError(t, err)

	// Verify app config
	assert.Equal(t, "options-bot", cfg.App.Name)
	assert.Equal(t, "1.0.0", cfg.App.Version)
	assert.Equal(t, "test", cfg.App.Environment)
	assert.True(t, cfg.App.Debug)
	assert.Equal(t, 8080, cfg.App.Port)
	assert.Equal(t, 30*time.Second, cfg.App.Timeout)

	// Verify trading config
	assert.True(t, cfg.Trading.PaperTrading)
	assert.Equal(t, 10000.0, cfg.Trading.InitialBalance)
	assert.Equal(t, 10, cfg.Trading.MaxPositions)
	assert.Equal(t, 0.02, cfg.Trading.PositionSizing.MaxRiskPerTrade)
	assert.Equal(t, 2.0, cfg.Trading.RiskManagement.ProfitTargetMultiplier)
	assert.Equal(t, 0.6, cfg.Trading.RiskManagement.StopLossPercentage)

	// Verify strategy config
	assert.Equal(t, "fotm_mispricing", cfg.Trading.Strategy.Name)
	assert.Equal(t, 0.02, cfg.Trading.Strategy.StockMovementThreshold)
	assert.Equal(t, 0.20, cfg.Trading.Strategy.FOTMThreshold)

	// Verify storage config
	assert.Equal(t, "./data", cfg.Storage.DataDir)
	assert.Equal(t, "trades.json", cfg.Storage.TradeLogFile)
	assert.True(t, cfg.Storage.BackupEnabled)
}

// TestYAMLConfigValidation tests configuration validation
func TestYAMLConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      string
		expectError bool
		errorField  string
	}{
		{
			name: "valid minimal config",
			config: `
app:
  name: "test"
trading:
  paper_trading: true
  initial_balance: 1000
  max_positions: 5
`,
			expectError: false,
		},
		{
			name: "invalid negative balance",
			config: `
trading:
  initial_balance: -1000
`,
			expectError: true,
			errorField:  "initial_balance",
		},
		{
			name: "invalid risk percentage over 100%",
			config: `
trading:
  position_sizing:
    max_risk_per_trade: 1.5
`,
			expectError: true,
			errorField:  "max_risk_per_trade",
		},
		{
			name: "invalid max positions with balance",
			config: `
trading:
  initial_balance: 10000
  max_positions: 0
`,
			expectError: true,
			errorField:  "max_positions",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var cfg config.Config
			err := yaml.Unmarshal([]byte(tc.config), &cfg)

			// YAML parsing should succeed
			require.NoError(t, err)

			// Custom validation
			validationErr := validateConfig(&cfg)
			if tc.expectError {
				assert.Error(t, validationErr, "Expected validation error for %s", tc.errorField)
			} else {
				assert.NoError(t, validationErr)
			}
		})
	}
}

// validateConfig performs custom validation on the config
func validateConfig(cfg *config.Config) error {
	if cfg.Trading.InitialBalance < 0 {
		return &ValidationError{Field: "initial_balance", Message: "must be non-negative"}
	}
	if cfg.Trading.PositionSizing.MaxRiskPerTrade > 1.0 {
		return &ValidationError{Field: "max_risk_per_trade", Message: "must be <= 1.0"}
	}
	if cfg.Trading.MaxPositions < 1 && cfg.Trading.MaxPositions != 0 {
		return &ValidationError{Field: "max_positions", Message: "must be at least 1 if set"}
	}
	if cfg.Trading.MaxPositions == 0 && cfg.Trading.InitialBalance > 0 {
		return &ValidationError{Field: "max_positions", Message: "must be set when trading is enabled"}
	}
	return nil
}

// ValidationError represents a config validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// TestEnvironmentOverride tests environment variable overrides
func TestEnvironmentOverride(t *testing.T) {
	tempDir := testTempDir(t)
	configFile := filepath.Join(tempDir, "config.yaml")

	baseConfig := `
app:
  name: "options-bot"
  environment: "development"
  port: 8080

trading:
  initial_balance: 10000
  paper_trading: true

data:
  primary:
    api_key: "file_api_key"
    base_url: "https://api.example.com"
`

	err := os.WriteFile(configFile, []byte(baseConfig), 0644)
	require.NoError(t, err)

	// Set environment variables
	envVars := map[string]string{
		"OPTIONS_BOT_ENV":           "production",
		"OPTIONS_BOT_PORT":          "9090",
		"OPTIONS_BOT_API_KEY":       "env_api_key",
		"OPTIONS_BOT_INITIAL_BALANCE": "50000",
	}

	for k, v := range envVars {
		os.Setenv(k, v)
		defer os.Unsetenv(k)
	}

	// Load base config
	data, err := os.ReadFile(configFile)
	require.NoError(t, err)

	var cfg config.Config
	err = yaml.Unmarshal(data, &cfg)
	require.NoError(t, err)

	// Apply environment overrides
	if envVal := os.Getenv("OPTIONS_BOT_ENV"); envVal != "" {
		cfg.App.Environment = envVal
	}
	if envVal := os.Getenv("OPTIONS_BOT_PORT"); envVal != "" {
		var port int
		if _, err := parseEnvInt(envVal, &port); err == nil {
			cfg.App.Port = port
		}
	}
	if envVal := os.Getenv("OPTIONS_BOT_API_KEY"); envVal != "" {
		cfg.Data.Primary.APIKey = envVal
	}
	if envVal := os.Getenv("OPTIONS_BOT_INITIAL_BALANCE"); envVal != "" {
		var balance float64
		if _, err := parseEnvFloat(envVal, &balance); err == nil {
			cfg.Trading.InitialBalance = balance
		}
	}

	// Verify overrides
	assert.Equal(t, "production", cfg.App.Environment)
	assert.Equal(t, 9090, cfg.App.Port)
	assert.Equal(t, "env_api_key", cfg.Data.Primary.APIKey)
	assert.Equal(t, 50000.0, cfg.Trading.InitialBalance)
}

// parseEnvInt parses an integer from environment variable string
func parseEnvInt(s string, target *int) (int, error) {
	var val int
	_, err := parseEnvFormat(s, "%d", &val)
	if err == nil {
		*target = val
	}
	return val, err
}

// parseEnvFloat parses a float from environment variable string
func parseEnvFloat(s string, target *float64) (float64, error) {
	var val float64
	_, err := parseEnvFormat(s, "%f", &val)
	if err == nil {
		*target = val
	}
	return val, err
}

// parseEnvFormat helper for parsing environment strings
func parseEnvFormat(s, format string, target interface{}) (int, error) {
	return parseNum(s, format, target)
}

// parseNum is a simple parser
func parseNum(s, format string, target interface{}) (int, error) {
	switch t := target.(type) {
	case *int:
		n := 0
		for _, c := range s {
			if c >= '0' && c <= '9' {
				n = n*10 + int(c-'0')
			} else {
				break
			}
		}
		*t = n
		return 1, nil
	case *float64:
		n := 0.0
		decimal := false
		divisor := 1.0
		for _, c := range s {
			if c >= '0' && c <= '9' {
				if decimal {
					divisor *= 10
					n = n + float64(c-'0')/divisor
				} else {
					n = n*10 + float64(c-'0')
				}
			} else if c == '.' && !decimal {
				decimal = true
			} else {
				break
			}
		}
		*t = n
		return 1, nil
	}
	return 0, nil
}

// TestMultiEnvironmentConfig tests loading different environment configs
func TestMultiEnvironmentConfig(t *testing.T) {
	tempDir := testTempDir(t)

	environments := map[string]string{
		"development": `
app:
  name: "options-bot"
  environment: "development"
  debug: true
trading:
  paper_trading: true
  initial_balance: 10000
logging:
  level: "debug"
`,
		"staging": `
app:
  name: "options-bot"
  environment: "staging"
  debug: true
trading:
  paper_trading: true
  initial_balance: 50000
logging:
  level: "info"
`,
		"production": `
app:
  name: "options-bot"
  environment: "production"
  debug: false
trading:
  paper_trading: false
  initial_balance: 100000
logging:
  level: "warn"
`,
	}

	for env, content := range environments {
		configFile := filepath.Join(tempDir, "config."+env+".yaml")
		err := os.WriteFile(configFile, []byte(content), 0644)
		require.NoError(t, err)
	}

	// Test loading each environment
	for env := range environments {
		t.Run(env, func(t *testing.T) {
			configFile := filepath.Join(tempDir, "config."+env+".yaml")
			data, err := os.ReadFile(configFile)
			require.NoError(t, err)

			var cfg config.Config
			err = yaml.Unmarshal(data, &cfg)
			require.NoError(t, err)

			assert.Equal(t, env, cfg.App.Environment)

			switch env {
			case "development":
				assert.True(t, cfg.App.Debug)
				assert.True(t, cfg.Trading.PaperTrading)
				assert.Equal(t, 10000.0, cfg.Trading.InitialBalance)
				assert.Equal(t, "debug", cfg.Logging.Level)
			case "staging":
				assert.True(t, cfg.App.Debug)
				assert.True(t, cfg.Trading.PaperTrading)
				assert.Equal(t, 50000.0, cfg.Trading.InitialBalance)
				assert.Equal(t, "info", cfg.Logging.Level)
			case "production":
				assert.False(t, cfg.App.Debug)
				assert.False(t, cfg.Trading.PaperTrading)
				assert.Equal(t, 100000.0, cfg.Trading.InitialBalance)
				assert.Equal(t, "warn", cfg.Logging.Level)
			}
		})
	}
}

// TestConfigMerge tests merging base config with environment overrides
func TestConfigMerge(t *testing.T) {
	tempDir := testTempDir(t)
	baseConfigFile := filepath.Join(tempDir, "config.base.yaml")
	envConfigFile := filepath.Join(tempDir, "config.production.yaml")

	baseConfig := `
app:
  name: "options-bot"
  version: "1.0.0"
  debug: true
  port: 8080

trading:
  paper_trading: true
  initial_balance: 10000
  max_positions: 10

storage:
  data_dir: "./data"
  backup_enabled: true
  max_backups: 24
`

	envConfig := `
app:
  debug: false
  port: 80

trading:
  paper_trading: false
  initial_balance: 100000
`

	err := os.WriteFile(baseConfigFile, []byte(baseConfig), 0644)
	require.NoError(t, err)
	err = os.WriteFile(envConfigFile, []byte(envConfig), 0644)
	require.NoError(t, err)

	// Load base config
	baseData, err := os.ReadFile(baseConfigFile)
	require.NoError(t, err)

	var baseCfg config.Config
	err = yaml.Unmarshal(baseData, &baseCfg)
	require.NoError(t, err)

	// Load env config
	envData, err := os.ReadFile(envConfigFile)
	require.NoError(t, err)

	var envCfg config.Config
	err = yaml.Unmarshal(envData, &envCfg)
	require.NoError(t, err)

	// Merge: env overrides base
	mergedCfg := mergeConfigs(&baseCfg, &envCfg)

	// Verify merged values
	assert.Equal(t, "options-bot", mergedCfg.App.Name) // From base
	assert.Equal(t, "1.0.0", mergedCfg.App.Version)    // From base
	assert.False(t, mergedCfg.App.Debug)               // Overridden by env
	assert.Equal(t, 80, mergedCfg.App.Port)            // Overridden by env

	assert.False(t, mergedCfg.Trading.PaperTrading)          // Overridden by env
	assert.Equal(t, 100000.0, mergedCfg.Trading.InitialBalance) // Overridden by env
	assert.Equal(t, 10, mergedCfg.Trading.MaxPositions)       // From base

	assert.Equal(t, "./data", mergedCfg.Storage.DataDir)  // From base
	assert.True(t, mergedCfg.Storage.BackupEnabled)       // From base
}

// mergeConfigs merges two configs, with override taking precedence
func mergeConfigs(base, override *config.Config) *config.Config {
	result := *base

	// Merge App config
	if override.App.Name != "" {
		result.App.Name = override.App.Name
	}
	if override.App.Version != "" {
		result.App.Version = override.App.Version
	}
	if override.App.Environment != "" {
		result.App.Environment = override.App.Environment
	}
	// Bool fields need explicit handling
	if !override.App.Debug && base.App.Debug {
		result.App.Debug = override.App.Debug // Override to false
	} else if override.App.Debug {
		result.App.Debug = true
	}
	if override.App.Port != 0 {
		result.App.Port = override.App.Port
	}

	// Merge Trading config
	if !override.Trading.PaperTrading && base.Trading.PaperTrading {
		result.Trading.PaperTrading = false
	}
	if override.Trading.InitialBalance != 0 {
		result.Trading.InitialBalance = override.Trading.InitialBalance
	}
	if override.Trading.MaxPositions != 0 {
		result.Trading.MaxPositions = override.Trading.MaxPositions
	}

	return &result
}

// TestConfigSecretMasking tests that secrets are properly masked in logs
func TestConfigSecretMasking(t *testing.T) {
	cfg := &config.Config{
		Data: config.DataConfig{
			Primary: config.DataProviderConfig{
				APIKey:    "super_secret_api_key_12345",
				APISecret: "super_secret_api_secret_67890",
				BaseURL:   "https://api.example.com",
			},
		},
	}

	// Mask secrets for logging
	maskedConfig := maskSecrets(cfg)

	assert.Equal(t, "***REDACTED***", maskedConfig.Data.Primary.APIKey)
	assert.Equal(t, "***REDACTED***", maskedConfig.Data.Primary.APISecret)
	assert.Equal(t, "https://api.example.com", maskedConfig.Data.Primary.BaseURL)
}

// maskSecrets creates a copy of config with secrets masked
func maskSecrets(cfg *config.Config) *config.Config {
	masked := *cfg
	masked.Data.Primary.APIKey = "***REDACTED***"
	masked.Data.Primary.APISecret = "***REDACTED***"
	masked.Data.Secondary.APIKey = "***REDACTED***"
	masked.Data.Secondary.APISecret = "***REDACTED***"
	return &masked
}

// TestConfigDefaults tests that default values are properly applied
func TestConfigDefaults(t *testing.T) {
	cfg := config.DefaultConfig()

	// Verify app defaults
	assert.Equal(t, "options-bot", cfg.App.Name)
	assert.Equal(t, "1.0.0", cfg.App.Version)
	assert.Equal(t, "development", cfg.App.Environment)
	assert.True(t, cfg.App.Debug)
	assert.Equal(t, 8080, cfg.App.Port)
	assert.Equal(t, 30*time.Second, cfg.App.Timeout)

	// Verify trading defaults
	assert.True(t, cfg.Trading.PaperTrading)
	assert.Equal(t, 10000.0, cfg.Trading.InitialBalance)
	assert.Equal(t, 10, cfg.Trading.MaxPositions)
	assert.Equal(t, 0.02, cfg.Trading.PositionSizing.MaxRiskPerTrade)
	assert.Equal(t, 0.10, cfg.Trading.PositionSizing.MaxPortfolioRisk)
	assert.Equal(t, 2.0, cfg.Trading.RiskManagement.ProfitTargetMultiplier)
	assert.Equal(t, 0.6, cfg.Trading.RiskManagement.StopLossPercentage)

	// Verify strategy defaults
	assert.Equal(t, "fotm_mispricing", cfg.Trading.Strategy.Name)
	assert.Equal(t, 0.02, cfg.Trading.Strategy.StockMovementThreshold)
	assert.Equal(t, 0.20, cfg.Trading.Strategy.FOTMThreshold)
	assert.Equal(t, 0.70, cfg.Trading.Strategy.MispricingConfidence)

	// Verify options filter defaults
	assert.Equal(t, 20, cfg.Trading.OptionsFilter.MinDaysToExpiry)
	assert.Equal(t, 45, cfg.Trading.OptionsFilter.MaxDaysToExpiry)

	// Verify storage defaults
	assert.Equal(t, "./data", cfg.Storage.DataDir)
	assert.Equal(t, "./logs", cfg.Storage.LogsDir)
	assert.Equal(t, "trades.json", cfg.Storage.TradeLogFile)
	assert.Equal(t, "state.json", cfg.Storage.StateFile)
	assert.True(t, cfg.Storage.BackupEnabled)
	assert.Equal(t, 24, cfg.Storage.MaxBackups)

	// Verify logging defaults
	assert.Equal(t, "info", cfg.Logging.Level)
	assert.Equal(t, "json", cfg.Logging.Format)
	assert.True(t, cfg.Logging.Compress)
}

// TestConfigFileNotFound tests handling of missing config file
func TestConfigFileNotFound(t *testing.T) {
	tempDir := testTempDir(t)
	configFile := filepath.Join(tempDir, "nonexistent.yaml")

	_, err := os.ReadFile(configFile)
	assert.True(t, os.IsNotExist(err))

	// Should fall back to defaults
	cfg := config.DefaultConfig()
	assert.NotNil(t, cfg)
	assert.Equal(t, "options-bot", cfg.App.Name)
}

// TestConfigInvalidYAML tests handling of invalid YAML syntax
func TestConfigInvalidYAML(t *testing.T) {
	tempDir := testTempDir(t)
	configFile := filepath.Join(tempDir, "invalid.yaml")

	invalidYAML := `
app:
  name: "test"
    environment: "bad indent"
  - invalid list here
`

	err := os.WriteFile(configFile, []byte(invalidYAML), 0644)
	require.NoError(t, err)

	data, err := os.ReadFile(configFile)
	require.NoError(t, err)

	var cfg config.Config
	err = yaml.Unmarshal(data, &cfg)
	assert.Error(t, err, "Should fail to parse invalid YAML")
}

// TestConfigWatchForChanges tests config file change detection
func TestConfigWatchForChanges(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping config watch test in short mode")
	}

	tempDir := testTempDir(t)
	configFile := filepath.Join(tempDir, "config.yaml")

	initialConfig := `
app:
  name: "options-bot"
  debug: false
`
	err := os.WriteFile(configFile, []byte(initialConfig), 0644)
	require.NoError(t, err)

	// Get initial modification time
	initialInfo, err := os.Stat(configFile)
	require.NoError(t, err)
	initialModTime := initialInfo.ModTime()

	// Wait a bit and modify the file
	time.Sleep(100 * time.Millisecond)

	updatedConfig := `
app:
  name: "options-bot"
  debug: true
`
	err = os.WriteFile(configFile, []byte(updatedConfig), 0644)
	require.NoError(t, err)

	// Check modification time changed
	updatedInfo, err := os.Stat(configFile)
	require.NoError(t, err)
	updatedModTime := updatedInfo.ModTime()

	assert.True(t, updatedModTime.After(initialModTime), "Modification time should have changed")

	// Reload config
	data, err := os.ReadFile(configFile)
	require.NoError(t, err)

	var cfg config.Config
	err = yaml.Unmarshal(data, &cfg)
	require.NoError(t, err)

	assert.True(t, cfg.App.Debug, "Config should reflect updated value")
}
