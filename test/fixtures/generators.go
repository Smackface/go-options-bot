// Package fixtures provides test data generators for the options trading bot.
package fixtures

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/options-bot/pkg/types"
)

// DefaultSeed is the default random seed for reproducible test data.
const DefaultSeed = 42

// Generator provides methods for generating test data.
type Generator struct {
	rng *rand.Rand
}

// NewGenerator creates a new Generator with the given seed.
func NewGenerator(seed int64) *Generator {
	return &Generator{
		rng: rand.New(rand.NewSource(seed)),
	}
}

// NewDefaultGenerator creates a new Generator with the default seed.
func NewDefaultGenerator() *Generator {
	return NewGenerator(DefaultSeed)
}

// StockPriceBuilder builds StockPrice test data.
type StockPriceBuilder struct {
	gen    *Generator
	symbol string
	price  float64
	change float64
	volume int64
	ts     time.Time
}

// NewStockPriceBuilder creates a new StockPriceBuilder.
func (g *Generator) NewStockPriceBuilder() *StockPriceBuilder {
	return &StockPriceBuilder{
		gen:    g,
		symbol: "TEST",
		price:  100.00,
		change: 0,
		volume: 1000000,
		ts:     time.Now(),
	}
}

// WithSymbol sets the stock symbol.
func (b *StockPriceBuilder) WithSymbol(symbol string) *StockPriceBuilder {
	b.symbol = symbol
	return b
}

// WithPrice sets the stock price.
func (b *StockPriceBuilder) WithPrice(price float64) *StockPriceBuilder {
	b.price = price
	return b
}

// WithChange sets the price change.
func (b *StockPriceBuilder) WithChange(change float64) *StockPriceBuilder {
	b.change = change
	return b
}

// WithVolume sets the volume.
func (b *StockPriceBuilder) WithVolume(volume int64) *StockPriceBuilder {
	b.volume = volume
	return b
}

// WithTimestamp sets the timestamp.
func (b *StockPriceBuilder) WithTimestamp(ts time.Time) *StockPriceBuilder {
	b.ts = ts
	return b
}

// Build creates the StockPrice.
func (b *StockPriceBuilder) Build() *types.StockPrice {
	changePercent := 0.0
	if b.price-b.change != 0 {
		changePercent = (b.change / (b.price - b.change)) * 100
	}

	return &types.StockPrice{
		Symbol:        b.symbol,
		Price:         b.price,
		Change:        b.change,
		ChangePercent: changePercent,
		Volume:        b.volume,
		Timestamp:     b.ts,
	}
}

// OptionBuilder builds Option test data.
type OptionBuilder struct {
	gen              *Generator
	symbol           string
	underlyingSymbol string
	strike           float64
	expiry           time.Time
	optionType       types.OptionType
	bid              float64
	ask              float64
	volume           int64
	openInterest     int64
	impliedVol       float64
	delta            float64
	gamma            float64
	theta            float64
	vega             float64
}

// NewOptionBuilder creates a new OptionBuilder.
func (g *Generator) NewOptionBuilder() *OptionBuilder {
	return &OptionBuilder{
		gen:              g,
		symbol:           "TEST240119C00100000",
		underlyingSymbol: "TEST",
		strike:           100.00,
		expiry:           time.Now().AddDate(0, 1, 0), // 1 month out
		optionType:       types.Call,
		bid:              2.00,
		ask:              2.20,
		volume:           1000,
		openInterest:     5000,
		impliedVol:       0.30,
		delta:            0.50,
		gamma:            0.05,
		theta:            -0.05,
		vega:             0.10,
	}
}

// WithSymbol sets the option symbol.
func (b *OptionBuilder) WithSymbol(symbol string) *OptionBuilder {
	b.symbol = symbol
	return b
}

// WithUnderlying sets the underlying symbol.
func (b *OptionBuilder) WithUnderlying(symbol string) *OptionBuilder {
	b.underlyingSymbol = symbol
	return b
}

