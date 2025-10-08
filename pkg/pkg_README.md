# pkg/ Directory - Public Interfaces & Domain Types

## Purpose & Responsibility

The `pkg/` directory contains the **Public API Layer** of the Options Trading Bot, defining the core domain types and interfaces that form the contract between different components of the system. This directory follows Go conventions where `pkg/` contains code that is safe for external consumption and provides stable, well-documented APIs for the trading system's core functionality.

## Architecture Role

In Clean Architecture, this represents the **Interface Definition Layer** that spans multiple architectural boundaries:

- **Domain Entities**: Core business objects and their behaviors
- **Use Case Interfaces**: Contracts for application business rules
- **Gateway Interfaces**: Contracts for external system interactions
- **Data Transfer Objects**: Structures for data exchange between layers

## Directory Structure

```
pkg/
├── interfaces/    # Core system interfaces and contracts
└── types/         # Domain entities and data structures
```

## Design Philosophy

### 1. Interface-Driven Design

The pkg directory embraces Go's interface-driven design philosophy:

```go
// Small, focused interfaces
type MarketDataProvider interface {
    GetStockPrice(ctx context.Context, symbol string) (*StockPrice, error)
    GetOptionsChain(ctx context.Context, symbol string, expiry time.Time) (*OptionsChain, error)
}

// Composable interfaces
type TradingEngine interface {
    MarketDataProvider
    TradeExecutor
    RiskManager
}
```

### 2. Dependency Inversion

All dependencies point inward toward abstractions, not concrete implementations:

```
internal/trading → pkg/interfaces ← internal/data
internal/execution → pkg/interfaces ← internal/storage
```

### 3. Domain-Driven Design

Types are organized around core trading domain concepts:

- **Market Data**: Prices, options chains, movements
- **Trading Signals**: Analysis results and trade recommendations
- **Positions**: Active and closed trading positions
- **Risk Management**: Exposure, limits, and controls
- **Portfolio**: Overall trading account state

## interfaces/ Subdirectory - System Contracts

### Purpose
Defines the core interfaces that establish contracts between different components of the trading system, enabling loose coupling, testability, and modularity.

### Core Interface Categories

#### 1. Market Data Interfaces

```go
// MarketDataProvider - Primary contract for market data access
type MarketDataProvider interface {
    // Real-time stock price retrieval
    GetStockPrice(ctx context.Context, symbol string) (*types.StockPrice, error)

    // Options chain data retrieval
    GetOptionsChain(ctx context.Context, symbol string, expiry time.Time) (*types.OptionsChain, error)

    // Real-time price streaming
    StreamPrices(ctx context.Context, symbols []string) (<-chan *types.PriceUpdate, error)

    // Market status and calendar information
    IsMarketOpen(ctx context.Context) (bool, error)
}

// StockScanner - Contract for market movement detection
type StockScanner interface {
    // Scan for stocks with significant price movements
    ScanForMovements(ctx context.Context, threshold float64) ([]*types.StockMovement, error)

    // Get top N moving stocks
    GetTopMovers(ctx context.Context, limit int) ([]*types.StockMovement, error)
}

// OptionsAnalyzer - Contract for options analysis
type OptionsAnalyzer interface {
    // Identify far out-of-the-money options
    IdentifyFOTM(ctx context.Context, chain *types.OptionsChain, underlyingPrice float64) ([]*types.Option, error)

    // Detect mispricing patterns
    DetectMispricing(ctx context.Context, options []*types.Option) ([]*types.MispricedOption, error)

    // Calculate option Greeks
    CalculateGreeks(ctx context.Context, option *types.Option, underlyingPrice float64) (*types.Greeks, error)
}
```

#### 2. Trading Strategy Interfaces

```go
// TradingStrategy - Core contract for trading logic
type TradingStrategy interface {
    // Analyze market data and generate trading signals
    Analyze(ctx context.Context, data *types.MarketData) ([]*types.TradeSignal, error)

    // Strategy identification
    GetName() string

    // Strategy configuration
    GetParameters() map[string]interface{}
}

// SignalGenerator - Contract for signal creation and management
type SignalGenerator interface {
    // Generate signals from multiple strategies
    GenerateSignals(ctx context.Context, marketData *types.MarketData) ([]*types.TradeSignal, error)

    // Signal validation and filtering
    ValidateSignal(ctx context.Context, signal *types.TradeSignal) error

    // Signal prioritization
    PrioritizeSignals(signals []*types.TradeSignal) []*types.TradeSignal
}
```

