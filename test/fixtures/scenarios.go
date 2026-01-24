// Package fixtures provides test data generators for the options trading bot.
package fixtures

import (
	"fmt"
	"math"
	"time"

	"github.com/options-bot/pkg/types"
)

// =============================================================================
// FOTM Scenario Builders
// =============================================================================

// FOTMScenarioBuilder builds far out-of-the-money options scenarios.
// FOTM options require ≥20% move in underlying to reach ATM.
type FOTMScenarioBuilder struct {
	gen             *Generator
	underlyingPrice float64
	symbol          string
	expiry          time.Time
	fotmThreshold   float64 // Default 0.20 (20%)
	strikeInterval  float64
}

// NewFOTMScenarioBuilder creates a new FOTMScenarioBuilder.
func (g *Generator) NewFOTMScenarioBuilder() *FOTMScenarioBuilder {
	return &FOTMScenarioBuilder{
		gen:             g,
		underlyingPrice: 100.00,
		symbol:          "TEST",
		expiry:          time.Now().AddDate(0, 1, 0),
		fotmThreshold:   0.20, // 20% move required
		strikeInterval:  5.0,
	}
}

// WithUnderlying sets the underlying symbol and price.
func (b *FOTMScenarioBuilder) WithUnderlying(symbol string, price float64) *FOTMScenarioBuilder {
	b.symbol = symbol
	b.underlyingPrice = price
	return b
}

// WithExpiry sets the expiration date.
func (b *FOTMScenarioBuilder) WithExpiry(expiry time.Time) *FOTMScenarioBuilder {
	b.expiry = expiry
	return b
}

// WithFOTMThreshold sets the FOTM threshold (default 0.20 for 20%).
func (b *FOTMScenarioBuilder) WithFOTMThreshold(threshold float64) *FOTMScenarioBuilder {
	b.fotmThreshold = threshold
	return b
}

// WithStrikeInterval sets the strike interval.
func (b *FOTMScenarioBuilder) WithStrikeInterval(interval float64) *FOTMScenarioBuilder {
	b.strikeInterval = interval
	return b
}

// BuildFOTMCall builds a far OTM call option (strike > price * 1.20).
func (b *FOTMScenarioBuilder) BuildFOTMCall() *types.Option {
	// Calculate minimum FOTM strike (price + 20%)
	minFOTMStrike := b.underlyingPrice * (1 + b.fotmThreshold)

	// Round up to nearest strike interval
	strike := math.Ceil(minFOTMStrike/b.strikeInterval) * b.strikeInterval

	// Add a bit more to be comfortably FOTM
	strike += b.strikeInterval

	return b.buildOption(strike, types.Call)
}

// BuildFOTMPut builds a far OTM put option (strike < price * 0.80).
func (b *FOTMScenarioBuilder) BuildFOTMPut() *types.Option {
	// Calculate maximum FOTM strike (price - 20%)
	maxFOTMStrike := b.underlyingPrice * (1 - b.fotmThreshold)

	// Round down to nearest strike interval
	strike := math.Floor(maxFOTMStrike/b.strikeInterval) * b.strikeInterval

	// Subtract a bit more to be comfortably FOTM
	strike -= b.strikeInterval

	if strike <= 0 {
		strike = b.strikeInterval
	}

	return b.buildOption(strike, types.Put)
}

// BuildFOTMCallChain builds a chain of FOTM calls with increasing strikes.
func (b *FOTMScenarioBuilder) BuildFOTMCallChain(count int) []*types.Option {
	var options []*types.Option

	// Start at minimum FOTM strike
	minFOTMStrike := b.underlyingPrice * (1 + b.fotmThreshold)
	startStrike := math.Ceil(minFOTMStrike/b.strikeInterval) * b.strikeInterval

	for i := 0; i < count; i++ {
		strike := startStrike + float64(i)*b.strikeInterval
		options = append(options, b.buildOption(strike, types.Call))
	}

	return options
}

