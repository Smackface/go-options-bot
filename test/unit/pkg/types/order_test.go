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
// Order (TradeSignal) Validation Tests
// =============================================================================

func TestTradeSignal_Validation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	tests := []struct {
		name      string
		buildFunc func() *types.TradeSignal
		wantValid bool
		desc      string
	}{
		{
			name: "valid_buy_signal",
			buildFunc: func() *types.TradeSignal {
				opt := gen.NewOptionBuilder().Build()
				return &types.TradeSignal{
					ID:               "sig-001",
					Symbol:           opt.Symbol,
					UnderlyingSymbol: opt.UnderlyingSymbol,
					Strike:           opt.Strike,
					Expiry:           opt.Expiry,
					OptionType:       opt.Type,
					Action:           types.Buy,
					Confidence:       0.85,
					ExpectedPrice:    opt.Mark,
					Quantity:         1,
					Reason:           "Mispricing detected",
					GeneratedAt:      time.Now(),
				}
			},
			wantValid: true,
			desc:      "Valid buy signal with all fields",
		},
		{
			name: "signal_empty_id",
			buildFunc: func() *types.TradeSignal {
				return &types.TradeSignal{
					ID:               "",
					Symbol:           "TEST240119C00100000",
					UnderlyingSymbol: "TEST",
					Action:           types.Buy,
					Quantity:         1,
				}
			},
			wantValid: false,
			desc:      "Signal with empty ID should be invalid",
		},
		{
			name: "signal_empty_symbol",
			buildFunc: func() *types.TradeSignal {
				return &types.TradeSignal{
					ID:               "sig-001",
					Symbol:           "",
					UnderlyingSymbol: "TEST",
					Action:           types.Buy,
					Quantity:         1,
				}
			},
			wantValid: false,
			desc:      "Signal with empty symbol should be invalid",
		},
		{
			name: "signal_zero_quantity",
			buildFunc: func() *types.TradeSignal {
				return &types.TradeSignal{
					ID:               "sig-001",
					Symbol:           "TEST240119C00100000",
					UnderlyingSymbol: "TEST",
					Action:           types.Buy,
					Quantity:         0,
				}
			},
			wantValid: false,
			desc:      "Signal with zero quantity should be invalid",
		},
		{
			name: "signal_negative_quantity",
			buildFunc: func() *types.TradeSignal {
				return &types.TradeSignal{
					ID:               "sig-001",
					Symbol:           "TEST240119C00100000",
					UnderlyingSymbol: "TEST",
					Action:           types.Buy,
					Quantity:         -1,
				}
			},
			wantValid: false,
			desc:      "Signal with negative quantity should be invalid",
		},
		{
			name: "signal_negative_expected_price",
			buildFunc: func() *types.TradeSignal {
				return &types.TradeSignal{
					ID:               "sig-001",
					Symbol:           "TEST240119C00100000",
					UnderlyingSymbol: "TEST",
					Action:           types.Buy,
					Quantity:         1,
					ExpectedPrice:    -1.00,
				}
			},
			wantValid: false,
			desc:      "Signal with negative expected price should be invalid",
		},
		{
			name: "signal_zero_strike",
			buildFunc: func() *types.TradeSignal {
				return &types.TradeSignal{
					ID:               "sig-001",
					Symbol:           "TEST240119C00100000",
					UnderlyingSymbol: "TEST",
					Strike:           0,
					Action:           types.Buy,
					Quantity:         1,
				}
			},
			wantValid: false,
			desc:      "Signal with zero strike should be invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signal := tt.buildFunc()
			isValid := validateTradeSignal(signal)
			if isValid != tt.wantValid {
				t.Errorf("%s: got valid=%v, want valid=%v", tt.desc, isValid, tt.wantValid)
			}
		})
	}
}

