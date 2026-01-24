package mocks

import (
	"context"
	"sync"
	"time"

	"github.com/options-bot/pkg/types"
)

// BrokerService defines the interface for broker operations that MockBrokerService implements
type BrokerService interface {
	SubmitOrder(ctx context.Context, order *Order) (*OrderResult, error)
	CancelOrder(ctx context.Context, orderID string) error
	GetOrderStatus(ctx context.Context, orderID string) (*OrderStatus, error)
	GetPositions(ctx context.Context) ([]*types.Position, error)
	GetAccountBalance(ctx context.Context) (*AccountBalance, error)
}

// Order represents a trade order
type Order struct {
	ID         string           `json:"id"`
	Symbol     string           `json:"symbol"`
	Side       types.TradeAction `json:"side"`
	Quantity   int              `json:"quantity"`
	OrderType  OrderType        `json:"order_type"`
	LimitPrice float64          `json:"limit_price,omitempty"`
	StopPrice  float64          `json:"stop_price,omitempty"`
	TimeInForce TimeInForce     `json:"time_in_force"`
	CreatedAt  time.Time        `json:"created_at"`
}

// OrderResult represents the result of submitting an order
type OrderResult struct {
	OrderID     string      `json:"order_id"`
	Status      OrderStatus `json:"status"`
	FilledPrice float64     `json:"filled_price,omitempty"`
	FilledQty   int         `json:"filled_qty"`
	Commission  float64     `json:"commission"`
	Timestamp   time.Time   `json:"timestamp"`
}

