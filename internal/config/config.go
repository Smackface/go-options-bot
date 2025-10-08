package config

import (
	"time"
)

// Config represents the application configuration
type Config struct {
	App      AppConfig      `yaml:"app" json:"app"`
	Market   MarketConfig   `yaml:"market" json:"market"`
	Trading  TradingConfig  `yaml:"trading" json:"trading"`
	Data     DataConfig     `yaml:"data" json:"data"`
	Storage  StorageConfig  `yaml:"storage" json:"storage"`
	Logging  LoggingConfig  `yaml:"logging" json:"logging"`
}

// AppConfig contains general application settings
type AppConfig struct {
	Name        string        `yaml:"name" json:"name"`
	Version     string        `yaml:"version" json:"version"`
	Environment string        `yaml:"environment" json:"environment"`
	Debug       bool          `yaml:"debug" json:"debug"`
	Port        int           `yaml:"port" json:"port"`
	Timeout     time.Duration `yaml:"timeout" json:"timeout"`
}

// MarketConfig contains market-related settings
type MarketConfig struct {
	Timezone       string    `yaml:"timezone" json:"timezone"`
	MarketOpen     time.Time `yaml:"market_open" json:"market_open"`
	MarketClose    time.Time `yaml:"market_close" json:"market_close"`
	PreMarketOpen  time.Time `yaml:"pre_market_open" json:"pre_market_open"`
	PostMarketClose time.Time `yaml:"post_market_close" json:"post_market_close"`
	TradingDays    []string  `yaml:"trading_days" json:"trading_days"`
	Holidays       []string  `yaml:"holidays" json:"holidays"`
}

// TradingConfig contains trading strategy settings
type TradingConfig struct {
	PaperTrading    bool                   `yaml:"paper_trading" json:"paper_trading"`
	InitialBalance  float64                `yaml:"initial_balance" json:"initial_balance"`
	MaxPositions    int                    `yaml:"max_positions" json:"max_positions"`
	PositionSizing  PositionSizingConfig   `yaml:"position_sizing" json:"position_sizing"`
	RiskManagement  RiskManagementConfig   `yaml:"risk_management" json:"risk_management"`
	Strategy        StrategyConfig         `yaml:"strategy" json:"strategy"`
	OptionsFilter   OptionsFilterConfig    `yaml:"options_filter" json:"options_filter"`
}

// PositionSizingConfig contains position sizing settings
type PositionSizingConfig struct {
	DefaultQuantity    int     `yaml:"default_quantity" json:"default_quantity"`
	MaxRiskPerTrade    float64 `yaml:"max_risk_per_trade" json:"max_risk_per_trade"`
	MaxPortfolioRisk   float64 `yaml:"max_portfolio_risk" json:"max_portfolio_risk"`
	PositionSizeMethod string  `yaml:"position_size_method" json:"position_size_method"`
}

// RiskManagementConfig contains risk management settings
type RiskManagementConfig struct {
	ProfitTargetMultiplier float64       `yaml:"profit_target_multiplier" json:"profit_target_multiplier"`
	StopLossPercentage     float64       `yaml:"stop_loss_percentage" json:"stop_loss_percentage"`
	MaxDrawdown           float64       `yaml:"max_drawdown" json:"max_drawdown"`
	DailyLossLimit        float64       `yaml:"daily_loss_limit" json:"daily_loss_limit"`
	MaxHoldingPeriod      time.Duration `yaml:"max_holding_period" json:"max_holding_period"`
}

// StrategyConfig contains strategy-specific settings
type StrategyConfig struct {
	Name                string    `yaml:"name" json:"name"`
	StockMovementThreshold float64 `yaml:"stock_movement_threshold" json:"stock_movement_threshold"`
	FOTMThreshold       float64   `yaml:"fotm_threshold" json:"fotm_threshold"`
	MispricingConfidence float64   `yaml:"mispricing_confidence" json:"mispricing_confidence"`
	ScanInterval        time.Duration `yaml:"scan_interval" json:"scan_interval"`
	AnalysisInterval    time.Duration `yaml:"analysis_interval" json:"analysis_interval"`
	PositionMonitorInterval time.Duration `yaml:"position_monitor_interval" json:"position_monitor_interval"`
}

// OptionsFilterConfig contains options filtering settings
type OptionsFilterConfig struct {
	MinDaysToExpiry     int     `yaml:"min_days_to_expiry" json:"min_days_to_expiry"`
	MaxDaysToExpiry     int     `yaml:"max_days_to_expiry" json:"max_days_to_expiry"`
	MinVolume          int64   `yaml:"min_volume" json:"min_volume"`
	MinOpenInterest    int64   `yaml:"min_open_interest" json:"min_open_interest"`
	MinBidPrice        float64 `yaml:"min_bid_price" json:"min_bid_price"`
	MaxBidAskSpread    float64 `yaml:"max_bid_ask_spread" json:"max_bid_ask_spread"`
	MinImpliedVol      float64 `yaml:"min_implied_vol" json:"min_implied_vol"`
	MaxImpliedVol      float64 `yaml:"max_implied_vol" json:"max_implied_vol"`
}

