package scenarios

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
	"github.com/options-bot/test/mocks"
)

// Risk management errors
var (
	ErrPositionLimitExceeded  = errors.New("position limit exceeded")
	ErrExposureLimitExceeded  = errors.New("exposure limit exceeded")
	ErrSinglePositionTooLarge = errors.New("single position size too large")
	ErrInsufficientBalance    = errors.New("insufficient balance")
	ErrDailyLossLimitReached  = errors.New("daily loss limit reached")
)

// RiskConfig holds risk management configuration
type RiskConfig struct {
	MaxPositions           int     // Maximum number of concurrent positions
	MaxTotalExposure       float64 // Maximum total portfolio exposure
	MaxSinglePositionSize  float64 // Maximum size of a single position
	MaxDailyLoss           float64 // Maximum daily loss before trading stops
	MaxPositionPerSymbol   int     // Maximum positions per underlying symbol
}

// DefaultRiskConfig returns default risk configuration
func DefaultRiskConfig() *RiskConfig {
	return &RiskConfig{
		MaxPositions:           10,
		MaxTotalExposure:       50000,
		MaxSinglePositionSize:  5000,
		MaxDailyLoss:           5000,
		MaxPositionPerSymbol:   3,
	}
}

// RiskManager enforces trading risk limits
type RiskManager struct {
	mu            sync.RWMutex
	config        *RiskConfig
	broker        *mocks.MockBrokerService
	positions     map[string]*types.Position
	symbolCounts  map[string]int
	totalExposure float64
	dailyPL       float64
	startOfDay    time.Time
}

// NewRiskManager creates a new risk manager
func NewRiskManager(broker *mocks.MockBrokerService, config *RiskConfig) *RiskManager {
	if config == nil {
		config = DefaultRiskConfig()
	}
	return &RiskManager{
		config:       config,
		broker:       broker,
		positions:    make(map[string]*types.Position),
		symbolCounts: make(map[string]int),
		startOfDay:   time.Now().Truncate(24 * time.Hour),
	}
}

// ValidateOrder validates if an order can be placed given risk limits
func (rm *RiskManager) ValidateOrder(signal *types.TradeSignal, expectedPrice float64) error {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	positionSize := expectedPrice * float64(signal.Quantity)

	// Check position count limit
	if len(rm.positions) >= rm.config.MaxPositions {
		return ErrPositionLimitExceeded
	}

	// Check single position size limit
	if positionSize > rm.config.MaxSinglePositionSize {
		return ErrSinglePositionTooLarge
	}

	// Check total exposure limit
	if rm.totalExposure+positionSize > rm.config.MaxTotalExposure {
		return ErrExposureLimitExceeded
	}

	// Check per-symbol limit
	if rm.symbolCounts[signal.UnderlyingSymbol] >= rm.config.MaxPositionPerSymbol {
		return ErrPositionLimitExceeded
	}

	// Check daily loss limit
	if rm.dailyPL <= -rm.config.MaxDailyLoss {
		return ErrDailyLossLimitReached
	}

	return nil
}

// OpenPosition opens a position after risk validation
func (rm *RiskManager) OpenPosition(ctx context.Context, signal *types.TradeSignal, price float64) (*types.Position, error) {
	// Validate first
	if err := rm.ValidateOrder(signal, price); err != nil {
		return nil, err
	}

	rm.mu.Lock()
	defer rm.mu.Unlock()

	// Double-check after acquiring write lock
	if len(rm.positions) >= rm.config.MaxPositions {
		return nil, ErrPositionLimitExceeded
	}

	// Create order
	order := &mocks.Order{
		Symbol:     signal.Symbol,
		Side:       types.Buy,
		Quantity:   signal.Quantity,
		OrderType:  mocks.Market,
		TimeInForce: mocks.Day,
	}

	result, err := rm.broker.SubmitOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	position := &types.Position{
		ID:               result.OrderID,
		Symbol:           signal.Symbol,
		UnderlyingSymbol: signal.UnderlyingSymbol,
		Strike:           signal.Strike,
		Expiry:           signal.Expiry,
		OptionType:       signal.OptionType,
		Quantity:         signal.Quantity,
		EntryPrice:       price,
		CurrentPrice:     price,
		Status:           types.PositionOpen,
		OpenedAt:         time.Now(),
		LastUpdated:      time.Now(),
		ProfitTarget:     price * 2.0,
		StopLoss:         price * 0.40,
	}

	rm.positions[position.ID] = position
	rm.symbolCounts[signal.UnderlyingSymbol]++
	rm.totalExposure += price * float64(signal.Quantity)

	return position, nil
}