// WithStrike sets the strike price.
func (b *OptionBuilder) WithStrike(strike float64) *OptionBuilder {
	b.strike = strike
	return b
}

// WithExpiry sets the expiration date.
func (b *OptionBuilder) WithExpiry(expiry time.Time) *OptionBuilder {
	b.expiry = expiry
	return b
}

// WithType sets the option type (call or put).
func (b *OptionBuilder) WithType(optionType types.OptionType) *OptionBuilder {
	b.optionType = optionType
	return b
}

// WithBidAsk sets the bid and ask prices.
func (b *OptionBuilder) WithBidAsk(bid, ask float64) *OptionBuilder {
	b.bid = bid
	b.ask = ask
	return b
}

// WithVolume sets the volume.
func (b *OptionBuilder) WithVolume(volume int64) *OptionBuilder {
	b.volume = volume
	return b
}

// WithOpenInterest sets the open interest.
func (b *OptionBuilder) WithOpenInterest(oi int64) *OptionBuilder {
	b.openInterest = oi
	return b
}

// WithGreeks sets all the Greeks.
func (b *OptionBuilder) WithGreeks(delta, gamma, theta, vega float64) *OptionBuilder {
	b.delta = delta
	b.gamma = gamma
	b.theta = theta
	b.vega = vega
	return b
}

// WithImpliedVol sets the implied volatility.
func (b *OptionBuilder) WithImpliedVol(iv float64) *OptionBuilder {
	b.impliedVol = iv
	return b
}

// Build creates the Option.
func (b *OptionBuilder) Build() *types.Option {
	return &types.Option{
		Symbol:           b.symbol,
		UnderlyingSymbol: b.underlyingSymbol,
		Strike:           b.strike,
		Expiry:           b.expiry,
		Type:             b.optionType,
		Bid:              b.bid,
		Ask:              b.ask,
		Mark:             (b.bid + b.ask) / 2,
		Volume:           b.volume,
		OpenInterest:     b.openInterest,
		ImpliedVol:       b.impliedVol,
		Delta:            b.delta,
		Gamma:            b.gamma,
		Theta:            b.theta,
		Vega:             b.vega,
		LastUpdated:      time.Now(),
	}
}

// TradeBuilder builds Trade test data.
type TradeBuilder struct {
	gen              *Generator
	id               string
	ticker           string
	underlyingSymbol string
	strike           float64
	expiry           time.Time
	optionType       types.OptionType
	quantity         int
	purchasePrice    float64
	sellPrice        *float64
	timeBought       time.Time
	timeSold         *time.Time
	status           types.TradeStatus
	exitReason       *types.ExitReason
}

// NewTradeBuilder creates a new TradeBuilder.
func (g *Generator) NewTradeBuilder() *TradeBuilder {
	return &TradeBuilder{
		gen:              g,
		id:               fmt.Sprintf("trade-%d", g.rng.Int63()),
		ticker:           "TEST240119C00100000",
		underlyingSymbol: "TEST",
		strike:           100.00,
		expiry:           time.Now().AddDate(0, 1, 0),
		optionType:       types.Call,
		quantity:         1,
		purchasePrice:    2.10,
		sellPrice:        nil,
		timeBought:       time.Now(),
		timeSold:         nil,
		status:           types.Open,
		exitReason:       nil,
	}
}

// WithID sets the trade ID.
func (b *TradeBuilder) WithID(id string) *TradeBuilder {
	b.id = id
	return b
}

// WithTicker sets the option ticker.
func (b *TradeBuilder) WithTicker(ticker string) *TradeBuilder {
	b.ticker = ticker
	return b
}

// WithUnderlying sets the underlying symbol.
func (b *TradeBuilder) WithUnderlying(symbol string) *TradeBuilder {
	b.underlyingSymbol = symbol
	return b
}

// WithStrike sets the strike price.
func (b *TradeBuilder) WithStrike(strike float64) *TradeBuilder {
	b.strike = strike
	return b
}