// BuildFOTMPutChain builds a chain of FOTM puts with decreasing strikes.
func (b *FOTMScenarioBuilder) BuildFOTMPutChain(count int) []*types.Option {
	var options []*types.Option

	// Start at maximum FOTM strike
	maxFOTMStrike := b.underlyingPrice * (1 - b.fotmThreshold)
	startStrike := math.Floor(maxFOTMStrike/b.strikeInterval) * b.strikeInterval

	for i := 0; i < count; i++ {
		strike := startStrike - float64(i)*b.strikeInterval
		if strike <= 0 {
			break
		}
		options = append(options, b.buildOption(strike, types.Put))
	}

	return options
}

// buildOption creates a single option with realistic FOTM pricing.
func (b *FOTMScenarioBuilder) buildOption(strike float64, optType types.OptionType) *types.Option {
	// FOTM options have low delta and are cheap
	moneyness := b.underlyingPrice / strike

	// Time value calculation (simplified)
	timeToExpiry := b.expiry.Sub(time.Now()).Hours() / (24 * 365.25)
	if timeToExpiry < 0 {
		timeToExpiry = 0.01
	}

	baseIV := 0.30

	// FOTM options are cheap with wide spreads
	var theoreticalPrice float64
	if optType == types.Call {
		// For OTM calls: price decreases as strike increases
		otmness := strike/b.underlyingPrice - 1
		theoreticalPrice = b.underlyingPrice * baseIV * math.Sqrt(timeToExpiry) * 0.4 *
			math.Exp(-2*otmness*otmness)
	} else {
		// For OTM puts: price decreases as strike decreases
		otmness := 1 - strike/b.underlyingPrice
		theoreticalPrice = b.underlyingPrice * baseIV * math.Sqrt(timeToExpiry) * 0.4 *
			math.Exp(-2*otmness*otmness)
	}

	if theoreticalPrice < 0.01 {
		theoreticalPrice = 0.01
	}

	// Wide spreads for FOTM options
	spread := theoreticalPrice * 0.20
	bid := math.Max(0.01, theoreticalPrice-spread/2)
	ask := theoreticalPrice + spread/2
	mark := (bid + ask) / 2

	// Low delta for FOTM
	var delta float64
	if optType == types.Call {
		delta = 0.05 + b.gen.rng.Float64()*0.10 // 0.05-0.15
	} else {
		delta = -0.05 - b.gen.rng.Float64()*0.10 // -0.05 to -0.15
	}

	return &types.Option{
		Symbol:           fmt.Sprintf("%s%s%s%08d", b.symbol, b.expiry.Format("060102"), string(optType)[0:1], int(strike*1000)),
		UnderlyingSymbol: b.symbol,
		Strike:           strike,
		Expiry:           b.expiry,
		Type:             optType,
		Bid:              roundToTick(bid),
		Ask:              roundToTick(ask),
		Mark:             roundToTick(mark),
		Volume:           int64(100 + b.gen.rng.Intn(900)),
		OpenInterest:     int64(500 + b.gen.rng.Intn(4500)),
		ImpliedVol:       baseIV * (1 + 0.1*math.Abs(math.Log(moneyness))),
		Delta:            delta,
		Gamma:            0.01 + b.gen.rng.Float64()*0.02,
		Theta:            -0.01 - b.gen.rng.Float64()*0.02,
		Vega:             0.02 + b.gen.rng.Float64()*0.03,
		LastUpdated:      time.Now(),
	}
}

// =============================================================================
// Mispricing Scenario Builders
// =============================================================================

// MispricingScenarioBuilder builds options mispricing scenarios.
// Mispricing rule: Bid(S-1) > Bid(S) AND Bid(S+1) > Bid(S)
type MispricingScenarioBuilder struct {
	gen             *Generator
	underlyingPrice float64
	symbol          string
	expiry          time.Time
	strikeInterval  float64
	baseBid         float64
	mispricingGap   float64 // How much lower the mispriced bid is
}

// NewMispricingScenarioBuilder creates a new MispricingScenarioBuilder.
func (g *Generator) NewMispricingScenarioBuilder() *MispricingScenarioBuilder {
	return &MispricingScenarioBuilder{
		gen:             g,
		underlyingPrice: 100.00,
		symbol:          "TEST",
		expiry:          time.Now().AddDate(0, 1, 0),
		strikeInterval:  5.0,
		baseBid:         1.00,
		mispricingGap:   0.20, // 20% lower than neighbors
	}
}

