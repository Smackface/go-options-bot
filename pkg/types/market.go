package types

import (
	"time"
)

// StockPrice represents a stock's current price information
type StockPrice struct {
	Symbol        string    `json:"symbol"`
	Price         float64   `json:"price"`
	Change        float64   `json:"change"`
	ChangePercent float64   `json:"change_percent"`
	Volume        int64     `json:"volume"`
	Timestamp     time.Time `json:"timestamp"`
}

// StockMovement represents a significant stock price movement
type StockMovement struct {
	Symbol        string    `json:"symbol"`
	CurrentPrice  float64   `json:"current_price"`
	OpenPrice     float64   `json:"open_price"`
	Change        float64   `json:"change"`
	ChangePercent float64   `json:"change_percent"`
	Volume        int64     `json:"volume"`
	DetectedAt    time.Time `json:"detected_at"`
}

// Option represents an options contract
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

// OptionsChain represents a complete options chain for a symbol
type OptionsChain struct {
	UnderlyingSymbol string             `json:"underlying_symbol"`
	UnderlyingPrice  float64            `json:"underlying_price"`
	Expiry           time.Time          `json:"expiry"`
	Calls            map[float64]Option `json:"calls"` // Strike -> Option
	Puts             map[float64]Option `json:"puts"`  // Strike -> Option
	FetchedAt        time.Time          `json:"fetched_at"`
}

// MispricedOption represents an option with detected mispricing
type MispricedOption struct {
	Option      *Option   `json:"option"`
	Reason      string    `json:"reason"`
	Confidence  float64   `json:"confidence"`
	ExpectedBid float64   `json:"expected_bid"`
	ActualBid   float64   `json:"actual_bid"`
	PricingGap  float64   `json:"pricing_gap"`
	DetectedAt  time.Time `json:"detected_at"`
}

// Greeks represents options Greeks calculations
type Greeks struct {
	Delta float64 `json:"delta"`
	Gamma float64 `json:"gamma"`
	Theta float64 `json:"theta"`
	Vega  float64 `json:"vega"`
	Rho   float64 `json:"rho"`
}

// MarketData represents consolidated market data for analysis
type MarketData struct {
	StockMovements   []*StockMovement   `json:"stock_movements"`
	OptionsChains    []*OptionsChain    `json:"options_chains"`
	MispricedOptions []*MispricedOption `json:"mispriced_options"`
	Timestamp        time.Time          `json:"timestamp"`
}

// PriceUpdate represents a real-time price update
type PriceUpdate struct {
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Bid       float64   `json:"bid"`
	Ask       float64   `json:"ask"`
	Volume    int64     `json:"volume"`
	Timestamp time.Time `json:"timestamp"`
}

// OptionType represents the type of option (call or put)
type OptionType string

const (
	Call OptionType = "call"
	Put  OptionType = "put"
)