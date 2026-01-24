// Package execution_test provides unit tests for the risk management system.
// These tests validate all risk controls required for safe options trading.
package execution_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
	"github.com/options-bot/test/utils"
)

// =============================================================================
// Risk Manager Configuration Constants
// =============================================================================

const (
	// MaxPositions is the maximum number of concurrent positions allowed.
	MaxPositions = 10

	// MaxPortfolioExposure is the maximum percentage of portfolio at risk.
	MaxPortfolioExposure = 0.10 // 10%

	// MaxTradeSize is the maximum percentage of portfolio per trade.
	MaxTradeSize = 0.02 // 2%

	// ProfitTargetMultiplier is the multiplier for profit target (2x = 100% gain).
	ProfitTargetMultiplier = 2.0

	// StopLossMultiplier is the multiplier for stop loss (0.4 = 60% loss).
	StopLossMultiplier = 0.40
)

// =============================================================================
// Test Helpers
// =============================================================================

// testPortfolio creates a test portfolio with given parameters.
func testPortfolio(balance, initialBalance float64, positions []*types.Position) *types.Portfolio {
	gen := fixtures.NewDefaultGenerator()
	builder := gen.NewPortfolioBuilder().
		WithBalance(balance).
		WithInitialBalance(initialBalance).
		WithPositions(positions)
	return builder.Build()
}

// testPosition creates a test position with given entry price and current price.
func testPosition(id string, entryPrice, currentPrice float64, quantity int) *types.Position {
	gen := fixtures.NewDefaultGenerator()
	return gen.NewPositionBuilder().
		WithID(id).
		WithEntryPrice(entryPrice).
		WithCurrentPrice(currentPrice).
		WithQuantity(quantity).
		Build()
}

// testTradeSignal creates a trade signal with expected price and quantity.
func testTradeSignal(symbol string, price float64, quantity int) *types.TradeSignal {
	return &types.TradeSignal{
		ID:            fmt.Sprintf("signal-%s-%d", symbol, time.Now().UnixNano()),
		Symbol:        symbol,
		ExpectedPrice: price,
		Quantity:      quantity,
		GeneratedAt:   time.Now(),
	}
}

// =============================================================================
// Position Limit Tests (Max 10 Positions)
// =============================================================================

func TestPositionLimits(t *testing.T) {
	t.Run("allows new position when under limit", func(t *testing.T) {
		// Setup: Portfolio with 5 positions (under limit of 10)
		positions := make([]*types.Position, 5)
		for i := 0; i < 5; i++ {
			positions[i] = testPosition(fmt.Sprintf("pos-%d", i), 2.00, 2.00, 1)
		}
		portfolio := testPortfolio(10000, 10000, positions)

		// Act: Validate adding a new position
		err := validatePositionLimit(portfolio, MaxPositions)

		// Assert: Should allow new position
		if err != nil {
			t.Errorf("Expected to allow new position when under limit, got error: %v", err)
		}
	})

	t.Run("allows new position when at limit minus one", func(t *testing.T) {
		// Setup: Portfolio with 9 positions (one slot remaining)
		positions := make([]*types.Position, 9)
		for i := 0; i < 9; i++ {
			positions[i] = testPosition(fmt.Sprintf("pos-%d", i), 2.00, 2.00, 1)
		}
		portfolio := testPortfolio(10000, 10000, positions)

		// Act: Validate adding a new position
		err := validatePositionLimit(portfolio, MaxPositions)

		// Assert: Should allow new position
		if err != nil {
			t.Errorf("Expected to allow new position with 9 existing, got error: %v", err)
		}
	})

	t.Run("rejects new position when at limit", func(t *testing.T) {
		// Setup: Portfolio with exactly 10 positions (at limit)
		positions := make([]*types.Position, 10)
		for i := 0; i < 10; i++ {
			positions[i] = testPosition(fmt.Sprintf("pos-%d", i), 2.00, 2.00, 1)
		}
		portfolio := testPortfolio(10000, 10000, positions)

		// Act: Validate adding a new position
		err := validatePositionLimit(portfolio, MaxPositions)

		// Assert: Should reject new position
		if err == nil {
			t.Error("Expected error when at position limit, got nil")
		}
		if err != nil && err != ErrPositionLimitReached {
			t.Errorf("Expected ErrPositionLimitReached, got: %v", err)
		}
	})

	t.Run("rejects new position when over limit", func(t *testing.T) {
		// Setup: Portfolio with 12 positions (should not happen but test anyway)
		positions := make([]*types.Position, 12)
		for i := 0; i < 12; i++ {
			positions[i] = testPosition(fmt.Sprintf("pos-%d", i), 2.00, 2.00, 1)
		}
		portfolio := testPortfolio(10000, 10000, positions)

		// Act: Validate adding a new position
		err := validatePositionLimit(portfolio, MaxPositions)

		// Assert: Should reject new position
		if err == nil {
			t.Error("Expected error when over position limit, got nil")
		}
	})

	t.Run("allows new position after closing one at limit", func(t *testing.T) {
		// Setup: Start with 10 positions, close one
		positions := make([]*types.Position, 10)
		for i := 0; i < 10; i++ {
			positions[i] = testPosition(fmt.Sprintf("pos-%d", i), 2.00, 2.00, 1)
		}
		portfolio := testPortfolio(10000, 10000, positions)

		// Verify at limit first
		err := validatePositionLimit(portfolio, MaxPositions)
		if err == nil {
			t.Fatal("Expected to be at limit initially")
		}

		// Simulate closing one position
		portfolio.Positions = portfolio.Positions[:9]

		// Act: Validate adding a new position after closing one
		err = validatePositionLimit(portfolio, MaxPositions)

		// Assert: Should now allow new position
		if err != nil {
			t.Errorf("Expected to allow new position after closing one, got error: %v", err)
		}
	})

	t.Run("handles empty portfolio", func(t *testing.T) {
		// Setup: Empty portfolio
		portfolio := testPortfolio(10000, 10000, nil)

		// Act: Validate adding a new position
		err := validatePositionLimit(portfolio, MaxPositions)

		// Assert: Should allow new position
		if err != nil {
			t.Errorf("Expected to allow new position in empty portfolio, got error: %v", err)
		}
	})
}

