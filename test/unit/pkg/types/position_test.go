// Package types_test provides unit tests for core trading domain models.
package types_test

import (
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
	"github.com/options-bot/test/utils"
)

// =============================================================================
// Position Creation and Validation Tests
// =============================================================================

func TestPosition_Creation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("new_position_has_correct_initial_values", func(t *testing.T) {
		entryPrice := 2.10
		pos := gen.NewPositionBuilder().
			WithID("pos-001").
			WithSymbol("AAPL240119C00150000").
			WithUnderlying("AAPL").
			WithStrike(150.00).
			WithType(types.Call).
			WithQuantity(1).
			WithEntryPrice(entryPrice).
			WithCurrentPrice(entryPrice).
			Build()

		if pos.ID != "pos-001" {
			t.Errorf("Expected ID pos-001, got %s", pos.ID)
		}
		if pos.Symbol != "AAPL240119C00150000" {
			t.Errorf("Expected symbol AAPL240119C00150000, got %s", pos.Symbol)
		}
		if pos.UnderlyingSymbol != "AAPL" {
			t.Errorf("Expected underlying AAPL, got %s", pos.UnderlyingSymbol)
		}
		utils.AssertPriceEqual(t, 150.00, pos.Strike, "Strike price")
		if pos.OptionType != types.Call {
			t.Errorf("Expected Call, got %s", pos.OptionType)
		}
		if pos.Quantity != 1 {
			t.Errorf("Expected quantity 1, got %d", pos.Quantity)
		}
		utils.AssertPriceEqual(t, entryPrice, pos.EntryPrice, "Entry price")
		utils.AssertPriceEqual(t, entryPrice, pos.CurrentPrice, "Current price")
		if pos.Status != types.PositionOpen {
			t.Errorf("Expected PositionOpen status, got %s", pos.Status)
		}
	})

	t.Run("new_position_has_profit_target_and_stop_loss", func(t *testing.T) {
		entryPrice := 2.00
		expectedProfitTarget := 4.00 // 2x entry
		expectedStopLoss := 0.80     // 40% of entry

		pos := gen.NewPositionBuilder().
			WithEntryPrice(entryPrice).
			WithProfitTarget(expectedProfitTarget).
			WithStopLoss(expectedStopLoss).
			Build()

		utils.AssertPriceEqual(t, expectedProfitTarget, pos.ProfitTarget, "Profit target")
		utils.AssertPriceEqual(t, expectedStopLoss, pos.StopLoss, "Stop loss")
	})

	t.Run("position_at_entry_has_zero_pl", func(t *testing.T) {
		entryPrice := 2.50
		pos := gen.NewPositionBuilder().
			WithEntryPrice(entryPrice).
			WithCurrentPrice(entryPrice).
			Build()

		utils.AssertPriceEqual(t, 0.00, pos.ProfitLoss, "P&L at entry should be 0")
		utils.AssertPercentEqual(t, 0.00, pos.ProfitLossPercent, "P&L % at entry should be 0")
	})
}

func TestPosition_RequiredFieldsValidation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	tests := []struct {
		name      string
		buildFunc func() *types.Position
		wantValid bool
		desc      string
	}{
		{
			name: "valid_position_all_fields",
			buildFunc: func() *types.Position {
				return gen.NewPositionBuilder().
					WithID("pos-001").
					WithSymbol("TEST240119C00100000").
					WithUnderlying("TEST").
					WithStrike(100.00).
					WithQuantity(1).
					WithEntryPrice(2.00).
					Build()
			},
			wantValid: true,
			desc:      "Position with all required fields should be valid",
		},
		{
			name: "position_empty_id",
			buildFunc: func() *types.Position {
				return gen.NewPositionBuilder().WithID("").Build()
			},
			wantValid: false,
			desc:      "Position with empty ID should be invalid",
		},
		{
			name: "position_empty_symbol",
			buildFunc: func() *types.Position {
				return gen.NewPositionBuilder().WithSymbol("").Build()
			},
			wantValid: false,
			desc:      "Position with empty symbol should be invalid",
		},
		{
			name: "position_zero_quantity",
			buildFunc: func() *types.Position {
				return gen.NewPositionBuilder().WithQuantity(0).Build()
			},
			wantValid: false,
			desc:      "Position with zero quantity should be invalid",
		},
		{
			name: "position_negative_entry_price",
			buildFunc: func() *types.Position {
				return gen.NewPositionBuilder().WithEntryPrice(-1.00).Build()
			},
			wantValid: false,
			desc:      "Position with negative entry price should be invalid",
		},
		{
			name: "position_zero_strike",
			buildFunc: func() *types.Position {
				return gen.NewPositionBuilder().WithStrike(0).Build()
			},
			wantValid: false,
			desc:      "Position with zero strike should be invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := tt.buildFunc()
			isValid := validatePosition(pos)
			if isValid != tt.wantValid {
				t.Errorf("%s: got valid=%v, want valid=%v", tt.desc, isValid, tt.wantValid)
			}
		})
	}
}