// WithExpiry sets the expiration date.
func (b *TradeBuilder) WithExpiry(expiry time.Time) *TradeBuilder {
	b.expiry = expiry
	return b
}

// WithType sets the option type.
func (b *TradeBuilder) WithType(optionType types.OptionType) *TradeBuilder {
	b.optionType = optionType
	return b
}

// WithQuantity sets the quantity.
func (b *TradeBuilder) WithQuantity(qty int) *TradeBuilder {
	b.quantity = qty
	return b
}

// WithPurchasePrice sets the purchase price.
func (b *TradeBuilder) WithPurchasePrice(price float64) *TradeBuilder {
	b.purchasePrice = price
	return b
}

// WithSellPrice sets the sell price.
func (b *TradeBuilder) WithSellPrice(price float64) *TradeBuilder {
	b.sellPrice = &price
	return b
}

// WithTimeBought sets the time bought.
func (b *TradeBuilder) WithTimeBought(t time.Time) *TradeBuilder {
	b.timeBought = t
	return b
}

// WithTimeSold sets the time sold.
func (b *TradeBuilder) WithTimeSold(t time.Time) *TradeBuilder {
	b.timeSold = &t
	return b
}

// WithStatus sets the trade status.
func (b *TradeBuilder) WithStatus(status types.TradeStatus) *TradeBuilder {
	b.status = status
	return b
}

// WithExitReason sets the exit reason.
func (b *TradeBuilder) WithExitReason(reason types.ExitReason) *TradeBuilder {
	b.exitReason = &reason
	return b
}

// AsClosed marks the trade as closed with the given sell price and reason.
func (b *TradeBuilder) AsClosed(sellPrice float64, reason types.ExitReason) *TradeBuilder {
	b.sellPrice = &sellPrice
	timeSold := b.timeBought.Add(time.Hour)
	b.timeSold = &timeSold
	b.status = types.Closed
	b.exitReason = &reason
	return b
}

// Build creates the Trade.
func (b *TradeBuilder) Build() *types.Trade {
	var profitPercentage *float64
	var profitLoss float64

	if b.sellPrice != nil {
		pct := ((*b.sellPrice - b.purchasePrice) / b.purchasePrice) * 100
		profitPercentage = &pct
		profitLoss = (*b.sellPrice - b.purchasePrice) * float64(b.quantity)
	}

	return &types.Trade{
		ID:               b.id,
		Ticker:           b.ticker,
		UnderlyingSymbol: b.underlyingSymbol,
		Strike:           b.strike,
		Expiry:           b.expiry,
		OptionType:       b.optionType,
		Quantity:         b.quantity,
		PurchasePrice:    b.purchasePrice,
		SellPrice:        b.sellPrice,
		TimeBought:       b.timeBought,
		TimeSold:         b.timeSold,
		ProfitPercentage: profitPercentage,
		Status:           b.status,
		ExitReason:       b.exitReason,
		ProfitLoss:       profitLoss,
	}
}

// PositionBuilder builds Position test data.
type PositionBuilder struct {
	gen              *Generator
	id               string
	symbol           string
	underlyingSymbol string
	strike           float64
	expiry           time.Time
	optionType       types.OptionType
	quantity         int
	entryPrice       float64
	currentPrice     float64
	status           types.PositionStatus
	openedAt         time.Time
	profitTarget     float64
	stopLoss         float64
}

// NewPositionBuilder creates a new PositionBuilder.
func (g *Generator) NewPositionBuilder() *PositionBuilder {
	entryPrice := 2.10
	return &PositionBuilder{
		gen:              g,
		id:               fmt.Sprintf("pos-%d", g.rng.Int63()),
		symbol:           "TEST240119C00100000",
		underlyingSymbol: "TEST",
		strike:           100.00,
		expiry:           time.Now().AddDate(0, 1, 0),
		optionType:       types.Call,
		quantity:         1,
		entryPrice:       entryPrice,
		currentPrice:     entryPrice,
		status:           types.PositionOpen,
		openedAt:         time.Now(),
		profitTarget:     entryPrice * 2,   // 100% profit target
		stopLoss:         entryPrice * 0.4, // 60% stop loss
	}
}