// WithUnderlying sets the underlying symbol and price.
func (b *MispricingScenarioBuilder) WithUnderlying(symbol string, price float64) *MispricingScenarioBuilder {
	b.symbol = symbol
	b.underlyingPrice = price
	return b
}

// WithExpiry sets the expiration date.
func (b *MispricingScenarioBuilder) WithExpiry(expiry time.Time) *MispricingScenarioBuilder {
	b.expiry = expiry
	return b
}

// WithStrikeInterval sets the strike interval.
func (b *MispricingScenarioBuilder) WithStrikeInterval(interval float64) *MispricingScenarioBuilder {
	b.strikeInterval = interval
	return b
}

// WithBaseBid sets the base bid price for options.
func (b *MispricingScenarioBuilder) WithBaseBid(bid float64) *MispricingScenarioBuilder {
	b.baseBid = bid
	return b
}

// WithMispricingGap sets how much lower the mispriced option's bid is.
func (b *MispricingScenarioBuilder) WithMispricingGap(gap float64) *MispricingScenarioBuilder {
	b.mispricingGap = gap
	return b
}

// MispricingScenario represents a scenario with a mispriced option.
type MispricingScenario struct {
	LowerStrikeOption    *types.Option // S-1 (higher bid)
	MispricedOption      *types.Option // S (lower bid - the mispriced one)
	HigherStrikeOption   *types.Option // S+1 (higher bid)
	ExpectedBid          float64       // What the bid should be based on interpolation
	ActualBid            float64       // The mispriced (lower) bid
	PricingGap           float64       // Difference between expected and actual
	Confidence           float64       // Confidence in mispricing detection
}

// BuildMispricingScenario builds a complete mispricing scenario.
// Creates three adjacent strikes where the middle one is mispriced.
func (b *MispricingScenarioBuilder) BuildMispricingScenario(optType types.OptionType) *MispricingScenario {
	// Calculate strikes starting from FOTM territory
	var strike float64
	if optType == types.Call {
		strike = b.underlyingPrice * 1.25 // 25% OTM
	} else {
		strike = b.underlyingPrice * 0.75 // 25% OTM
	}

	strike = math.Round(strike/b.strikeInterval) * b.strikeInterval

	lowerStrike := strike - b.strikeInterval
	higherStrike := strike + b.strikeInterval

	// For calls: bids decrease as strike increases (higher strikes are more OTM)
	// For puts: bids decrease as strike decreases (lower strikes are more OTM)
	var lowerBid, higherBid, mispricedBid float64

	if optType == types.Call {
		// Normal pattern: lower strike has higher bid
		lowerBid = b.baseBid
		higherBid = b.baseBid * 0.70 // Lower but still > mispriced

		// Mispriced: should be between them but is lower than both
		expectedMid := (lowerBid + higherBid) / 2
		mispricedBid = expectedMid * (1 - b.mispricingGap)
	} else {
		// Normal pattern for puts: higher strike has higher bid
		higherBid = b.baseBid
		lowerBid = b.baseBid * 0.70 // Lower but still > mispriced

		// Mispriced: should be between them but is lower than both
		expectedMid := (lowerBid + higherBid) / 2
		mispricedBid = expectedMid * (1 - b.mispricingGap)
	}

	// Build the options
	lowerOpt := b.buildOptionWithBid(lowerStrike, optType, lowerBid)
	mispricedOpt := b.buildOptionWithBid(strike, optType, mispricedBid)
	higherOpt := b.buildOptionWithBid(higherStrike, optType, higherBid)

	// Calculate expected bid (linear interpolation)
	expectedBid := (lowerBid + higherBid) / 2
	pricingGap := expectedBid - mispricedBid

	// Calculate confidence
	avgNeighborBid := (lowerBid + higherBid) / 2
	confidence := math.Min((avgNeighborBid-mispricedBid)/avgNeighborBid*5, 1.0)

	return &MispricingScenario{
		LowerStrikeOption:  lowerOpt,
		MispricedOption:    mispricedOpt,
		HigherStrikeOption: higherOpt,
		ExpectedBid:        expectedBid,
		ActualBid:          mispricedBid,
		PricingGap:         pricingGap,
		Confidence:         confidence,
	}
}

