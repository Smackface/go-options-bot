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

// TradierMockServer provides a realistic mock implementation of Tradier API
type TradierMockServer struct {
	server          *httptest.Server
	mu              sync.RWMutex
	rateLimiter     *RateLimiter
	failureInjector *FailureInjector
	config          *TradierServerConfig
	marketData      *fixtures.MarketDataFixtures
	accounts        map[string]*TradierAccount
	orders          map[string]*TradierOrder
	positions       map[string][]*TradierPosition
	stats           *ServerStats
	orderIDCounter  int64
}

// TradierServerConfig configures the mock server behavior
type TradierServerConfig struct {
	// Rate limiting configuration (Tradier has strict limits)
	RequestsPerMinute int
	BurstLimit        int

	// Response delays (brokerage APIs are typically slower)
	BaseLatency       time.Duration
	LatencyJitter     time.Duration
	OrderFillDelay    time.Duration

	// Failure simulation
	FailureRate       float64
	TimeoutRate       float64
	OrderRejectRate   float64

	// Market simulation
	EnableRealtimeUpdates bool
	UpdateInterval        time.Duration
}

// DefaultTradierConfig returns realistic configuration for Tradier API
func DefaultTradierConfig() *TradierServerConfig {
	return &TradierServerConfig{
		RequestsPerMinute:     120, // Tradier's standard rate limit
		BurstLimit:            20,
		BaseLatency:          150 * time.Millisecond, // Broker APIs are slower
		LatencyJitter:        75 * time.Millisecond,
		OrderFillDelay:       500 * time.Millisecond, // Order processing delay
		FailureRate:          0.001, // 0.1% failure rate
		TimeoutRate:          0.002, // 0.2% timeout rate
		OrderRejectRate:      0.005, // 0.5% order rejection rate
		EnableRealtimeUpdates: true,
		UpdateInterval:       2 * time.Second,
	}
}

// TradierAccount represents a trading account
type TradierAccount struct {
	AccountNumber   string  `json:"account_number"`
	Type            string  `json:"type"`
	DayTrader       bool    `json:"day_trader"`
	OptionLevel     int     `json:"option_level"`
	AccountValue    float64 `json:"account_value"`
	BuyingPower     float64 `json:"buying_power"`
	DayTradeBuyingPower float64 `json:"day_trade_buying_power"`
	Cash            float64 `json:"cash"`
	UnsettledFunds  float64 `json:"unsettled_funds"`
	PendingOrders   int     `json:"pending_orders"`
	OpenPositions   int     `json:"open_positions"`
	LastUpdated     time.Time `json:"last_updated"`
}

// TradierOrder represents a trading order
type TradierOrder struct {
	ID              string    `json:"id"`
	AccountNumber   string    `json:"account_number"`
	Symbol          string    `json:"symbol"`
	Side            string    `json:"side"` // "buy" or "sell"
	Quantity        int       `json:"quantity"`
	Type            string    `json:"type"` // "market", "limit", "stop"
	Duration        string    `json:"duration"` // "day", "gtc"
	Price           float64   `json:"price,omitempty"`
	StopPrice       float64   `json:"stop_price,omitempty"`
	AvgFillPrice    float64   `json:"avg_fill_price"`
	FilledQuantity  int       `json:"filled_quantity"`
	Status          string    `json:"status"` // "pending", "filled", "canceled", "rejected"
	CreatedAt       time.Time `json:"created_at"`
	FilledAt        *time.Time `json:"filled_at,omitempty"`
	RejectReason    string    `json:"reject_reason,omitempty"`
	Commission      float64   `json:"commission"`
	OptionType      string    `json:"option_type,omitempty"` // "call" or "put"
	Strike          float64   `json:"strike,omitempty"`
	Expiration      string    `json:"expiration,omitempty"`
}

// TradierPosition represents a current position
type TradierPosition struct {
	Symbol         string    `json:"symbol"`
	Quantity       int       `json:"quantity"`
	AvgPrice       float64   `json:"avg_price"`
	CurrentPrice   float64   `json:"current_price"`
	MarketValue    float64   `json:"market_value"`
	PnL            float64   `json:"pnl"`
	PnLPercent     float64   `json:"pnl_percent"`
	AssetType      string    `json:"asset_type"` // "equity" or "option"
	OptionType     string    `json:"option_type,omitempty"`
	Strike         float64   `json:"strike,omitempty"`
	Expiration     string    `json:"expiration,omitempty"`
	LastUpdated    time.Time `json:"last_updated"`
}