// WithID sets the position ID.
func (b *PositionBuilder) WithID(id string) *PositionBuilder {
	b.id = id
	return b
}

// WithSymbol sets the option symbol.
func (b *PositionBuilder) WithSymbol(symbol string) *PositionBuilder {
	b.symbol = symbol
	return b
}

// WithUnderlying sets the underlying symbol.
func (b *PositionBuilder) WithUnderlying(symbol string) *PositionBuilder {
	b.underlyingSymbol = symbol
	return b
}

// WithStrike sets the strike price.
func (b *PositionBuilder) WithStrike(strike float64) *PositionBuilder {
	b.strike = strike
	return b
}

// WithExpiry sets the expiration date.
func (b *PositionBuilder) WithExpiry(expiry time.Time) *PositionBuilder {
	b.expiry = expiry
	return b
}

// WithType sets the option type.
func (b *PositionBuilder) WithType(optionType types.OptionType) *PositionBuilder {
	b.optionType = optionType
	return b
}

// WithQuantity sets the quantity.
func (b *PositionBuilder) WithQuantity(qty int) *PositionBuilder {
	b.quantity = qty
	return b
}

// WithEntryPrice sets the entry price.
func (b *PositionBuilder) WithEntryPrice(price float64) *PositionBuilder {
	b.entryPrice = price
	return b
}

// WithCurrentPrice sets the current price.
func (b *PositionBuilder) WithCurrentPrice(price float64) *PositionBuilder {
	b.currentPrice = price
	return b
}

// WithStatus sets the position status.
func (b *PositionBuilder) WithStatus(status types.PositionStatus) *PositionBuilder {
	b.status = status
	return b
}

// WithOpenedAt sets when the position was opened.
func (b *PositionBuilder) WithOpenedAt(t time.Time) *PositionBuilder {
	b.openedAt = t
	return b
}

// WithProfitTarget sets the profit target price.
func (b *PositionBuilder) WithProfitTarget(target float64) *PositionBuilder {
	b.profitTarget = target
	return b
}

// WithStopLoss sets the stop loss price.
func (b *PositionBuilder) WithStopLoss(stopLoss float64) *PositionBuilder {
	b.stopLoss = stopLoss
	return b
}

// Build creates the Position.
func (b *PositionBuilder) Build() *types.Position {
	profitLoss := (b.currentPrice - b.entryPrice) * float64(b.quantity)
	profitLossPercent := 0.0
	if b.entryPrice != 0 {
		profitLossPercent = ((b.currentPrice - b.entryPrice) / b.entryPrice) * 100
	}

	return &types.Position{
		ID:                b.id,
		Symbol:            b.symbol,
		UnderlyingSymbol:  b.underlyingSymbol,
		Strike:            b.strike,
		Expiry:            b.expiry,
		OptionType:        b.optionType,
		Quantity:          b.quantity,
		EntryPrice:        b.entryPrice,
		CurrentPrice:      b.currentPrice,
		ProfitLoss:        profitLoss,
		ProfitLossPercent: profitLossPercent,
		Status:            b.status,
		OpenedAt:          b.openedAt,
		LastUpdated:       time.Now(),
		ProfitTarget:      b.profitTarget,
		StopLoss:          b.stopLoss,
	}
}

// =============================================================================
// Stock Movement Builders
// =============================================================================

// StockMovementBuilder builds StockMovement test data.
type StockMovementBuilder struct {
	gen           *Generator
	symbol        string
	currentPrice  float64
	openPrice     float64
	volume        int64
	detectedAt    time.Time
}

// NewStockMovementBuilder creates a new StockMovementBuilder.
func (g *Generator) NewStockMovementBuilder() *StockMovementBuilder {
	return &StockMovementBuilder{
		gen:          g,
		symbol:       "TEST",
		currentPrice: 100.00,
		openPrice:    100.00,
		volume:       1000000,
		detectedAt:   time.Now(),
	}
}