func TestTradeSignal_ActionValidation(t *testing.T) {
	tests := []struct {
		name      string
		action    types.TradeAction
		wantValid bool
	}{
		{
			name:      "valid_buy_action",
			action:    types.Buy,
			wantValid: true,
		},
		{
			name:      "valid_sell_action",
			action:    types.Sell,
			wantValid: true,
		},
		{
			name:      "invalid_action",
			action:    types.TradeAction("hold"),
			wantValid: false,
		},
		{
			name:      "empty_action",
			action:    types.TradeAction(""),
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := validateTradeAction(tt.action)
			if isValid != tt.wantValid {
				t.Errorf("Action %q: got valid=%v, want valid=%v", tt.action, isValid, tt.wantValid)
			}
		})
	}
}

func TestTradeSignal_ConfidenceValidation(t *testing.T) {
	tests := []struct {
		name       string
		confidence float64
		wantValid  bool
		desc       string
	}{
		{
			name:       "valid_high_confidence",
			confidence: 0.95,
			wantValid:  true,
			desc:       "95% confidence is valid",
		},
		{
			name:       "valid_low_confidence",
			confidence: 0.50,
			wantValid:  true,
			desc:       "50% confidence is valid",
		},
		{
			name:       "valid_min_confidence",
			confidence: 0.00,
			wantValid:  true,
			desc:       "0% confidence is valid (edge case)",
		},
		{
			name:       "valid_max_confidence",
			confidence: 1.00,
			wantValid:  true,
			desc:       "100% confidence is valid",
		},
		{
			name:       "invalid_negative_confidence",
			confidence: -0.10,
			wantValid:  false,
			desc:       "Negative confidence is invalid",
		},
		{
			name:       "invalid_over_100_confidence",
			confidence: 1.10,
			wantValid:  false,
			desc:       "Over 100% confidence is invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signal := &types.TradeSignal{
				ID:         "sig-001",
				Confidence: tt.confidence,
			}
			isValid := validateConfidence(signal.Confidence)
			if isValid != tt.wantValid {
				t.Errorf("%s: got valid=%v, want valid=%v", tt.desc, isValid, tt.wantValid)
			}
		})
	}
}

// =============================================================================
// Order Execution Tests - Entry at Mark Price
// =============================================================================

func TestOrder_MarkPriceEntry(t *testing.T) {
	// Per PRD: Buy at mark price (midpoint of bid/ask)
	tests := []struct {
		name         string
		bid          float64
		ask          float64
		wantMark     float64
		desc         string
	}{
		{
			name:     "standard_spread",
			bid:      2.00,
			ask:      2.20,
			wantMark: 2.10,
			desc:     "Standard 10% spread, entry at midpoint",
		},
		{
			name:     "tight_spread",
			bid:      5.00,
			ask:      5.02,
			wantMark: 5.01,
			desc:     "Tight penny spread",
		},
		{
			name:     "wide_spread",
			bid:      1.00,
			ask:      2.00,
			wantMark: 1.50,
			desc:     "Wide spread (50%)",
		},
		{
			name:     "locked_market",
			bid:      3.50,
			ask:      3.50,
			wantMark: 3.50,
			desc:     "Locked market, entry at bid/ask",
		},
		{
			name:     "fractional_midpoint",
			bid:      1.23,
			ask:      1.78,
			wantMark: 1.51, // (1.23 + 1.78) / 2 = 1.505 -> 1.51
			desc:     "Fractional midpoint rounded to cents",
		},
		{
			name:     "low_price_option",
			bid:      0.05,
			ask:      0.10,
			wantMark: 0.08, // (0.05 + 0.10) / 2 = 0.075 -> 0.08
			desc:     "Low price option mark calculation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markPrice := utils.CalculateMarkPrice(tt.bid, tt.ask)
			utils.AssertPriceEqual(t, tt.wantMark, markPrice, tt.desc)
		})
	}
}