// BuildValidPricingScenario builds a scenario where pricing is correct (no mispricing).
func (b *MispricingScenarioBuilder) BuildValidPricingScenario(optType types.OptionType) []*types.Option {
	// Calculate strikes starting from FOTM territory
	var startStrike float64
	if optType == types.Call {
		startStrike = b.underlyingPrice * 1.25
	} else {
		startStrike = b.underlyingPrice * 0.75
	}

	startStrike = math.Round(startStrike/b.strikeInterval) * b.strikeInterval

	// Build 5 options with properly decreasing bids
	var options []*types.Option
	for i := 0; i < 5; i++ {
		var strike, bid float64
		if optType == types.Call {
			// Calls: strikes increase, bids decrease monotonically
			strike = startStrike + float64(i)*b.strikeInterval
			bid = b.baseBid * (1 - float64(i)*0.15) // 15% decrease per strike
		} else {
			// Puts: strikes decrease, bids decrease monotonically
			strike = startStrike - float64(i)*b.strikeInterval
			bid = b.baseBid * (1 - float64(i)*0.15)
		}

		if strike <= 0 || bid <= 0.01 {
			break
		}

		options = append(options, b.buildOptionWithBid(strike, optType, bid))
	}

	return options
}

// buildOptionWithBid creates an option with a specific bid price.
func (b *MispricingScenarioBuilder) buildOptionWithBid(strike float64, optType types.OptionType, bid float64) *types.Option {
	bid = math.Max(0.01, bid)
	spread := bid * 0.10
	ask := bid + spread
	mark := (bid + ask) / 2

	return &types.Option{
		Symbol:           fmt.Sprintf("%s%s%s%08d", b.symbol, b.expiry.Format("060102"), string(optType)[0:1], int(strike*1000)),
		UnderlyingSymbol: b.symbol,
		Strike:           strike,
		Expiry:           b.expiry,
		Type:             optType,
		Bid:              roundToTick(bid),
		Ask:              roundToTick(ask),
		Mark:             roundToTick(mark),
		Volume:           int64(100 + b.gen.rng.Intn(900)),
		OpenInterest:     int64(500 + b.gen.rng.Intn(4500)),
		ImpliedVol:       0.30 + b.gen.rng.Float64()*0.10,
		Delta:            0.10,
		Gamma:            0.02,
		Theta:            -0.01,
		Vega:             0.03,
		LastUpdated:      time.Now(),
	}
}

// =============================================================================
// Portfolio State Builders
// =============================================================================

// PortfolioBuilder builds Portfolio test data.
type PortfolioBuilder struct {
	gen            *Generator
	balance        float64
	initialBalance float64
	positions      []*types.Position
}

// NewPortfolioBuilder creates a new PortfolioBuilder.
func (g *Generator) NewPortfolioBuilder() *PortfolioBuilder {
	return &PortfolioBuilder{
		gen:            g,
		balance:        10000.00,
		initialBalance: 10000.00,
		positions:      nil,
	}
}

// WithBalance sets the current balance.
func (b *PortfolioBuilder) WithBalance(balance float64) *PortfolioBuilder {
	b.balance = balance
	return b
}

// WithInitialBalance sets the initial balance.
func (b *PortfolioBuilder) WithInitialBalance(balance float64) *PortfolioBuilder {
	b.initialBalance = balance
	return b
}

// WithPosition adds a position to the portfolio.
func (b *PortfolioBuilder) WithPosition(pos *types.Position) *PortfolioBuilder {
	b.positions = append(b.positions, pos)
	return b
}

// WithPositions sets the positions.
func (b *PortfolioBuilder) WithPositions(positions []*types.Position) *PortfolioBuilder {
	b.positions = positions
	return b
}

// Build creates the Portfolio.
func (b *PortfolioBuilder) Build() *types.Portfolio {
	totalValue := b.balance
	totalPL := 0.0

	for _, pos := range b.positions {
		positionValue := pos.CurrentPrice * float64(pos.Quantity)
		totalValue += positionValue
		totalPL += pos.ProfitLoss
	}

	plPercent := 0.0
	if b.initialBalance != 0 {
		plPercent = (totalValue - b.initialBalance) / b.initialBalance * 100
	}

	return &types.Portfolio{
		Balance:        b.balance,
		InitialBalance: b.initialBalance,
		Positions:      b.positions,
		TotalValue:     totalValue,
		TotalPL:        totalPL,
		TotalPLPercent: plPercent,
		LastUpdated:    time.Now(),
	}
}