// WithSymbol sets the stock symbol.
func (b *StockMovementBuilder) WithSymbol(symbol string) *StockMovementBuilder {
	b.symbol = symbol
	return b
}

// WithCurrentPrice sets the current price.
func (b *StockMovementBuilder) WithCurrentPrice(price float64) *StockMovementBuilder {
	b.currentPrice = price
	return b
}

// WithOpenPrice sets the open price.
func (b *StockMovementBuilder) WithOpenPrice(price float64) *StockMovementBuilder {
	b.openPrice = price
	return b
}

// WithVolume sets the volume.
func (b *StockMovementBuilder) WithVolume(volume int64) *StockMovementBuilder {
	b.volume = volume
	return b
}

// WithDetectedAt sets when the movement was detected.
func (b *StockMovementBuilder) WithDetectedAt(t time.Time) *StockMovementBuilder {
	b.detectedAt = t
	return b
}

// WithChangePercent sets the movement to achieve a specific change percent.
// Adjusts currentPrice based on openPrice.
func (b *StockMovementBuilder) WithChangePercent(pct float64) *StockMovementBuilder {
	b.currentPrice = b.openPrice * (1 + pct/100)
	return b
}

// Build creates the StockMovement.
func (b *StockMovementBuilder) Build() *types.StockMovement {
	change := b.currentPrice - b.openPrice
	changePercent := 0.0
	if b.openPrice != 0 {
		changePercent = (change / b.openPrice) * 100
	}

	return &types.StockMovement{
		Symbol:        b.symbol,
		CurrentPrice:  b.currentPrice,
		OpenPrice:     b.openPrice,
		Change:        change,
		ChangePercent: changePercent,
		Volume:        b.volume,
		DetectedAt:    b.detectedAt,
	}
}

// SignificantMoveUp creates a movement with ≥2% upward move (trading trigger).
func (b *StockMovementBuilder) SignificantMoveUp() *StockMovementBuilder {
	return b.WithChangePercent(2.5) // Comfortably above 2% threshold
}

// SignificantMoveDown creates a movement with ≥2% downward move (trading trigger).
func (b *StockMovementBuilder) SignificantMoveDown() *StockMovementBuilder {
	return b.WithChangePercent(-2.5) // Comfortably below -2% threshold
}

// =============================================================================
// Options Chain Builders
// =============================================================================

// OptionsChainBuilder builds OptionsChain test data.
type OptionsChainBuilder struct {
	gen              *Generator
	underlyingSymbol string
	underlyingPrice  float64
	expiry           time.Time
	strikeInterval   float64
	strikeCount      int
	baseIV           float64
	calls            map[float64]types.Option
	puts             map[float64]types.Option
}

// NewOptionsChainBuilder creates a new OptionsChainBuilder.
func (g *Generator) NewOptionsChainBuilder() *OptionsChainBuilder {
	return &OptionsChainBuilder{
		gen:              g,
		underlyingSymbol: "TEST",
		underlyingPrice:  100.00,
		expiry:           time.Now().AddDate(0, 1, 0), // 1 month out
		strikeInterval:   5.0,
		strikeCount:      10,  // 10 strikes above and below ATM
		baseIV:           0.30,
		calls:            make(map[float64]types.Option),
		puts:             make(map[float64]types.Option),
	}
}

// WithUnderlying sets the underlying symbol and price.
func (b *OptionsChainBuilder) WithUnderlying(symbol string, price float64) *OptionsChainBuilder {
	b.underlyingSymbol = symbol
	b.underlyingPrice = price
	return b
}

// WithExpiry sets the expiration date.
func (b *OptionsChainBuilder) WithExpiry(expiry time.Time) *OptionsChainBuilder {
	b.expiry = expiry
	return b
}

// WithStrikeInterval sets the interval between strikes.
func (b *OptionsChainBuilder) WithStrikeInterval(interval float64) *OptionsChainBuilder {
	b.strikeInterval = interval
	return b
}