func TestOrder_ExecutionAtMark(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("execute_buy_at_mark", func(t *testing.T) {
		opt := gen.NewOptionBuilder().
			WithBidAsk(2.00, 2.20).
			Build()

		signal := &types.TradeSignal{
			ID:            "sig-001",
			Symbol:        opt.Symbol,
			Action:        types.Buy,
			ExpectedPrice: opt.Mark,
			Quantity:      1,
		}

		executionPrice := calculateExecutionPrice(opt.Bid, opt.Ask, signal.Action)
		utils.AssertPriceEqual(t, 2.10, executionPrice, "Buy execution at mark")
	})

	t.Run("execute_sell_at_bid", func(t *testing.T) {
		opt := gen.NewOptionBuilder().
			WithBidAsk(2.00, 2.20).
			Build()

		signal := &types.TradeSignal{
			ID:       "sig-001",
			Symbol:   opt.Symbol,
			Action:   types.Sell,
			Quantity: 1,
		}

		// For exits, we use bid price (conservative)
		executionPrice := calculateExecutionPrice(opt.Bid, opt.Ask, signal.Action)
		utils.AssertPriceEqual(t, 2.00, executionPrice, "Sell execution at bid")
	})
}

// =============================================================================
// Order Exit Condition Tests - Profit Target
// =============================================================================

func TestOrder_ProfitTargetCondition(t *testing.T) {
	// Per PRD: Profit Target = Sell when bid >= 2x purchase mark
	tests := []struct {
		name          string
		purchasePrice float64
		currentBid    float64
		shouldTrigger bool
		desc          string
	}{
		{
			name:          "exactly_at_target",
			purchasePrice: 2.00,
			currentBid:    4.00,
			shouldTrigger: true,
			desc:          "Bid exactly at 2x purchase price",
		},
		{
			name:          "above_target",
			purchasePrice: 2.00,
			currentBid:    5.00,
			shouldTrigger: true,
			desc:          "Bid above 2x purchase price",
		},
		{
			name:          "slightly_above_target",
			purchasePrice: 2.00,
			currentBid:    4.01,
			shouldTrigger: true,
			desc:          "Bid slightly above 2x",
		},
		{
			name:          "just_below_target",
			purchasePrice: 2.00,
			currentBid:    3.99,
			shouldTrigger: false,
			desc:          "Bid just below 2x",
		},
		{
			name:          "at_entry",
			purchasePrice: 2.00,
			currentBid:    2.00,
			shouldTrigger: false,
			desc:          "Bid at entry price",
		},
		{
			name:          "50_percent_profit",
			purchasePrice: 2.00,
			currentBid:    3.00,
			shouldTrigger: false,
			desc:          "50% profit, not at target yet",
		},
		{
			name:          "low_price_option",
			purchasePrice: 0.10,
			currentBid:    0.20,
			shouldTrigger: true,
			desc:          "Low price option at 2x",
		},
		{
			name:          "high_price_option",
			purchasePrice: 25.00,
			currentBid:    50.00,
			shouldTrigger: true,
			desc:          "High price option at 2x",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldTrigger := checkProfitTargetCondition(tt.currentBid, tt.purchasePrice)
			if shouldTrigger != tt.shouldTrigger {
				t.Errorf("%s: got shouldTrigger=%v, want shouldTrigger=%v", tt.desc, shouldTrigger, tt.shouldTrigger)
			}
		})
	}
}

func TestOrder_ProfitTargetCalculation(t *testing.T) {
	tests := []struct {
		name          string
		purchasePrice float64
		wantTarget    float64
		desc          string
	}{
		{
			name:          "standard_price",
			purchasePrice: 2.00,
			wantTarget:    4.00,
			desc:          "2.00 -> target 4.00",
		},
		{
			name:          "penny_option",
			purchasePrice: 0.05,
			wantTarget:    0.10,
			desc:          "0.05 -> target 0.10",
		},
		{
			name:          "fractional_price",
			purchasePrice: 1.23,
			wantTarget:    2.46,
			desc:          "1.23 -> target 2.46",
		},
		{
			name:          "high_price",
			purchasePrice: 50.00,
			wantTarget:    100.00,
			desc:          "50.00 -> target 100.00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := calculateProfitTargetPrice(tt.purchasePrice)
			utils.AssertPriceEqual(t, tt.wantTarget, target, tt.desc)
		})
	}
}