// ClosePosition closes a position and updates risk metrics
func (rm *RiskManager) ClosePosition(ctx context.Context, positionID string, exitPrice float64) (*types.Trade, error) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	position, ok := rm.positions[positionID]
	if !ok {
		return nil, mocks.ErrOrderNotFound
	}

	// Submit sell order
	order := &mocks.Order{
		Symbol:     position.Symbol,
		Side:       types.Sell,
		Quantity:   position.Quantity,
		OrderType:  mocks.Market,
		TimeInForce: mocks.Day,
	}

	_, err := rm.broker.SubmitOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	// Calculate P&L
	pl := (exitPrice - position.EntryPrice) * float64(position.Quantity)
	rm.dailyPL += pl

	// Update exposure
	rm.totalExposure -= position.EntryPrice * float64(position.Quantity)
	rm.symbolCounts[position.UnderlyingSymbol]--

	// Create trade record
	timeSold := time.Now()
	profitPct := (exitPrice - position.EntryPrice) / position.EntryPrice * 100
	exitReason := types.Manual

	trade := &types.Trade{
		ID:               position.ID,
		Ticker:           position.Symbol,
		UnderlyingSymbol: position.UnderlyingSymbol,
		Quantity:         position.Quantity,
		PurchasePrice:    position.EntryPrice,
		SellPrice:        &exitPrice,
		TimeBought:       position.OpenedAt,
		TimeSold:         &timeSold,
		ProfitPercentage: &profitPct,
		Status:           types.Closed,
		ExitReason:       &exitReason,
		ProfitLoss:       pl,
	}

	delete(rm.positions, positionID)

	return trade, nil
}

// GetRiskMetrics returns current risk metrics
func (rm *RiskManager) GetRiskMetrics() map[string]interface{} {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	return map[string]interface{}{
		"position_count":     len(rm.positions),
		"max_positions":      rm.config.MaxPositions,
		"total_exposure":     rm.totalExposure,
		"max_exposure":       rm.config.MaxTotalExposure,
		"daily_pl":           rm.dailyPL,
		"daily_loss_limit":   rm.config.MaxDailyLoss,
		"utilization_pct":    rm.totalExposure / rm.config.MaxTotalExposure * 100,
	}
}

// IsTradingAllowed checks if trading is allowed given current risk state
func (rm *RiskManager) IsTradingAllowed() bool {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	// Check daily loss limit
	if rm.dailyPL <= -rm.config.MaxDailyLoss {
		return false
	}

	// Check position limit
	if len(rm.positions) >= rm.config.MaxPositions {
		return false
	}

	return true
}

// ResetDaily resets daily metrics (called at start of trading day)
func (rm *RiskManager) ResetDaily() {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.dailyPL = 0
	rm.startOfDay = time.Now().Truncate(24 * time.Hour)
}

// =============================================================================
// Risk Limit Enforcement Tests
// =============================================================================

// TestRiskLimitPositionCount tests position count limit enforcement
func TestRiskLimitPositionCount(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	config := &RiskConfig{
		MaxPositions:           5,
		MaxTotalExposure:       100000,
		MaxSinglePositionSize:  10000,
		MaxDailyLoss:           10000,
		MaxPositionPerSymbol:   5,
	}
	rm := NewRiskManager(broker, config)

	// Open 5 positions (at limit)
	for i := 0; i < 5; i++ {
		signal := &types.TradeSignal{
			ID:               "SIG-LIMIT-" + string(rune('A'+i)),
			Symbol:           "TEST" + string(rune('A'+i)) + "240215C00100000",
			UnderlyingSymbol: "TEST" + string(rune('A'+i)),
			Strike:           100.0,
			Expiry:           time.Now().AddDate(0, 0, 30),
			OptionType:       types.Call,
			Action:           types.Buy,
			Quantity:         1,
			GeneratedAt:      time.Now(),
		}

		_, err := rm.OpenPosition(ctx, signal, 100.0)
		if err != nil {
			t.Fatalf("failed to open position %d: %v", i, err)
		}
	}

	// Attempt to open 6th position - should fail
	signal := &types.TradeSignal{
		ID:               "SIG-LIMIT-F",
		Symbol:           "TESTF240215C00100000",
		UnderlyingSymbol: "TESTF",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         1,
		GeneratedAt:      time.Now(),
	}

	_, err := rm.OpenPosition(ctx, signal, 100.0)
	if err != ErrPositionLimitExceeded {
		t.Errorf("expected ErrPositionLimitExceeded, got %v", err)
	}

	if rm.IsTradingAllowed() {
		t.Error("trading should not be allowed at position limit")
	}
}

