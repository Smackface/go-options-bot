package interfaces

import (
	"context"
	"time"

	"github.com/options-bot/pkg/types"
)

// MarketDataProvider defines the interface for market data sources
type MarketDataProvider interface {
	GetStockPrice(ctx context.Context, symbol string) (*types.StockPrice, error)
	GetOptionsChain(ctx context.Context, symbol string, expiry time.Time) (*types.OptionsChain, error)
	StreamPrices(ctx context.Context, symbols []string) (<-chan *types.PriceUpdate, error)
	IsMarketOpen(ctx context.Context) (bool, error)
}

// StockScanner defines the interface for scanning stock movements
type StockScanner interface {
	ScanForMovements(ctx context.Context, threshold float64) ([]*types.StockMovement, error)
	GetTopMovers(ctx context.Context, limit int) ([]*types.StockMovement, error)
}

// TradingStrategy defines the interface for trading strategy implementations
type TradingStrategy interface {
	Analyze(ctx context.Context, data *types.MarketData) ([]*types.TradeSignal, error)
	GetName() string
	GetParameters() map[string]interface{}
}

// PositionManager defines the interface for managing trading positions
type PositionManager interface {
	OpenPosition(ctx context.Context, signal *types.TradeSignal) (*types.Position, error)
	ClosePosition(ctx context.Context, positionID string, reason string) (*types.ClosedPosition, error)
	GetOpenPositions(ctx context.Context) ([]*types.Position, error)
	MonitorPositions(ctx context.Context) error
	GetPosition(ctx context.Context, positionID string) (*types.Position, error)
}

// RiskManager defines the interface for risk management
type RiskManager interface {
	ValidateSignal(ctx context.Context, signal *types.TradeSignal) error
	CalculatePositionSize(ctx context.Context, signal *types.TradeSignal, portfolio *types.Portfolio) (int, error)
	CheckExitConditions(ctx context.Context, position *types.Position, currentPrice float64) (*types.ExitSignal, error)
}

// TradeLogger defines the interface for trade logging and persistence
type TradeLogger interface {
	LogTrade(ctx context.Context, trade *types.Trade) error
	GetTradeHistory(ctx context.Context, limit int) ([]*types.Trade, error)
	UpdatePortfolioStats(ctx context.Context, stats *types.PortfolioStats) error
	GetPortfolioStats(ctx context.Context) (*types.PortfolioStats, error)
	ExportTrades(ctx context.Context, format string) ([]byte, error)
}

// StateStore defines the interface for application state persistence
type StateStore interface {
	SaveState(ctx context.Context, state *types.AppState) error
	LoadState(ctx context.Context) (*types.AppState, error)
	Clear(ctx context.Context) error
}

// OptionsAnalyzer defines the interface for options chain analysis
type OptionsAnalyzer interface {
	IdentifyFOTM(ctx context.Context, chain *types.OptionsChain, underlyingPrice float64) ([]*types.Option, error)
	DetectMispricing(ctx context.Context, options []*types.Option) ([]*types.MispricedOption, error)
	CalculateGreeks(ctx context.Context, option *types.Option, underlyingPrice float64) (*types.Greeks, error)
}

// PaperTrader defines the interface for paper trading simulation
type PaperTrader interface {
	ExecuteTrade(ctx context.Context, signal *types.TradeSignal) (*types.Trade, error)
	GetCurrentPrice(ctx context.Context, symbol string) (float64, error)
	SimulateSlippage(ctx context.Context, expectedPrice float64) float64
}