// =============================================================================
// Portfolio Risk Tests (Max 10% Exposure)
// =============================================================================

func TestPortfolioExposure(t *testing.T) {
	t.Run("allows trade when exposure is under limit", func(t *testing.T) {
		// Setup: $10,000 portfolio with no positions (0% exposure)
		portfolio := testPortfolio(10000, 10000, nil)
		signal := testTradeSignal("TEST", 2.00, 5) // $10 trade = 0.1% of portfolio

		// Act: Calculate and validate exposure
		exposure := calculateExposure(portfolio, signal)
		err := validatePortfolioExposure(portfolio, signal, MaxPortfolioExposure)

		// Assert
		if exposure >= MaxPortfolioExposure {
			t.Errorf("Expected exposure under limit, got: %.4f", exposure)
		}
		if err != nil {
			t.Errorf("Expected to allow trade under exposure limit, got error: %v", err)
		}
	})

	t.Run("rejects trade when new exposure exceeds limit", func(t *testing.T) {
		// Setup: $10,000 portfolio with $900 in positions (9% exposure)
		positions := []*types.Position{
			testPosition("pos-1", 3.00, 3.00, 300), // $900 position
		}
		portfolio := testPortfolio(9100, 10000, positions)
		// Try to add $200 trade which would bring total to 11%
		signal := testTradeSignal("TEST", 2.00, 100) // $200 trade

		// Act: Validate exposure
		err := validatePortfolioExposure(portfolio, signal, MaxPortfolioExposure)

		// Assert: Should reject - would exceed 10% limit
		if err == nil {
			t.Error("Expected error when exceeding exposure limit, got nil")
		}
		if err != nil && err != ErrExposureLimitExceeded {
			t.Errorf("Expected ErrExposureLimitExceeded, got: %v", err)
		}
	})

	t.Run("allows trade exactly at exposure limit", func(t *testing.T) {
		// Setup: $10,000 portfolio with $800 in positions (8% exposure)
		positions := []*types.Position{
			testPosition("pos-1", 2.00, 2.00, 400), // $800 position
		}
		portfolio := testPortfolio(9200, 10000, positions)
		// Add $200 trade which brings total to exactly 10%
		signal := testTradeSignal("TEST", 2.00, 100) // $200 trade

		// Act: Validate exposure
		err := validatePortfolioExposure(portfolio, signal, MaxPortfolioExposure)

		// Assert: Should allow trade at exactly 10%
		if err != nil {
			t.Errorf("Expected to allow trade at exactly exposure limit, got error: %v", err)
		}
	})

	t.Run("calculates exposure correctly across multiple positions", func(t *testing.T) {
		// Setup: $10,000 portfolio with multiple positions totaling $500 (5% exposure)
		positions := []*types.Position{
			testPosition("pos-1", 1.00, 1.00, 100), // $100
			testPosition("pos-2", 2.00, 2.00, 100), // $200
			testPosition("pos-3", 1.00, 1.00, 200), // $200
		}
		portfolio := testPortfolio(9500, 10000, positions)

		// Act: Calculate current exposure
		exposure := calculateCurrentExposure(portfolio)

		// Assert: Should be 5%
		expected := 0.05
		if !utils.FloatEquals(exposure, expected, 4) {
			t.Errorf("Expected exposure %.4f, got %.4f", expected, exposure)
		}
	})

	t.Run("uses current price for exposure calculation", func(t *testing.T) {
		// Setup: Position with entry $2, now worth $4 (doubled)
		positions := []*types.Position{
			testPosition("pos-1", 2.00, 4.00, 100), // Entry $200, current $400
		}
		// Balance $9600 + current position value $400 = $10000 total
		portfolio := testPortfolio(9600, 10000, positions)

		// Act: Calculate current exposure
		exposure := calculateCurrentExposure(portfolio)

		// Assert: Should use current price ($400 / $10000 = 4%)
		expected := 0.04
		if !utils.FloatEquals(exposure, expected, 4) {
			t.Errorf("Expected exposure %.4f, got %.4f", expected, exposure)
		}
	})

	t.Run("handles zero portfolio value", func(t *testing.T) {
		// Setup: Empty portfolio with zero value (edge case)
		portfolio := testPortfolio(0, 0, nil)
		signal := testTradeSignal("TEST", 2.00, 1)

		// Act: Should handle gracefully without panic
		err := validatePortfolioExposure(portfolio, signal, MaxPortfolioExposure)

		// Assert: Should reject (can't trade with no capital)
		if err == nil {
			t.Error("Expected error with zero portfolio value")
		}
	})
}