// =============================================================================
// Portfolio Stats Builders
// =============================================================================

// PortfolioStatsBuilder builds PortfolioStats test data.
type PortfolioStatsBuilder struct {
	gen               *Generator
	totalTrades       int
	winningTrades     int
	losingTrades      int
	totalProfits      float64
	totalLosses       float64
	initialInvestment float64
	finalInvestment   float64
}

// NewPortfolioStatsBuilder creates a new PortfolioStatsBuilder.
func (g *Generator) NewPortfolioStatsBuilder() *PortfolioStatsBuilder {
	return &PortfolioStatsBuilder{
		gen:               g,
		totalTrades:       0,
		winningTrades:     0,
		losingTrades:      0,
		totalProfits:      0,
		totalLosses:       0,
		initialInvestment: 10000.00,
		finalInvestment:   10000.00,
	}
}

// WithTrades sets the trade counts.
func (b *PortfolioStatsBuilder) WithTrades(total, winning, losing int) *PortfolioStatsBuilder {
	b.totalTrades = total
	b.winningTrades = winning
	b.losingTrades = losing
	return b
}

// WithProfitsAndLosses sets the P&L values.
func (b *PortfolioStatsBuilder) WithProfitsAndLosses(profits, losses float64) *PortfolioStatsBuilder {
	b.totalProfits = profits
	b.totalLosses = losses
	return b
}

// WithInvestment sets the investment values.
func (b *PortfolioStatsBuilder) WithInvestment(initial, final float64) *PortfolioStatsBuilder {
	b.initialInvestment = initial
	b.finalInvestment = final
	return b
}

// Build creates the PortfolioStats.
func (b *PortfolioStatsBuilder) Build() *types.PortfolioStats {
	winRate := 0.0
	if b.totalTrades > 0 {
		winRate = float64(b.winningTrades) / float64(b.totalTrades) * 100
	}

	avgWinningTrade := 0.0
	if b.winningTrades > 0 {
		avgWinningTrade = b.totalProfits / float64(b.winningTrades)
	}

	avgLosingTrade := 0.0
	if b.losingTrades > 0 {
		avgLosingTrade = b.totalLosses / float64(b.losingTrades)
	}

	profitFactor := 0.0
	if b.totalLosses > 0 {
		profitFactor = b.totalProfits / b.totalLosses
	}

	return &types.PortfolioStats{
		TotalTrades:       b.totalTrades,
		WinningTrades:     b.winningTrades,
		LosingTrades:      b.losingTrades,
		WinRate:           winRate,
		TotalProfits:      b.totalProfits,
		TotalLosses:       b.totalLosses,
		NetProfitLoss:     b.totalProfits - b.totalLosses,
		InitialInvestment: b.initialInvestment,
		FinalInvestment:   b.finalInvestment,
		ProfitFactor:      profitFactor,
		AvgWinningTrade:   avgWinningTrade,
		AvgLosingTrade:    avgLosingTrade,
		LastUpdated:       time.Now(),
	}
}

// =============================================================================
// Market Data Builder
// =============================================================================

// MarketDataBuilder builds complete MarketData test scenarios.
type MarketDataBuilder struct {
	gen              *Generator
	stockMovements   []*types.StockMovement
	optionsChains    []*types.OptionsChain
	mispricedOptions []*types.MispricedOption
}

// NewMarketDataBuilder creates a new MarketDataBuilder.
func (g *Generator) NewMarketDataBuilder() *MarketDataBuilder {
	return &MarketDataBuilder{
		gen:              g,
		stockMovements:   nil,
		optionsChains:    nil,
		mispricedOptions: nil,
	}
}

// WithStockMovement adds a stock movement.
func (b *MarketDataBuilder) WithStockMovement(movement *types.StockMovement) *MarketDataBuilder {
	b.stockMovements = append(b.stockMovements, movement)
	return b
}

