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
// Trade Validation Tests
// =============================================================================

func TestTrade_RequiredFields(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	tests := []struct {
		name      string
		buildFunc func() *types.Trade
		wantValid bool
		desc      string
	}{
		{
			name: "valid_trade_with_all_required_fields",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithID("trade-001").
					WithTicker("AAPL240119C00150000").
					WithUnderlying("AAPL").
					WithStrike(150.00).
					WithQuantity(1).
					WithPurchasePrice(2.50).
					Build()
			},
			wantValid: true,
			desc:      "Trade with all required fields should be valid",
		},
		{
			name: "trade_with_empty_id",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithID("").
					Build()
			},
			wantValid: false,
			desc:      "Trade with empty ID should be invalid",
		},
		{
			name: "trade_with_empty_ticker",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithTicker("").
					Build()
			},
			wantValid: false,
			desc:      "Trade with empty ticker should be invalid",
		},
		{
			name: "trade_with_empty_underlying",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithUnderlying("").
					Build()
			},
			wantValid: false,
			desc:      "Trade with empty underlying symbol should be invalid",
		},
		{
			name: "trade_with_zero_quantity",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithQuantity(0).
					Build()
			},
			wantValid: false,
			desc:      "Trade with zero quantity should be invalid",
		},
		{
			name: "trade_with_negative_quantity",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithQuantity(-1).
					Build()
			},
			wantValid: false,
			desc:      "Trade with negative quantity should be invalid",
		},
		{
			name: "trade_with_zero_purchase_price",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithPurchasePrice(0).
					Build()
			},
			wantValid: false,
			desc:      "Trade with zero purchase price should be invalid",
		},
		{
			name: "trade_with_negative_purchase_price",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithPurchasePrice(-1.00).
					Build()
			},
			wantValid: false,
			desc:      "Trade with negative purchase price should be invalid",
		},
		{
			name: "trade_with_zero_strike",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithStrike(0).
					Build()
			},
			wantValid: false,
			desc:      "Trade with zero strike price should be invalid",
		},
		{
			name: "trade_with_negative_strike",
			buildFunc: func() *types.Trade {
				return gen.NewTradeBuilder().
					WithStrike(-100.00).
					Build()
			},
			wantValid: false,
			desc:      "Trade with negative strike price should be invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade := tt.buildFunc()
			isValid := validateTrade(trade)
			if isValid != tt.wantValid {
				t.Errorf("%s: got valid=%v, want valid=%v", tt.desc, isValid, tt.wantValid)
			}
		})
	}
}

func TestTrade_OptionTypeValidation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	tests := []struct {
		name       string
		optionType types.OptionType
		wantValid  bool
	}{
		{
			name:       "valid_call_option",
			optionType: types.Call,
			wantValid:  true,
		},
		{
			name:       "valid_put_option",
			optionType: types.Put,
			wantValid:  true,
		},
		{
			name:       "invalid_option_type",
			optionType: types.OptionType("invalid"),
			wantValid:  false,
		},
		{
			name:       "empty_option_type",
			optionType: types.OptionType(""),
			wantValid:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade := gen.NewTradeBuilder().
				WithType(tt.optionType).
				Build()
			isValid := validateOptionType(trade.OptionType)
			if isValid != tt.wantValid {
				t.Errorf("Option type %q: got valid=%v, want valid=%v", tt.optionType, isValid, tt.wantValid)
			}
		})
	}
}

func TestTrade_ExpiryValidation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	tests := []struct {
		name      string
		expiry    time.Time
		wantValid bool
		desc      string
	}{
		{
			name:      "valid_future_expiry",
			expiry:    time.Now().AddDate(0, 1, 0),
			wantValid: true,
			desc:      "Future expiry should be valid",
		},
		{
			name:      "expiry_today",
			expiry:    time.Now(),
			wantValid: true,
			desc:      "Expiry today should be valid (can still trade)",
		},
		{
			name:      "past_expiry",
			expiry:    time.Now().AddDate(0, -1, 0),
			wantValid: false,
			desc:      "Past expiry should be invalid for new trades",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade := gen.NewTradeBuilder().
				WithExpiry(tt.expiry).
				Build()
			isValid := validateExpiry(trade.Expiry, trade.TimeBought)
			if isValid != tt.wantValid {
				t.Errorf("%s: got valid=%v, want valid=%v", tt.desc, isValid, tt.wantValid)
			}
		})
	}
}

// =============================================================================
// Trade State Transition Tests
// =============================================================================