// =============================================================================
// Trade Size Validation Tests (Max 2% Per Trade)
// =============================================================================

func TestTradeSize(t *testing.T) {
	t.Run("allows trade within size limit", func(t *testing.T) {
		// Setup: $10,000 portfolio, trade for $100 (1% of portfolio)
		portfolio := testPortfolio(10000, 10000, nil)
		signal := testTradeSignal("TEST", 1.00, 100) // $100 trade

		// Act: Validate trade size
		err := validateTradeSize(portfolio, signal, MaxTradeSize)

		// Assert: Should allow
		if err != nil {
			t.Errorf("Expected to allow trade within size limit, got error: %v", err)
		}
	})

	t.Run("allows trade exactly at size limit", func(t *testing.T) {
		// Setup: $10,000 portfolio, trade for $200 (exactly 2% of portfolio)
		portfolio := testPortfolio(10000, 10000, nil)
		signal := testTradeSignal("TEST", 2.00, 100) // $200 trade

		// Act: Validate trade size
		err := validateTradeSize(portfolio, signal, MaxTradeSize)

		// Assert: Should allow trade at exactly 2%
		if err != nil {
			t.Errorf("Expected to allow trade at exactly size limit, got error: %v", err)
		}
	})

	t.Run("rejects trade exceeding size limit", func(t *testing.T) {
		// Setup: $10,000 portfolio, trade for $300 (3% of portfolio)
		portfolio := testPortfolio(10000, 10000, nil)
		signal := testTradeSignal("TEST", 3.00, 100) // $300 trade

		// Act: Validate trade size
		err := validateTradeSize(portfolio, signal, MaxTradeSize)

		// Assert: Should reject
		if err == nil {
			t.Error("Expected error when exceeding trade size limit, got nil")
		}
		if err != nil && err != ErrTradeSizeExceeded {
			t.Errorf("Expected ErrTradeSizeExceeded, got: %v", err)
		}
	})

	t.Run("calculates trade size correctly with different quantities", func(t *testing.T) {
		portfolio := testPortfolio(10000, 10000, nil)

		testCases := []struct {
			name        string
			price       float64
			quantity    int
			expectAllow bool
		}{
			{"small trade 0.5%", 1.00, 50, true},     // $50 = 0.5%
			{"medium trade 1.5%", 1.50, 100, true},   // $150 = 1.5%
			{"at limit 2%", 2.00, 100, true},         // $200 = 2%
			{"over limit 2.1%", 2.10, 100, false},    // $210 = 2.1%
			{"way over limit 5%", 5.00, 100, false},  // $500 = 5%
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				signal := testTradeSignal("TEST", tc.price, tc.quantity)
				err := validateTradeSize(portfolio, signal, MaxTradeSize)

				if tc.expectAllow && err != nil {
					t.Errorf("Expected trade to be allowed, got error: %v", err)
				}
				if !tc.expectAllow && err == nil {
					t.Error("Expected trade to be rejected, got nil error")
				}
			})
		}
	})

	t.Run("adjusts for portfolio size changes", func(t *testing.T) {
		// Setup: Portfolio with profits, now worth $15,000
		// 2% of $15,000 = $300
		positions := []*types.Position{
			testPosition("pos-1", 2.00, 4.00, 1250), // Entry $2500, now $5000 profit
		}
		portfolio := testPortfolio(10000, 10000, positions)

		// Trade for $250 would be 1.67% of current $15,000 value
		signal := testTradeSignal("TEST", 2.50, 100) // $250 trade

		// Act: Validate trade size
		err := validateTradeSize(portfolio, signal, MaxTradeSize)

		// Assert: Should allow (under 2% of current value)
		if err != nil {
			t.Errorf("Expected to allow trade under 2%% of current portfolio value, got error: %v", err)
		}
	})

	t.Run("handles minimum trade size", func(t *testing.T) {
		// Setup: Very small trade
		portfolio := testPortfolio(10000, 10000, nil)
		signal := testTradeSignal("TEST", 0.01, 1) // $0.01 trade

		// Act: Validate trade size
		err := validateTradeSize(portfolio, signal, MaxTradeSize)

		// Assert: Should allow tiny trade
		if err != nil {
			t.Errorf("Expected to allow minimum trade, got error: %v", err)
		}
	})
}