// =============================================================================
// Position P&L Tracking Tests
// =============================================================================

func TestPosition_ProfitLossTracking(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	tests := []struct {
		name         string
		entryPrice   float64
		currentPrice float64
		quantity     int
		wantPL       float64
		wantPLPct    float64
		desc         string
	}{
		{
			name:         "unrealized_profit",
			entryPrice:   2.00,
			currentPrice: 3.00,
			quantity:     1,
			wantPL:       1.00,
			wantPLPct:    50.0,
			desc:         "50% unrealized profit",
		},
		{
			name:         "unrealized_loss",
			entryPrice:   2.00,
			currentPrice: 1.50,
			quantity:     1,
			wantPL:       -0.50,
			wantPLPct:    -25.0,
			desc:         "25% unrealized loss",
		},
		{
			name:         "profit_at_target",
			entryPrice:   2.00,
			currentPrice: 4.00,
			quantity:     1,
			wantPL:       2.00,
			wantPLPct:    100.0,
			desc:         "100% profit at target",
		},
		{
			name:         "loss_at_stop",
			entryPrice:   2.00,
			currentPrice: 0.80,
			quantity:     1,
			wantPL:       -1.20,
			wantPLPct:    -60.0,
			desc:         "60% loss at stop",
		},
		{
			name:         "multiple_contracts_profit",
			entryPrice:   2.00,
			currentPrice: 3.00,
			quantity:     10,
			wantPL:       10.00,
			wantPLPct:    50.0,
			desc:         "50% profit on 10 contracts",
		},
		{
			name:         "breakeven",
			entryPrice:   2.50,
			currentPrice: 2.50,
			quantity:     5,
			wantPL:       0.00,
			wantPLPct:    0.0,
			desc:         "Breakeven position",
		},
		{
			name:         "penny_movement_up",
			entryPrice:   1.00,
			currentPrice: 1.01,
			quantity:     100,
			wantPL:       1.00,
			wantPLPct:    1.0,
			desc:         "Penny movement up on 100 contracts",
		},
		{
			name:         "penny_movement_down",
			entryPrice:   1.00,
			currentPrice: 0.99,
			quantity:     100,
			wantPL:       -1.00,
			wantPLPct:    -1.0,
			desc:         "Penny movement down on 100 contracts",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := gen.NewPositionBuilder().
				WithEntryPrice(tt.entryPrice).
				WithCurrentPrice(tt.currentPrice).
				WithQuantity(tt.quantity).
				Build()

			utils.AssertPriceEqual(t, tt.wantPL, pos.ProfitLoss, tt.desc+" - absolute P&L")
			utils.AssertPercentEqual(t, tt.wantPLPct, pos.ProfitLossPercent, tt.desc+" - percentage P&L")
		})
	}
}

func TestPosition_PriceChangePLUpdates(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("price_increases_update_pl", func(t *testing.T) {
		entryPrice := 2.00

		// Simulate price updates
		prices := []float64{2.00, 2.50, 3.00, 3.50, 4.00}
		expectedPLPcts := []float64{0.0, 25.0, 50.0, 75.0, 100.0}

		for i, price := range prices {
			pos := gen.NewPositionBuilder().
				WithEntryPrice(entryPrice).
				WithCurrentPrice(price).
				WithQuantity(1).
				Build()

			utils.AssertPercentEqual(t, expectedPLPcts[i], pos.ProfitLossPercent,
				"P&L % at price %.2f", price)
		}
	})

	t.Run("price_decreases_update_pl", func(t *testing.T) {
		entryPrice := 2.00

		// Simulate price drops
		prices := []float64{2.00, 1.80, 1.60, 1.20, 0.80}
		expectedPLPcts := []float64{0.0, -10.0, -20.0, -40.0, -60.0}

		for i, price := range prices {
			pos := gen.NewPositionBuilder().
				WithEntryPrice(entryPrice).
				WithCurrentPrice(price).
				WithQuantity(1).
				Build()

			utils.AssertPercentEqual(t, expectedPLPcts[i], pos.ProfitLossPercent,
				"P&L % at price %.2f", price)
		}
	})
}