func TestTrade_StatusTransitions(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("open_trade_has_correct_initial_state", func(t *testing.T) {
		trade := gen.NewTradeBuilder().
			WithStatus(types.Open).
			Build()

		if trade.Status != types.Open {
			t.Errorf("New trade should have Open status, got %s", trade.Status)
		}
		if trade.SellPrice != nil {
			t.Error("Open trade should have nil sell price")
		}
		if trade.TimeSold != nil {
			t.Error("Open trade should have nil time sold")
		}
		if trade.ProfitPercentage != nil {
			t.Error("Open trade should have nil profit percentage")
		}
		if trade.ExitReason != nil {
			t.Error("Open trade should have nil exit reason")
		}
	})

	t.Run("closed_trade_has_required_fields", func(t *testing.T) {
		sellPrice := 4.20
		exitReason := types.ProfitTarget
		timeSold := time.Now()
		profitPct := 100.0

		trade := gen.NewTradeBuilder().
			WithPurchasePrice(2.10).
			AsClosed(sellPrice, exitReason).
			Build()

		if trade.Status != types.Closed {
			t.Errorf("Closed trade should have Closed status, got %s", trade.Status)
		}
		if trade.SellPrice == nil {
			t.Fatal("Closed trade should have sell price")
		}
		utils.AssertPriceEqual(t, sellPrice, *trade.SellPrice, "Sell price mismatch")

		if trade.ExitReason == nil {
			t.Fatal("Closed trade should have exit reason")
		}
		if *trade.ExitReason != exitReason {
			t.Errorf("Exit reason mismatch: got %s, want %s", *trade.ExitReason, exitReason)
		}
		if trade.TimeSold == nil {
			t.Error("Closed trade should have time sold")
		}
		if trade.TimeSold != nil && trade.TimeSold.Before(trade.TimeBought) {
			t.Error("Time sold should not be before time bought")
		}
		if trade.ProfitPercentage == nil {
			t.Fatal("Closed trade should have profit percentage")
		}
		utils.AssertPercentEqual(t, profitPct, *trade.ProfitPercentage, "Profit percentage mismatch")
		_ = timeSold // suppress unused variable warning
	})

	t.Run("trade_status_values", func(t *testing.T) {
		// Verify all expected status values exist
		statuses := []types.TradeStatus{types.Open, types.Closed, types.Failed}
		for _, status := range statuses {
			trade := gen.NewTradeBuilder().
				WithStatus(status).
				Build()
			if trade.Status != status {
				t.Errorf("Expected status %s, got %s", status, trade.Status)
			}
		}
	})

	t.Run("failed_trade_state", func(t *testing.T) {
		trade := gen.NewTradeBuilder().
			WithStatus(types.Failed).
			Build()

		if trade.Status != types.Failed {
			t.Errorf("Trade should have Failed status, got %s", trade.Status)
		}
	})
}

func TestTrade_ExitReasons(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	exitReasons := []struct {
		reason types.ExitReason
		desc   string
	}{
		{types.ProfitTarget, "Profit target reached (bid >= 2x purchase mark)"},
		{types.StopLoss, "Stop loss triggered (bid <= 40% of purchase mark)"},
		{types.Expiration, "Option expired"},
		{types.Manual, "Manual exit by user"},
		{types.Error, "Exit due to error"},
	}

	for _, er := range exitReasons {
		t.Run(string(er.reason), func(t *testing.T) {
			trade := gen.NewTradeBuilder().
				AsClosed(4.00, er.reason).
				Build()

			if trade.ExitReason == nil {
				t.Fatalf("Exit reason should not be nil")
			}
			if *trade.ExitReason != er.reason {
				t.Errorf("Expected exit reason %s, got %s", er.reason, *trade.ExitReason)
			}
		})
	}
}

// =============================================================================
// Trade P&L Calculation Tests
// =============================================================================