// WithStockMovements sets the stock movements.
func (b *MarketDataBuilder) WithStockMovements(movements []*types.StockMovement) *MarketDataBuilder {
	b.stockMovements = movements
	return b
}

// WithOptionsChain adds an options chain.
func (b *MarketDataBuilder) WithOptionsChain(chain *types.OptionsChain) *MarketDataBuilder {
	b.optionsChains = append(b.optionsChains, chain)
	return b
}

// WithOptionsChains sets the options chains.
func (b *MarketDataBuilder) WithOptionsChains(chains []*types.OptionsChain) *MarketDataBuilder {
	b.optionsChains = chains
	return b
}

// WithMispricedOption adds a mispriced option.
func (b *MarketDataBuilder) WithMispricedOption(opt *types.MispricedOption) *MarketDataBuilder {
	b.mispricedOptions = append(b.mispricedOptions, opt)
	return b
}

// Build creates the MarketData.
func (b *MarketDataBuilder) Build() *types.MarketData {
	return &types.MarketData{
		StockMovements:   b.stockMovements,
		OptionsChains:    b.optionsChains,
		MispricedOptions: b.mispricedOptions,
		Timestamp:        time.Now(),
	}
}

// BuildTradingScenario builds a complete trading scenario with:
// - A stock with significant movement (≥2%)
// - An options chain for that stock
// - A mispriced FOTM option in the chain
func (b *MarketDataBuilder) BuildTradingScenario(symbol string, price float64) *types.MarketData {
	// Create significant stock movement
	movement := b.gen.NewStockMovementBuilder().
		WithSymbol(symbol).
		WithOpenPrice(price).
		SignificantMoveUp().
		Build()

	// Create options chain
	chain := b.gen.NewOptionsChainBuilder().
		WithUnderlying(symbol, movement.CurrentPrice).
		WithExpiry(time.Now().AddDate(0, 0, 35)). // 5 weeks out (in 4-6 week range)
		Build()

	// Create mispricing scenario
	mispricingScenario := b.gen.NewMispricingScenarioBuilder().
		WithUnderlying(symbol, movement.CurrentPrice).
		WithExpiry(time.Now().AddDate(0, 0, 35)).
		BuildMispricingScenario(types.Call)

	// Add mispriced option to the chain
	chain.Calls[mispricingScenario.LowerStrikeOption.Strike] = *mispricingScenario.LowerStrikeOption
	chain.Calls[mispricingScenario.MispricedOption.Strike] = *mispricingScenario.MispricedOption
	chain.Calls[mispricingScenario.HigherStrikeOption.Strike] = *mispricingScenario.HigherStrikeOption

	// Create MispricedOption record
	mispricedOpt := &types.MispricedOption{
		Option:      mispricingScenario.MispricedOption,
		Reason:      fmt.Sprintf("Bid relationship violation: %.4f > %.4f < %.4f", mispricingScenario.LowerStrikeOption.Bid, mispricingScenario.MispricedOption.Bid, mispricingScenario.HigherStrikeOption.Bid),
		Confidence:  mispricingScenario.Confidence,
		ExpectedBid: mispricingScenario.ExpectedBid,
		ActualBid:   mispricingScenario.ActualBid,
		PricingGap:  mispricingScenario.PricingGap,
		DetectedAt:  time.Now(),
	}

	return &types.MarketData{
		StockMovements:   []*types.StockMovement{movement},
		OptionsChains:    []*types.OptionsChain{chain},
		MispricedOptions: []*types.MispricedOption{mispricedOpt},
		Timestamp:        time.Now(),
	}
}

// =============================================================================
// Risk Scenario Builders
// =============================================================================

// RiskScenario represents different risk scenarios for testing.
type RiskScenario string

const (
	// RiskScenarioNormal represents normal market conditions.
	RiskScenarioNormal RiskScenario = "normal"

	// RiskScenarioHighVolatility represents high volatility conditions.
	RiskScenarioHighVolatility RiskScenario = "high_volatility"

	// RiskScenarioLowLiquidity represents low liquidity conditions.
	RiskScenarioLowLiquidity RiskScenario = "low_liquidity"

	// RiskScenarioWideSpreads represents wide bid-ask spreads.
	RiskScenarioWideSpreads RiskScenario = "wide_spreads"

	// RiskScenarioGapDown represents a significant gap down.
	RiskScenarioGapDown RiskScenario = "gap_down"

	// RiskScenarioGapUp represents a significant gap up.
	RiskScenarioGapUp RiskScenario = "gap_up"

	// RiskScenarioExpiration represents near-expiration conditions.
	RiskScenarioExpiration RiskScenario = "near_expiration"
)