// WithStrikeCount sets the number of strikes above and below ATM.
func (b *OptionsChainBuilder) WithStrikeCount(count int) *OptionsChainBuilder {
	b.strikeCount = count
	return b
}

// WithBaseIV sets the base implied volatility.
func (b *OptionsChainBuilder) WithBaseIV(iv float64) *OptionsChainBuilder {
	b.baseIV = iv
	return b
}

// AddCall adds a specific call option to the chain.
func (b *OptionsChainBuilder) AddCall(strike float64, opt types.Option) *OptionsChainBuilder {
	opt.Type = types.Call
	opt.Strike = strike
	b.calls[strike] = opt
	return b
}

// AddPut adds a specific put option to the chain.
func (b *OptionsChainBuilder) AddPut(strike float64, opt types.Option) *OptionsChainBuilder {
	opt.Type = types.Put
	opt.Strike = strike
	b.puts[strike] = opt
	return b
}

// Build creates the OptionsChain with auto-generated options if not manually added.
func (b *OptionsChainBuilder) Build() *types.OptionsChain {
	// If no manual options, generate a realistic chain
	if len(b.calls) == 0 && len(b.puts) == 0 {
		b.generateRealisticChain()
	}

	return &types.OptionsChain{
		UnderlyingSymbol: b.underlyingSymbol,
		UnderlyingPrice:  b.underlyingPrice,
		Expiry:           b.expiry,
		Calls:            b.calls,
		Puts:             b.puts,
		FetchedAt:        time.Now(),
	}
}

// generateRealisticChain generates a realistic options chain with proper pricing.
func (b *OptionsChainBuilder) generateRealisticChain() {
	// Find ATM strike (round to nearest strike interval)
	atmStrike := math.Round(b.underlyingPrice/b.strikeInterval) * b.strikeInterval

	// Time to expiry in years
	timeToExpiry := b.expiry.Sub(time.Now()).Hours() / (24 * 365.25)
	if timeToExpiry < 0 {
		timeToExpiry = 0.01 // Minimum
	}

	// Generate strikes above and below ATM
	for i := -b.strikeCount; i <= b.strikeCount; i++ {
		strike := atmStrike + float64(i)*b.strikeInterval
		if strike <= 0 {
			continue
		}

		// Generate call option
		callOption := b.generateOption(strike, types.Call, timeToExpiry)
		b.calls[strike] = callOption

		// Generate put option
		putOption := b.generateOption(strike, types.Put, timeToExpiry)
		b.puts[strike] = putOption
	}
}