func TestTrade_ProfitLossCalculation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	tests := []struct {
		name          string
		purchasePrice float64
		sellPrice     float64
		quantity      int
		wantPL        float64
		wantPLPct     float64
		desc          string
	}{
		{
			name:          "100_percent_profit_single_contract",
			purchasePrice: 2.00,
			sellPrice:     4.00,
			quantity:      1,
			wantPL:        2.00,
			wantPLPct:     100.0,
			desc:          "100% profit on single contract",
		},
		{
			name:          "100_percent_profit_multiple_contracts",
			purchasePrice: 2.00,
			sellPrice:     4.00,
			quantity:      10,
			wantPL:        20.00,
			wantPLPct:     100.0,
			desc:          "100% profit on 10 contracts",
		},
		{
			name:          "60_percent_loss_stop_loss",
			purchasePrice: 2.00,
			sellPrice:     0.80,
			quantity:      1,
			wantPL:        -1.20,
			wantPLPct:     -60.0,
			desc:          "60% loss (stop loss at 40% of purchase)",
		},
		{
			name:          "50_percent_profit",
			purchasePrice: 4.00,
			sellPrice:     6.00,
			quantity:      1,
			wantPL:        2.00,
			wantPLPct:     50.0,
			desc:          "50% profit",
		},
		{
			name:          "breakeven_trade",
			purchasePrice: 2.50,
			sellPrice:     2.50,
			quantity:      1,
			wantPL:        0.00,
			wantPLPct:     0.0,
			desc:          "Breakeven trade",
		},
		{
			name:          "small_profit",
			purchasePrice: 1.00,
			sellPrice:     1.05,
			quantity:      1,
			wantPL:        0.05,
			wantPLPct:     5.0,
			desc:          "Small 5% profit",
		},
		{
			name:          "large_profit_target",
			purchasePrice: 0.50,
			sellPrice:     1.00,
			quantity:      5,
			wantPL:        2.50,
			wantPLPct:     100.0,
			desc:          "100% profit target on low-priced option",
		},
		{
			name:          "penny_precision",
			purchasePrice: 2.15,
			sellPrice:     4.31,
			quantity:      1,
			wantPL:        2.16,
			wantPLPct:     100.4651,
			desc:          "Penny precision in P&L calculation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade := gen.NewTradeBuilder().
				WithPurchasePrice(tt.purchasePrice).
				WithQuantity(tt.quantity).
				AsClosed(tt.sellPrice, types.ProfitTarget).
				Build()

			// Verify absolute P&L
			utils.AssertPriceEqual(t, tt.wantPL, trade.ProfitLoss, tt.desc+" - absolute P&L")

			// Verify percentage P&L
			if trade.ProfitPercentage == nil {
				t.Fatalf("%s: profit percentage should not be nil", tt.desc)
			}
			utils.AssertPercentEqual(t, tt.wantPLPct, *trade.ProfitPercentage, tt.desc+" - percentage P&L")
		})
	}
}

func TestTrade_ProfitTargetThreshold(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	// Per PRD: Profit Target = Sell when bid >= 2x purchase mark
	tests := []struct {
		name          string
		purchasePrice float64
		currentBid    float64
		shouldExit    bool
		desc          string
	}{
		{
			name:          "at_profit_target",
			purchasePrice: 2.00,
			currentBid:    4.00,
			shouldExit:    true,
			desc:          "Bid exactly at 2x purchase (profit target)",
		},
		{
			name:          "above_profit_target",
			purchasePrice: 2.00,
			currentBid:    4.50,
			shouldExit:    true,
			desc:          "Bid above 2x purchase",
		},
		{
			name:          "below_profit_target",
			purchasePrice: 2.00,
			currentBid:    3.99,
			shouldExit:    false,
			desc:          "Bid just below 2x purchase",
		},
		{
			name:          "at_entry_price",
			purchasePrice: 2.00,
			currentBid:    2.00,
			shouldExit:    false,
			desc:          "Bid at entry price (no profit yet)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade := gen.NewTradeBuilder().
				WithPurchasePrice(tt.purchasePrice).
				Build()

			shouldExit := checkProfitTarget(tt.currentBid, trade.PurchasePrice)
			if shouldExit != tt.shouldExit {
				t.Errorf("%s: got shouldExit=%v, want shouldExit=%v", tt.desc, shouldExit, tt.shouldExit)
			}
		})
	}
}

func TestTrade_StopLossThreshold(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	// Per PRD: Stop Loss = Sell when bid <= 40% of purchase mark (-60% loss)
	tests := []struct {
		name          string
		purchasePrice float64
		currentBid    float64
		shouldExit    bool
		desc          string
	}{
		{
			name:          "at_stop_loss",
			purchasePrice: 2.00,
			currentBid:    0.80,
			shouldExit:    true,
			desc:          "Bid exactly at 40% of purchase (stop loss)",
		},
		{
			name:          "below_stop_loss",
			purchasePrice: 2.00,
			currentBid:    0.70,
			shouldExit:    true,
			desc:          "Bid below 40% of purchase",
		},
		{
			name:          "above_stop_loss",
			purchasePrice: 2.00,
			currentBid:    0.81,
			shouldExit:    false,
			desc:          "Bid just above 40% of purchase",
		},
		{
			name:          "at_50_percent_loss",
			purchasePrice: 2.00,
			currentBid:    1.00,
			shouldExit:    false,
			desc:          "Bid at 50% (not yet at stop loss)",
		},
		{
			name:          "near_zero",
			purchasePrice: 2.00,
			currentBid:    0.01,
			shouldExit:    true,
			desc:          "Bid near zero (definitely stop loss)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade := gen.NewTradeBuilder().
				WithPurchasePrice(tt.purchasePrice).
				Build()

			shouldExit := checkStopLoss(tt.currentBid, trade.PurchasePrice)
			if shouldExit != tt.shouldExit {
				t.Errorf("%s: got shouldExit=%v, want shouldExit=%v", tt.desc, shouldExit, tt.shouldExit)
			}
		})
	}
}

