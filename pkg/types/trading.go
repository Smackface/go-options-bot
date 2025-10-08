package types

import (
	"time"
)

// TradeSignal represents a signal to enter a trade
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
	Metadata         map[string]string `json:"metadata"`
	GeneratedAt      time.Time         `json:"generated_at"`
}

// ExitSignal represents a signal to exit a position
type ExitSignal struct {
	PositionID string     `json:"position_id"`
	Reason     ExitReason `json:"reason"`
	Price      float64    `json:"price"`
	Timestamp  time.Time  `json:"timestamp"`
}

// Position represents an open trading position
type Position struct {
	ID               string      `json:"id"`
	Symbol           string      `json:"symbol"`
	UnderlyingSymbol string      `json:"underlying_symbol"`
	Strike           float64     `json:"strike"`
	Expiry           time.Time   `json:"expiry"`
	OptionType       OptionType  `json:"option_type"`
	Quantity         int         `json:"quantity"`
	EntryPrice       float64     `json:"entry_price"`
	CurrentPrice     float64     `json:"current_price"`
	ProfitLoss       float64     `json:"profit_loss"`
	ProfitLossPercent float64    `json:"profit_loss_percent"`
	Status           PositionStatus `json:"status"`
	OpenedAt         time.Time   `json:"opened_at"`
	LastUpdated      time.Time   `json:"last_updated"`
	ProfitTarget     float64     `json:"profit_target"`
	StopLoss         float64     `json:"stop_loss"`
}

// ClosedPosition represents a closed trading position
type ClosedPosition struct {
	Position  *Position `json:"position"`
	ExitPrice float64   `json:"exit_price"`
	ExitReason ExitReason `json:"exit_reason"`
	ClosedAt  time.Time `json:"closed_at"`
	FinalPL   float64   `json:"final_pl"`
	FinalPLPercent float64 `json:"final_pl_percent"`
}

// Trade represents a complete trade transaction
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
}

// Portfolio represents the current portfolio state
type Portfolio struct {
	Balance        float64     `json:"balance"`
	InitialBalance float64     `json:"initial_balance"`
	Positions      []*Position `json:"positions"`
	TotalValue     float64     `json:"total_value"`
	TotalPL        float64     `json:"total_pl"`
	TotalPLPercent float64     `json:"total_pl_percent"`
	LastUpdated    time.Time   `json:"last_updated"`
}

// PortfolioStats represents portfolio performance statistics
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
	SharpeRatio        float64 `json:"sharpe_ratio"`
	ProfitFactor       float64 `json:"profit_factor"`
	AvgWinningTrade    float64 `json:"avg_winning_trade"`
	AvgLosingTrade     float64 `json:"avg_losing_trade"`
	LargestWin         float64 `json:"largest_win"`
	LargestLoss        float64 `json:"largest_loss"`
	LastUpdated        time.Time `json:"last_updated"`
}

// AppState represents the current application state
type AppState struct {
	Portfolio    *Portfolio             `json:"portfolio"`
	OpenTrades   map[string]*Position   `json:"open_trades"`
	ClosedTrades []*ClosedPosition      `json:"closed_trades"`
	Config       map[string]interface{} `json:"config"`
	LastRuntime  time.Time              `json:"last_runtime"`
	Version      string                 `json:"version"`
}

// TradeAction represents the action type for a trade
type TradeAction string

const (
	Buy  TradeAction = "buy"
	Sell TradeAction = "sell"
)

// TradeStatus represents the status of a trade
type TradeStatus string

const (
	Open   TradeStatus = "open"
	Closed TradeStatus = "closed"
	Failed TradeStatus = "failed"
)

// PositionStatus represents the status of a position
type PositionStatus string

const (
	PositionOpen   PositionStatus = "open"
	PositionClosed PositionStatus = "closed"
)

// ExitReason represents the reason for exiting a position
type ExitReason string

const (
	ProfitTarget ExitReason = "profit_target"
	StopLoss     ExitReason = "stop_loss"
	Expiration   ExitReason = "expiration"
	Manual       ExitReason = "manual"
	Error        ExitReason = "error"
)