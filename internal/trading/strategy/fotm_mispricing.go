package strategy

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/options-bot/pkg/interfaces"
	"github.com/options-bot/pkg/types"
)

// FOTMMispricingStrategy implements the FOTM mispricing detection strategy
type FOTMMispricingStrategy struct {
	name                   string
	stockMovementThreshold float64
	fotmThreshold         float64
	mispricingConfidence  float64
	optionsAnalyzer       interfaces.OptionsAnalyzer
}

// NewFOTMMispricingStrategy creates a new FOTM mispricing strategy
func NewFOTMMispricingStrategy(
	stockMovementThreshold, fotmThreshold, mispricingConfidence float64,
	optionsAnalyzer interfaces.OptionsAnalyzer,
) *FOTMMispricingStrategy {
	return &FOTMMispricingStrategy{
		name:                   "fotm_mispricing",
		stockMovementThreshold: stockMovementThreshold,
		fotmThreshold:         fotmThreshold,
		mispricingConfidence:  mispricingConfidence,
		optionsAnalyzer:       optionsAnalyzer,
	}
}

// Analyze implements the TradingStrategy interface
func (s *FOTMMispricingStrategy) Analyze(ctx context.Context, data *types.MarketData) ([]*types.TradeSignal, error) {
	var signals []*types.TradeSignal

	// Filter stock movements that meet our threshold
	significantMovements := s.filterSignificantMovements(data.StockMovements)

	log.Printf("Found %d stocks with significant movements (≥%.1f%%)",
		len(significantMovements), s.stockMovementThreshold*100)

	// Analyze options chains for each significant movement
	for _, movement := range significantMovements {
		movementSignals, err := s.analyzeStockMovement(ctx, movement, data.OptionsChains)
		if err != nil {
			log.Printf("Error analyzing movement for %s: %v", movement.Symbol, err)
			continue
		}
		signals = append(signals, movementSignals...)
	}

	log.Printf("Generated %d trade signals", len(signals))
	return signals, nil
}

// GetName returns the strategy name
func (s *FOTMMispricingStrategy) GetName() string {
	return s.name
}

// GetParameters returns the strategy parameters
func (s *FOTMMispricingStrategy) GetParameters() map[string]interface{} {
	return map[string]interface{}{
		"stock_movement_threshold": s.stockMovementThreshold,
		"fotm_threshold":          s.fotmThreshold,
		"mispricing_confidence":   s.mispricingConfidence,
	}
}

// filterSignificantMovements filters movements that meet our threshold
func (s *FOTMMispricingStrategy) filterSignificantMovements(movements []*types.StockMovement) []*types.StockMovement {
	var filtered []*types.StockMovement

	for _, movement := range movements {
		if abs(movement.ChangePercent) >= s.stockMovementThreshold {
			filtered = append(filtered, movement)
		}
	}

	return filtered
}

// analyzeStockMovement analyzes a specific stock movement for FOTM mispricing opportunities
func (s *FOTMMispricingStrategy) analyzeStockMovement(
	ctx context.Context,
	movement *types.StockMovement,
	chains []*types.OptionsChain,
) ([]*types.TradeSignal, error) {
	var signals []*types.TradeSignal

	// Find options chains for this symbol
	relevantChains := s.findRelevantOptionsChains(movement.Symbol, chains)

	for _, chain := range relevantChains {
		chainSignals, err := s.analyzeOptionsChain(ctx, movement, chain)
		if err != nil {
			log.Printf("Error analyzing options chain for %s expiry %s: %v",
				movement.Symbol, chain.Expiry.Format("2006-01-02"), err)
			continue
		}
		signals = append(signals, chainSignals...)
	}

	return signals, nil
}

// findRelevantOptionsChains finds options chains for the given symbol that are 4-6 weeks out
func (s *FOTMMispricingStrategy) findRelevantOptionsChains(symbol string, chains []*types.OptionsChain) []*types.OptionsChain {
	var relevant []*types.OptionsChain
	now := time.Now()

	for _, chain := range chains {
		if chain.UnderlyingSymbol != symbol {
			continue
		}

		daysToExpiry := int(chain.Expiry.Sub(now).Hours() / 24)

		// Look for options expiring in 4-6 weeks (28-42 days)
		if daysToExpiry >= 28 && daysToExpiry <= 42 {
			relevant = append(relevant, chain)
		}
	}

	return relevant
}

// analyzeOptionsChain analyzes an options chain for FOTM mispricing
func (s *FOTMMispricingStrategy) analyzeOptionsChain(
	ctx context.Context,
	movement *types.StockMovement,
	chain *types.OptionsChain,
) ([]*types.TradeSignal, error) {
	var signals []*types.TradeSignal

	// Identify FOTM options (require ≥20% move to reach ATM)
	fotmOptions, err := s.optionsAnalyzer.IdentifyFOTM(ctx, chain, movement.CurrentPrice)
	if err != nil {
		return nil, fmt.Errorf("failed to identify FOTM options: %w", err)
	}

	// Detect mispricing in FOTM options
	mispricedOptions, err := s.optionsAnalyzer.DetectMispricing(ctx, fotmOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to detect mispricing: %w", err)
	}

	// Generate trade signals for mispriced options
	for _, mispriced := range mispricedOptions {
		if mispriced.Confidence >= s.mispricingConfidence {
			signal := s.createTradeSignal(movement, mispriced)
			signals = append(signals, signal)
		}
	}

	return signals, nil
}

// createTradeSignal creates a trade signal from a mispriced option
func (s *FOTMMispricingStrategy) createTradeSignal(
	movement *types.StockMovement,
	mispriced *types.MispricedOption,
) *types.TradeSignal {
	return &types.TradeSignal{
		ID:               fmt.Sprintf("fotm_%s_%s_%s_%d",
			movement.Symbol,
			mispriced.Option.Type,
			mispriced.Option.Expiry.Format("20060102"),
			int(mispriced.Option.Strike)),
		Symbol:           mispriced.Option.Symbol,
		UnderlyingSymbol: movement.Symbol,
		Strike:           mispriced.Option.Strike,
		Expiry:           mispriced.Option.Expiry,
		OptionType:       mispriced.Option.Type,
		Action:           types.Buy,
		Confidence:       mispriced.Confidence,
		ExpectedPrice:    mispriced.Option.Mark,
		Quantity:         1, // Default quantity
		Reason:           fmt.Sprintf("FOTM mispricing detected: %s", mispriced.Reason),
		Metadata: map[string]string{
			"strategy":           s.name,
			"underlying_change":  fmt.Sprintf("%.2f%%", movement.ChangePercent*100),
			"pricing_gap":        fmt.Sprintf("%.4f", mispriced.PricingGap),
			"expected_bid":       fmt.Sprintf("%.4f", mispriced.ExpectedBid),
			"actual_bid":         fmt.Sprintf("%.4f", mispriced.ActualBid),
		},
		GeneratedAt: time.Now(),
	}
}

// abs returns the absolute value of a float64
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}