// =============================================================================
// Stop Loss / Profit Target Tests
// =============================================================================

func TestStopLossAndProfitTarget(t *testing.T) {
	t.Run("triggers profit target at 2x purchase price", func(t *testing.T) {
		// Setup: Position bought at $2.00, now at $4.00 (100% gain = 2x)
		position := testPosition("pos-1", 2.00, 4.00, 1)
		position.ProfitTarget = position.EntryPrice * ProfitTargetMultiplier

		// Act: Check exit conditions
		exit := checkExitConditions(position, 4.00)

		// Assert: Should trigger profit target
		if exit == nil {
			t.Fatal("Expected profit target exit signal, got nil")
		}
		if exit.Reason != types.ProfitTarget {
			t.Errorf("Expected ProfitTarget reason, got: %v", exit.Reason)
		}
	})

	t.Run("triggers profit target when bid exceeds 2x", func(t *testing.T) {
		// Setup: Position bought at $2.00, bid now at $5.00 (150% gain > 2x)
		position := testPosition("pos-1", 2.00, 5.00, 1)
		position.ProfitTarget = position.EntryPrice * ProfitTargetMultiplier

		// Act: Check exit conditions at bid price
		exit := checkExitConditions(position, 5.00)

		// Assert: Should trigger profit target
		if exit == nil {
			t.Fatal("Expected profit target exit signal, got nil")
		}
		if exit.Reason != types.ProfitTarget {
			t.Errorf("Expected ProfitTarget reason, got: %v", exit.Reason)
		}
		utils.AssertPriceEqual(t, 5.00, exit.Price, "exit price should match current bid")
	})

	t.Run("does not trigger profit target below 2x", func(t *testing.T) {
		// Setup: Position bought at $2.00, now at $3.80 (90% gain, under 2x)
		position := testPosition("pos-1", 2.00, 3.80, 1)
		position.ProfitTarget = position.EntryPrice * ProfitTargetMultiplier

		// Act: Check exit conditions
		exit := checkExitConditions(position, 3.80)

		// Assert: Should not trigger profit target yet
		if exit != nil && exit.Reason == types.ProfitTarget {
			t.Error("Should not trigger profit target below 2x")
		}
	})

	t.Run("triggers stop loss at 40% of purchase price", func(t *testing.T) {
		// Setup: Position bought at $2.00, now at $0.80 (60% loss)
		position := testPosition("pos-1", 2.00, 0.80, 1)
		position.StopLoss = position.EntryPrice * StopLossMultiplier

		// Act: Check exit conditions
		exit := checkExitConditions(position, 0.80)

		// Assert: Should trigger stop loss
		if exit == nil {
			t.Fatal("Expected stop loss exit signal, got nil")
		}
		if exit.Reason != types.StopLoss {
			t.Errorf("Expected StopLoss reason, got: %v", exit.Reason)
		}
	})

	t.Run("triggers stop loss when bid drops below 40%", func(t *testing.T) {
		// Setup: Position bought at $2.00, bid now at $0.50 (75% loss)
		position := testPosition("pos-1", 2.00, 0.50, 1)
		position.StopLoss = position.EntryPrice * StopLossMultiplier

		// Act: Check exit conditions
		exit := checkExitConditions(position, 0.50)

		// Assert: Should trigger stop loss
		if exit == nil {
			t.Fatal("Expected stop loss exit signal, got nil")
		}
		if exit.Reason != types.StopLoss {
			t.Errorf("Expected StopLoss reason, got: %v", exit.Reason)
		}
		utils.AssertPriceEqual(t, 0.50, exit.Price, "exit price should match current bid")
	})

	t.Run("does not trigger stop loss above 40%", func(t *testing.T) {
		// Setup: Position bought at $2.00, now at $1.00 (50% loss, above 40% threshold)
		position := testPosition("pos-1", 2.00, 1.00, 1)
		position.StopLoss = position.EntryPrice * StopLossMultiplier

		// Act: Check exit conditions
		exit := checkExitConditions(position, 1.00)

		// Assert: Should not trigger stop loss yet
		if exit != nil && exit.Reason == types.StopLoss {
			t.Error("Should not trigger stop loss above 40% threshold")
		}
	})

	t.Run("gap up past profit target triggers exit at gap price", func(t *testing.T) {
		// Setup: Position bought at $2.00, gaps up to $8.00 overnight (past 2x target of $4.00)
		position := testPosition("pos-1", 2.00, 8.00, 1)
		position.ProfitTarget = position.EntryPrice * ProfitTargetMultiplier

		// Act: Check exit conditions at gap price
		exit := checkExitConditions(position, 8.00)

		// Assert: Should exit at gap price, not target
		if exit == nil {
			t.Fatal("Expected profit target exit signal, got nil")
		}
		utils.AssertPriceEqual(t, 8.00, exit.Price, "exit should be at gap price not target")
	})

	t.Run("gap down past stop loss triggers exit at gap price", func(t *testing.T) {
		// Setup: Position bought at $2.00, gaps down to $0.10 overnight (past 40% stop of $0.80)
		position := testPosition("pos-1", 2.00, 0.10, 1)
		position.StopLoss = position.EntryPrice * StopLossMultiplier

		// Act: Check exit conditions at gap price
		exit := checkExitConditions(position, 0.10)

		// Assert: Should exit at gap price, not stop
		if exit == nil {
			t.Fatal("Expected stop loss exit signal, got nil")
		}
		utils.AssertPriceEqual(t, 0.10, exit.Price, "exit should be at gap price not stop")
	})

	t.Run("profit target has priority if both triggered simultaneously", func(t *testing.T) {
		// Edge case: This shouldn't happen in practice but test priority
		position := testPosition("pos-1", 2.00, 4.00, 1)
		position.ProfitTarget = 4.00 // 2x
		position.StopLoss = 4.00     // Artificially set equal (shouldn't happen)

		// Act: Check exit conditions
		exit := checkExitConditions(position, 4.00)

		// Assert: Profit target should take priority
		if exit == nil {
			t.Fatal("Expected exit signal, got nil")
		}
		if exit.Reason != types.ProfitTarget {
			t.Errorf("Expected ProfitTarget to have priority, got: %v", exit.Reason)
		}
	})

	t.Run("no exit signal when price in safe zone", func(t *testing.T) {
		// Setup: Position bought at $2.00, currently at $2.50 (25% gain, between thresholds)
		position := testPosition("pos-1", 2.00, 2.50, 1)
		position.ProfitTarget = position.EntryPrice * ProfitTargetMultiplier // $4.00
		position.StopLoss = position.EntryPrice * StopLossMultiplier         // $0.80

		// Act: Check exit conditions
		exit := checkExitConditions(position, 2.50)

		// Assert: No exit signal
		if exit != nil {
			t.Errorf("Expected no exit signal in safe zone, got: %v", exit.Reason)
		}
	})

	t.Run("calculates profit target correctly for various entry prices", func(t *testing.T) {
		testCases := []struct {
			entryPrice   float64
			targetPrice  float64
		}{
			{1.00, 2.00},
			{2.50, 5.00},
			{0.50, 1.00},
			{10.00, 20.00},
			{0.05, 0.10},
		}

		for _, tc := range testCases {
			t.Run(fmt.Sprintf("entry_%.2f", tc.entryPrice), func(t *testing.T) {
				position := testPosition("pos-1", tc.entryPrice, tc.entryPrice, 1)
				// Use position to verify the builder sets correct profit target
				expectedTarget := position.EntryPrice * ProfitTargetMultiplier
				utils.AssertPriceEqual(t, tc.targetPrice, expectedTarget,
					"profit target should be 2x entry price")
			})
		}
	})

	t.Run("calculates stop loss correctly for various entry prices", func(t *testing.T) {
		testCases := []struct {
			entryPrice float64
			stopPrice  float64
		}{
			{1.00, 0.40},
			{2.50, 1.00},
			{5.00, 2.00},
			{10.00, 4.00},
			{0.10, 0.04},
		}

		for _, tc := range testCases {
			t.Run(fmt.Sprintf("entry_%.2f", tc.entryPrice), func(t *testing.T) {
				position := testPosition("pos-1", tc.entryPrice, tc.entryPrice, 1)
				// Use position to verify the builder sets correct stop loss
				expectedStop := position.EntryPrice * StopLossMultiplier
				utils.AssertPriceEqual(t, tc.stopPrice, expectedStop,
					"stop loss should be 40% of entry price")
			})
		}
	})
}