// RiskScenarioBuilder builds risk scenario test data.
type RiskScenarioBuilder struct {
	gen      *Generator
	scenario RiskScenario
	symbol   string
	price    float64
}

// NewRiskScenarioBuilder creates a new RiskScenarioBuilder.
func (g *Generator) NewRiskScenarioBuilder() *RiskScenarioBuilder {
	return &RiskScenarioBuilder{
		gen:      g,
		scenario: RiskScenarioNormal,
		symbol:   "TEST",
		price:    100.00,
	}
}

// WithScenario sets the risk scenario type.
func (b *RiskScenarioBuilder) WithScenario(scenario RiskScenario) *RiskScenarioBuilder {
	b.scenario = scenario
	return b
}

// WithSymbol sets the symbol.
func (b *RiskScenarioBuilder) WithSymbol(symbol string) *RiskScenarioBuilder {
	b.symbol = symbol
	return b
}

// WithPrice sets the base price.
func (b *RiskScenarioBuilder) WithPrice(price float64) *RiskScenarioBuilder {
	b.price = price
	return b
}

// BuildOption builds an option reflecting the risk scenario.
func (b *RiskScenarioBuilder) BuildOption(strike float64, optType types.OptionType) *types.Option {
	expiry := time.Now().AddDate(0, 1, 0)
	bid := 1.00
	ask := 1.10
	iv := 0.30
	volume := int64(1000)
	oi := int64(5000)

	switch b.scenario {
	case RiskScenarioHighVolatility:
		iv = 0.60 // Double normal IV
		bid *= 1.5
		ask *= 1.5

	case RiskScenarioLowLiquidity:
		volume = 10
		oi = 50
		// Wider spread due to low liquidity
		spread := bid * 0.20
		ask = bid + spread

	case RiskScenarioWideSpreads:
		spread := bid * 0.30
		ask = bid + spread

	case RiskScenarioGapDown:
		// Option prices collapsed
		bid = 0.05
		ask = 0.10
		iv = 0.50

	case RiskScenarioGapUp:
		// Call prices spiked
		if optType == types.Call {
			bid = 3.00
			ask = 3.30
		} else {
			bid = 0.05
			ask = 0.10
		}
		iv = 0.50

	case RiskScenarioExpiration:
		expiry = time.Now().AddDate(0, 0, 2) // 2 days to expiry
		// Faster time decay
		bid = 0.10
		ask = 0.15
		iv = 0.40
	}

	return &types.Option{
		Symbol:           fmt.Sprintf("%s%s%s%08d", b.symbol, expiry.Format("060102"), string(optType)[0:1], int(strike*1000)),
		UnderlyingSymbol: b.symbol,
		Strike:           strike,
		Expiry:           expiry,
		Type:             optType,
		Bid:              roundToTick(bid),
		Ask:              roundToTick(ask),
		Mark:             roundToTick((bid + ask) / 2),
		Volume:           volume,
		OpenInterest:     oi,
		ImpliedVol:       iv,
		Delta:            0.20,
		Gamma:            0.05,
		Theta:            -0.03,
		Vega:             0.05,
		LastUpdated:      time.Now(),
	}
}

// BuildPosition builds a position reflecting the risk scenario.
func (b *RiskScenarioBuilder) BuildPosition() *types.Position {
	entryPrice := 2.00
	currentPrice := entryPrice

	switch b.scenario {
	case RiskScenarioGapDown:
		currentPrice = 0.20 // -90% loss
	case RiskScenarioGapUp:
		currentPrice = 6.00 // +200% gain
	case RiskScenarioHighVolatility:
		// Random large move
		if b.gen.rng.Float64() > 0.5 {
			currentPrice = entryPrice * 2.5
		} else {
			currentPrice = entryPrice * 0.3
		}
	}

	return b.gen.NewPositionBuilder().
		WithSymbol(fmt.Sprintf("%s240215C00%d000", b.symbol, int(b.price*1.2))).
		WithUnderlying(b.symbol).
		WithStrike(b.price * 1.2).
		WithEntryPrice(entryPrice).
		WithCurrentPrice(currentPrice).
		Build()
}

