package server

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/options-bot/test/fixtures"
)

// PolygonMockServer provides a realistic mock implementation of Polygon.io API
type PolygonMockServer struct {
	server          *httptest.Server
	mu              sync.RWMutex
	rateLimiter     *RateLimiter
	marketData      *fixtures.MarketDataFixtures
	failureInjector *FailureInjector
	config          *PolygonServerConfig
}

// PolygonServerConfig configures the mock server behavior
type PolygonServerConfig struct {
	// Rate limiting configuration
	RequestsPerMinute int
	BurstLimit        int

	// Response delays
	BaseLatency   time.Duration
	LatencyJitter time.Duration

	// Failure injection
	FailureRate float64
	TimeoutRate float64

	// Market simulation
	EnableRealtimeUpdates bool
	UpdateInterval        time.Duration
	VolatilityMultiplier  float64
}

// DefaultPolygonConfig returns a realistic configuration for Polygon.io
func DefaultPolygonConfig() *PolygonServerConfig {
	return &PolygonServerConfig{
		RequestsPerMinute:     5, // Polygon.io free tier limit
		BurstLimit:            10,
		BaseLatency:           50 * time.Millisecond,
		LatencyJitter:         25 * time.Millisecond,
		FailureRate:           0.001, // 0.1% failure rate
		TimeoutRate:           0.002, // 0.2% timeout rate
		EnableRealtimeUpdates: true,
		UpdateInterval:        1 * time.Second,
		VolatilityMultiplier:  1.0,
	}
}

// PolygonStockPrice represents Polygon.io stock price response
type PolygonStockPrice struct {
	Status    string `json:"status"`
	RequestID string `json:"request_id"`
	Results   []struct {
		Symbol    string  `json:"T"`
		Price     float64 `json:"c"`
		High      float64 `json:"h"`
		Low       float64 `json:"l"`
		Open      float64 `json:"o"`
		Volume    int64   `json:"v"`
		Timestamp int64   `json:"t"`
	} `json:"results"`
	Count int `json:"count"`
}

// PolygonOptionsChain represents Polygon.io options chain response
type PolygonOptionsChain struct {
	Status    string `json:"status"`
	RequestID string `json:"request_id"`
	Results   []struct {
		Symbol           string  `json:"ticker"`
		UnderlyingSymbol string  `json:"underlying_ticker"`
		Strike           float64 `json:"strike_price"`
		ExpirationDate   string  `json:"expiration_date"`
		OptionType       string  `json:"option_type"`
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
		LastUpdated      int64   `json:"last_updated"`
	} `json:"results"`
	Count int `json:"count"`
}

// NewPolygonMockServer creates a new Polygon.io mock server
func NewPolygonMockServer(config *PolygonServerConfig, marketData *fixtures.MarketDataFixtures) *PolygonMockServer {
	if config == nil {
		config = DefaultPolygonConfig()
	}

	pms := &PolygonMockServer{
		rateLimiter:     NewRateLimiter(config.RequestsPerMinute, config.BurstLimit),
		marketData:      marketData,
		failureInjector: NewFailureInjector(config.FailureRate, config.TimeoutRate),
		config:          config,
	}

	// Create HTTP server with middleware chain
	mux := http.NewServeMux()

	// Register API endpoints
	mux.HandleFunc("/v2/aggs/ticker/", pms.handleStockPrice)
	mux.HandleFunc("/v3/reference/options/contracts", pms.handleOptionsChain)
	mux.HandleFunc("/v2/snapshot/locale/us/markets/stocks/tickers/", pms.handleSnapshot)
	mux.HandleFunc("/v1/marketstatus/now", pms.handleMarketStatus)

	// Apply middleware
	handler := pms.applyMiddleware(mux)
	pms.server = httptest.NewServer(handler)

	// Start real-time market simulation if enabled
	if config.EnableRealtimeUpdates {
		go pms.startMarketSimulation()
	}

	return pms
}