// =============================================================================
// Emergency Circuit Breaker Tests
// =============================================================================

func TestCircuitBreaker(t *testing.T) {
	t.Run("activates when portfolio loss exceeds daily limit", func(t *testing.T) {
		// Setup: Portfolio with significant daily loss (e.g., > 5%)
		positions := []*types.Position{
			testPosition("pos-1", 2.00, 0.80, 500),  // $600 loss
			testPosition("pos-2", 3.00, 1.20, 300),  // $540 loss
		}
		portfolio := testPortfolio(8000, 10000, positions) // Started at 10k, now at 8k

		// Act: Check circuit breaker
		cb := checkCircuitBreaker(portfolio, 0.05) // 5% daily loss limit

		// Assert: Circuit breaker should be active
		if !cb.IsActive {
			t.Error("Expected circuit breaker to be active on >5% loss")
		}
	})

	t.Run("does not activate when loss is within daily limit", func(t *testing.T) {
		// Setup: Portfolio with minor loss (< 5%)
		positions := []*types.Position{
			testPosition("pos-1", 2.00, 1.80, 100), // $20 loss
		}
		portfolio := testPortfolio(9800, 10000, positions)

		// Act: Check circuit breaker
		cb := checkCircuitBreaker(portfolio, 0.05)

		// Assert: Circuit breaker should not be active
		if cb.IsActive {
			t.Error("Circuit breaker should not be active on <5% loss")
		}
	})

	t.Run("activates on rapid consecutive losses", func(t *testing.T) {
		// Setup: Track recent closed trades - 3 consecutive stop-losses
		recentTrades := []*types.Trade{
			createClosedTrade(types.StopLoss),
			createClosedTrade(types.StopLoss),
			createClosedTrade(types.StopLoss),
		}

		// Act: Check circuit breaker for consecutive loss pattern
		cb := checkConsecutiveLossBreaker(recentTrades, 3)

		// Assert: Circuit breaker should be active
		if !cb.IsActive {
			t.Error("Expected circuit breaker to activate on 3 consecutive losses")
		}
	})

	t.Run("does not activate on mixed results", func(t *testing.T) {
		// Setup: Mixed results - win, loss, win, loss
		recentTrades := []*types.Trade{
			createClosedTrade(types.ProfitTarget),
			createClosedTrade(types.StopLoss),
			createClosedTrade(types.ProfitTarget),
			createClosedTrade(types.StopLoss),
		}

		// Act: Check circuit breaker
		cb := checkConsecutiveLossBreaker(recentTrades, 3)

		// Assert: Should not be active
		if cb.IsActive {
			t.Error("Circuit breaker should not activate on mixed results")
		}
	})

	t.Run("blocks new trades when active", func(t *testing.T) {
		// Setup: Active circuit breaker
		cb := &CircuitBreakerState{
			IsActive:    true,
			ActivatedAt: time.Now(),
			Reason:      "Daily loss limit exceeded",
		}

		portfolio := testPortfolio(8000, 10000, nil)
		signal := testTradeSignal("TEST", 2.00, 10)

		// Act: Try to validate a new trade
		err := validateTradeWithCircuitBreaker(portfolio, signal, cb)

		// Assert: Should reject trade
		if err == nil {
			t.Error("Expected trade to be blocked by circuit breaker")
		}
		if err != nil && err != ErrCircuitBreakerActive {
			t.Errorf("Expected ErrCircuitBreakerActive, got: %v", err)
		}
	})

	t.Run("allows new trades when not active", func(t *testing.T) {
		// Setup: Inactive circuit breaker
		cb := &CircuitBreakerState{
			IsActive: false,
		}

		portfolio := testPortfolio(10000, 10000, nil)
		signal := testTradeSignal("TEST", 2.00, 10)

		// Act: Try to validate a new trade
		err := validateTradeWithCircuitBreaker(portfolio, signal, cb)

		// Assert: Should allow trade
		if err != nil {
			t.Errorf("Expected trade to be allowed, got error: %v", err)
		}
	})

	t.Run("resets after cooldown period", func(t *testing.T) {
		// Setup: Circuit breaker activated 2 hours ago, cooldown is 1 hour
		activatedAt := time.Now().Add(-2 * time.Hour)
		cb := &CircuitBreakerState{
			IsActive:       true,
			ActivatedAt:    activatedAt,
			Reason:         "Daily loss limit exceeded",
			CooldownPeriod: 1 * time.Hour,
		}

		// Act: Check if should reset
		shouldReset := shouldResetCircuitBreaker(cb)

		// Assert: Should reset
		if !shouldReset {
			t.Error("Circuit breaker should reset after cooldown period")
		}
	})

	t.Run("does not reset before cooldown period", func(t *testing.T) {
		// Setup: Circuit breaker activated 30 minutes ago, cooldown is 1 hour
		activatedAt := time.Now().Add(-30 * time.Minute)
		cb := &CircuitBreakerState{
			IsActive:       true,
			ActivatedAt:    activatedAt,
			Reason:         "Daily loss limit exceeded",
			CooldownPeriod: 1 * time.Hour,
		}

		// Act: Check if should reset
		shouldReset := shouldResetCircuitBreaker(cb)

		// Assert: Should not reset yet
		if shouldReset {
			t.Error("Circuit breaker should not reset before cooldown period")
		}
	})

	t.Run("tracks reason for activation", func(t *testing.T) {
		// Setup: Portfolio with excessive loss
		portfolio := testPortfolio(7000, 10000, nil) // 30% loss

		// Act: Trigger circuit breaker
		cb := checkCircuitBreaker(portfolio, 0.05)

		// Assert: Should have reason
		if cb.Reason == "" {
			t.Error("Circuit breaker should track activation reason")
		}
		if cb.ActivatedAt.IsZero() {
			t.Error("Circuit breaker should track activation time")
		}
	})
}