func TestTrade_MarkPriceEntry(t *testing.T) {
	// Per PRD: Buy at mark price (midpoint of bid/ask)
	tests := []struct {
		name     string
		bid      float64
		ask      float64
		wantMark float64
		desc     string
	}{
		{
			name:     "standard_spread",
			bid:      2.00,
			ask:      2.20,
			wantMark: 2.10,
			desc:     "Standard 10% spread",
		},
		{
			name:     "tight_spread",
			bid:      2.00,
			ask:      2.02,
			wantMark: 2.01,
			desc:     "Tight penny spread",
		},
		{
			name:     "wide_spread",
			bid:      1.50,
			ask:      2.50,
			wantMark: 2.00,
			desc:     "Wide spread",
		},
		{
			name:     "locked_market",
			bid:      2.00,
			ask:      2.00,
			wantMark: 2.00,
			desc:     "Locked market (bid = ask)",
		},
		{
			name:     "penny_precision",
			bid:      1.23,
			ask:      1.45,
			wantMark: 1.34,
			desc:     "Penny precision calculation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markPrice := utils.CalculateMarkPrice(tt.bid, tt.ask)
			utils.AssertPriceEqual(t, tt.wantMark, markPrice, tt.desc)
		})
	}
}

// =============================================================================
// Trade Edge Case Tests
// =============================================================================

func TestTrade_EdgeCases(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("trade_with_minimum_valid_price", func(t *testing.T) {
		trade := gen.NewTradeBuilder().
			WithPurchasePrice(0.01).
			Build()

		if trade.PurchasePrice != 0.01 {
			t.Errorf("Expected minimum price 0.01, got %f", trade.PurchasePrice)
		}
	})

	t.Run("trade_with_large_quantity", func(t *testing.T) {
		trade := gen.NewTradeBuilder().
			WithQuantity(1000).
			WithPurchasePrice(2.00).
			AsClosed(4.00, types.ProfitTarget).
			Build()

		expectedPL := 2000.00 // (4.00 - 2.00) * 1000
		utils.AssertPriceEqual(t, expectedPL, trade.ProfitLoss, "Large quantity P&L")
	})

	t.Run("trade_with_high_value_option", func(t *testing.T) {
		trade := gen.NewTradeBuilder().
			WithPurchasePrice(50.00).
			AsClosed(100.00, types.ProfitTarget).
			Build()

		expectedPL := 50.00
		expectedPct := 100.0
		utils.AssertPriceEqual(t, expectedPL, trade.ProfitLoss, "High value option P&L")
		if trade.ProfitPercentage != nil {
			utils.AssertPercentEqual(t, expectedPct, *trade.ProfitPercentage, "High value option P&L %")
		}
	})

	t.Run("trade_with_fractional_penny_handling", func(t *testing.T) {
		// Test that fractional pennies are handled correctly
		bid := 1.234
		ask := 1.456
		markPrice := utils.CalculateMarkPrice(bid, ask)

		// Mark should be rounded to cents: (1.234 + 1.456) / 2 = 1.345 -> 1.35
		utils.AssertPriceEqual(t, 1.35, markPrice, "Fractional penny rounding")
	})
}

// =============================================================================
// Helper Functions (simulate validation logic)
// =============================================================================

// validateTrade checks if a trade has all required fields with valid values.
func validateTrade(trade *types.Trade) bool {
	if trade.ID == "" {
		return false
	}
	if trade.Ticker == "" {
		return false
	}
	if trade.UnderlyingSymbol == "" {
		return false
	}
	if trade.Quantity <= 0 {
		return false
	}
	if trade.PurchasePrice <= 0 {
		return false
	}
	if trade.Strike <= 0 {
		return false
	}
	if !validateOptionType(trade.OptionType) {
		return false
	}
	return true
}

// validateOptionType checks if an option type is valid.
func validateOptionType(optType types.OptionType) bool {
	return optType == types.Call || optType == types.Put
}

// validateExpiry checks if an expiry date is valid for a trade.
func validateExpiry(expiry, timeBought time.Time) bool {
	// For existing trades, expiry can be in the past
	// For new trades, expiry should be >= current time
	return !expiry.Before(timeBought.Truncate(24 * time.Hour))
}

// checkProfitTarget returns true if the current bid meets the profit target.
// Per PRD: Profit Target = bid >= 2x purchase mark
func checkProfitTarget(currentBid, purchasePrice float64) bool {
	target := purchasePrice * 2
	return currentBid >= target
}

// checkStopLoss returns true if the current bid triggers stop loss.
// Per PRD: Stop Loss = bid <= 40% of purchase mark
func checkStopLoss(currentBid, purchasePrice float64) bool {
	stopLossPrice := purchasePrice * 0.4
	return currentBid <= stopLossPrice
}