// =============================================================================
// Position Mark-to-Market Tests
// =============================================================================

func TestPosition_MarkToMarket(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("position_value_at_entry", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(2.50).
			WithCurrentPrice(2.50).
			WithQuantity(10).
			Build()

		// Position value = current price * quantity
		expectedValue := 25.00 // 2.50 * 10
		actualValue := calculatePositionValue(pos)
		utils.AssertPriceEqual(t, expectedValue, actualValue, "Position value at entry")
	})

	t.Run("position_value_after_appreciation", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(2.00).
			WithCurrentPrice(4.00).
			WithQuantity(5).
			Build()

		expectedValue := 20.00 // 4.00 * 5
		actualValue := calculatePositionValue(pos)
		utils.AssertPriceEqual(t, expectedValue, actualValue, "Position value after appreciation")
	})

	t.Run("position_value_after_depreciation", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(2.00).
			WithCurrentPrice(0.80).
			WithQuantity(10).
			Build()

		expectedValue := 8.00 // 0.80 * 10
		actualValue := calculatePositionValue(pos)
		utils.AssertPriceEqual(t, expectedValue, actualValue, "Position value after depreciation")
	})

	t.Run("position_cost_basis", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(3.50).
			WithQuantity(20).
			Build()

		expectedCostBasis := 70.00 // 3.50 * 20
		actualCostBasis := calculateCostBasis(pos)
		utils.AssertPriceEqual(t, expectedCostBasis, actualCostBasis, "Position cost basis")
	})
}

func TestPosition_MarkToMarketWithBidAsk(t *testing.T) {
	// Mark-to-market using bid/ask midpoint
	tests := []struct {
		name      string
		bid       float64
		ask       float64
		quantity  int
		wantValue float64
		desc      string
	}{
		{
			name:      "standard_spread",
			bid:       2.00,
			ask:       2.20,
			quantity:  10,
			wantValue: 21.00, // mark = 2.10, value = 2.10 * 10
			desc:      "Standard spread MTM value",
		},
		{
			name:      "wide_spread",
			bid:       1.50,
			ask:       2.50,
			quantity:  5,
			wantValue: 10.00, // mark = 2.00, value = 2.00 * 5
			desc:      "Wide spread MTM value",
		},
		{
			name:      "tight_spread",
			bid:       3.00,
			ask:       3.02,
			quantity:  100,
			wantValue: 301.00, // mark = 3.01, value = 3.01 * 100
			desc:      "Tight spread MTM value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markPrice := utils.CalculateMarkPrice(tt.bid, tt.ask)
			value := markPrice * float64(tt.quantity)
			utils.AssertPriceEqual(t, tt.wantValue, value, tt.desc)
		})
	}
}

// =============================================================================
// Position Exit Condition Tests
// =============================================================================

func TestPosition_ExitConditions(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("profit_target_reached", func(t *testing.T) {
		entryPrice := 2.00
		profitTarget := entryPrice * 2 // Per PRD: 2x entry

		pos := gen.NewPositionBuilder().
			WithEntryPrice(entryPrice).
			WithProfitTarget(profitTarget).
			WithCurrentPrice(4.00).
			Build()

		shouldExit, reason := checkExitConditions(pos)
		if !shouldExit {
			t.Error("Should exit at profit target")
		}
		if reason != types.ProfitTarget {
			t.Errorf("Expected ProfitTarget reason, got %s", reason)
		}
	})

	t.Run("stop_loss_triggered", func(t *testing.T) {
		entryPrice := 2.00
		stopLoss := entryPrice * 0.4 // Per PRD: 40% of entry

		pos := gen.NewPositionBuilder().
			WithEntryPrice(entryPrice).
			WithStopLoss(stopLoss).
			WithCurrentPrice(0.80).
			Build()

		shouldExit, reason := checkExitConditions(pos)
		if !shouldExit {
			t.Error("Should exit at stop loss")
		}
		if reason != types.StopLoss {
			t.Errorf("Expected StopLoss reason, got %s", reason)
		}
	})

	t.Run("between_targets_no_exit", func(t *testing.T) {
		entryPrice := 2.00
		pos := gen.NewPositionBuilder().
			WithEntryPrice(entryPrice).
			WithProfitTarget(4.00).
			WithStopLoss(0.80).
			WithCurrentPrice(2.50).
			Build()

		shouldExit, _ := checkExitConditions(pos)
		if shouldExit {
			t.Error("Should not exit when between stop loss and profit target")
		}
	})

	t.Run("at_entry_no_exit", func(t *testing.T) {
		entryPrice := 2.00
		pos := gen.NewPositionBuilder().
			WithEntryPrice(entryPrice).
			WithProfitTarget(4.00).
			WithStopLoss(0.80).
			WithCurrentPrice(entryPrice).
			Build()

		shouldExit, _ := checkExitConditions(pos)
		if shouldExit {
			t.Error("Should not exit at entry price")
		}
	})
}

