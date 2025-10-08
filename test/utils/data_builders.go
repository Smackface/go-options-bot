package testutils

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

// StockBuilder helps build stock data for testing
type StockBuilder struct {
	symbol        string
	price         float64
	openPrice     float64
	volume        int64
	changePercent float64
	timestamp     time.Time
}

// NewStockBuilder creates a new stock builder with defaults
func NewStockBuilder() *StockBuilder {
	return &StockBuilder{
		symbol:        "TEST",
		price:         100.0,
		openPrice:     100.0,
		volume:        1000000,
		changePercent: 0.0,
		timestamp:     time.Now(),
	}
}

// WithSymbol sets the stock symbol
func (sb *StockBuilder) WithSymbol(symbol string) *StockBuilder {
	sb.symbol = symbol
	return sb
}

// WithPrice sets the current stock price
func (sb *StockBuilder) WithPrice(price float64) *StockBuilder {
	sb.price = price
	return sb
}

// WithOpenPrice sets the opening stock price
func (sb *StockBuilder) WithOpenPrice(openPrice float64) *StockBuilder {
	sb.openPrice = openPrice
	return sb
}

// WithVolume sets the trading volume
func (sb *StockBuilder) WithVolume(volume int64) *StockBuilder {
	sb.volume = volume
	return sb
}

// WithChangePercent sets the percentage change
func (sb *StockBuilder) WithChangePercent(changePercent float64) *StockBuilder {
	sb.changePercent = changePercent
	sb.openPrice = sb.price / (1.0 + changePercent)
	return sb
}

// WithTimestamp sets the timestamp
func (sb *StockBuilder) WithTimestamp(timestamp time.Time) *StockBuilder {
	sb.timestamp = timestamp
	return sb
}

// WithRandomMovement adds random price movement
func (sb *StockBuilder) WithRandomMovement(maxChangePercent float64) *StockBuilder {
	change := (rand.Float64() - 0.5) * 2 * maxChangePercent
	return sb.WithChangePercent(change)
}

// BuildStockPrice builds a StockPrice structure
func (sb *StockBuilder) BuildStockPrice() map[string]interface{} {
	change := sb.price - sb.openPrice
	return map[string]interface{}{
		"symbol":         sb.symbol,
		"price":          sb.price,
		"change":         change,
		"change_percent": sb.changePercent,
		"volume":         sb.volume,
		"timestamp":      sb.timestamp,
	}
}

// BuildStockMovement builds a StockMovement structure
func (sb *StockBuilder) BuildStockMovement() map[string]interface{} {
	change := sb.price - sb.openPrice
	return map[string]interface{}{
		"symbol":         sb.symbol,
		"current_price":  sb.price,
		"open_price":     sb.openPrice,
		"change":         change,
		"change_percent": sb.changePercent,
		"volume":         sb.volume,
		"detected_at":    sb.timestamp,
	}
}

// OptionBuilder helps build options data for testing
type OptionBuilder struct {
	symbol           string
	underlyingSymbol string
	strike           float64
	expiry           time.Time
	optionType       string
	bid              float64
	ask              float64
	volume           int64
	openInterest     int64
	impliedVol       float64
	delta            float64
	gamma            float64
	theta            float64
	vega             float64
	lastUpdated      time.Time
}

// NewOptionBuilder creates a new option builder with defaults
func NewOptionBuilder() *OptionBuilder {
	expiry := time.Now().Add(30 * 24 * time.Hour) // 30 days out
	return &OptionBuilder{
		symbol:           "TEST_CALL_100",
		underlyingSymbol: "TEST",
		strike:           100.0,
		expiry:           expiry,
		optionType:       "call",
		bid:              2.50,
		ask:              2.60,
		volume:           100,
		openInterest:     500,
		impliedVol:       0.25,
		delta:            0.50,
		gamma:            0.05,
		theta:            -0.02,
		vega:             0.10,
		lastUpdated:      time.Now(),
	}
}

// WithSymbol sets the option symbol
func (ob *OptionBuilder) WithSymbol(symbol string) *OptionBuilder {
	ob.symbol = symbol
	return ob
}