// TradierQuote represents market data quote
type TradierQuote struct {
	Symbol      string  `json:"symbol"`
	Last        float64 `json:"last"`
	Change      float64 `json:"change"`
	ChangePercent float64 `json:"change_percentage"`
	Volume      int64   `json:"volume"`
	Bid         float64 `json:"bid"`
	Ask         float64 `json:"ask"`
	BidSize     int     `json:"bidsize"`
	AskSize     int     `json:"asksize"`
	High        float64 `json:"high"`
	Low         float64 `json:"low"`
	Open        float64 `json:"open"`
	PrevClose   float64 `json:"prevclose"`
	UpdatedAt   int64   `json:"updated_at"`
}

// NewTradierMockServer creates a new Tradier mock server
func NewTradierMockServer(config *TradierServerConfig, marketData *fixtures.MarketDataFixtures) *TradierMockServer {
	if config == nil {
		config = DefaultTradierConfig()
	}

	tms := &TradierMockServer{
		rateLimiter:     NewRateLimiter(config.RequestsPerMinute, config.BurstLimit),
		failureInjector: NewFailureInjector(config.FailureRate, config.TimeoutRate),
		config:          config,
		marketData:      marketData,
		accounts:        make(map[string]*TradierAccount),
		orders:          make(map[string]*TradierOrder),
		positions:       make(map[string][]*TradierPosition),
		stats:           NewServerStats(),
		orderIDCounter:  1000,
	}

	// Initialize demo account
	tms.initializeDemoAccount()

	// Create HTTP server with middleware chain
	mux := http.NewServeMux()

	// Register API endpoints
	mux.HandleFunc("/v1/user/profile", tms.handleUserProfile)
	mux.HandleFunc("/v1/accounts", tms.handleAccounts)
	mux.HandleFunc("/v1/accounts/", tms.handleAccountDetails)
	mux.HandleFunc("/v1/markets/quotes", tms.handleQuotes)
	mux.HandleFunc("/v1/markets/options/chains", tms.handleOptionsChains)
	mux.HandleFunc("/v1/markets/calendar", tms.handleMarketCalendar)

	// Apply middleware
	handler := tms.applyMiddleware(mux)
	tms.server = httptest.NewServer(handler)

	// Start order processing simulation
	if config.EnableRealtimeUpdates {
		go tms.startOrderProcessing()
		go tms.startPositionUpdates()
	}

	return tms
}

// initializeDemoAccount sets up a demo trading account
func (tms *TradierMockServer) initializeDemoAccount() {
	accountNumber := "123456789"
	tms.accounts[accountNumber] = &TradierAccount{
		AccountNumber:       accountNumber,
		Type:               "margin",
		DayTrader:          false,
		OptionLevel:        4, // Full options trading
		AccountValue:       25000.00,
		BuyingPower:        50000.00, // 2:1 margin
		DayTradeBuyingPower: 100000.00, // PDT buying power
		Cash:               5000.00,
		UnsettledFunds:     0.00,
		PendingOrders:      0,
		OpenPositions:      0,
		LastUpdated:        time.Now(),
	}

	// Initialize with some sample positions if needed
	tms.positions[accountNumber] = make([]*TradierPosition, 0)
}