// =============================================================================
// Position Status Tests
// =============================================================================

func TestPosition_StatusTransitions(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("new_position_is_open", func(t *testing.T) {
		pos := gen.NewPositionBuilder().Build()
		if pos.Status != types.PositionOpen {
			t.Errorf("New position should be Open, got %s", pos.Status)
		}
	})

	t.Run("closed_position_status", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithStatus(types.PositionClosed).
			Build()
		if pos.Status != types.PositionClosed {
			t.Errorf("Expected PositionClosed, got %s", pos.Status)
		}
	})
}

// =============================================================================
// Position Edge Cases
// =============================================================================

func TestPosition_EdgeCases(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("minimum_price_position", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(0.01).
			WithCurrentPrice(0.02).
			WithQuantity(1).
			Build()

		utils.AssertPriceEqual(t, 0.01, pos.ProfitLoss, "Minimum price P&L")
		utils.AssertPercentEqual(t, 100.0, pos.ProfitLossPercent, "100% gain on penny stock")
	})

	t.Run("high_value_position", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(100.00).
			WithCurrentPrice(200.00).
			WithQuantity(100).
			Build()

		expectedPL := 10000.00 // (200 - 100) * 100
		utils.AssertPriceEqual(t, expectedPL, pos.ProfitLoss, "High value position P&L")
	})

	t.Run("near_zero_price", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(1.00).
			WithCurrentPrice(0.01).
			WithQuantity(10).
			Build()

		expectedPL := -9.90 // (0.01 - 1.00) * 10
		utils.AssertPriceEqual(t, expectedPL, pos.ProfitLoss, "Near-zero price P&L")
		utils.AssertPercentEqual(t, -99.0, pos.ProfitLossPercent, "99% loss")
	})

	t.Run("position_timestamp_tracking", func(t *testing.T) {
		now := time.Now()
		pos := gen.NewPositionBuilder().
			WithOpenedAt(now).
			Build()

		if pos.OpenedAt.IsZero() {
			t.Error("OpenedAt should not be zero")
		}
		if pos.LastUpdated.Before(pos.OpenedAt) {
			t.Error("LastUpdated should not be before OpenedAt")
		}
	})

	t.Run("call_vs_put_option_type", func(t *testing.T) {
		callPos := gen.NewPositionBuilder().
			WithType(types.Call).
			Build()
		putPos := gen.NewPositionBuilder().
			WithType(types.Put).
			Build()

		if callPos.OptionType != types.Call {
			t.Errorf("Expected Call, got %s", callPos.OptionType)
		}
		if putPos.OptionType != types.Put {
			t.Errorf("Expected Put, got %s", putPos.OptionType)
		}
	})
}

// =============================================================================
// Helper Functions
// =============================================================================

// validatePosition checks if a position has all required fields with valid values.
func validatePosition(pos *types.Position) bool {
	if pos.ID == "" {
		return false
	}
	if pos.Symbol == "" {
		return false
	}
	if pos.Quantity <= 0 {
		return false
	}
	if pos.EntryPrice <= 0 {
		return false
	}
	if pos.Strike <= 0 {
		return false
	}
	if pos.OptionType != types.Call && pos.OptionType != types.Put {
		return false
	}
	return true
}

// calculatePositionValue calculates current market value of a position.
func calculatePositionValue(pos *types.Position) float64 {
	return utils.RoundToCents(pos.CurrentPrice * float64(pos.Quantity))
}

// calculateCostBasis calculates the original cost of a position.
func calculateCostBasis(pos *types.Position) float64 {
	return utils.RoundToCents(pos.EntryPrice * float64(pos.Quantity))
}

// checkExitConditions determines if a position should be closed.
func checkExitConditions(pos *types.Position) (shouldExit bool, reason types.ExitReason) {
	// Check profit target (bid >= 2x purchase mark)
	if pos.CurrentPrice >= pos.ProfitTarget {
		return true, types.ProfitTarget
	}
	// Check stop loss (bid <= 40% of purchase mark)
	if pos.CurrentPrice <= pos.StopLoss {
		return true, types.StopLoss
	}
	return false, ""
}