// WithUnderlying sets the underlying symbol
func (ob *OptionBuilder) WithUnderlying(underlying string) *OptionBuilder {
	ob.underlyingSymbol = underlying
	return ob
}

// WithStrike sets the strike price
func (ob *OptionBuilder) WithStrike(strike float64) *OptionBuilder {
	ob.strike = strike
	ob.symbol = fmt.Sprintf("%s_%s_%.0f", ob.underlyingSymbol, ob.optionType, strike)
	return ob
}

// WithExpiry sets the expiration date
func (ob *OptionBuilder) WithExpiry(expiry time.Time) *OptionBuilder {
	ob.expiry = expiry
	return ob
}

// WithType sets the option type (call or put)
func (ob *OptionBuilder) WithType(optionType string) *OptionBuilder {
	ob.optionType = optionType
	ob.symbol = fmt.Sprintf("%s_%s_%.0f", ob.underlyingSymbol, optionType, ob.strike)
	return ob
}

// WithBid sets the bid price
func (ob *OptionBuilder) WithBid(bid float64) *OptionBuilder {
	ob.bid = bid
	return ob
}

// WithAsk sets the ask price
func (ob *OptionBuilder) WithAsk(ask float64) *OptionBuilder {
	ob.ask = ask
	return ob
}

// WithBidAskSpread sets bid and ask with a specific spread
func (ob *OptionBuilder) WithBidAskSpread(midPrice, spread float64) *OptionBuilder {
	ob.bid = midPrice - spread/2
	ob.ask = midPrice + spread/2
	return ob
}

// WithVolume sets the trading volume
func (ob *OptionBuilder) WithVolume(volume int64) *OptionBuilder {
	ob.volume = volume
	return ob
}

// WithOpenInterest sets the open interest
func (ob *OptionBuilder) WithOpenInterest(openInterest int64) *OptionBuilder {
	ob.openInterest = openInterest
	return ob
}

// WithImpliedVol sets the implied volatility
func (ob *OptionBuilder) WithImpliedVol(impliedVol float64) *OptionBuilder {
	ob.impliedVol = impliedVol
	return ob
}

// WithGreeks sets all the Greeks
func (ob *OptionBuilder) WithGreeks(delta, gamma, theta, vega float64) *OptionBuilder {
	ob.delta = delta
	ob.gamma = gamma
	ob.theta = theta
	ob.vega = vega
	return ob
}

// WithRealisticGreeks sets realistic Greeks based on strike and underlying price
func (ob *OptionBuilder) WithRealisticGreeks(underlyingPrice float64, daysToExpiry int) *OptionBuilder {
	moneyness := underlyingPrice / ob.strike
	timeDecay := float64(daysToExpiry) / 365.0

	if ob.optionType == "call" {
		// Call option Greeks
		if moneyness > 1.1 {
			ob.delta = 0.7 + rand.Float64()*0.2 // Deep ITM
		} else if moneyness > 0.9 {
			ob.delta = 0.4 + rand.Float64()*0.3 // Near ATM
		} else {
			ob.delta = 0.1 + rand.Float64()*0.2 // OTM
		}
	} else {
		// Put option Greeks (negative delta)
		if moneyness < 0.9 {
			ob.delta = -0.7 - rand.Float64()*0.2 // Deep ITM
		} else if moneyness < 1.1 {
			ob.delta = -0.4 - rand.Float64()*0.3 // Near ATM
		} else {
			ob.delta = -0.1 - rand.Float64()*0.2 // OTM
		}
	}

	ob.gamma = 0.02 + rand.Float64()*0.08
	ob.theta = -0.01 - rand.Float64()*0.05*timeDecay
	ob.vega = 0.05 + rand.Float64()*0.15

	return ob
}

// BuildOption builds an Option structure
func (ob *OptionBuilder) BuildOption() map[string]interface{} {
	mark := (ob.bid + ob.ask) / 2
	return map[string]interface{}{
		"symbol":            ob.symbol,
		"underlying_symbol": ob.underlyingSymbol,
		"strike":            ob.strike,
		"expiry":            ob.expiry,
		"type":              ob.optionType,
		"bid":               ob.bid,
		"ask":               ob.ask,
		"mark":              mark,
		"volume":            ob.volume,
		"open_interest":     ob.openInterest,
		"implied_volatility": ob.impliedVol,
		"delta":             ob.delta,
		"gamma":             ob.gamma,
		"theta":             ob.theta,
		"vega":              ob.vega,
		"last_updated":      ob.lastUpdated,
	}
}

