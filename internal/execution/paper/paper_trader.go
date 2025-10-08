package paper

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/options-bot/pkg/interfaces"
	"github.com/options-bot/pkg/types"
)

// PaperTrader implements paper trading simulation
type PaperTrader struct {
	slippageRange float64 // Maximum slippage as percentage (e.g., 0.02 for 2%)
}

// NewPaperTrader creates a new paper trader
func NewPaperTrader(slippageRange float64) interfaces.PaperTrader {
	return &PaperTrader{
		slippageRange: slippageRange,
	}
}

// ExecuteTrade simulates executing a trade
func (pt *PaperTrader) ExecuteTrade(ctx context.Context, signal *types.TradeSignal) (*types.Trade, error) {
	// Simulate execution price with slippage
	executionPrice := pt.SimulateSlippage(ctx, signal.ExpectedPrice)

	trade := &types.Trade{
		ID:               signal.ID,
		Ticker:           signal.Symbol,
		UnderlyingSymbol: signal.UnderlyingSymbol,
		Strike:           signal.Strike,
		Expiry:           signal.Expiry,
		OptionType:       signal.OptionType,
		Quantity:         signal.Quantity,
		PurchasePrice:    executionPrice,
		SellPrice:        nil, // Will be set when position is closed
		TimeBought:       time.Now(),
		TimeSold:         nil,
		ProfitPercentage: nil,
		Status:           types.Open,
		ExitReason:       nil,
		ProfitLoss:       0.0,
	}

	return trade, nil
}

// GetCurrentPrice simulates getting current market price
func (pt *PaperTrader) GetCurrentPrice(ctx context.Context, symbol string) (float64, error) {
	// In a real implementation, this would fetch from a market data provider
	// For paper trading simulation, we'll generate realistic price movements

	// This is a placeholder - in reality you'd integrate with your market data provider
	basePrice := 1.00 // Default base price

	// Simulate some random price movement (±20%)
	randomFactor := 0.8 + rand.Float64()*0.4 // Range: 0.8 to 1.2
	currentPrice := basePrice * randomFactor

	return currentPrice, nil
}

// SimulateSlippage simulates market slippage on trade execution
func (pt *PaperTrader) SimulateSlippage(ctx context.Context, expectedPrice float64) float64 {
	// Generate random slippage between -slippageRange and +slippageRange
	slippageMultiplier := 1.0 + (rand.Float64()*2-1)*pt.slippageRange

	// Apply slippage (buying typically has positive slippage, selling negative)
	actualPrice := expectedPrice * slippageMultiplier

	// Ensure price doesn't go negative
	if actualPrice < 0.01 {
		actualPrice = 0.01
	}

	return actualPrice
}

// ExecuteSell simulates selling a position
func (pt *PaperTrader) ExecuteSell(ctx context.Context, position *types.Position, exitReason types.ExitReason) (*types.ClosedPosition, error) {
	// Get current market price
	currentPrice, err := pt.GetCurrentPrice(ctx, position.Symbol)
	if err != nil {
		return nil, fmt.Errorf("failed to get current price: %w", err)
	}

	// Apply slippage to exit price
	exitPrice := pt.SimulateSlippage(ctx, currentPrice)

	// Calculate final P&L
	finalPL := float64(position.Quantity) * (exitPrice - position.EntryPrice)
	finalPLPercent := (exitPrice - position.EntryPrice) / position.EntryPrice

	closedPosition := &types.ClosedPosition{
		Position:       position,
		ExitPrice:      exitPrice,
		ExitReason:     exitReason,
		ClosedAt:       time.Now(),
		FinalPL:        finalPL,
		FinalPLPercent: finalPLPercent,
	}

	return closedPosition, nil
}

// EstimateTransactionCosts estimates the costs of executing a trade
func (pt *PaperTrader) EstimateTransactionCosts(signal *types.TradeSignal) float64 {
	// For paper trading, we can simulate realistic transaction costs
	// Options typically have higher commissions than stocks

	baseCost := 0.65        // Base commission per contract
	regulatoryFees := 0.04  // Regulatory fees per contract

	totalCost := (baseCost + regulatoryFees) * float64(signal.Quantity)

	return totalCost
}

// ValidateSignal validates if a trade signal can be executed
func (pt *PaperTrader) ValidateSignal(ctx context.Context, signal *types.TradeSignal) error {
	// Basic validation checks
	if signal.Quantity <= 0 {
		return fmt.Errorf("invalid quantity: %d", signal.Quantity)
	}

	if signal.ExpectedPrice <= 0 {
		return fmt.Errorf("invalid expected price: %.4f", signal.ExpectedPrice)
	}

	if signal.Expiry.Before(time.Now()) {
		return fmt.Errorf("option has already expired")
	}

	// Check if option expires too soon (less than 1 day)
	if signal.Expiry.Sub(time.Now()) < 24*time.Hour {
		return fmt.Errorf("option expires too soon: %s", signal.Expiry.Format("2006-01-02"))
	}

	return nil
}

// GetMarketHours returns current market hours status
func (pt *PaperTrader) GetMarketHours(ctx context.Context) (bool, error) {
	now := time.Now()

	// Get Eastern Time
	est, err := time.LoadLocation("America/New_York")
	if err != nil {
		return false, fmt.Errorf("failed to load timezone: %w", err)
	}

	estNow := now.In(est)
	hour := estNow.Hour()
	minute := estNow.Minute()
	weekday := estNow.Weekday()

	// Check if it's a weekday
	if weekday == time.Saturday || weekday == time.Sunday {
		return false, nil
	}

	// Market hours: 9:30 AM - 4:00 PM EST
	marketOpen := hour > 9 || (hour == 9 && minute >= 30)
	marketClose := hour < 16

	return marketOpen && marketClose, nil
}