#### 3. Execution & Position Management Interfaces

```go
// PositionManager - Contract for position lifecycle management
type PositionManager interface {
    // Create new position from trading signal
    OpenPosition(ctx context.Context, signal *types.TradeSignal) (*types.Position, error)

    // Close existing position
    ClosePosition(ctx context.Context, positionID string, reason string) (*types.ClosedPosition, error)

    // Retrieve current open positions
    GetOpenPositions(ctx context.Context) ([]*types.Position, error)

    // Monitor positions for exit conditions
    MonitorPositions(ctx context.Context) error

    // Get specific position details
    GetPosition(ctx context.Context, positionID string) (*types.Position, error)
}

// PaperTrader - Contract for paper trading simulation
type PaperTrader interface {
    // Execute trade in simulation
    ExecuteTrade(ctx context.Context, signal *types.TradeSignal) (*types.Trade, error)

    // Get current market price for position valuation
    GetCurrentPrice(ctx context.Context, symbol string) (float64, error)

    // Simulate market slippage
    SimulateSlippage(ctx context.Context, expectedPrice float64) float64
}

// RiskManager - Contract for risk assessment and control
type RiskManager interface {
    // Validate trading signal against risk parameters
    ValidateSignal(ctx context.Context, signal *types.TradeSignal) error

    // Calculate appropriate position size
    CalculatePositionSize(ctx context.Context, signal *types.TradeSignal, portfolio *types.Portfolio) (int, error)

    // Check position exit conditions
    CheckExitConditions(ctx context.Context, position *types.Position, currentPrice float64) (*types.ExitSignal, error)
}
```

#### 4. Data Persistence Interfaces

```go
// TradeLogger - Contract for trade data persistence
type TradeLogger interface {
    // Log completed trade
    LogTrade(ctx context.Context, trade *types.Trade) error

    // Retrieve trade history
    GetTradeHistory(ctx context.Context, limit int) ([]*types.Trade, error)

    // Update portfolio statistics
    UpdatePortfolioStats(ctx context.Context, stats *types.PortfolioStats) error

    // Get current portfolio statistics
    GetPortfolioStats(ctx context.Context) (*types.PortfolioStats, error)

    // Export trade data
    ExportTrades(ctx context.Context, format string) ([]byte, error)
}

// StateStore - Contract for application state management
type StateStore interface {
    // Save current application state
    SaveState(ctx context.Context, state *types.AppState) error

    // Load previous application state
    LoadState(ctx context.Context) (*types.AppState, error)

    // Clear stored state
    Clear(ctx context.Context) error
}
```

### Interface Design Principles

#### 1. Single Responsibility Principle

Each interface has a focused, cohesive responsibility:

```go
// Good: Focused on one concern
type PriceProvider interface {
    GetPrice(symbol string) (float64, error)
}

// Bad: Multiple concerns mixed
type DataProviderEverything interface {
    GetPrice(symbol string) (float64, error)
    LogTrade(trade *Trade) error
    SendEmail(message string) error
}
```

#### 2. Interface Segregation

Clients depend only on interfaces they actually use:

```go
// Segregated interfaces
type PriceReader interface {
    GetPrice(symbol string) (float64, error)
}

type PriceStreamer interface {
    StreamPrices(symbols []string) <-chan PriceUpdate
}

// Composed interface for clients needing both
type MarketDataProvider interface {
    PriceReader
    PriceStreamer
}
```

#### 3. Dependency Inversion

High-level modules don't depend on low-level modules:

```go
// High-level trading strategy depends on abstraction
type Strategy struct {
    dataProvider MarketDataProvider // Interface, not concrete type
    riskManager  RiskManager        // Interface, not concrete type
}
```

## types/ Subdirectory - Domain Data Structures

### Purpose
Defines the core domain entities, value objects, and data transfer objects that represent the trading system's business concepts.