// OptionsChainBuilder helps build options chains for testing
type OptionsChainBuilder struct {
	underlyingSymbol string
	underlyingPrice  float64
	expiry           time.Time
	strikes          []float64
	fetchedAt        time.Time
}

// NewOptionsChainBuilder creates a new options chain builder
func NewOptionsChainBuilder() *OptionsChainBuilder {
	return &OptionsChainBuilder{
		underlyingSymbol: "TEST",
		underlyingPrice:  100.0,
		expiry:           time.Now().Add(30 * 24 * time.Hour),
		strikes:          []float64{},
		fetchedAt:        time.Now(),
	}
}

// WithUnderlying sets the underlying symbol and price
func (ocb *OptionsChainBuilder) WithUnderlying(symbol string, price float64) *OptionsChainBuilder {
	ocb.underlyingSymbol = symbol
	ocb.underlyingPrice = price
	return ocb
}

// WithExpiry sets the expiration date
func (ocb *OptionsChainBuilder) WithExpiry(expiry time.Time) *OptionsChainBuilder {
	ocb.expiry = expiry
	return ocb
}

// WithStrikeRange generates strikes around the underlying price
func (ocb *OptionsChainBuilder) WithStrikeRange(minPercent, maxPercent float64, increment float64) *OptionsChainBuilder {
	minStrike := ocb.underlyingPrice * (1 + minPercent)
	maxStrike := ocb.underlyingPrice * (1 + maxPercent)

	for strike := minStrike; strike <= maxStrike; strike += increment {
		ocb.strikes = append(ocb.strikes, math.Round(strike))
	}

	return ocb
}

// WithFOTMStrikes generates far out-of-the-money strikes
func (ocb *OptionsChainBuilder) WithFOTMStrikes() *OptionsChainBuilder {
	// FOTM defined as requiring ≥20% move to reach ATM
	fotmThreshold := 0.20

	// Call strikes (above current price + 20%)
	for i := 1; i <= 10; i++ {
		callStrike := ocb.underlyingPrice * (1 + fotmThreshold + float64(i)*0.05)
		ocb.strikes = append(ocb.strikes, math.Round(callStrike))
	}

	// Put strikes (below current price - 20%)
	for i := 1; i <= 10; i++ {
		putStrike := ocb.underlyingPrice * (1 - fotmThreshold - float64(i)*0.05)
		if putStrike > 0 {
			ocb.strikes = append(ocb.strikes, math.Round(putStrike))
		}
	}

	return ocb
}

// WithCustomStrikes sets custom strike prices
func (ocb *OptionsChainBuilder) WithCustomStrikes(strikes []float64) *OptionsChainBuilder {
	ocb.strikes = strikes
	return ocb
}

// BuildOptionsChain builds a complete options chain
func (ocb *OptionsChainBuilder) BuildOptionsChain() map[string]interface{} {
	calls := make(map[string]interface{})
	puts := make(map[string]interface{})

	daysToExpiry := int(ocb.expiry.Sub(time.Now()).Hours() / 24)

	for _, strike := range ocb.strikes {
		// Build call option
		callBuilder := NewOptionBuilder().
			WithUnderlying(ocb.underlyingSymbol).
			WithStrike(strike).
			WithExpiry(ocb.expiry).
			WithType("call").
			WithRealisticGreeks(ocb.underlyingPrice, daysToExpiry)

		call := callBuilder.BuildOption()
		calls[fmt.Sprintf("%.0f", strike)] = call

		// Build put option
		putBuilder := NewOptionBuilder().
			WithUnderlying(ocb.underlyingSymbol).
			WithStrike(strike).
			WithExpiry(ocb.expiry).
			WithType("put").
			WithRealisticGreeks(ocb.underlyingPrice, daysToExpiry)

		put := putBuilder.BuildOption()
		puts[fmt.Sprintf("%.0f", strike)] = put
	}

	return map[string]interface{}{
		"underlying_symbol": ocb.underlyingSymbol,
		"underlying_price":  ocb.underlyingPrice,
		"expiry":            ocb.expiry,
		"calls":             calls,
		"puts":              puts,
		"fetched_at":        ocb.fetchedAt,
	}
}