// applyMiddleware applies rate limiting, failure injection, and latency simulation
func (pms *PolygonMockServer) applyMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Apply rate limiting
		if !pms.rateLimiter.Allow() {
			http.Error(w, `{"status":"ERROR","error":"API rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}

		// Apply failure injection
		if err := pms.failureInjector.ShouldFail(); err != nil {
			switch err.Type {
			case FailureTypeTimeout:
				time.Sleep(30 * time.Second) // Simulate timeout
				return
			case FailureTypeServerError:
				http.Error(w, `{"status":"ERROR","error":"Internal server error"}`, http.StatusInternalServerError)
				return
			case FailureTypeServiceUnavailable:
				http.Error(w, `{"status":"ERROR","error":"Service temporarily unavailable"}`, http.StatusServiceUnavailable)
				return
			}
		}

		// Apply realistic latency
		latency := pms.calculateLatency()
		time.Sleep(latency)

		// Add realistic headers
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(pms.config.RequestsPerMinute))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(pms.rateLimiter.Remaining()))
		w.Header().Set("X-Server-Time", strconv.FormatInt(time.Now().UnixNano()/int64(time.Millisecond), 10))

		handler.ServeHTTP(w, r)
	})
}

// handleStockPrice handles stock price requests
func (pms *PolygonMockServer) handleStockPrice(w http.ResponseWriter, r *http.Request) {
	// Extract symbol from URL path
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, `{"status":"ERROR","error":"Invalid symbol"}`, http.StatusBadRequest)
		return
	}

	symbol := strings.ToUpper(pathParts[4])

	// Get market data from fixtures
	stockData, exists := pms.marketData.GetStockPrice(symbol)
	if !exists {
		http.Error(w, fmt.Sprintf(`{"status":"ERROR","error":"Symbol %s not found"}`, symbol), http.StatusNotFound)
		return
	}

	// Apply volatility simulation
	simulatedPrice := pms.simulateRealTimePrice(stockData)

	response := PolygonStockPrice{
		Status:    "OK",
		RequestID: fmt.Sprintf("req_%d", time.Now().UnixNano()),
		Results: []struct {
			Symbol    string  `json:"T"`
			Price     float64 `json:"c"`
			High      float64 `json:"h"`
			Low       float64 `json:"l"`
			Open      float64 `json:"o"`
			Volume    int64   `json:"v"`
			Timestamp int64   `json:"t"`
		}{
			{
				Symbol:    symbol,
				Price:     simulatedPrice.Price,
				High:      simulatedPrice.High,
				Low:       simulatedPrice.Low,
				Open:      simulatedPrice.Open,
				Volume:    simulatedPrice.Volume,
				Timestamp: time.Now().UnixNano() / int64(time.Millisecond),
			},
		},
		Count: 1,
	}

	json.NewEncoder(w).Encode(response)
}

// handleOptionsChain handles options chain requests
func (pms *PolygonMockServer) handleOptionsChain(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("underlying_ticker")
	if symbol == "" {
		http.Error(w, `{"status":"ERROR","error":"Missing underlying_ticker parameter"}`, http.StatusBadRequest)
		return
	}

	symbol = strings.ToUpper(symbol)

	// Get options chain from fixtures
	optionsData, exists := pms.marketData.GetOptionsChain(symbol)
	if !exists {
		http.Error(w, fmt.Sprintf(`{"status":"ERROR","error":"Options chain for %s not found"}`, symbol), http.StatusNotFound)
		return
	}

	response := PolygonOptionsChain{
		Status:    "OK",
		RequestID: fmt.Sprintf("req_%d", time.Now().UnixNano()),
		Results: make([]struct {
			Symbol           string  `json:"ticker"`
			UnderlyingSymbol string  `json:"underlying_ticker"`
			Strike           float64 `json:"strike_price"`
			ExpirationDate   string  `json:"expiration_date"`
			OptionType       string  `json:"option_type"`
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
			LastUpdated      int64   `json:"last_updated"`
		}, 0),
	}

	// Convert fixture data to Polygon format
	for _, option := range optionsData.Calls {
		result := struct {
			Symbol           string  `json:"ticker"`
			UnderlyingSymbol string  `json:"underlying_ticker"`
			Strike           float64 `json:"strike_price"`
			ExpirationDate   string  `json:"expiration_date"`
			OptionType       string  `json:"option_type"`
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
			LastUpdated      int64   `json:"last_updated"`
		}{
			Symbol:           option.Symbol,
			UnderlyingSymbol: symbol,
			Strike:           option.Strike,
			ExpirationDate:   option.Expiry.Format("2006-01-02"),
			OptionType:       "C",
			Bid:              option.Bid,
			Ask:              option.Ask,
			Mark:             option.Mark,
			Volume:           option.Volume,
			OpenInterest:     option.OpenInterest,
			ImpliedVol:       option.ImpliedVol,
			Delta:            option.Delta,
			Gamma:            option.Gamma,
			Theta:            option.Theta,
			Vega:             option.Vega,
			LastUpdated:      time.Now().UnixNano() / int64(time.Millisecond),
		}
		response.Results = append(response.Results, result)
	}

	response.Count = len(response.Results)
	json.NewEncoder(w).Encode(response)
}

// handleSnapshot handles market snapshot requests
func (pms *PolygonMockServer) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	symbols := r.URL.Query().Get("tickers")
	if symbols == "" {
		http.Error(w, `{"status":"ERROR","error":"Missing tickers parameter"}`, http.StatusBadRequest)
		return
	}

	tickerList := strings.Split(symbols, ",")
	results := make([]interface{}, 0, len(tickerList))

	for _, symbol := range tickerList {
		symbol = strings.ToUpper(strings.TrimSpace(symbol))
		if stockData, exists := pms.marketData.GetStockPrice(symbol); exists {
			simulatedPrice := pms.simulateRealTimePrice(stockData)
			results = append(results, map[string]interface{}{
				"ticker":         symbol,
				"price":          simulatedPrice.Price,
				"change":         simulatedPrice.Change,
				"change_percent": simulatedPrice.ChangePercent,
				"volume":         simulatedPrice.Volume,
				"updated":        time.Now().UnixNano() / int64(time.Millisecond),
			})
		}
	}

	response := map[string]interface{}{
		"status":     "OK",
		"request_id": fmt.Sprintf("req_%d", time.Now().UnixNano()),
		"results":    results,
		"count":      len(results),
	}

	json.NewEncoder(w).Encode(response)
}

// handleMarketStatus handles market status requests
func (pms *PolygonMockServer) handleMarketStatus(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	isOpen := pms.marketData.IsMarketOpen(now)

	response := map[string]interface{}{
		"market":     "open",
		"serverTime": now.Format(time.RFC3339),
		"exchanges": map[string]interface{}{
			"nasdaq": isOpen,
			"nyse":   isOpen,
		},
		"currencies": map[string]interface{}{
			"fx": true,
		},
	}

	json.NewEncoder(w).Encode(response)
}

// simulateRealTimePrice applies volatility and real-time price movement
func (pms *PolygonMockServer) simulateRealTimePrice(baseData *fixtures.StockPrice) *fixtures.StockPrice {
	pms.mu.RLock()
	defer pms.mu.RUnlock()

	// Apply small random movements based on volatility
	volatilityFactor := pms.config.VolatilityMultiplier
	randomChange := (rand.Float64() - 0.5) * 0.002 * volatilityFactor // ±0.1% base movement

	simulatedPrice := &fixtures.StockPrice{
		Symbol:        baseData.Symbol,
		Price:         baseData.Price * (1 + randomChange),
		Change:        baseData.Change + (baseData.Price * randomChange),
		ChangePercent: baseData.ChangePercent + randomChange,
		Volume:        baseData.Volume + int64(rand.Float64()*10000),
		High:          baseData.High,
		Low:           baseData.Low,
		Open:          baseData.Open,
		Timestamp:     time.Now(),
	}

	return simulatedPrice
}

// calculateLatency calculates realistic API latency with jitter
func (pms *PolygonMockServer) calculateLatency() time.Duration {
	jitter := time.Duration(rand.Float64() * float64(pms.config.LatencyJitter))
	return pms.config.BaseLatency + jitter
}

// startMarketSimulation starts continuous market data updates
func (pms *PolygonMockServer) startMarketSimulation() {
	ticker := time.NewTicker(pms.config.UpdateInterval)
	defer ticker.Stop()

	for range ticker.C {
		// Update volatility multiplier based on market conditions
		pms.mu.Lock()
		// Simulate changing market conditions
		pms.config.VolatilityMultiplier = 0.5 + rand.Float64()*1.5 // 0.5x to 2.0x volatility
		pms.mu.Unlock()
	}
}

// URL returns the mock server's URL
func (pms *PolygonMockServer) URL() string {
	return pms.server.URL
}

// Close shuts down the mock server
func (pms *PolygonMockServer) Close() {
	pms.server.Close()
}

// GetStats returns server statistics
func (pms *PolygonMockServer) GetStats() *ServerStats {
	return &ServerStats{
		RequestCount:   pms.rateLimiter.RequestCount(),
		RateLimitHits:  pms.rateLimiter.RateLimitHits(),
		FailureCount:   pms.failureInjector.FailureCount(),
		AverageLatency: pms.config.BaseLatency,
	}
}