// applyMiddleware applies rate limiting, failure injection, and latency simulation
func (tms *TradierMockServer) applyMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify authentication token
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, `{"error":"Unauthorized","message":"Missing or invalid authorization token"}`, http.StatusUnauthorized)
			return
		}

		// Apply rate limiting
		if !tms.rateLimiter.Allow() {
			tms.stats.RecordRateLimit()
			http.Error(w, `{"error":"Rate limit exceeded","message":"API rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}

		// Apply failure injection
		if err := tms.failureInjector.ShouldFail(); err != nil {
			tms.stats.RecordRequest(r.URL.Path, 0, true)
			switch err.Type {
			case FailureTypeTimeout:
				time.Sleep(30 * time.Second)
				return
			case FailureTypeServerError:
				http.Error(w, `{"error":"Internal server error","message":"Service temporarily unavailable"}`, http.StatusInternalServerError)
				return
			case FailureTypeServiceUnavailable:
				http.Error(w, `{"error":"Service unavailable","message":"Broker services temporarily unavailable"}`, http.StatusServiceUnavailable)
				return
			}
		}

		// Apply realistic broker latency
		latency := tms.calculateLatency()
		time.Sleep(latency)

		// Add realistic headers
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(tms.config.RequestsPerMinute))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(tms.rateLimiter.Remaining()))
		w.Header().Set("X-Broker-Time", strconv.FormatInt(time.Now().UnixNano()/int64(time.Millisecond), 10))

		start := time.Now()
		handler.ServeHTTP(w, r)
		tms.stats.RecordRequest(r.URL.Path, time.Since(start), false)
	})
}

// handleUserProfile returns user profile information
func (tms *TradierMockServer) handleUserProfile(w http.ResponseWriter, r *http.Request) {
	profile := map[string]interface{}{
		"profile": map[string]interface{}{
			"id":         "12345",
			"name":       "Test User",
			"email":      "test@example.com",
			"status":     "active",
			"created_at": "2024-01-01T00:00:00Z",
			"accounts": []string{"123456789"},
		},
	}
	json.NewEncoder(w).Encode(profile)
}

// handleAccounts returns all accounts for the user
func (tms *TradierMockServer) handleAccounts(w http.ResponseWriter, r *http.Request) {
	tms.mu.RLock()
	defer tms.mu.RUnlock()

	accounts := make([]interface{}, 0, len(tms.accounts))
	for _, account := range tms.accounts {
		accounts = append(accounts, map[string]interface{}{
			"account_number": account.AccountNumber,
			"type":          account.Type,
			"day_trader":    account.DayTrader,
			"option_level":  account.OptionLevel,
		})
	}

	response := map[string]interface{}{
		"accounts": accounts,
	}
	json.NewEncoder(w).Encode(response)
}

// handleAccountDetails handles account-specific endpoints
func (tms *TradierMockServer) handleAccountDetails(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, `{"error":"Invalid account number"}`, http.StatusBadRequest)
		return
	}

	accountNumber := pathParts[3]

	// Route to specific handlers based on the endpoint
	if len(pathParts) > 4 {
		switch pathParts[4] {
		case "balances":
			tms.handleAccountBalances(w, r, accountNumber)
		case "positions":
			tms.handleAccountPositions(w, r, accountNumber)
		case "orders":
			if r.Method == "POST" {
				tms.handlePlaceOrder(w, r, accountNumber)
			} else {
				tms.handleGetOrders(w, r, accountNumber)
			}
		case "history":
			tms.handleAccountHistory(w, r, accountNumber)
		default:
			http.Error(w, `{"error":"Endpoint not found"}`, http.StatusNotFound)
		}
	} else {
		tms.handleAccountBalances(w, r, accountNumber)
	}
}

// handleAccountBalances returns account balance information
func (tms *TradierMockServer) handleAccountBalances(w http.ResponseWriter, r *http.Request, accountNumber string) {
	tms.mu.RLock()
	account, exists := tms.accounts[accountNumber]
	tms.mu.RUnlock()

	if !exists {
		http.Error(w, `{"error":"Account not found"}`, http.StatusNotFound)
		return
	}

	balance := map[string]interface{}{
		"balances": map[string]interface{}{
			"account_number":         account.AccountNumber,
			"account_value":          account.AccountValue,
			"buying_power":           account.BuyingPower,
			"day_trade_buying_power": account.DayTradeBuyingPower,
			"cash":                   account.Cash,
			"unsettled_funds":        account.UnsettledFunds,
			"pending_orders":         account.PendingOrders,
			"open_positions":         account.OpenPositions,
			"last_updated":           account.LastUpdated.Format(time.RFC3339),
		},
	}
	json.NewEncoder(w).Encode(balance)
}

// handleAccountPositions returns current positions
func (tms *TradierMockServer) handleAccountPositions(w http.ResponseWriter, r *http.Request, accountNumber string) {
	tms.mu.RLock()
	positions, exists := tms.positions[accountNumber]
	tms.mu.RUnlock()

	if !exists {
		http.Error(w, `{"error":"Account not found"}`, http.StatusNotFound)
		return
	}

	response := map[string]interface{}{
		"positions": positions,
	}
	json.NewEncoder(w).Encode(response)
}

// handlePlaceOrder handles order placement
func (tms *TradierMockServer) handlePlaceOrder(w http.ResponseWriter, r *http.Request, accountNumber string) {
	// Parse order details from request body
	var orderRequest struct {
		Symbol     string  `json:"symbol"`
		Side       string  `json:"side"`
		Quantity   int     `json:"quantity"`
		Type       string  `json:"type"`
		Duration   string  `json:"duration"`
		Price      float64 `json:"price,omitempty"`
		StopPrice  float64 `json:"stop_price,omitempty"`
		OptionType string  `json:"option_type,omitempty"`
		Strike     float64 `json:"strike,omitempty"`
		Expiration string  `json:"expiration,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&orderRequest); err != nil {
		http.Error(w, `{"error":"Invalid order format"}`, http.StatusBadRequest)
		return
	}

	// Validate account exists
	tms.mu.RLock()
	account, exists := tms.accounts[accountNumber]
	tms.mu.RUnlock()

	if !exists {
		http.Error(w, `{"error":"Account not found"}`, http.StatusNotFound)
		return
	}

	// Simulate order rejection
	if rand.Float64() < tms.config.OrderRejectRate {
		response := map[string]interface{}{
			"order": map[string]interface{}{
				"status": "rejected",
				"reject_reason": "Insufficient buying power",
			},
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	// Create order
	orderID := fmt.Sprintf("ORD%d", tms.orderIDCounter)
	tms.orderIDCounter++

	order := &TradierOrder{
		ID:             orderID,
		AccountNumber:  accountNumber,
		Symbol:         strings.ToUpper(orderRequest.Symbol),
		Side:           orderRequest.Side,
		Quantity:       orderRequest.Quantity,
		Type:           orderRequest.Type,
		Duration:       orderRequest.Duration,
		Price:          orderRequest.Price,
		StopPrice:      orderRequest.StopPrice,
		Status:         "pending",
		CreatedAt:      time.Now(),
		Commission:     0.65, // Tradier's standard commission
		OptionType:     orderRequest.OptionType,
		Strike:         orderRequest.Strike,
		Expiration:     orderRequest.Expiration,
	}

	tms.mu.Lock()
	tms.orders[orderID] = order
	account.PendingOrders++
	tms.mu.Unlock()

	response := map[string]interface{}{
		"order": map[string]interface{}{
			"id":     orderID,
			"status": "pending",
		},
	}
	json.NewEncoder(w).Encode(response)
}

// handleGetOrders returns order history
func (tms *TradierMockServer) handleGetOrders(w http.ResponseWriter, r *http.Request, accountNumber string) {
	tms.mu.RLock()
	defer tms.mu.RUnlock()

	var accountOrders []*TradierOrder
	for _, order := range tms.orders {
		if order.AccountNumber == accountNumber {
			accountOrders = append(accountOrders, order)
		}
	}

	response := map[string]interface{}{
		"orders": accountOrders,
	}
	json.NewEncoder(w).Encode(response)
}

// handleAccountHistory returns account transaction history
func (tms *TradierMockServer) handleAccountHistory(w http.ResponseWriter, r *http.Request, accountNumber string) {
	// Return empty history for now
	response := map[string]interface{}{
		"history": []interface{}{},
	}
	json.NewEncoder(w).Encode(response)
}

// handleQuotes returns market quotes
func (tms *TradierMockServer) handleQuotes(w http.ResponseWriter, r *http.Request) {
	symbols := r.URL.Query().Get("symbols")
	if symbols == "" {
		http.Error(w, `{"error":"Missing symbols parameter"}`, http.StatusBadRequest)
		return
	}

	symbolList := strings.Split(symbols, ",")
	quotes := make([]TradierQuote, 0, len(symbolList))

	for _, symbol := range symbolList {
		symbol = strings.ToUpper(strings.TrimSpace(symbol))
		if stockData, exists := tms.marketData.GetStockPrice(symbol); exists {
			quote := TradierQuote{
				Symbol:        symbol,
				Last:          stockData.Price,
				Change:        stockData.Change,
				ChangePercent: stockData.ChangePercent,
				Volume:        stockData.Volume,
				Bid:           stockData.Price - 0.01,
				Ask:           stockData.Price + 0.01,
				BidSize:       100,
				AskSize:       100,
				High:          stockData.High,
				Low:           stockData.Low,
				Open:          stockData.Open,
				PrevClose:     stockData.Price - stockData.Change,
				UpdatedAt:     time.Now().UnixNano() / int64(time.Millisecond),
			}
			quotes = append(quotes, quote)
		}
	}

	response := map[string]interface{}{
		"quotes": quotes,
	}
	json.NewEncoder(w).Encode(response)
}

// handleOptionsChains returns options chain data
func (tms *TradierMockServer) handleOptionsChains(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		http.Error(w, `{"error":"Missing symbol parameter"}`, http.StatusBadRequest)
		return
	}

	symbol = strings.ToUpper(symbol)

	optionsData, exists := tms.marketData.GetOptionsChain(symbol)
	if !exists {
		http.Error(w, fmt.Sprintf(`{"error":"Options chain for %s not found"}`, symbol), http.StatusNotFound)
		return
	}

	// Convert to Tradier format (simplified)
	response := map[string]interface{}{
		"options": map[string]interface{}{
			"underlying": symbol,
			"expiration": optionsData.Expiry.Format("2006-01-02"),
			"calls":      optionsData.Calls,
			"puts":       optionsData.Puts,
		},
	}
	json.NewEncoder(w).Encode(response)
}

// handleMarketCalendar returns market calendar information
func (tms *TradierMockServer) handleMarketCalendar(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	isOpen := tms.marketData.IsMarketOpen(now)

	response := map[string]interface{}{
		"calendar": map[string]interface{}{
			"date":     now.Format("2006-01-02"),
			"status":   map[string]bool{"open": isOpen},
			"timezone": "America/New_York",
		},
	}
	json.NewEncoder(w).Encode(response)
}

// startOrderProcessing simulates order processing and fills
func (tms *TradierMockServer) startOrderProcessing() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		tms.mu.Lock()
		for _, order := range tms.orders {
			if order.Status == "pending" {
				// Simulate order processing delay
				if time.Since(order.CreatedAt) > tms.config.OrderFillDelay {
					// Fill the order at current market price
					if stockData, exists := tms.marketData.GetStockPrice(order.Symbol); exists {
						fillTime := time.Now()
						order.Status = "filled"
						order.FilledQuantity = order.Quantity
						order.AvgFillPrice = stockData.Price
						order.FilledAt = &fillTime

						// Update account balances
						if account, exists := tms.accounts[order.AccountNumber]; exists {
							account.PendingOrders--
							cost := float64(order.Quantity) * order.AvgFillPrice
							if order.Side == "buy" {
								account.Cash -= cost + order.Commission
							} else {
								account.Cash += cost - order.Commission
							}
							account.LastUpdated = time.Now()
						}
					}
				}
			}
		}
		tms.mu.Unlock()
	}
}