### Core Type Categories

#### 1. Market Data Types

```go
// StockPrice - Real-time stock price information
type StockPrice struct {
    Symbol        string    `json:"symbol"`
    Price         float64   `json:"price"`
    Change        float64   `json:"change"`
    ChangePercent float64   `json:"change_percent"`
    Volume        int64     `json:"volume"`
    Timestamp     time.Time `json:"timestamp"`
}

// Option - Individual options contract data
type Option struct {
    Symbol           string     `json:"symbol"`
    UnderlyingSymbol string     `json:"underlying_symbol"`
    Strike           float64    `json:"strike"`
    Expiry           time.Time  `json:"expiry"`
    Type             OptionType `json:"type"`
    Bid              float64    `json:"bid"`
    Ask              float64    `json:"ask"`
    Mark             float64    `json:"mark"`
    Volume           int64      `json:"volume"`
    OpenInterest     int64      `json:"open_interest"`
    ImpliedVol       float64    `json:"implied_volatility"`
    Delta            float64    `json:"delta"`
    Gamma            float64    `json:"gamma"`
    Theta            float64    `json:"theta"`
    Vega             float64    `json:"vega"`
    LastUpdated      time.Time  `json:"last_updated"`
}

// OptionsChain - Complete options chain for a symbol/expiry
type OptionsChain struct {
    UnderlyingSymbol string             `json:"underlying_symbol"`
    UnderlyingPrice  float64            `json:"underlying_price"`
    Expiry           time.Time          `json:"expiry"`
    Calls            map[float64]Option `json:"calls"` // Strike -> Option
    Puts             map[float64]Option `json:"puts"`  // Strike -> Option
    FetchedAt        time.Time          `json:"fetched_at"`
}

// StockMovement - Significant stock price movement detection
type StockMovement struct {
    Symbol        string    `json:"symbol"`
    CurrentPrice  float64   `json:"current_price"`
    OpenPrice     float64   `json:"open_price"`
    Change        float64   `json:"change"`
    ChangePercent float64   `json:"change_percent"`
    Volume        int64     `json:"volume"`
    DetectedAt    time.Time `json:"detected_at"`
}
```

#### 2. Trading Signal Types

```go
// TradeSignal - Generated trading recommendation
type TradeSignal struct {
    ID               string            `json:"id"`
    Symbol           string            `json:"symbol"`
    UnderlyingSymbol string            `json:"underlying_symbol"`
    Strike           float64           `json:"strike"`
    Expiry           time.Time         `json:"expiry"`
    OptionType       OptionType        `json:"option_type"`
    Action           TradeAction       `json:"action"`
    Confidence       float64           `json:"confidence"`
    ExpectedPrice    float64           `json:"expected_price"`
    Quantity         int               `json:"quantity"`
    Reason           string            `json:"reason"`
    Priority         float64           `json:"priority"`
    Metadata         map[string]string `json:"metadata"`
    GeneratedAt      time.Time         `json:"generated_at"`
}

// MispricedOption - Detected options mispricing opportunity
type MispricedOption struct {
    Option      *Option   `json:"option"`
    Reason      string    `json:"reason"`
    Confidence  float64   `json:"confidence"`
    ExpectedBid float64   `json:"expected_bid"`
    ActualBid   float64   `json:"actual_bid"`
    PricingGap  float64   `json:"pricing_gap"`
    DetectedAt  time.Time `json:"detected_at"`
}

// ExitSignal - Signal to close an existing position
type ExitSignal struct {
    PositionID string     `json:"position_id"`
    Reason     ExitReason `json:"reason"`
    Price      float64    `json:"price"`
    Timestamp  time.Time  `json:"timestamp"`
}
```

#### 3. Position & Trade Types

