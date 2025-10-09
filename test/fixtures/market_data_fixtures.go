package fixtures

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"sync"
	"time"
)

// MarketDataFixtures provides access to test market data
type MarketDataFixtures struct {
	mu                   sync.RWMutex
	stockPrices         map[string]*StockPrice
	significantMovements map[string]*StockMovement
	optionsChains       map[string]*OptionsChain
	intradayData        map[string][]*IntradayPrice
	marketCalendar      *MarketCalendar
	loaded              bool
}

// StockPrice represents stock price data
type StockPrice struct {
	Symbol        string    `json:"symbol"`
	Price         float64   `json:"price"`
	Change        float64   `json:"change"`
	ChangePercent float64   `json:"change_percent"`
	Volume        int64     `json:"volume"`
	High          float64   `json:"high"`
	Low           float64   `json:"low"`
	Open          float64   `json:"open"`
	Timestamp     time.Time `json:"timestamp"`
}

// StockMovement represents significant stock movements
type StockMovement struct {
	Symbol        string    `json:"symbol"`
	CurrentPrice  float64   `json:"current_price"`
	OpenPrice     float64   `json:"open_price"`
	Change        float64   `json:"change"`
	ChangePercent float64   `json:"change_percent"`
	Volume        int64     `json:"volume"`
	DetectedAt    time.Time `json:"detected_at"`
	Catalyst      string    `json:"catalyst"`
}

// OptionsChain represents an options chain
type OptionsChain struct {
	UnderlyingSymbol string             `json:"underlying_symbol"`
	UnderlyingPrice  float64            `json:"underlying_price"`
	Expiry           time.Time          `json:"expiry"`
	Calls            map[float64]*Option `json:"calls"`
	Puts             map[float64]*Option `json:"puts"`
	FetchedAt        time.Time          `json:"fetched_at"`
}

// Option represents an individual option
type Option struct {
	Symbol           string    `json:"symbol"`
	UnderlyingSymbol string    `json:"underlying_symbol"`
	Strike           float64   `json:"strike"`
	Expiry           time.Time `json:"expiry"`
	Type             string    `json:"type"`
	Bid              float64   `json:"bid"`
	Ask              float64   `json:"ask"`
	Mark             float64   `json:"mark"`
	Volume           int64     `json:"volume"`
	OpenInterest     int64     `json:"open_interest"`
	ImpliedVol       float64   `json:"implied_volatility"`
	Delta            float64   `json:"delta"`
	Gamma            float64   `json:"gamma"`
	Theta            float64   `json:"theta"`
	Vega             float64   `json:"vega"`
	LastUpdated      time.Time `json:"last_updated"`
}

// IntradayPrice represents minute-by-minute price data
type IntradayPrice struct {
	Time          time.Time `json:"time"`
	Open          float64   `json:"open"`
	High          float64   `json:"high"`
	Low           float64   `json:"low"`
	Close         float64   `json:"close"`
	Volume        int64     `json:"volume"`
	Change        float64   `json:"change"`
	ChangePercent float64   `json:"change_percent"`
}

// MarketCalendar represents market trading calendar
type MarketCalendar struct {
	TradingDays map[string]*TradingDay `json:"trading_days"`
	Holidays    []*Holiday             `json:"market_holidays_2025"`
}

// TradingDay represents a single trading day
type TradingDay struct {
	Date         string                 `json:"date"`
	DayOfWeek    string                 `json:"day_of_week"`
	IsTradingDay bool                   `json:"is_trading_day"`
	MarketOpen   string                 `json:"market_open"`
	MarketClose  string                 `json:"market_close"`
	EarlyClose   bool                   `json:"early_close"`
	Holiday      string                 `json:"holiday"`
	Conditions   map[string]interface{} `json:"market_conditions"`
}