// generateOption generates a single option with realistic pricing and Greeks.
func (b *OptionsChainBuilder) generateOption(strike float64, optType types.OptionType, timeToExpiry float64) types.Option {
	moneyness := b.underlyingPrice / strike

	// Simple approximation of option price and Greeks
	intrinsicValue := 0.0
	if optType == types.Call {
		intrinsicValue = math.Max(0, b.underlyingPrice-strike)
	} else {
		intrinsicValue = math.Max(0, strike-b.underlyingPrice)
	}

	// Time value (simplified Black-Scholes approximation)
	timeValue := b.underlyingPrice * b.baseIV * math.Sqrt(timeToExpiry) * 0.4

	// Adjust for OTM options (less time value)
	if optType == types.Call && strike > b.underlyingPrice {
		otmFactor := math.Exp(-0.5 * math.Pow(math.Log(moneyness), 2) / (b.baseIV * b.baseIV * timeToExpiry))
		timeValue *= otmFactor
	} else if optType == types.Put && strike < b.underlyingPrice {
		otmFactor := math.Exp(-0.5 * math.Pow(math.Log(1/moneyness), 2) / (b.baseIV * b.baseIV * timeToExpiry))
		timeValue *= otmFactor
	}

	theoreticalPrice := intrinsicValue + timeValue
	if theoreticalPrice < 0.01 {
		theoreticalPrice = 0.01
	}

	// Add realistic bid-ask spread (wider for OTM)
	spreadPercent := 0.05 + 0.10*(1-math.Min(1, theoreticalPrice/10))
	halfSpread := theoreticalPrice * spreadPercent / 2

	bid := math.Max(0.01, theoreticalPrice-halfSpread)
	ask := theoreticalPrice + halfSpread
	mark := (bid + ask) / 2

	// Generate Greeks
	delta, gamma, theta, vega := b.generateGreeks(strike, optType, timeToExpiry)

	// Generate volume and OI with some randomness
	baseVolume := int64(1000)
	baseOI := int64(5000)

	// ATM options have more volume
	atmFactor := math.Exp(-math.Abs(math.Log(moneyness)) * 5)
	volume := int64(float64(baseVolume) * atmFactor * (0.5 + b.gen.rng.Float64()))
	openInterest := int64(float64(baseOI) * atmFactor * (0.5 + b.gen.rng.Float64()))

	// IV smile (higher IV for OTM options)
	ivSkew := 1 + 0.1*math.Abs(math.Log(moneyness))
	impliedVol := b.baseIV * ivSkew

	return types.Option{
		Symbol:           fmt.Sprintf("%s%s%s%08d", b.underlyingSymbol, b.expiry.Format("060102"), string(optType)[0:1], int(strike*1000)),
		UnderlyingSymbol: b.underlyingSymbol,
		Strike:           strike,
		Expiry:           b.expiry,
		Type:             optType,
		Bid:              roundToTick(bid),
		Ask:              roundToTick(ask),
		Mark:             roundToTick(mark),
		Volume:           volume,
		OpenInterest:     openInterest,
		ImpliedVol:       impliedVol,
		Delta:            delta,
		Gamma:            gamma,
		Theta:            theta,
		Vega:             vega,
		LastUpdated:      time.Now(),
	}
}

// generateGreeks generates realistic Greeks for an option.
func (b *OptionsChainBuilder) generateGreeks(strike float64, optType types.OptionType, timeToExpiry float64) (delta, gamma, theta, vega float64) {
	moneyness := b.underlyingPrice / strike
	sqrtT := math.Sqrt(timeToExpiry)

	// Simplified delta calculation
	d1 := (math.Log(moneyness) + (0.05+0.5*b.baseIV*b.baseIV)*timeToExpiry) / (b.baseIV * sqrtT)
	normCDF := 0.5 * (1 + math.Erf(d1/math.Sqrt2))

	if optType == types.Call {
		delta = normCDF
	} else {
		delta = normCDF - 1
	}

	// Gamma (same for calls and puts)
	normPDF := math.Exp(-d1*d1/2) / math.Sqrt(2*math.Pi)
	gamma = normPDF / (b.underlyingPrice * b.baseIV * sqrtT)

	// Theta (simplified, always negative)
	theta = -(b.underlyingPrice * normPDF * b.baseIV) / (2 * sqrtT) / 365

	// Vega
	vega = b.underlyingPrice * normPDF * sqrtT / 100 // Per 1% change in IV

	return delta, gamma, theta, vega
}

// roundToTick rounds a price to the nearest tick (0.01).
func roundToTick(price float64) float64 {
	return math.Round(price*100) / 100
}

// =============================================================================
// Volume and Open Interest Simulators
// =============================================================================

// VolumeProfile represents different volume patterns.
type VolumeProfile string

const (
	VolumeNormal     VolumeProfile = "normal"
	VolumeHighLiquid VolumeProfile = "high_liquid"
	VolumeLowLiquid  VolumeProfile = "low_liquid"
	VolumeSpike      VolumeProfile = "spike"
)

// GenerateVolume generates realistic volume based on profile.
func (g *Generator) GenerateVolume(profile VolumeProfile) int64 {
	switch profile {
	case VolumeHighLiquid:
		return int64(10000 + g.rng.Float64()*90000) // 10k-100k
	case VolumeLowLiquid:
		return int64(10 + g.rng.Float64()*990) // 10-1000
	case VolumeSpike:
		return int64(50000 + g.rng.Float64()*450000) // 50k-500k
	default: // VolumeNormal
		return int64(1000 + g.rng.Float64()*9000) // 1k-10k
	}
}