// =============================================================================
// Order Exit Condition Tests - Stop Loss
// =============================================================================

func TestOrder_StopLossCondition(t *testing.T) {
	// Per PRD: Stop Loss = Sell when bid <= 40% of purchase mark (-60% loss)
	tests := []struct {
		name          string
		purchasePrice float64
		currentBid    float64
		shouldTrigger bool
		desc          string
	}{
		{
			name:          "exactly_at_stop",
			purchasePrice: 2.00,
			currentBid:    0.80,
			shouldTrigger: true,
			desc:          "Bid exactly at 40% of purchase price",
		},
		{
			name:          "below_stop",
			purchasePrice: 2.00,
			currentBid:    0.50,
			shouldTrigger: true,
			desc:          "Bid below 40% of purchase price",
		},
		{
			name:          "just_below_stop",
			purchasePrice: 2.00,
			currentBid:    0.79,
			shouldTrigger: true,
			desc:          "Bid just below 40%",
		},
		{
			name:          "just_above_stop",
			purchasePrice: 2.00,
			currentBid:    0.81,
			shouldTrigger: false,
			desc:          "Bid just above 40%",
		},
		{
			name:          "at_entry",
			purchasePrice: 2.00,
			currentBid:    2.00,
			shouldTrigger: false,
			desc:          "Bid at entry price",
		},
		{
			name:          "50_percent_loss",
			purchasePrice: 2.00,
			currentBid:    1.00,
			shouldTrigger: false,
			desc:          "50% loss, not at stop yet",
		},
		{
			name:          "near_zero",
			purchasePrice: 2.00,
			currentBid:    0.01,
			shouldTrigger: true,
			desc:          "Near zero bid",
		},
		{
			name:          "zero_bid",
			purchasePrice: 2.00,
			currentBid:    0.00,
			shouldTrigger: true,
			desc:          "Zero bid",
		},
		{
			name:          "low_price_option_stop",
			purchasePrice: 0.10,
			currentBid:    0.04,
			shouldTrigger: true,
			desc:          "Low price option at stop (0.04 <= 0.04)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldTrigger := checkStopLossCondition(tt.currentBid, tt.purchasePrice)
			if shouldTrigger != tt.shouldTrigger {
				t.Errorf("%s: got shouldTrigger=%v, want shouldTrigger=%v", tt.desc, shouldTrigger, tt.shouldTrigger)
			}
		})
	}
}

func TestOrder_StopLossCalculation(t *testing.T) {
	tests := []struct {
		name          string
		purchasePrice float64
		wantStop      float64
		desc          string
	}{
		{
			name:          "standard_price",
			purchasePrice: 2.00,
			wantStop:      0.80,
			desc:          "2.00 -> stop at 0.80",
		},
		{
			name:          "penny_option",
			purchasePrice: 0.10,
			wantStop:      0.04,
			desc:          "0.10 -> stop at 0.04",
		},
		{
			name:          "fractional_price",
			purchasePrice: 1.50,
			wantStop:      0.60,
			desc:          "1.50 -> stop at 0.60",
		},
		{
			name:          "high_price",
			purchasePrice: 50.00,
			wantStop:      20.00,
			desc:          "50.00 -> stop at 20.00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stop := calculateStopLossPrice(tt.purchasePrice)
			utils.AssertPriceEqual(t, tt.wantStop, stop, tt.desc)
		})
	}
}

// =============================================================================
// Exit Signal Tests
// =============================================================================