// DataConfig contains data provider settings
type DataConfig struct {
	Primary   DataProviderConfig `yaml:"primary" json:"primary"`
	Secondary DataProviderConfig `yaml:"secondary" json:"secondary"`
	Cache     CacheConfig        `yaml:"cache" json:"cache"`
}

// DataProviderConfig contains data provider configuration
type DataProviderConfig struct {
	Name        string            `yaml:"name" json:"name"`
	APIKey      string            `yaml:"api_key" json:"api_key"`
	APISecret   string            `yaml:"api_secret" json:"api_secret"`
	BaseURL     string            `yaml:"base_url" json:"base_url"`
	RateLimit   int               `yaml:"rate_limit" json:"rate_limit"`
	Timeout     time.Duration     `yaml:"timeout" json:"timeout"`
	RetryCount  int               `yaml:"retry_count" json:"retry_count"`
	RetryDelay  time.Duration     `yaml:"retry_delay" json:"retry_delay"`
	Endpoints   map[string]string `yaml:"endpoints" json:"endpoints"`
}

// CacheConfig contains caching configuration
type CacheConfig struct {
	Enabled            bool          `yaml:"enabled" json:"enabled"`
	TTL                time.Duration `yaml:"ttl" json:"ttl"`
	MaxSize            int           `yaml:"max_size" json:"max_size"`
	CleanupInterval    time.Duration `yaml:"cleanup_interval" json:"cleanup_interval"`
}

// StorageConfig contains storage configuration
type StorageConfig struct {
	DataDir       string        `yaml:"data_dir" json:"data_dir"`
	LogsDir       string        `yaml:"logs_dir" json:"logs_dir"`
	TradeLogFile  string        `yaml:"trade_log_file" json:"trade_log_file"`
	StateFile     string        `yaml:"state_file" json:"state_file"`
	BackupEnabled bool          `yaml:"backup_enabled" json:"backup_enabled"`
	BackupInterval time.Duration `yaml:"backup_interval" json:"backup_interval"`
	MaxBackups    int           `yaml:"max_backups" json:"max_backups"`
}

// LoggingConfig contains logging configuration
type LoggingConfig struct {
	Level      string `yaml:"level" json:"level"`
	Format     string `yaml:"format" json:"format"`
	Output     string `yaml:"output" json:"output"`
	File       string `yaml:"file" json:"file"`
	MaxSize    int    `yaml:"max_size" json:"max_size"`
	MaxBackups int    `yaml:"max_backups" json:"max_backups"`
	MaxAge     int    `yaml:"max_age" json:"max_age"`
	Compress   bool   `yaml:"compress" json:"compress"`
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		App: AppConfig{
			Name:        "options-bot",
			Version:     "1.0.0",
			Environment: "development",
			Debug:       true,
			Port:        8080,
			Timeout:     30 * time.Second,
		},
		Market: MarketConfig{
			Timezone:        "America/New_York",
			TradingDays:     []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday"},
			Holidays:        []string{},
		},
		Trading: TradingConfig{
			PaperTrading:   true,
			InitialBalance: 10000.0,
			MaxPositions:   10,
			PositionSizing: PositionSizingConfig{
				DefaultQuantity:    1,
				MaxRiskPerTrade:    0.02,
				MaxPortfolioRisk:   0.10,
				PositionSizeMethod: "fixed",
			},
			RiskManagement: RiskManagementConfig{
				ProfitTargetMultiplier: 2.0,
				StopLossPercentage:     0.6,
				MaxDrawdown:           0.20,
				DailyLossLimit:        500.0,
				MaxHoldingPeriod:      24 * time.Hour,
			},
			Strategy: StrategyConfig{
				Name:                   "fotm_mispricing",
				StockMovementThreshold: 0.02,
				FOTMThreshold:         0.20,
				MispricingConfidence:  0.70,
				ScanInterval:          30 * time.Second,
				AnalysisInterval:      60 * time.Second,
				PositionMonitorInterval: 15 * time.Second,
			},
			OptionsFilter: OptionsFilterConfig{
				MinDaysToExpiry:  20,
				MaxDaysToExpiry:  45,
				MinVolume:       10,
				MinOpenInterest: 10,
				MinBidPrice:     0.05,
				MaxBidAskSpread: 0.50,
				MinImpliedVol:   0.10,
				MaxImpliedVol:   2.00,
			},
		},
		Data: DataConfig{
			Cache: CacheConfig{
				Enabled:         true,
				TTL:            5 * time.Minute,
				MaxSize:        1000,
				CleanupInterval: 10 * time.Minute,
			},
		},
		Storage: StorageConfig{
			DataDir:       "./data",
			LogsDir:       "./logs",
			TradeLogFile:  "trades.json",
			StateFile:     "state.json",
			BackupEnabled: true,
			BackupInterval: 1 * time.Hour,
			MaxBackups:    24,
		},
		Logging: LoggingConfig{
			Level:      "info",
			Format:     "json",
			Output:     "both",
			File:       "options-bot.log",
			MaxSize:    100,
			MaxBackups: 10,
			MaxAge:     30,
			Compress:   true,
		},
	}
}