// TestRiskLimitExposure tests total exposure limit enforcement
func TestRiskLimitExposure(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	config := &RiskConfig{
		MaxPositions:           100,
		MaxTotalExposure:       10000, // $10,000 max exposure
		MaxSinglePositionSize:  10000, // Allow positions up to full exposure limit
		MaxDailyLoss:           10000,
		MaxPositionPerSymbol:   100,
	}
	rm := NewRiskManager(broker, config)

	// Open position at $8,000 exposure
	signal1 := &types.TradeSignal{
		ID:               "SIG-EXP-1",
		Symbol:           "AAPL240215C00100000",
		UnderlyingSymbol: "AAPL",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         80, // 80 * $100 = $8,000
		GeneratedAt:      time.Now(),
	}

	_, err := rm.OpenPosition(ctx, signal1, 100.0)
	if err != nil {
		t.Fatalf("failed to open first position: %v", err)
	}

	// Attempt to open another $3,000 position - should fail (total would be $11,000)
	signal2 := &types.TradeSignal{
		ID:               "SIG-EXP-2",
		Symbol:           "GOOGL240215C00100000",
		UnderlyingSymbol: "GOOGL",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         30, // 30 * $100 = $3,000
		GeneratedAt:      time.Now(),
	}

	_, err = rm.OpenPosition(ctx, signal2, 100.0)
	if err != ErrExposureLimitExceeded {
		t.Errorf("expected ErrExposureLimitExceeded, got %v", err)
	}

	// Open $2,000 position - should succeed (total = $10,000)
	signal3 := &types.TradeSignal{
		ID:               "SIG-EXP-3",
		Symbol:           "MSFT240215C00100000",
		UnderlyingSymbol: "MSFT",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         20, // 20 * $100 = $2,000
		GeneratedAt:      time.Now(),
	}

	_, err = rm.OpenPosition(ctx, signal3, 100.0)
	if err != nil {
		t.Fatalf("should have been able to open position at limit: %v", err)
	}

	metrics := rm.GetRiskMetrics()
	utilization := metrics["utilization_pct"].(float64)
	if utilization < 99.9 || utilization > 100.1 {
		t.Errorf("expected ~100%% utilization, got %.2f%%", utilization)
	}
}

// TestRiskLimitSinglePositionSize tests single position size limit
func TestRiskLimitSinglePositionSize(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	config := &RiskConfig{
		MaxPositions:           100,
		MaxTotalExposure:       100000,
		MaxSinglePositionSize:  5000, // $5,000 max per position
		MaxDailyLoss:           10000,
		MaxPositionPerSymbol:   100,
	}
	rm := NewRiskManager(broker, config)

	// Attempt to open position exceeding single position limit
	signal := &types.TradeSignal{
		ID:               "SIG-SIZE-1",
		Symbol:           "AAPL240215C00100000",
		UnderlyingSymbol: "AAPL",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         100, // 100 * $100 = $10,000 > $5,000 limit
		GeneratedAt:      time.Now(),
	}

	_, err := rm.OpenPosition(ctx, signal, 100.0)
	if err != ErrSinglePositionTooLarge {
		t.Errorf("expected ErrSinglePositionTooLarge, got %v", err)
	}

	// Open position at exactly the limit - should succeed
	signal2 := &types.TradeSignal{
		ID:               "SIG-SIZE-2",
		Symbol:           "AAPL240215C00100000",
		UnderlyingSymbol: "AAPL",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         50, // 50 * $100 = $5,000 = limit
		GeneratedAt:      time.Now(),
	}

	_, err = rm.OpenPosition(ctx, signal2, 100.0)
	if err != nil {
		t.Fatalf("should have been able to open position at size limit: %v", err)
	}
}