// GenerateOpenInterest generates realistic open interest based on volume.
func (g *Generator) GenerateOpenInterest(volume int64, multiplier float64) int64 {
	if multiplier <= 0 {
		multiplier = 5.0 // Default: OI is typically 5x volume
	}
	base := float64(volume) * multiplier
	// Add some variance
	variance := base * 0.3 * (g.rng.Float64() - 0.5)
	return int64(math.Max(float64(volume), base+variance))
}

// =============================================================================
// Market Calendar Utilities
// =============================================================================

// MarketCalendar provides market hours and trading day utilities.
type MarketCalendar struct {
	location *time.Location
}

// NewMarketCalendar creates a new MarketCalendar for US markets.
func NewMarketCalendar() *MarketCalendar {
	loc, _ := time.LoadLocation("America/New_York")
	return &MarketCalendar{location: loc}
}

// IsMarketOpen returns true if the market is open at the given time.
func (mc *MarketCalendar) IsMarketOpen(t time.Time) bool {
	// Convert to Eastern Time
	et := t.In(mc.location)

	// Check if weekend
	weekday := et.Weekday()
	if weekday == time.Saturday || weekday == time.Sunday {
		return false
	}

	// Check market hours (9:30 AM - 4:00 PM ET)
	hour, minute, _ := et.Clock()
	marketMinutes := hour*60 + minute
	openMinutes := 9*60 + 30   // 9:30 AM
	closeMinutes := 16 * 60    // 4:00 PM

	return marketMinutes >= openMinutes && marketMinutes < closeMinutes
}

// NextMarketOpen returns the next market open time.
func (mc *MarketCalendar) NextMarketOpen(from time.Time) time.Time {
	et := from.In(mc.location)

	// Start with today at market open
	candidate := time.Date(et.Year(), et.Month(), et.Day(), 9, 30, 0, 0, mc.location)

	// If we're past market open today, start from tomorrow
	if et.After(candidate) {
		candidate = candidate.AddDate(0, 0, 1)
	}

	// Skip weekends
	for candidate.Weekday() == time.Saturday || candidate.Weekday() == time.Sunday {
		candidate = candidate.AddDate(0, 0, 1)
	}

	return candidate
}

// NextMarketClose returns the next market close time.
func (mc *MarketCalendar) NextMarketClose(from time.Time) time.Time {
	et := from.In(mc.location)

	// Start with today at market close
	candidate := time.Date(et.Year(), et.Month(), et.Day(), 16, 0, 0, 0, mc.location)

	// If we're past market close today, start from tomorrow
	if et.After(candidate) {
		candidate = candidate.AddDate(0, 0, 1)
	}

	// Skip weekends
	for candidate.Weekday() == time.Saturday || candidate.Weekday() == time.Sunday {
		candidate = candidate.AddDate(0, 0, 1)
	}

	return candidate
}

// TradingDaysBetween returns the number of trading days between two dates.
func (mc *MarketCalendar) TradingDaysBetween(start, end time.Time) int {
	if end.Before(start) {
		start, end = end, start
	}

	count := 0
	current := start.In(mc.location)
	endET := end.In(mc.location)

	for !current.After(endET) {
		if current.Weekday() != time.Saturday && current.Weekday() != time.Sunday {
			count++
		}
		current = current.AddDate(0, 0, 1)
	}

	return count
}

// GenerateTradingTime generates a random time during market hours.
func (g *Generator) GenerateTradingTime(date time.Time) time.Time {
	loc, _ := time.LoadLocation("America/New_York")

	// Random minute between 9:30 AM and 4:00 PM (390 minutes)
	minutesSinceOpen := g.rng.Intn(390)
	hour := 9 + (minutesSinceOpen+30)/60
	minute := (minutesSinceOpen + 30) % 60

	return time.Date(date.Year(), date.Month(), date.Day(), hour, minute, 0, 0, loc)
}