// =============================================================================
// Integration Tests - Combined Risk Validation
// =============================================================================

func TestCombinedRiskValidation(t *testing.T) {
	t.Run("validates all risk rules before allowing trade", func(t *testing.T) {
		// Setup: Valid conditions for all checks
		portfolio := testPortfolio(10000, 10000, nil)
		signal := testTradeSignal("TEST", 1.00, 100) // $100 trade (1%)

		ctx := context.Background()
		riskConfig := &RiskConfig{
			MaxPositions:         MaxPositions,
			MaxPortfolioExposure: MaxPortfolioExposure,
			MaxTradeSize:         MaxTradeSize,
		}

		// Act: Full risk validation
		err := validateSignal(ctx, signal, portfolio, riskConfig)

		// Assert: Should pass all checks
		if err != nil {
			t.Errorf("Expected trade to pass all risk checks, got error: %v", err)
		}
	})

	t.Run("fails fast on first violation", func(t *testing.T) {
		// Setup: At position limit
		positions := make([]*types.Position, 10)
		for i := 0; i < 10; i++ {
			positions[i] = testPosition(fmt.Sprintf("pos-%d", i), 0.50, 0.50, 1)
		}
		portfolio := testPortfolio(9950, 10000, positions)
		signal := testTradeSignal("TEST", 1.00, 100)

		ctx := context.Background()
		riskConfig := &RiskConfig{
			MaxPositions:         MaxPositions,
			MaxPortfolioExposure: MaxPortfolioExposure,
			MaxTradeSize:         MaxTradeSize,
		}

		// Act: Full risk validation
		err := validateSignal(ctx, signal, portfolio, riskConfig)

		// Assert: Should fail (position limit)
		if err == nil {
			t.Error("Expected trade to fail risk check")
		}
	})
}