// startPositionUpdates simulates real-time position value updates
func (tms *TradierMockServer) startPositionUpdates() {
	ticker := time.NewTicker(tms.config.UpdateInterval)
	defer ticker.Stop()

	for range ticker.C {
		tms.mu.Lock()
		for _, positions := range tms.positions {
			for _, position := range positions {
				if stockData, exists := tms.marketData.GetStockPrice(position.Symbol); exists {
					position.CurrentPrice = stockData.Price
					position.MarketValue = float64(position.Quantity) * position.CurrentPrice
					position.PnL = position.MarketValue - (float64(position.Quantity) * position.AvgPrice)
					position.PnLPercent = (position.PnL / (float64(position.Quantity) * position.AvgPrice)) * 100
					position.LastUpdated = time.Now()
				}
			}
		}
		tms.mu.Unlock()
	}
}

// calculateLatency calculates realistic broker API latency with jitter
func (tms *TradierMockServer) calculateLatency() time.Duration {
	jitter := time.Duration(rand.Float64() * float64(tms.config.LatencyJitter))
	return tms.config.BaseLatency + jitter
}

// URL returns the mock server's URL
func (tms *TradierMockServer) URL() string {
	return tms.server.URL
}

// Close shuts down the mock server
func (tms *TradierMockServer) Close() {
	tms.server.Close()
}

// GetStats returns server statistics
func (tms *TradierMockServer) GetStats() *ServerStats {
	return tms.stats.GetStats()
}

// GetAccount returns account information
func (tms *TradierMockServer) GetAccount(accountNumber string) (*TradierAccount, bool) {
	tms.mu.RLock()
	defer tms.mu.RUnlock()
	account, exists := tms.accounts[accountNumber]
	return account, exists
}

// GetOrder returns order information
func (tms *TradierMockServer) GetOrder(orderID string) (*TradierOrder, bool) {
	tms.mu.RLock()
	defer tms.mu.RUnlock()
	order, exists := tms.orders[orderID]
	return order, exists
}

// GetPositions returns all positions for an account
func (tms *TradierMockServer) GetPositions(accountNumber string) ([]*TradierPosition, bool) {
	tms.mu.RLock()
	defer tms.mu.RUnlock()
	positions, exists := tms.positions[accountNumber]
	return positions, exists
}