func TestExitSignal_Validation(t *testing.T) {
	tests := []struct {
		name      string
		signal    *types.ExitSignal
		wantValid bool
		desc      string
	}{
		{
			name: "valid_profit_target_exit",
			signal: &types.ExitSignal{
				PositionID: "pos-001",
				Reason:     types.ProfitTarget,
				Price:      4.00,
				Timestamp:  time.Now(),
			},
			wantValid: true,
			desc:      "Valid profit target exit",
		},
		{
			name: "valid_stop_loss_exit",
			signal: &types.ExitSignal{
				PositionID: "pos-001",
				Reason:     types.StopLoss,
				Price:      0.80,
				Timestamp:  time.Now(),
			},
			wantValid: true,
			desc:      "Valid stop loss exit",
		},
		{
			name: "empty_position_id",
			signal: &types.ExitSignal{
				PositionID: "",
				Reason:     types.ProfitTarget,
				Price:      4.00,
				Timestamp:  time.Now(),
			},
			wantValid: false,
			desc:      "Exit signal with empty position ID",
		},
		{
			name: "negative_price",
			signal: &types.ExitSignal{
				PositionID: "pos-001",
				Reason:     types.ProfitTarget,
				Price:      -1.00,
				Timestamp:  time.Now(),
			},
			wantValid: false,
			desc:      "Exit signal with negative price",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := validateExitSignal(tt.signal)
			if isValid != tt.wantValid {
				t.Errorf("%s: got valid=%v, want valid=%v", tt.desc, isValid, tt.wantValid)
			}
		})
	}
}

func TestExitSignal_Reasons(t *testing.T) {
	reasons := []types.ExitReason{
		types.ProfitTarget,
		types.StopLoss,
		types.Expiration,
		types.Manual,
		types.Error,
	}

	for _, reason := range reasons {
		t.Run(string(reason), func(t *testing.T) {
			signal := &types.ExitSignal{
				PositionID: "pos-001",
				Reason:     reason,
				Price:      2.00,
				Timestamp:  time.Now(),
			}

			if signal.Reason != reason {
				t.Errorf("Expected reason %s, got %s", reason, signal.Reason)
			}
		})
	}
}

// =============================================================================
// Order Flow Tests
// =============================================================================

func TestOrder_CompleteFlow(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("buy_to_profit_target_flow", func(t *testing.T) {
		// 1. Create option with bid/ask
		opt := gen.NewOptionBuilder().
			WithBidAsk(2.00, 2.20).
			Build()

		// 2. Calculate entry price (mark)
		entryPrice := utils.CalculateMarkPrice(opt.Bid, opt.Ask)
		utils.AssertPriceEqual(t, 2.10, entryPrice, "Entry at mark")

		// 3. Calculate profit target
		profitTarget := calculateProfitTargetPrice(entryPrice)
		utils.AssertPriceEqual(t, 4.20, profitTarget, "Profit target = 2x entry")

		// 4. Calculate stop loss
		stopLoss := calculateStopLossPrice(entryPrice)
		utils.AssertPriceEqual(t, 0.84, stopLoss, "Stop loss = 40% of entry")

		// 5. Simulate price reaching profit target
		newBid := 4.20
		shouldExit := checkProfitTargetCondition(newBid, entryPrice)
		if !shouldExit {
			t.Error("Should exit at profit target")
		}

		// 6. Calculate P&L
		exitPrice := newBid // Exit at bid
		pl := exitPrice - entryPrice
		plPct := (pl / entryPrice) * 100
		utils.AssertPriceEqual(t, 2.10, pl, "Profit amount")
		utils.AssertPercentEqual(t, 100.0, plPct, "100% profit")
	})

	t.Run("buy_to_stop_loss_flow", func(t *testing.T) {
		// 1. Create option
		opt := gen.NewOptionBuilder().
			WithBidAsk(2.00, 2.20).
			Build()

		// 2. Entry at mark
		entryPrice := utils.CalculateMarkPrice(opt.Bid, opt.Ask)
		utils.AssertPriceEqual(t, 2.10, entryPrice, "Entry at mark")

		// 3. Calculate stop loss
		stopLoss := calculateStopLossPrice(entryPrice)
		utils.AssertPriceEqual(t, 0.84, stopLoss, "Stop loss price")

		// 4. Simulate price dropping to stop loss
		newBid := 0.84
		shouldExit := checkStopLossCondition(newBid, entryPrice)
		if !shouldExit {
			t.Error("Should exit at stop loss")
		}

		// 5. Calculate P&L
		exitPrice := newBid
		pl := exitPrice - entryPrice
		plPct := (pl / entryPrice) * 100
		utils.AssertPriceEqual(t, -1.26, pl, "Loss amount")
		utils.AssertPercentEqual(t, -60.0, plPct, "-60% loss")
	})
}