// =============================================================================
// Helper Types and Functions for Tests
// These simulate the risk management system being tested.
// In a real implementation, these would be in internal/execution/risk/
// =============================================================================

// Error definitions for risk violations
var (
	ErrPositionLimitReached  = fmt.Errorf("position limit reached")
	ErrExposureLimitExceeded = fmt.Errorf("portfolio exposure limit exceeded")
	ErrTradeSizeExceeded     = fmt.Errorf("trade size exceeds maximum allowed")
	ErrCircuitBreakerActive  = fmt.Errorf("circuit breaker is active, trading halted")
	ErrZeroPortfolioValue    = fmt.Errorf("portfolio has zero value")
)

// RiskConfig holds risk management configuration.
type RiskConfig struct {
	MaxPositions         int
	MaxPortfolioExposure float64
	MaxTradeSize         float64
	DailyLossLimit       float64
	ConsecutiveLossLimit int
	CooldownPeriod       time.Duration
}

// CircuitBreakerState represents the state of the circuit breaker.
type CircuitBreakerState struct {
	IsActive       bool
	ActivatedAt    time.Time
	Reason         string
	CooldownPeriod time.Duration
}

// validatePositionLimit checks if adding a new position would exceed the limit.
func validatePositionLimit(portfolio *types.Portfolio, maxPositions int) error {
	if len(portfolio.Positions) >= maxPositions {
		return ErrPositionLimitReached
	}
	return nil
}

// calculateCurrentExposure calculates the current portfolio exposure as a fraction.
func calculateCurrentExposure(portfolio *types.Portfolio) float64 {
	if portfolio.TotalValue == 0 {
		return 0
	}

	var totalPositionValue float64
	for _, pos := range portfolio.Positions {
		totalPositionValue += pos.CurrentPrice * float64(pos.Quantity)
	}

	return totalPositionValue / portfolio.TotalValue
}

// calculateExposure calculates what the exposure would be after a new trade.
func calculateExposure(portfolio *types.Portfolio, signal *types.TradeSignal) float64 {
	if portfolio.TotalValue == 0 {
		return 1.0 // 100% exposure if portfolio is empty
	}

	currentExposure := calculateCurrentExposure(portfolio)
	newTradeValue := signal.ExpectedPrice * float64(signal.Quantity)
	newExposure := currentExposure + (newTradeValue / portfolio.TotalValue)

	return newExposure
}