// Holiday represents a market holiday
type Holiday struct {
	Date string `json:"date"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// NewMarketDataFixtures creates a new market data fixtures instance
func NewMarketDataFixtures() *MarketDataFixtures {
	return &MarketDataFixtures{
		stockPrices:          make(map[string]*StockPrice),
		significantMovements: make(map[string]*StockMovement),
		optionsChains:        make(map[string]*OptionsChain),
		intradayData:         make(map[string][]*IntradayPrice),
	}
}

// LoadFixtures loads all fixture data from JSON files
func (mdf *MarketDataFixtures) LoadFixtures(fixturesDir string) error {
	mdf.mu.Lock()
	defer mdf.mu.Unlock()

	if mdf.loaded {
		return nil // Already loaded
	}

	// Load stock prices
	if err := mdf.loadStockPrices(filepath.Join(fixturesDir, "market_data", "stock_prices.json")); err != nil {
		return fmt.Errorf("failed to load stock prices: %w", err)
	}

	// Load significant movements
	if err := mdf.loadSignificantMovements(filepath.Join(fixturesDir, "market_data", "significant_movements.json")); err != nil {
		return fmt.Errorf("failed to load significant movements: %w", err)
	}

	// Load options chains
	if err := mdf.loadOptionsChains(filepath.Join(fixturesDir, "market_data", "options_chains.json")); err != nil {
		return fmt.Errorf("failed to load options chains: %w", err)
	}

	// Load intraday data
	if err := mdf.loadIntradayData(filepath.Join(fixturesDir, "market_data", "intraday_data.json")); err != nil {
		return fmt.Errorf("failed to load intraday data: %w", err)
	}

	// Load market calendar
	if err := mdf.loadMarketCalendar(filepath.Join(fixturesDir, "market_data", "market_calendar.json")); err != nil {
		return fmt.Errorf("failed to load market calendar: %w", err)
	}

	mdf.loaded = true
	return nil
}

// loadStockPrices loads stock price data from JSON file
func (mdf *MarketDataFixtures) loadStockPrices(filePath string) error {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return err
	}

	var stockData struct {
		Stocks []struct {
			Symbol        string  `json:"symbol"`
			Close         float64 `json:"close"`
			Change        float64 `json:"change"`
			ChangePercent float64 `json:"change_percent"`
			Volume        int64   `json:"volume"`
			High          float64 `json:"high"`
			Low           float64 `json:"low"`
			Open          float64 `json:"open"`
			Date          string  `json:"date"`
			Time          string  `json:"time"`
		} `json:"stocks"`
	}

	if err := json.Unmarshal(data, &stockData); err != nil {
		return err
	}

	for _, stock := range stockData.Stocks {
		timestamp, _ := time.Parse("2006-01-02T15:04:05", stock.Date+"T"+stock.Time)
		mdf.stockPrices[stock.Symbol] = &StockPrice{
			Symbol:        stock.Symbol,
			Price:         stock.Close,
			Change:        stock.Change,
			ChangePercent: stock.ChangePercent,
			Volume:        stock.Volume,
			High:          stock.High,
			Low:           stock.Low,
			Open:          stock.Open,
			Timestamp:     timestamp,
		}
	}

	return nil
}

// loadSignificantMovements loads significant movement data
func (mdf *MarketDataFixtures) loadSignificantMovements(filePath string) error {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return err
	}

	var movementData struct {
		Movements []struct {
			ID            string  `json:"id"`
			Symbol        string  `json:"symbol"`
			CurrentPrice  float64 `json:"current_price"`
			OpenPrice     float64 `json:"open_price"`
			ChangeDollar  float64 `json:"change_dollar"`
			ChangePercent float64 `json:"change_percent"`
			Volume        int64   `json:"volume"`
			DetectedAt    string  `json:"detected_at"`
			Catalyst      string  `json:"catalyst"`
		} `json:"movements"`
	}

	if err := json.Unmarshal(data, &movementData); err != nil {
		return err
	}

	for _, movement := range movementData.Movements {
		detectedAt, _ := time.Parse(time.RFC3339, movement.DetectedAt)
		mdf.significantMovements[movement.Symbol] = &StockMovement{
			Symbol:        movement.Symbol,
			CurrentPrice:  movement.CurrentPrice,
			OpenPrice:     movement.OpenPrice,
			Change:        movement.ChangeDollar,
			ChangePercent: movement.ChangePercent,
			Volume:        movement.Volume,
			DetectedAt:    detectedAt,
			Catalyst:      movement.Catalyst,
		}
	}

	return nil
}

// loadOptionsChains loads options chain data
func (mdf *MarketDataFixtures) loadOptionsChains(filePath string) error {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return err
	}

	var chainData struct {
		Chains []struct {
			ChainID          string    `json:"chain_id"`
			UnderlyingSymbol string    `json:"underlying_symbol"`
			UnderlyingPrice  float64   `json:"underlying_price"`
			Expiry           string    `json:"expiry"`
			Options          struct {
				Calls []struct {
					Strike           float64 `json:"strike"`
					Bid              float64 `json:"bid"`
					Ask              float64 `json:"ask"`
					Mark             float64 `json:"mark"`
					Volume           int64   `json:"volume"`
					OpenInterest     int64   `json:"open_interest"`
					ImpliedVol       float64 `json:"implied_volatility"`
					Delta            float64 `json:"delta"`
					Gamma            float64 `json:"gamma"`
					Theta            float64 `json:"theta"`
					Vega             float64 `json:"vega"`
				} `json:"calls"`
				Puts []struct {
					Strike           float64 `json:"strike"`
					Bid              float64 `json:"bid"`
					Ask              float64 `json:"ask"`
					Mark             float64 `json:"mark"`
					Volume           int64   `json:"volume"`
					OpenInterest     int64   `json:"open_interest"`
					ImpliedVol       float64 `json:"implied_volatility"`
					Delta            float64 `json:"delta"`
					Gamma            float64 `json:"gamma"`
					Theta            float64 `json:"theta"`
					Vega             float64 `json:"vega"`
				} `json:"puts"`
			} `json:"options"`
		} `json:"chains"`
	}

	if err := json.Unmarshal(data, &chainData); err != nil {
		return err
	}

	for _, chain := range chainData.Chains {
		expiry, _ := time.Parse("2006-01-02", chain.Expiry)

		optionsChain := &OptionsChain{
			UnderlyingSymbol: chain.UnderlyingSymbol,
			UnderlyingPrice:  chain.UnderlyingPrice,
			Expiry:           expiry,
			Calls:            make(map[float64]*Option),
			Puts:             make(map[float64]*Option),
			FetchedAt:        time.Now(),
		}

		// Load calls
		for _, call := range chain.Options.Calls {
			optionsChain.Calls[call.Strike] = &Option{
				Symbol:           fmt.Sprintf("%s%sC%08.0f", chain.UnderlyingSymbol, expiry.Format("060102"), call.Strike*1000),
				UnderlyingSymbol: chain.UnderlyingSymbol,
				Strike:           call.Strike,
				Expiry:           expiry,
				Type:             "call",
				Bid:              call.Bid,
				Ask:              call.Ask,
				Mark:             call.Mark,
				Volume:           call.Volume,
				OpenInterest:     call.OpenInterest,
				ImpliedVol:       call.ImpliedVol,
				Delta:            call.Delta,
				Gamma:            call.Gamma,
				Theta:            call.Theta,
				Vega:             call.Vega,
				LastUpdated:      time.Now(),
			}
		}

		// Load puts
		for _, put := range chain.Options.Puts {
			optionsChain.Puts[put.Strike] = &Option{
				Symbol:           fmt.Sprintf("%s%sP%08.0f", chain.UnderlyingSymbol, expiry.Format("060102"), put.Strike*1000),
				UnderlyingSymbol: chain.UnderlyingSymbol,
				Strike:           put.Strike,
				Expiry:           expiry,
				Type:             "put",
				Bid:              put.Bid,
				Ask:              put.Ask,
				Mark:             put.Mark,
				Volume:           put.Volume,
				OpenInterest:     put.OpenInterest,
				ImpliedVol:       put.ImpliedVol,
				Delta:            put.Delta,
				Gamma:            put.Gamma,
				Theta:            put.Theta,
				Vega:             put.Vega,
				LastUpdated:      time.Now(),
			}
		}

		mdf.optionsChains[chain.UnderlyingSymbol] = optionsChain
	}

	return nil
}

// loadIntradayData loads minute-by-minute intraday data
func (mdf *MarketDataFixtures) loadIntradayData(filePath string) error {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return err
	}

	var intradayData struct {
		IntradayMovements map[string][]struct {
			Time          string  `json:"time"`
			Open          float64 `json:"open"`
			High          float64 `json:"high"`
			Low           float64 `json:"low"`
			Close         float64 `json:"close"`
			Volume        int64   `json:"volume"`
			Change        float64 `json:"change"`
			ChangePercent float64 `json:"change_percent"`
		} `json:"intraday_movements"`
	}

	if err := json.Unmarshal(data, &intradayData); err != nil {
		return err
	}

	for symbol, movements := range intradayData.IntradayMovements {
		var prices []*IntradayPrice
		for _, movement := range movements {
			timestamp, _ := time.Parse("15:04:05", movement.Time)
			prices = append(prices, &IntradayPrice{
				Time:          timestamp,
				Open:          movement.Open,
				High:          movement.High,
				Low:           movement.Low,
				Close:         movement.Close,
				Volume:        movement.Volume,
				Change:        movement.Change,
				ChangePercent: movement.ChangePercent,
			})
		}
		mdf.intradayData[symbol] = prices
	}

	return nil
}

// loadMarketCalendar loads market calendar data
func (mdf *MarketDataFixtures) loadMarketCalendar(filePath string) error {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, &mdf.marketCalendar); err != nil {
		return err
	}

	return nil
}

// GetStockPrice returns stock price data for a symbol
func (mdf *MarketDataFixtures) GetStockPrice(symbol string) (*StockPrice, bool) {
	mdf.mu.RLock()
	defer mdf.mu.RUnlock()

	price, exists := mdf.stockPrices[symbol]
	return price, exists
}

// GetOptionsChain returns options chain data for a symbol
func (mdf *MarketDataFixtures) GetOptionsChain(symbol string) (*OptionsChain, bool) {
	mdf.mu.RLock()
	defer mdf.mu.RUnlock()

	chain, exists := mdf.optionsChains[symbol]
	return chain, exists
}

// GetSignificantMovement returns significant movement data for a symbol
func (mdf *MarketDataFixtures) GetSignificantMovement(symbol string) (*StockMovement, bool) {
	mdf.mu.RLock()
	defer mdf.mu.RUnlock()

	movement, exists := mdf.significantMovements[symbol]
	return movement, exists
}

// GetIntradayData returns intraday price data for a symbol
func (mdf *MarketDataFixtures) GetIntradayData(symbol string) ([]*IntradayPrice, bool) {
	mdf.mu.RLock()
	defer mdf.mu.RUnlock()

	data, exists := mdf.intradayData[symbol]
	return data, exists
}

// IsMarketOpen returns whether the market is open at the given time
func (mdf *MarketDataFixtures) IsMarketOpen(t time.Time) bool {
	mdf.mu.RLock()
	defer mdf.mu.RUnlock()

	if mdf.marketCalendar == nil {
		// Default to business hours if no calendar loaded
		hour := t.Hour()
		weekday := t.Weekday()
		return weekday >= time.Monday && weekday <= time.Friday && hour >= 9 && hour < 16
	}

	dateStr := t.Format("2006-01-02")
	tradingDay, exists := mdf.marketCalendar.TradingDays[dateStr]
	if !exists {
		return false
	}

	return tradingDay.IsTradingDay
}

// GetAllSymbols returns all available symbols
func (mdf *MarketDataFixtures) GetAllSymbols() []string {
	mdf.mu.RLock()
	defer mdf.mu.RUnlock()

	symbols := make([]string, 0, len(mdf.stockPrices))
	for symbol := range mdf.stockPrices {
		symbols = append(symbols, symbol)
	}
	return symbols
}