// TradeBuilder helps build trade data for testing
type TradeBuilder struct {
	id               string
	ticker           string
	underlyingSymbol string
	strike           float64
	expiry           time.Time
	optionType       string
	quantity         int
	purchasePrice    float64
	sellPrice        *float64
	timeBought       time.Time
	timeSold         *time.Time
	status           string
	exitReason       *string
}

// NewTradeBuilder creates a new trade builder
func NewTradeBuilder() *TradeBuilder {
	return &TradeBuilder{
		id:               "test-trade-001",
		ticker:           "TEST_CALL_100",
		underlyingSymbol: "TEST",
		strike:           100.0,
		expiry:           time.Now().Add(30 * 24 * time.Hour),
		optionType:       "call",
		quantity:         1,
		purchasePrice:    5.50,
		timeBought:       time.Now(),
		status:           "open",
	}
}

// WithID sets the trade ID
func (tb *TradeBuilder) WithID(id string) *TradeBuilder {
	tb.id = id
	return tb
}

// WithTicker sets the option ticker
func (tb *TradeBuilder) WithTicker(ticker string) *TradeBuilder {
	tb.ticker = ticker
	return tb
}

// WithUnderlying sets the underlying symbol
func (tb *TradeBuilder) WithUnderlying(symbol string) *TradeBuilder {
	tb.underlyingSymbol = symbol
	return tb
}

// WithStrike sets the strike price
func (tb *TradeBuilder) WithStrike(strike float64) *TradeBuilder {
	tb.strike = strike
	return tb
}

// WithPurchasePrice sets the purchase price
func (tb *TradeBuilder) WithPurchasePrice(price float64) *TradeBuilder {
	tb.purchasePrice = price
	return tb
}

// WithSell marks the trade as sold
func (tb *TradeBuilder) WithSell(sellPrice float64, sellTime time.Time, reason string) *TradeBuilder {
	tb.sellPrice = &sellPrice
	tb.timeSold = &sellTime
	tb.status = "closed"
	tb.exitReason = &reason
	return tb
}

// WithQuantity sets the quantity
func (tb *TradeBuilder) WithQuantity(quantity int) *TradeBuilder {
	tb.quantity = quantity
	return tb
}

// WithProfitableExit creates a profitable exit
func (tb *TradeBuilder) WithProfitableExit() *TradeBuilder {
	profitablePrice := tb.purchasePrice * 2.1 // 110% profit
	exitTime := tb.timeBought.Add(2 * time.Hour)
	reason := "profit_target"
	return tb.WithSell(profitablePrice, exitTime, reason)
}

// WithLossExit creates a loss exit
func (tb *TradeBuilder) WithLossExit() *TradeBuilder {
	lossPrice := tb.purchasePrice * 0.4 // 60% loss
	exitTime := tb.timeBought.Add(1 * time.Hour)
	reason := "stop_loss"
	return tb.WithSell(lossPrice, exitTime, reason)
}

// BuildTrade builds a Trade structure
func (tb *TradeBuilder) BuildTrade() map[string]interface{} {
	trade := map[string]interface{}{
		"id":                tb.id,
		"ticker":            tb.ticker,
		"underlying_symbol": tb.underlyingSymbol,
		"strike":            tb.strike,
		"expiry":            tb.expiry,
		"option_type":       tb.optionType,
		"quantity":          tb.quantity,
		"purchase_price":    tb.purchasePrice,
		"time_bought":       tb.timeBought,
		"status":            tb.status,
	}

	if tb.sellPrice != nil {
		trade["sell_price"] = *tb.sellPrice
		trade["time_sold"] = *tb.timeSold
		trade["exit_reason"] = *tb.exitReason

		// Calculate profit/loss
		totalPurchase := tb.purchasePrice * float64(tb.quantity)
		totalSale := *tb.sellPrice * float64(tb.quantity)
		profitLoss := totalSale - totalPurchase
		profitPercent := (profitLoss / totalPurchase) * 100

		trade["profit_loss"] = profitLoss
		trade["profit_percentage"] = profitPercent
	}

	return trade
}

