// Package fixtures provides test data generators for the options trading bot.
package fixtures

import (
	"fmt"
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