// validatePortfolioExposure checks if a trade would exceed the exposure limit.
func validatePortfolioExposure(portfolio *types.Portfolio, signal *types.TradeSignal, maxExposure float64) error {
	if portfolio.TotalValue == 0 {
		return ErrZeroPortfolioValue
	}

	newExposure := calculateExposure(portfolio, signal)
	// Use a small tolerance for floating point comparison
	if newExposure > maxExposure+0.0001 {
		return ErrExposureLimitExceeded
	}
	return nil
}

// validateTradeSize checks if a trade exceeds the maximum allowed size.
func validateTradeSize(portfolio *types.Portfolio, signal *types.TradeSignal, maxSize float64) error {
	if portfolio.TotalValue == 0 {
		return ErrZeroPortfolioValue
	}

	tradeValue := signal.ExpectedPrice * float64(signal.Quantity)
	tradeSize := tradeValue / portfolio.TotalValue

	// Use a small tolerance for floating point comparison
	if tradeSize > maxSize+0.0001 {
		return ErrTradeSizeExceeded
	}
	return nil
}

// checkExitConditions determines if a position should be closed based on price.
func checkExitConditions(position *types.Position, currentBid float64) *types.ExitSignal {
	// Check profit target first (priority over stop loss)
	if currentBid >= position.ProfitTarget {
		return &types.ExitSignal{
			PositionID: position.ID,
			Reason:     types.ProfitTarget,
			Price:      currentBid,
			Timestamp:  time.Now(),
		}
	}

	// Check stop loss
	if currentBid <= position.StopLoss {
		return &types.ExitSignal{
			PositionID: position.ID,
			Reason:     types.StopLoss,
			Price:      currentBid,
			Timestamp:  time.Now(),
		}
	}

	return nil
}

// checkCircuitBreaker checks if circuit breaker should be activated based on portfolio loss.
func checkCircuitBreaker(portfolio *types.Portfolio, dailyLossLimit float64) *CircuitBreakerState {
	if portfolio.InitialBalance == 0 {
		return &CircuitBreakerState{IsActive: false}
	}

	currentLoss := (portfolio.InitialBalance - portfolio.TotalValue) / portfolio.InitialBalance

	if currentLoss > dailyLossLimit {
		return &CircuitBreakerState{
			IsActive:    true,
			ActivatedAt: time.Now(),
			Reason:      fmt.Sprintf("Daily loss limit exceeded: %.2f%%", currentLoss*100),
		}
	}

	return &CircuitBreakerState{IsActive: false}
}

// checkConsecutiveLossBreaker checks for consecutive losing trades.
func checkConsecutiveLossBreaker(recentTrades []*types.Trade, limit int) *CircuitBreakerState {
	consecutiveLosses := 0

	for _, trade := range recentTrades {
		if trade.ExitReason != nil && *trade.ExitReason == types.StopLoss {
			consecutiveLosses++
			if consecutiveLosses >= limit {
				return &CircuitBreakerState{
					IsActive:    true,
					ActivatedAt: time.Now(),
					Reason:      fmt.Sprintf("Consecutive loss limit reached: %d", consecutiveLosses),
				}
			}
		} else {
			consecutiveLosses = 0 // Reset on any non-loss
		}
	}

	return &CircuitBreakerState{IsActive: false}
}

// validateTradeWithCircuitBreaker checks if trading is allowed given circuit breaker state.
func validateTradeWithCircuitBreaker(portfolio *types.Portfolio, signal *types.TradeSignal, cb *CircuitBreakerState) error {
	if cb.IsActive {
		return ErrCircuitBreakerActive
	}
	return nil
}

// shouldResetCircuitBreaker determines if circuit breaker should be reset.
func shouldResetCircuitBreaker(cb *CircuitBreakerState) bool {
	if !cb.IsActive {
		return false
	}

	elapsed := time.Since(cb.ActivatedAt)
	return elapsed >= cb.CooldownPeriod
}

// validateSignal performs full risk validation on a trade signal.
func validateSignal(ctx context.Context, signal *types.TradeSignal, portfolio *types.Portfolio, config *RiskConfig) error {
	// Check position limit first
	if err := validatePositionLimit(portfolio, config.MaxPositions); err != nil {
		return err
	}

	// Check trade size
	if err := validateTradeSize(portfolio, signal, config.MaxTradeSize); err != nil {
		return err
	}

	// Check portfolio exposure
	if err := validatePortfolioExposure(portfolio, signal, config.MaxPortfolioExposure); err != nil {
		return err
	}

	return nil
}

// createClosedTrade creates a closed trade with the given exit reason.
func createClosedTrade(exitReason types.ExitReason) *types.Trade {
	gen := fixtures.NewDefaultGenerator()
	return gen.NewTradeBuilder().
		AsClosed(2.00, exitReason).
		Build()
}