// =============================================================================
// P&L Scenario Builders
// =============================================================================

// PLScenario represents different P&L outcomes for testing.
type PLScenario string

const (
	// PLScenarioProfitTarget represents hitting the 2x profit target.
	PLScenarioProfitTarget PLScenario = "profit_target"

	// PLScenarioStopLoss represents hitting the 60% stop loss.
	PLScenarioStopLoss PLScenario = "stop_loss"

	// PLScenarioBreakEven represents a break-even trade.
	PLScenarioBreakEven PLScenario = "break_even"

	// PLScenarioSmallProfit represents a small profit (< 2x).
	PLScenarioSmallProfit PLScenario = "small_profit"

	// PLScenarioSmallLoss represents a small loss (< 60%).
	PLScenarioSmallLoss PLScenario = "small_loss"

	// PLScenarioExpired represents an expired worthless option.
	PLScenarioExpired PLScenario = "expired"
)

// PLScenarioBuilder builds P&L scenario test data.
type PLScenarioBuilder struct {
	gen        *Generator
	scenario   PLScenario
	entryPrice float64
}

// NewPLScenarioBuilder creates a new PLScenarioBuilder.
func (g *Generator) NewPLScenarioBuilder() *PLScenarioBuilder {
	return &PLScenarioBuilder{
		gen:        g,
		scenario:   PLScenarioProfitTarget,
		entryPrice: 2.00,
	}
}

// WithScenario sets the P&L scenario.
func (b *PLScenarioBuilder) WithScenario(scenario PLScenario) *PLScenarioBuilder {
	b.scenario = scenario
	return b
}

// WithEntryPrice sets the entry price.
func (b *PLScenarioBuilder) WithEntryPrice(price float64) *PLScenarioBuilder {
	b.entryPrice = price
	return b
}

// BuildTrade creates a trade reflecting the P&L scenario.
func (b *PLScenarioBuilder) BuildTrade() *types.Trade {
	tb := b.gen.NewTradeBuilder().
		WithPurchasePrice(b.entryPrice)

	switch b.scenario {
	case PLScenarioProfitTarget:
		// 2x profit target: sell at 200% of purchase
		sellPrice := b.entryPrice * 2.0
		tb.AsClosed(sellPrice, types.ProfitTarget)

	case PLScenarioStopLoss:
		// 60% loss stop loss: sell at 40% of purchase
		sellPrice := b.entryPrice * 0.40
		tb.AsClosed(sellPrice, types.StopLoss)

	case PLScenarioBreakEven:
		tb.AsClosed(b.entryPrice, types.Manual)

	case PLScenarioSmallProfit:
		// 50% profit
		sellPrice := b.entryPrice * 1.50
		tb.AsClosed(sellPrice, types.Manual)

	case PLScenarioSmallLoss:
		// 30% loss
		sellPrice := b.entryPrice * 0.70
		tb.AsClosed(sellPrice, types.Manual)

	case PLScenarioExpired:
		// Expired worthless
		tb.AsClosed(0, types.Expiration)
	}

	return tb.Build()
}

// BuildPosition creates a position reflecting the P&L scenario.
func (b *PLScenarioBuilder) BuildPosition() *types.Position {
	currentPrice := b.entryPrice

	switch b.scenario {
	case PLScenarioProfitTarget:
		currentPrice = b.entryPrice * 2.0
	case PLScenarioStopLoss:
		currentPrice = b.entryPrice * 0.40
	case PLScenarioBreakEven:
		currentPrice = b.entryPrice
	case PLScenarioSmallProfit:
		currentPrice = b.entryPrice * 1.50
	case PLScenarioSmallLoss:
		currentPrice = b.entryPrice * 0.70
	case PLScenarioExpired:
		currentPrice = 0.01
	}

	return b.gen.NewPositionBuilder().
		WithEntryPrice(b.entryPrice).
		WithCurrentPrice(currentPrice).
		Build()
}