// MarketDataBuilder builds comprehensive market data for testing
type MarketDataBuilder struct {
	stockMovements   []map[string]interface{}
	optionsChains    []map[string]interface{}
	mispricedOptions []map[string]interface{}
	timestamp        time.Time
}

// NewMarketDataBuilder creates a new market data builder
func NewMarketDataBuilder() *MarketDataBuilder {
	return &MarketDataBuilder{
		stockMovements:   make([]map[string]interface{}, 0),
		optionsChains:    make([]map[string]interface{}, 0),
		mispricedOptions: make([]map[string]interface{}, 0),
		timestamp:        time.Now(),
	}
}

// WithStockMovement adds a stock movement to the market data
func (mdb *MarketDataBuilder) WithStockMovement(symbol string, changePercent float64) *MarketDataBuilder {
	movement := NewStockBuilder().
		WithSymbol(symbol).
		WithChangePercent(changePercent).
		WithTimestamp(mdb.timestamp).
		BuildStockMovement()

	mdb.stockMovements = append(mdb.stockMovements, movement)
	return mdb
}

// WithSignificantMovements adds multiple stocks with significant movements
func (mdb *MarketDataBuilder) WithSignificantMovements() *MarketDataBuilder {
	movements := []struct {
		symbol string
		change float64
	}{
		{"AAPL", 0.025},  // 2.5% up
		{"GOOGL", -0.03}, // 3% down
		{"TSLA", 0.045},  // 4.5% up
		{"MSFT", -0.022}, // 2.2% down
		{"NVDA", 0.038},  // 3.8% up
	}

	for _, movement := range movements {
		mdb.WithStockMovement(movement.symbol, movement.change)
	}

	return mdb
}

// WithOptionsChain adds an options chain to the market data
func (mdb *MarketDataBuilder) WithOptionsChain(symbol string, underlyingPrice float64) *MarketDataBuilder {
	chain := NewOptionsChainBuilder().
		WithUnderlying(symbol, underlyingPrice).
		WithFOTMStrikes().
		BuildOptionsChain()

	mdb.optionsChains = append(mdb.optionsChains, chain)
	return mdb
}

// BuildMarketData builds comprehensive market data
func (mdb *MarketDataBuilder) BuildMarketData() map[string]interface{} {
	return map[string]interface{}{
		"stock_movements":   mdb.stockMovements,
		"options_chains":    mdb.optionsChains,
		"mispriced_options": mdb.mispricedOptions,
		"timestamp":         mdb.timestamp,
	}
}

// RandomDataGenerator provides utilities for generating random test data
type RandomDataGenerator struct {
	seed int64
	rand *rand.Rand
}

// NewRandomDataGenerator creates a new random data generator with seed
func NewRandomDataGenerator(seed int64) *RandomDataGenerator {
	source := rand.NewSource(seed)
	return &RandomDataGenerator{
		seed: seed,
		rand: rand.New(source),
	}
}

// RandomSymbol generates a random stock symbol
func (rdg *RandomDataGenerator) RandomSymbol() string {
	symbols := []string{"AAPL", "GOOGL", "MSFT", "TSLA", "NVDA", "AMZN", "META", "NFLX", "CRM", "ORCL"}
	return symbols[rdg.rand.Intn(len(symbols))]
}

// RandomPrice generates a random stock price between min and max
func (rdg *RandomDataGenerator) RandomPrice(min, max float64) float64 {
	return min + rdg.rand.Float64()*(max-min)
}

// RandomChangePercent generates a random percentage change
func (rdg *RandomDataGenerator) RandomChangePercent(maxChange float64) float64 {
	return (rdg.rand.Float64() - 0.5) * 2 * maxChange
}

// RandomVolume generates a random trading volume
func (rdg *RandomDataGenerator) RandomVolume() int64 {
	return int64(rdg.rand.Intn(10000000)) + 100000 // 100K to 10M
}