```go
// Position - Active trading position
type Position struct {
    ID               string         `json:"id"`
    Symbol           string         `json:"symbol"`
    UnderlyingSymbol string         `json:"underlying_symbol"`
    Strike           float64        `json:"strike"`
    Expiry           time.Time      `json:"expiry"`
    OptionType       OptionType     `json:"option_type"`
    Quantity         int            `json:"quantity"`
    EntryPrice       float64        `json:"entry_price"`
    CurrentPrice     float64        `json:"current_price"`
    ProfitLoss       float64        `json:"profit_loss"`
    ProfitLossPercent float64       `json:"profit_loss_percent"`
    Status           PositionStatus `json:"status"`
    OpenedAt         time.Time      `json:"opened_at"`
    LastUpdated      time.Time      `json:"last_updated"`
    ProfitTarget     float64        `json:"profit_target"`
    StopLoss         float64        `json:"stop_loss"`
    Metadata         map[string]string `json:"metadata"`
}

// Trade - Complete trade record (entry to exit)
type Trade struct {
    ID               string      `json:"id"`
    Ticker           string      `json:"ticker"`
    UnderlyingSymbol string      `json:"underlying_symbol"`
    Strike           float64     `json:"strike"`
    Expiry           time.Time   `json:"expiry"`
    OptionType       OptionType  `json:"option_type"`
    Quantity         int         `json:"quantity"`
    PurchasePrice    float64     `json:"purchase_price"`
    SellPrice        *float64    `json:"sell_price"`
    TimeBought       time.Time   `json:"time_bought"`
    TimeSold         *time.Time  `json:"time_sold"`
    ProfitPercentage *float64    `json:"profit_percentage"`
    Status           TradeStatus `json:"status"`
    ExitReason       *ExitReason `json:"exit_reason"`
    ProfitLoss       float64     `json:"profit_loss"`
    TransactionCost  float64     `json:"transaction_cost"`
    SignalID         string      `json:"signal_id"`
    Strategy         string      `json:"strategy"`
}

// ClosedPosition - Completed position with final results
type ClosedPosition struct {
    Position       *Position  `json:"position"`
    ExitPrice      float64    `json:"exit_price"`
    ExitReason     ExitReason `json:"exit_reason"`
    ClosedAt       time.Time  `json:"closed_at"`
    FinalPL        float64    `json:"final_pl"`
    FinalPLPercent float64    `json:"final_pl_percent"`
    HoldingPeriod  time.Duration `json:"holding_period"`
}
```

#### 4. Portfolio & Risk Types

```go
// Portfolio - Overall trading account state
type Portfolio struct {
    Balance        float64     `json:"balance"`
    InitialBalance float64     `json:"initial_balance"`
    Positions      []*Position `json:"positions"`
    TotalValue     float64     `json:"total_value"`
    TotalPL        float64     `json:"total_pl"`
    TotalPLPercent float64     `json:"total_pl_percent"`
    MarginUsed     float64     `json:"margin_used"`
    BuyingPower    float64     `json:"buying_power"`
    LastUpdated    time.Time   `json:"last_updated"`
}

// PortfolioStats - Portfolio performance metrics
type PortfolioStats struct {
    TotalTrades        int     `json:"total_trades"`
    WinningTrades      int     `json:"winning_trades"`
    LosingTrades       int     `json:"losing_trades"`
    WinRate            float64 `json:"win_rate"`
    TotalProfits       float64 `json:"total_profits"`
    TotalLosses        float64 `json:"total_losses"`
    NetProfitLoss      float64 `json:"net_profit_loss"`
    InitialInvestment  float64 `json:"initial_investment"`
    FinalInvestment    float64 `json:"final_investment"`
    MaxDrawdown        float64 `json:"max_drawdown"`
    CurrentDrawdown    float64 `json:"current_drawdown"`
    SharpeRatio        float64 `json:"sharpe_ratio"`
    ProfitFactor       float64 `json:"profit_factor"`
    AvgWinningTrade    float64 `json:"avg_winning_trade"`
    AvgLosingTrade     float64 `json:"avg_losing_trade"`
    LargestWin         float64 `json:"largest_win"`
    LargestLoss        float64 `json:"largest_loss"`
    LastUpdated        time.Time `json:"last_updated"`
}

// Greeks - Options Greeks calculations
type Greeks struct {
    Delta float64 `json:"delta"`
    Gamma float64 `json:"gamma"`
    Theta float64 `json:"theta"`
    Vega  float64 `json:"vega"`
    Rho   float64 `json:"rho"`
}
```

#### 5. Application State Types