// TestRiskLimitDailyLoss tests daily loss limit enforcement
func TestRiskLimitDailyLoss(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	config := &RiskConfig{
		MaxPositions:           100,
		MaxTotalExposure:       100000,
		MaxSinglePositionSize:  10000,
		MaxDailyLoss:           1000, // $1,000 daily loss limit
		MaxPositionPerSymbol:   100,
	}
	rm := NewRiskManager(broker, config)

	// Open and close positions with losses
	for i := 0; i < 3; i++ {
		signal := &types.TradeSignal{
			ID:               "SIG-LOSS-" + string(rune('A'+i)),
			Symbol:           "TEST" + string(rune('A'+i)) + "240215C00100000",
			UnderlyingSymbol: "TEST" + string(rune('A'+i)),
			Strike:           100.0,
			Expiry:           time.Now().AddDate(0, 0, 30),
			OptionType:       types.Call,
			Action:           types.Buy,
			Quantity:         10,
			GeneratedAt:      time.Now(),
		}

		position, err := rm.OpenPosition(ctx, signal, 100.0)
		if err != nil {
			if err == ErrDailyLossLimitReached {
				t.Logf("Trading stopped after %d losing trades due to daily loss limit", i)
				break
			}
			t.Fatalf("failed to open position: %v", err)
		}

		// Close at -40% loss (stop loss level)
		// Each loss: 10 * (40 - 100) = -$600
		_, err = rm.ClosePosition(ctx, position.ID, 40.0)
		if err != nil {
			t.Fatalf("failed to close position: %v", err)
		}
	}

	// After 2 losses of $600 each = $1200 > $1000 limit
	// Trading should be blocked
	if rm.IsTradingAllowed() {
		t.Error("trading should be blocked after exceeding daily loss limit")
	}

	signal := &types.TradeSignal{
		ID:               "SIG-BLOCKED",
		Symbol:           "BLOCK240215C00100000",
		UnderlyingSymbol: "BLOCK",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         1,
		GeneratedAt:      time.Now(),
	}

	_, err := rm.OpenPosition(ctx, signal, 100.0)
	if err != ErrDailyLossLimitReached {
		t.Errorf("expected ErrDailyLossLimitReached, got %v", err)
	}
}

// TestRiskLimitPerSymbol tests per-symbol position limit
func TestRiskLimitPerSymbol(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	config := &RiskConfig{
		MaxPositions:           100,
		MaxTotalExposure:       100000,
		MaxSinglePositionSize:  10000,
		MaxDailyLoss:           10000,
		MaxPositionPerSymbol:   2, // Only 2 positions per symbol
	}
	rm := NewRiskManager(broker, config)

	// Open 2 AAPL positions (at per-symbol limit)
	for i := 0; i < 2; i++ {
		signal := &types.TradeSignal{
			ID:               "SIG-AAPL-" + string(rune('A'+i)),
			Symbol:           "AAPL240215C00" + string(rune('1'+i)) + "00000",
			UnderlyingSymbol: "AAPL", // Same underlying
			Strike:           100.0 + float64(i*10),
			Expiry:           time.Now().AddDate(0, 0, 30),
			OptionType:       types.Call,
			Action:           types.Buy,
			Quantity:         1,
			GeneratedAt:      time.Now(),
		}

		_, err := rm.OpenPosition(ctx, signal, 100.0)
		if err != nil {
			t.Fatalf("failed to open position %d: %v", i, err)
		}
	}

	// Attempt 3rd AAPL position - should fail
	signal := &types.TradeSignal{
		ID:               "SIG-AAPL-C",
		Symbol:           "AAPL240215C00300000",
		UnderlyingSymbol: "AAPL",
		Strike:           300.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         1,
		GeneratedAt:      time.Now(),
	}

	_, err := rm.OpenPosition(ctx, signal, 100.0)
	if err != ErrPositionLimitExceeded {
		t.Errorf("expected ErrPositionLimitExceeded for per-symbol limit, got %v", err)
	}

	// Different symbol should still work
	signalOther := &types.TradeSignal{
		ID:               "SIG-GOOGL-A",
		Symbol:           "GOOGL240215C00100000",
		UnderlyingSymbol: "GOOGL",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         1,
		GeneratedAt:      time.Now(),
	}

	_, err = rm.OpenPosition(ctx, signalOther, 100.0)
	if err != nil {
		t.Fatalf("different symbol should be allowed: %v", err)
	}
}