// =============================================================================
// Order Edge Cases
// =============================================================================

func TestOrder_EdgeCases(t *testing.T) {
	t.Run("minimum_price_order", func(t *testing.T) {
		purchasePrice := 0.01
		profitTarget := calculateProfitTargetPrice(purchasePrice)
		stopLoss := calculateStopLossPrice(purchasePrice)

		utils.AssertPriceEqual(t, 0.02, profitTarget, "Minimum price profit target")
		utils.AssertPriceEqual(t, 0.00, stopLoss, "Minimum price stop loss")
	})

	t.Run("order_with_metadata", func(t *testing.T) {
		signal := &types.TradeSignal{
			ID:       "sig-001",
			Symbol:   "TEST240119C00100000",
			Action:   types.Buy,
			Quantity: 1,
			Metadata: map[string]string{
				"mispricing_type": "bid_anomaly",
				"detection_time":  "2025-01-01T10:00:00Z",
			},
		}

		if signal.Metadata["mispricing_type"] != "bid_anomaly" {
			t.Error("Metadata not preserved")
		}
	})

	t.Run("order_timestamp_tracking", func(t *testing.T) {
		now := time.Now()
		signal := &types.TradeSignal{
			ID:          "sig-001",
			Symbol:      "TEST240119C00100000",
			GeneratedAt: now,
		}

		if signal.GeneratedAt.IsZero() {
			t.Error("GeneratedAt should not be zero")
		}
	})
}

// =============================================================================
// Helper Functions
// =============================================================================

// validateTradeSignal checks if a trade signal has all required fields.
func validateTradeSignal(signal *types.TradeSignal) bool {
	if signal.ID == "" {
		return false
	}
	if signal.Symbol == "" {
		return false
	}
	if signal.Quantity <= 0 {
		return false
	}
	if signal.ExpectedPrice < 0 {
		return false
	}
	if signal.Strike <= 0 {
		return false
	}
	if !validateTradeAction(signal.Action) {
		return false
	}
	return true
}

// validateTradeAction checks if a trade action is valid.
func validateTradeAction(action types.TradeAction) bool {
	return action == types.Buy || action == types.Sell
}

// validateConfidence checks if confidence is within valid range [0, 1].
func validateConfidence(confidence float64) bool {
	return confidence >= 0 && confidence <= 1
}

// validateExitSignal checks if an exit signal is valid.
func validateExitSignal(signal *types.ExitSignal) bool {
	if signal.PositionID == "" {
		return false
	}
	if signal.Price < 0 {
		return false
	}
	return true
}

// calculateExecutionPrice determines the execution price based on action.
func calculateExecutionPrice(bid, ask float64, action types.TradeAction) float64 {
	if action == types.Buy {
		// Buy at mark (midpoint)
		return utils.CalculateMarkPrice(bid, ask)
	}
	// Sell at bid (conservative)
	return utils.RoundToCents(bid)
}

// checkProfitTargetCondition checks if profit target is reached.
// Per PRD: bid >= 2x purchase mark
func checkProfitTargetCondition(currentBid, purchasePrice float64) bool {
	target := purchasePrice * 2
	return currentBid >= target
}

// calculateProfitTargetPrice calculates the profit target price.
func calculateProfitTargetPrice(purchasePrice float64) float64 {
	return utils.RoundToCents(purchasePrice * 2)
}

// checkStopLossCondition checks if stop loss is triggered.
// Per PRD: bid <= 40% of purchase mark
func checkStopLossCondition(currentBid, purchasePrice float64) bool {
	stopPrice := purchasePrice * 0.4
	return currentBid <= stopPrice
}

// calculateStopLossPrice calculates the stop loss price.
func calculateStopLossPrice(purchasePrice float64) float64 {
	return utils.RoundToCents(purchasePrice * 0.4)
}