```go
// AppState - Complete application state for persistence
type AppState struct {
    Portfolio          *Portfolio             `json:"portfolio"`
    OpenTrades         map[string]*Position   `json:"open_trades"`
    ClosedTrades       []*ClosedPosition      `json:"closed_trades"`
    Configuration      map[string]interface{} `json:"configuration"`
    TradingSession     *TradingSession        `json:"trading_session"`
    PerformanceMetrics *PortfolioStats        `json:"performance_metrics"`
    LastRuntime        time.Time              `json:"last_runtime"`
    Version            string                 `json:"version"`
}

// MarketData - Aggregated market data for analysis
type MarketData struct {
    StockMovements   []*StockMovement   `json:"stock_movements"`
    OptionsChains    []*OptionsChain    `json:"options_chains"`
    MispricedOptions []*MispricedOption `json:"mispriced_options"`
    Timestamp        time.Time          `json:"timestamp"`
}
```

### Type Design Patterns

#### 1. Value Objects

Immutable objects representing domain concepts:

```go
type Money struct {
    Amount   float64 `json:"amount"`
    Currency string  `json:"currency"`
}

func (m Money) Add(other Money) Money {
    if m.Currency != other.Currency {
        panic("currency mismatch")
    }
    return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}
}
```

#### 2. Enumeration Types

Type-safe constants for domain values:

```go
type OptionType string

const (
    Call OptionType = "call"
    Put  OptionType = "put"
)

type TradeAction string

const (
    Buy  TradeAction = "buy"
    Sell TradeAction = "sell"
)

type ExitReason string

const (
    ProfitTarget ExitReason = "profit_target"
    StopLoss     ExitReason = "stop_loss"
    Expiration   ExitReason = "expiration"
    Manual       ExitReason = "manual"
    Risk         ExitReason = "risk_management"
)
```

#### 3. Aggregate Roots

Complex entities that maintain consistency:

```go
type TradingSession struct {
    SessionID      string                 `json:"session_id"`
    StartTime      time.Time              `json:"start_time"`
    EndTime        *time.Time             `json:"end_time,omitempty"`
    Positions      map[string]*Position   `json:"positions"`
    Trades         []*Trade               `json:"trades"`
    Performance    *SessionPerformance    `json:"performance"`
    Configuration  *SessionConfiguration  `json:"configuration"`
}

func (ts *TradingSession) AddPosition(position *Position) error {
    if ts.Positions == nil {
        ts.Positions = make(map[string]*Position)
    }

    if _, exists := ts.Positions[position.ID]; exists {
        return fmt.Errorf("position %s already exists", position.ID)
    }

    ts.Positions[position.ID] = position
    return nil
}
```

## API Stability & Versioning

### 1. Semantic Versioning

Types and interfaces follow semantic versioning principles:

```go
// Version tracking in interfaces
type TradingStrategyV1 interface {
    Analyze(data *MarketData) ([]*TradeSignal, error)
}

type TradingStrategyV2 interface {
    TradingStrategyV1 // Backwards compatible
    AnalyzeWithContext(ctx context.Context, data *MarketData) ([]*TradeSignal, error)
}
```

### 2. Deprecation Strategy

Clear deprecation paths for evolving APIs:

```go
// Deprecated: Use GetStockPriceWithContext instead
func (p *Provider) GetStockPrice(symbol string) (*StockPrice, error) {
    return p.GetStockPriceWithContext(context.Background(), symbol)
}

func (p *Provider) GetStockPriceWithContext(ctx context.Context, symbol string) (*StockPrice, error) {
    // New implementation with context support
}
```

### 3. Extension Points

Interfaces designed for future extension:

```go
type ExtensibleTradeSignal struct {
    TradeSignal
    Extensions map[string]interface{} `json:"extensions,omitempty"`
}

type FutureCompatibleInterface interface {
    CurrentMethod() error

    // Reserved for future methods
    ExtensionPoint(operation string, args ...interface{}) (interface{}, error)
}
```

This public API layer ensures that the Options Trading Bot has well-defined, stable contracts between components while maintaining the flexibility to evolve and extend functionality over time. The clear separation between interfaces and implementations enables comprehensive testing, modular development, and system reliability.