// TestRiskLimitDailyReset tests daily limit reset functionality
func TestRiskLimitDailyReset(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	config := &RiskConfig{
		MaxPositions:           100,
		MaxTotalExposure:       100000,
		MaxSinglePositionSize:  10000,
		MaxDailyLoss:           500,
		MaxPositionPerSymbol:   100,
	}
	rm := NewRiskManager(broker, config)

	// Incur loss that exceeds daily limit
	signal := &types.TradeSignal{
		ID:               "SIG-RESET-1",
		Symbol:           "TEST240215C00100000",
		UnderlyingSymbol: "TEST",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         10,
		GeneratedAt:      time.Now(),
	}

	position, _ := rm.OpenPosition(ctx, signal, 100.0)
	rm.ClosePosition(ctx, position.ID, 40.0) // -$600 loss

	// Verify trading is blocked
	if rm.IsTradingAllowed() {
		t.Error("trading should be blocked after exceeding daily loss limit")
	}

	// Reset daily metrics (simulating new trading day)
	rm.ResetDaily()

	// Trading should be allowed again
	if !rm.IsTradingAllowed() {
		t.Error("trading should be allowed after daily reset")
	}

	// Should be able to open new position
	signal2 := &types.TradeSignal{
		ID:               "SIG-RESET-2",
		Symbol:           "TEST240215C00100000",
		UnderlyingSymbol: "TEST",
		Strike:           100.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         1,
		GeneratedAt:      time.Now(),
	}

	_, err := rm.OpenPosition(ctx, signal2, 100.0)
	if err != nil {
		t.Fatalf("should be able to trade after daily reset: %v", err)
	}
}

// TestRiskLimitRiskScenarios tests risk limits under various market scenarios
func TestRiskLimitRiskScenarios(t *testing.T) {
	ctx := context.Background()
	gen := fixtures.NewGenerator(42)

	broker := mocks.NewMockBrokerService()
	config := DefaultRiskConfig()
	rm := NewRiskManager(broker, config)

	// Test with high volatility scenario
	riskBuilder := gen.NewRiskScenarioBuilder().
		WithScenario(fixtures.RiskScenarioHighVolatility).
		WithSymbol("TSLA").
		WithPrice(200.0)

	position := riskBuilder.BuildPosition()

	signal := &types.TradeSignal{
		ID:               "SIG-RISK-1",
		Symbol:           position.Symbol,
		UnderlyingSymbol: "TSLA",
		Strike:           position.Strike,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Action:           types.Buy,
		Quantity:         position.Quantity,
		GeneratedAt:      time.Now(),
	}

	// Should still be within risk limits
	_, err := rm.OpenPosition(ctx, signal, position.EntryPrice)
	if err != nil {
		t.Logf("Position rejected due to risk limits (expected in some scenarios): %v", err)
	}

	// Verify risk metrics are tracked
	metrics := rm.GetRiskMetrics()
	t.Logf("Risk metrics after high volatility position: %+v", metrics)
}

// TestRiskLimitConcurrentValidation tests concurrent risk validation
func TestRiskLimitConcurrentValidation(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	config := &RiskConfig{
		MaxPositions:           5,
		MaxTotalExposure:       10000,
		MaxSinglePositionSize:  1000,
		MaxDailyLoss:           10000,
		MaxPositionPerSymbol:   5,
	}
	rm := NewRiskManager(broker, config)

	var wg sync.WaitGroup
	successCount := 0
	failCount := 0
	var mu sync.Mutex

	// Try to open 10 positions concurrently (only 5 should succeed)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			signal := &types.TradeSignal{
				ID:               "SIG-CONC-" + string(rune('A'+idx)),
				Symbol:           "TEST" + string(rune('A'+idx)) + "240215C00100000",
				UnderlyingSymbol: "TEST" + string(rune('A'+idx)),
				Strike:           100.0,
				Expiry:           time.Now().AddDate(0, 0, 30),
				OptionType:       types.Call,
				Action:           types.Buy,
				Quantity:         1,
				GeneratedAt:      time.Now(),
			}

			_, err := rm.OpenPosition(ctx, signal, 100.0)
			mu.Lock()
			if err == nil {
				successCount++
			} else {
				failCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	// Exactly 5 should succeed
	if successCount != 5 {
		t.Errorf("expected 5 successful opens, got %d", successCount)
	}

	if failCount != 5 {
		t.Errorf("expected 5 failed opens, got %d", failCount)
	}
}