// OrderStatus represents the status of an order
type OrderStatus struct {
	OrderID     string    `json:"order_id"`
	Status      string    `json:"status"` // pending, filled, partial, cancelled, rejected
	FilledQty   int       `json:"filled_qty"`
	RemainingQty int      `json:"remaining_qty"`
	AvgPrice    float64   `json:"avg_price"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AccountBalance represents the account balance
type AccountBalance struct {
	Cash           float64   `json:"cash"`
	BuyingPower    float64   `json:"buying_power"`
	PortfolioValue float64   `json:"portfolio_value"`
	TotalEquity    float64   `json:"total_equity"`
	Timestamp      time.Time `json:"timestamp"`
}

// OrderType represents the type of order
type OrderType string

const (
	Market OrderType = "market"
	Limit  OrderType = "limit"
	Stop   OrderType = "stop"
	StopLimit OrderType = "stop_limit"
)

// TimeInForce represents order duration
type TimeInForce string

const (
	Day TimeInForce = "day"
	GTC TimeInForce = "gtc" // Good Till Cancelled
	IOC TimeInForce = "ioc" // Immediate or Cancel
	FOK TimeInForce = "fok" // Fill or Kill
)

// MockBrokerService implements BrokerService for testing
type MockBrokerService struct {
	mu sync.RWMutex

	// Configuration
	config *MockConfig

	// State
	orders         map[string]*Order
	orderResults   map[string]*OrderResult
	positions      []*types.Position
	accountBalance *AccountBalance

	// Testing infrastructure
	rateLimiter     *RateLimiter
	failureInjector *FailureInjector
	callStats       *CallStats

	// Simulation settings
	slippageBps     int     // Slippage in basis points
	commissionRate  float64 // Commission per trade
	fillProbability float64 // Probability that order fills immediately (0.0-1.0)
}

// MockBrokerServiceOption is a functional option for configuring MockBrokerService
type MockBrokerServiceOption func(*MockBrokerService)

// NewMockBrokerService creates a new mock broker service
func NewMockBrokerService(opts ...MockBrokerServiceOption) *MockBrokerService {
	m := &MockBrokerService{
		config:          DefaultMockConfig(),
		orders:          make(map[string]*Order),
		orderResults:    make(map[string]*OrderResult),
		positions:       make([]*types.Position, 0),
		accountBalance:  &AccountBalance{Cash: 100000, BuyingPower: 100000, TotalEquity: 100000, Timestamp: time.Now()},
		callStats:       NewCallStats(),
		slippageBps:     0,
		commissionRate:  0.0,
		fillProbability: 1.0, // Orders fill immediately by default
	}

	for _, opt := range opts {
		opt(m)
	}

	if m.config.RateLimitEnabled {
		m.rateLimiter = NewRateLimiter(m.config.RateLimitPerSecond, m.config.RateLimitBurst)
	}

	if m.config.FailureRate > 0 {
		m.failureInjector = NewFailureInjector(m.config.FailureRate, m.config.FailureError)
	}

	return m
}

// WithBrokerConfig sets the mock configuration
func WithBrokerConfig(config *MockConfig) MockBrokerServiceOption {
	return func(m *MockBrokerService) {
		m.config = config
	}
}

// WithSlippage sets the slippage in basis points
func WithSlippage(bps int) MockBrokerServiceOption {
	return func(m *MockBrokerService) {
		m.slippageBps = bps
	}
}

// WithCommission sets the commission rate per trade
func WithCommission(rate float64) MockBrokerServiceOption {
	return func(m *MockBrokerService) {
		m.commissionRate = rate
	}
}

// WithFillProbability sets the probability that orders fill immediately
func WithFillProbability(prob float64) MockBrokerServiceOption {
	return func(m *MockBrokerService) {
		m.fillProbability = prob
	}
}

// WithInitialBalance sets the initial account balance
func WithInitialBalance(balance *AccountBalance) MockBrokerServiceOption {
	return func(m *MockBrokerService) {
		m.accountBalance = balance
	}
}

// applyDelayAndCheck applies configured delay and checks for rate limits/failures
func (m *MockBrokerService) applyDelayAndCheck(ctx context.Context) error {
	if m.rateLimiter != nil && !m.rateLimiter.Allow() {
		return ErrRateLimited
	}

	if m.failureInjector != nil && m.failureInjector.ShouldFail() {
		return m.failureInjector.GetError()
	}

	if m.config.ResponseDelay > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(m.config.ResponseDelay):
		}
	}

	return nil
}

// SubmitOrder submits an order to the mock broker
func (m *MockBrokerService) SubmitOrder(ctx context.Context, order *Order) (*OrderResult, error) {
	m.callStats.Record("SubmitOrder", order)

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Generate order ID if not set
	if order.ID == "" {
		order.ID = generateOrderID()
	}
	order.CreatedAt = time.Now()

	// Store the order
	m.orders[order.ID] = order

	// Calculate filled price with slippage
	filledPrice := order.LimitPrice
	if order.OrderType == Market || filledPrice == 0 {
		filledPrice = 100.0 // Default market price
	}
	if m.slippageBps > 0 {
		slippageMultiplier := 1.0 + float64(m.slippageBps)/10000.0
		if order.Side == types.Buy {
			filledPrice *= slippageMultiplier
		} else {
			filledPrice /= slippageMultiplier
		}
	}

	// Calculate commission
	commission := float64(order.Quantity) * filledPrice * m.commissionRate

	result := &OrderResult{
		OrderID:     order.ID,
		Status:      OrderStatus{Status: "filled"},
		FilledPrice: filledPrice,
		FilledQty:   order.Quantity,
		Commission:  commission,
		Timestamp:   time.Now(),
	}

	m.orderResults[order.ID] = result

	return result, nil
}

// CancelOrder cancels an existing order
func (m *MockBrokerService) CancelOrder(ctx context.Context, orderID string) error {
	m.callStats.Record("CancelOrder", orderID)

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.orders[orderID]; !ok {
		return ErrOrderNotFound
	}

	// Update order result to cancelled
	if result, ok := m.orderResults[orderID]; ok {
		result.Status = OrderStatus{Status: "cancelled"}
	}

	return nil
}

// ErrOrderNotFound is returned when an order is not found
var ErrOrderNotFound = ErrInjectedFailure

// GetOrderStatus retrieves the status of an order
func (m *MockBrokerService) GetOrderStatus(ctx context.Context, orderID string) (*OrderStatus, error) {
	m.callStats.Record("GetOrderStatus", orderID)

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	order, ok := m.orders[orderID]
	if !ok {
		return nil, ErrOrderNotFound
	}

	result := m.orderResults[orderID]
	status := "pending"
	var filledQty int
	var avgPrice float64

	if result != nil {
		status = result.Status.Status
		filledQty = result.FilledQty
		avgPrice = result.FilledPrice
	}

	return &OrderStatus{
		OrderID:      orderID,
		Status:       status,
		FilledQty:    filledQty,
		RemainingQty: order.Quantity - filledQty,
		AvgPrice:     avgPrice,
		UpdatedAt:    time.Now(),
	}, nil
}

// GetPositions retrieves all current positions
func (m *MockBrokerService) GetPositions(ctx context.Context) ([]*types.Position, error) {
	m.callStats.Record("GetPositions")

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.positions, nil
}

// GetAccountBalance retrieves the current account balance
func (m *MockBrokerService) GetAccountBalance(ctx context.Context) (*AccountBalance, error) {
	m.callStats.Record("GetAccountBalance")

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.accountBalance, nil
}

// SetPositions sets the mock positions
func (m *MockBrokerService) SetPositions(positions []*types.Position) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.positions = positions
}

// SetAccountBalance sets the mock account balance
func (m *MockBrokerService) SetAccountBalance(balance *AccountBalance) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.accountBalance = balance
}

// GetCallStats returns the call statistics
func (m *MockBrokerService) GetCallStats() *CallStats {
	return m.callStats
}

// Reset resets the mock to its initial state
func (m *MockBrokerService) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.orders = make(map[string]*Order)
	m.orderResults = make(map[string]*OrderResult)
	m.positions = make([]*types.Position, 0)
	m.accountBalance = &AccountBalance{Cash: 100000, BuyingPower: 100000, TotalEquity: 100000, Timestamp: time.Now()}

	if m.callStats != nil {
		m.callStats.Reset()
	}
	if m.failureInjector != nil {
		m.failureInjector.Reset()
	}
	if m.rateLimiter != nil {
		m.rateLimiter.Reset()
	}
}

// SetFailureInjector sets a custom failure injector
func (m *MockBrokerService) SetFailureInjector(injector *FailureInjector) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failureInjector = injector
}

var orderIDCounter int
var orderIDMu sync.Mutex

func generateOrderID() string {
	orderIDMu.Lock()
	defer orderIDMu.Unlock()
	orderIDCounter++
	return "ORD-" + time.Now().Format("20060102") + "-" + string(rune('0'+orderIDCounter%10))
}
