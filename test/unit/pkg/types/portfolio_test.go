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
// Portfolio Creation Tests
// =============================================================================

func TestPortfolio_Creation(t *testing.T) {
	t.Run("new_empty_portfolio", func(t *testing.T) {
		portfolio := &types.Portfolio{
			Balance:        10000.00,
			InitialBalance: 10000.00,
			Positions:      []*types.Position{},
			TotalValue:     10000.00,
			TotalPL:        0.00,
			TotalPLPercent: 0.00,
			LastUpdated:    time.Now(),
		}

		utils.AssertPriceEqual(t, 10000.00, portfolio.Balance, "Initial balance")
		utils.AssertPriceEqual(t, 10000.00, portfolio.InitialBalance, "Initial investment")
		if len(portfolio.Positions) != 0 {
			t.Errorf("Expected 0 positions, got %d", len(portfolio.Positions))
		}
		utils.AssertPriceEqual(t, 0.00, portfolio.TotalPL, "Initial P&L should be 0")
	})

	t.Run("portfolio_with_initial_balance", func(t *testing.T) {
		balances := []float64{100.00, 1000.00, 10000.00, 100000.00}
		for _, balance := range balances {
			portfolio := &types.Portfolio{
				Balance:        balance,
				InitialBalance: balance,
				TotalValue:     balance,
			}
			utils.AssertPriceEqual(t, balance, portfolio.Balance, "Balance check")
			utils.AssertPriceEqual(t, balance, portfolio.TotalValue, "Total value check")
		}
	})
}

// =============================================================================
// Portfolio Aggregation Tests
// =============================================================================

func TestPortfolio_PositionAggregation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("aggregate_single_position", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(2.00).
			WithCurrentPrice(3.00).
			WithQuantity(10).
			Build()

		portfolio := createPortfolioWithPositions(10000.00, []*types.Position{pos})

		// Position value = 3.00 * 10 = 30.00
		// P&L = (3.00 - 2.00) * 10 = 10.00
		expectedPositionValue := 30.00
		expectedPL := 10.00

		actualPositionValue := calculateTotalPositionValue(portfolio)
		actualPL := calculateTotalPL(portfolio)

		utils.AssertPriceEqual(t, expectedPositionValue, actualPositionValue, "Position value")
		utils.AssertPriceEqual(t, expectedPL, actualPL, "Total P&L")
	})

	t.Run("aggregate_multiple_positions", func(t *testing.T) {
		positions := []*types.Position{
			gen.NewPositionBuilder().
				WithID("pos-1").
				WithEntryPrice(2.00).
				WithCurrentPrice(4.00). // +100% profit
				WithQuantity(5).
				Build(),
			gen.NewPositionBuilder().
				WithID("pos-2").
				WithEntryPrice(3.00).
				WithCurrentPrice(2.00). // -33% loss
				WithQuantity(10).
				Build(),
			gen.NewPositionBuilder().
				WithID("pos-3").
				WithEntryPrice(1.50).
				WithCurrentPrice(1.50). // breakeven
				WithQuantity(20).
				Build(),
		}

		portfolio := createPortfolioWithPositions(10000.00, positions)

		// Position 1: value = 20.00, P&L = 10.00
		// Position 2: value = 20.00, P&L = -10.00
		// Position 3: value = 30.00, P&L = 0.00
		// Total value = 70.00, Total P&L = 0.00
		expectedTotalValue := 70.00
		expectedTotalPL := 0.00

		actualTotalValue := calculateTotalPositionValue(portfolio)
		actualTotalPL := calculateTotalPL(portfolio)

		utils.AssertPriceEqual(t, expectedTotalValue, actualTotalValue, "Total position value")
		utils.AssertPriceEqual(t, expectedTotalPL, actualTotalPL, "Total P&L")
	})

	t.Run("aggregate_all_profitable_positions", func(t *testing.T) {
		positions := []*types.Position{
			gen.NewPositionBuilder().
				WithID("pos-1").
				WithEntryPrice(1.00).
				WithCurrentPrice(2.00).
				WithQuantity(10).
				Build(), // P&L = 10.00
			gen.NewPositionBuilder().
				WithID("pos-2").
				WithEntryPrice(2.00).
				WithCurrentPrice(4.00).
				WithQuantity(5).
				Build(), // P&L = 10.00
		}

		portfolio := createPortfolioWithPositions(10000.00, positions)

		expectedTotalPL := 20.00
		actualTotalPL := calculateTotalPL(portfolio)

		utils.AssertPriceEqual(t, expectedTotalPL, actualTotalPL, "All profitable P&L")
	})

	t.Run("aggregate_all_losing_positions", func(t *testing.T) {
		positions := []*types.Position{
			gen.NewPositionBuilder().
				WithID("pos-1").
				WithEntryPrice(2.00).
				WithCurrentPrice(1.00).
				WithQuantity(10).
				Build(), // P&L = -10.00
			gen.NewPositionBuilder().
				WithID("pos-2").
				WithEntryPrice(4.00).
				WithCurrentPrice(2.00).
				WithQuantity(5).
				Build(), // P&L = -10.00
		}

		portfolio := createPortfolioWithPositions(10000.00, positions)

		expectedTotalPL := -20.00
		actualTotalPL := calculateTotalPL(portfolio)

		utils.AssertPriceEqual(t, expectedTotalPL, actualTotalPL, "All losing P&L")
	})
}

// =============================================================================
// Portfolio Total P&L Calculation Tests
// =============================================================================

func TestPortfolio_TotalPLCalculation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	tests := []struct {
		name        string
		positions   func() []*types.Position
		wantTotalPL float64
		desc        string
	}{
		{
			name: "mixed_profit_and_loss",
			positions: func() []*types.Position {
				return []*types.Position{
					gen.NewPositionBuilder().WithEntryPrice(2.00).WithCurrentPrice(3.00).WithQuantity(10).Build(), // +10
					gen.NewPositionBuilder().WithEntryPrice(3.00).WithCurrentPrice(2.00).WithQuantity(5).Build(),  // -5
				}
			},
			wantTotalPL: 5.00,
			desc:        "Net profit from mixed positions",
		},
		{
			name: "all_breakeven",
			positions: func() []*types.Position {
				return []*types.Position{
					gen.NewPositionBuilder().WithEntryPrice(2.00).WithCurrentPrice(2.00).WithQuantity(10).Build(),
					gen.NewPositionBuilder().WithEntryPrice(5.00).WithCurrentPrice(5.00).WithQuantity(5).Build(),
				}
			},
			wantTotalPL: 0.00,
			desc:        "Breakeven positions",
		},
		{
			name: "large_quantity_positions",
			positions: func() []*types.Position {
				return []*types.Position{
					gen.NewPositionBuilder().WithEntryPrice(0.50).WithCurrentPrice(1.00).WithQuantity(1000).Build(), // +500
					gen.NewPositionBuilder().WithEntryPrice(1.00).WithCurrentPrice(0.75).WithQuantity(1000).Build(), // -250
				}
			},
			wantTotalPL: 250.00,
			desc:        "Large quantity positions",
		},
		{
			name: "penny_precision",
			positions: func() []*types.Position {
				return []*types.Position{
					gen.NewPositionBuilder().WithEntryPrice(1.23).WithCurrentPrice(1.45).WithQuantity(1).Build(), // +0.22
					gen.NewPositionBuilder().WithEntryPrice(2.67).WithCurrentPrice(2.55).WithQuantity(1).Build(), // -0.12
				}
			},
			wantTotalPL: 0.10,
			desc:        "Penny precision in P&L",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			positions := tt.positions()
			portfolio := createPortfolioWithPositions(10000.00, positions)
			actualPL := calculateTotalPL(portfolio)
			utils.AssertPriceEqual(t, tt.wantTotalPL, actualPL, tt.desc)
		})
	}
}

func TestPortfolio_PLPercentageCalculation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	tests := []struct {
		name           string
		initialBalance float64
		positions      func() []*types.Position
		wantPLPct      float64
		desc           string
	}{
		{
			name:           "10_percent_return",
			initialBalance: 1000.00,
			positions: func() []*types.Position {
				return []*types.Position{
					gen.NewPositionBuilder().WithEntryPrice(10.00).WithCurrentPrice(20.00).WithQuantity(10).Build(), // +100 P&L
				}
			},
			wantPLPct: 10.0,
			desc:      "10% portfolio return",
		},
		{
			name:           "5_percent_loss",
			initialBalance: 1000.00,
			positions: func() []*types.Position {
				return []*types.Position{
					gen.NewPositionBuilder().WithEntryPrice(10.00).WithCurrentPrice(5.00).WithQuantity(10).Build(), // -50 P&L
				}
			},
			wantPLPct: -5.0,
			desc:      "5% portfolio loss",
		},
		{
			name:           "breakeven",
			initialBalance: 1000.00,
			positions: func() []*types.Position {
				return []*types.Position{
					gen.NewPositionBuilder().WithEntryPrice(10.00).WithCurrentPrice(10.00).WithQuantity(10).Build(),
				}
			},
			wantPLPct: 0.0,
			desc:      "Breakeven portfolio",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			positions := tt.positions()
			portfolio := createPortfolioWithPositions(tt.initialBalance, positions)
			totalPL := calculateTotalPL(portfolio)
			plPct := calculatePLPercent(totalPL, tt.initialBalance)
			utils.AssertPercentEqual(t, tt.wantPLPct, plPct, tt.desc)
		})
	}
}

// =============================================================================
// Portfolio Risk Metrics Tests
// =============================================================================

func TestPortfolio_ExposureCalculation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("total_exposure_calculation", func(t *testing.T) {
		positions := []*types.Position{
			gen.NewPositionBuilder().
				WithEntryPrice(2.00).
				WithCurrentPrice(2.00).
				WithQuantity(10).
				Build(), // Value = 20.00
			gen.NewPositionBuilder().
				WithEntryPrice(5.00).
				WithCurrentPrice(5.00).
				WithQuantity(10).
				Build(), // Value = 50.00
		}

		portfolio := createPortfolioWithPositions(10000.00, positions)
		exposure := calculateTotalExposure(portfolio)

		// Total exposure = 70.00 (sum of position values)
		utils.AssertPriceEqual(t, 70.00, exposure, "Total exposure")
	})

	t.Run("exposure_as_percent_of_portfolio", func(t *testing.T) {
		positions := []*types.Position{
			gen.NewPositionBuilder().
				WithEntryPrice(10.00).
				WithCurrentPrice(10.00).
				WithQuantity(100).
				Build(), // Value = 1000.00
		}

		initialBalance := 10000.00
		portfolio := createPortfolioWithPositions(initialBalance, positions)

		exposure := calculateTotalExposure(portfolio)
		exposurePct := (exposure / initialBalance) * 100

		// 1000 / 10000 = 10%
		utils.AssertPercentEqual(t, 10.0, exposurePct, "Exposure percentage")
	})

	t.Run("zero_exposure_empty_portfolio", func(t *testing.T) {
		portfolio := createPortfolioWithPositions(10000.00, []*types.Position{})
		exposure := calculateTotalExposure(portfolio)
		utils.AssertPriceEqual(t, 0.00, exposure, "Zero exposure for empty portfolio")
	})
}

func TestPortfolio_ConcentrationRisk(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("single_position_100_percent_concentration", func(t *testing.T) {
		position := gen.NewPositionBuilder().
			WithUnderlying("AAPL").
			WithEntryPrice(10.00).
			WithCurrentPrice(10.00).
			WithQuantity(10).
			Build()

		positions := []*types.Position{position}
		concentrations := calculateConcentrationByUnderlying(positions)

		if conc, ok := concentrations["AAPL"]; !ok {
			t.Error("Expected AAPL concentration")
		} else {
			utils.AssertPercentEqual(t, 100.0, conc, "Single position = 100% concentration")
		}
	})

	t.Run("equal_concentration_two_underlyings", func(t *testing.T) {
		positions := []*types.Position{
			gen.NewPositionBuilder().
				WithUnderlying("AAPL").
				WithEntryPrice(10.00).
				WithCurrentPrice(10.00).
				WithQuantity(10).
				Build(), // Value = 100
			gen.NewPositionBuilder().
				WithUnderlying("MSFT").
				WithEntryPrice(10.00).
				WithCurrentPrice(10.00).
				WithQuantity(10).
				Build(), // Value = 100
		}

		concentrations := calculateConcentrationByUnderlying(positions)

		utils.AssertPercentEqual(t, 50.0, concentrations["AAPL"], "AAPL concentration")
		utils.AssertPercentEqual(t, 50.0, concentrations["MSFT"], "MSFT concentration")
	})

	t.Run("unequal_concentration", func(t *testing.T) {
		positions := []*types.Position{
			gen.NewPositionBuilder().
				WithUnderlying("AAPL").
				WithEntryPrice(10.00).
				WithCurrentPrice(10.00).
				WithQuantity(30).
				Build(), // Value = 300 (75%)
			gen.NewPositionBuilder().
				WithUnderlying("MSFT").
				WithEntryPrice(10.00).
				WithCurrentPrice(10.00).
				WithQuantity(10).
				Build(), // Value = 100 (25%)
		}

		concentrations := calculateConcentrationByUnderlying(positions)

		utils.AssertPercentEqual(t, 75.0, concentrations["AAPL"], "AAPL concentration")
		utils.AssertPercentEqual(t, 25.0, concentrations["MSFT"], "MSFT concentration")
	})

	t.Run("multiple_positions_same_underlying", func(t *testing.T) {
		positions := []*types.Position{
			gen.NewPositionBuilder().
				WithID("pos-1").
				WithUnderlying("AAPL").
				WithEntryPrice(10.00).
				WithCurrentPrice(10.00).
				WithQuantity(10).
				Build(), // Value = 100
			gen.NewPositionBuilder().
				WithID("pos-2").
				WithUnderlying("AAPL").
				WithEntryPrice(5.00).
				WithCurrentPrice(5.00).
				WithQuantity(20).
				Build(), // Value = 100
			gen.NewPositionBuilder().
				WithID("pos-3").
				WithUnderlying("MSFT").
				WithEntryPrice(10.00).
				WithCurrentPrice(10.00).
				WithQuantity(10).
				Build(), // Value = 100
		}

		concentrations := calculateConcentrationByUnderlying(positions)

		// AAPL = 200/300 = 66.67%, MSFT = 100/300 = 33.33%
		utils.AssertPercentEqual(t, 66.6667, concentrations["AAPL"], "AAPL concentration")
		utils.AssertPercentEqual(t, 33.3333, concentrations["MSFT"], "MSFT concentration")
	})
}

func TestPortfolio_MaxDrawdown(t *testing.T) {
	// Max drawdown measures the largest peak-to-trough decline
	tests := []struct {
		name        string
		values      []float64 // Portfolio values over time
		wantDrawdown float64
		desc        string
	}{
		{
			name:        "no_drawdown",
			values:      []float64{100, 110, 120, 130, 140},
			wantDrawdown: 0.0,
			desc:        "Continuously rising portfolio",
		},
		{
			name:        "simple_drawdown",
			values:      []float64{100, 120, 100, 110},
			wantDrawdown: 16.6667, // (120-100)/120 = 16.67%
			desc:        "Simple drawdown then recovery",
		},
		{
			name:        "multiple_drawdowns",
			values:      []float64{100, 150, 120, 140, 100},
			wantDrawdown: 33.3333, // max(150-120, 150-100)/150 = 33.33%
			desc:        "Multiple drawdowns, take largest",
		},
		{
			name:        "continuous_decline",
			values:      []float64{100, 90, 80, 70, 60},
			wantDrawdown: 40.0, // (100-60)/100 = 40%
			desc:        "Continuous decline from start",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			maxDrawdown := calculateMaxDrawdown(tt.values)
			utils.AssertPercentEqual(t, tt.wantDrawdown, maxDrawdown, tt.desc)
		})
	}
}

// =============================================================================
// Portfolio Stats Tests
// =============================================================================

func TestPortfolioStats_WinRate(t *testing.T) {
	tests := []struct {
		name         string
		winners      int
		losers       int
		wantWinRate  float64
		desc         string
	}{
		{
			name:        "all_winners",
			winners:     10,
			losers:      0,
			wantWinRate: 100.0,
			desc:        "All trades profitable",
		},
		{
			name:        "all_losers",
			winners:     0,
			losers:      10,
			wantWinRate: 0.0,
			desc:        "All trades losing",
		},
		{
			name:        "50_50",
			winners:     5,
			losers:      5,
			wantWinRate: 50.0,
			desc:        "50% win rate",
		},
		{
			name:        "60_percent_winners",
			winners:     6,
			losers:      4,
			wantWinRate: 60.0,
			desc:        "60% win rate",
		},
		{
			name:        "no_trades",
			winners:     0,
			losers:      0,
			wantWinRate: 0.0,
			desc:        "No trades = 0% win rate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := &types.PortfolioStats{
				WinningTrades: tt.winners,
				LosingTrades:  tt.losers,
				TotalTrades:   tt.winners + tt.losers,
			}
			winRate := calculateWinRate(stats)
			utils.AssertPercentEqual(t, tt.wantWinRate, winRate, tt.desc)
		})
	}
}

func TestPortfolioStats_ProfitFactor(t *testing.T) {
	// Profit Factor = Gross Profits / Gross Losses
	tests := []struct {
		name             string
		totalProfits     float64
		totalLosses      float64
		wantProfitFactor float64
		desc             string
	}{
		{
			name:             "2_to_1_profit_factor",
			totalProfits:     200.00,
			totalLosses:      100.00,
			wantProfitFactor: 2.0,
			desc:             "2:1 profit factor",
		},
		{
			name:             "1_to_1_profit_factor",
			totalProfits:     100.00,
			totalLosses:      100.00,
			wantProfitFactor: 1.0,
			desc:             "1:1 breakeven",
		},
		{
			name:             "losing_system",
			totalProfits:     50.00,
			totalLosses:      100.00,
			wantProfitFactor: 0.5,
			desc:             "0.5:1 losing system",
		},
		{
			name:             "no_losses",
			totalProfits:     100.00,
			totalLosses:      0.00,
			wantProfitFactor: 0.0, // Special case: return 0 when no losses (or infinity)
			desc:             "No losses - special case",
		},
		{
			name:             "no_profits",
			totalProfits:     0.00,
			totalLosses:      100.00,
			wantProfitFactor: 0.0,
			desc:             "No profits",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := &types.PortfolioStats{
				TotalProfits: tt.totalProfits,
				TotalLosses:  tt.totalLosses,
			}
			profitFactor := calculateProfitFactor(stats)
			utils.AssertFloatEqual(t, tt.wantProfitFactor, profitFactor, 2, tt.desc)
		})
	}
}

func TestPortfolioStats_AverageWinLoss(t *testing.T) {
	tests := []struct {
		name       string
		profits    float64
		losses     float64
		winners    int
		losers     int
		wantAvgWin float64
		wantAvgLoss float64
		desc       string
	}{
		{
			name:        "standard_metrics",
			profits:     100.00,
			losses:      50.00,
			winners:     5,
			losers:      5,
			wantAvgWin:  20.00,
			wantAvgLoss: 10.00,
			desc:        "Standard average calculations",
		},
		{
			name:        "no_winners",
			profits:     0.00,
			losses:      100.00,
			winners:     0,
			losers:      10,
			wantAvgWin:  0.00,
			wantAvgLoss: 10.00,
			desc:        "No winners",
		},
		{
			name:        "no_losers",
			profits:     100.00,
			losses:      0.00,
			winners:     10,
			losers:      0,
			wantAvgWin:  10.00,
			wantAvgLoss: 0.00,
			desc:        "No losers",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := &types.PortfolioStats{
				TotalProfits:  tt.profits,
				TotalLosses:   tt.losses,
				WinningTrades: tt.winners,
				LosingTrades:  tt.losers,
			}
			avgWin := calculateAvgWin(stats)
			avgLoss := calculateAvgLoss(stats)
			utils.AssertPriceEqual(t, tt.wantAvgWin, avgWin, tt.desc+" - avg win")
			utils.AssertPriceEqual(t, tt.wantAvgLoss, avgLoss, tt.desc+" - avg loss")
		})
	}
}

// =============================================================================
// Portfolio Edge Cases
// =============================================================================

func TestPortfolio_EdgeCases(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	t.Run("empty_portfolio_metrics", func(t *testing.T) {
		portfolio := createPortfolioWithPositions(10000.00, []*types.Position{})

		totalPL := calculateTotalPL(portfolio)
		exposure := calculateTotalExposure(portfolio)

		utils.AssertPriceEqual(t, 0.00, totalPL, "Empty portfolio P&L")
		utils.AssertPriceEqual(t, 0.00, exposure, "Empty portfolio exposure")
	})

	t.Run("single_penny_position", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(0.01).
			WithCurrentPrice(0.02).
			WithQuantity(1).
			Build()

		portfolio := createPortfolioWithPositions(10000.00, []*types.Position{pos})
		totalPL := calculateTotalPL(portfolio)

		utils.AssertPriceEqual(t, 0.01, totalPL, "Penny position P&L")
	})

	t.Run("large_portfolio", func(t *testing.T) {
		var positions []*types.Position
		for i := 0; i < 100; i++ {
			pos := gen.NewPositionBuilder().
				WithEntryPrice(1.00).
				WithCurrentPrice(1.10).
				WithQuantity(1).
				Build()
			positions = append(positions, pos)
		}

		portfolio := createPortfolioWithPositions(100000.00, positions)
		totalPL := calculateTotalPL(portfolio)

		// 100 positions * 0.10 profit each = 10.00
		utils.AssertPriceEqual(t, 10.00, totalPL, "Large portfolio P&L")
	})

	t.Run("high_precision_aggregation", func(t *testing.T) {
		// Test that small differences don't accumulate errors
		var positions []*types.Position
		for i := 0; i < 10; i++ {
			pos := gen.NewPositionBuilder().
				WithEntryPrice(1.00).
				WithCurrentPrice(1.01).
				WithQuantity(1).
				Build()
			positions = append(positions, pos)
		}

		portfolio := createPortfolioWithPositions(10000.00, positions)
		totalPL := calculateTotalPL(portfolio)

		// 10 * 0.01 = 0.10
		utils.AssertPriceEqual(t, 0.10, totalPL, "Precision aggregation")
	})
}

// =============================================================================
// Helper Functions
// =============================================================================

// createPortfolioWithPositions creates a portfolio with the given positions.
func createPortfolioWithPositions(initialBalance float64, positions []*types.Position) *types.Portfolio {
	return &types.Portfolio{
		Balance:        initialBalance,
		InitialBalance: initialBalance,
		Positions:      positions,
		LastUpdated:    time.Now(),
	}
}

// calculateTotalPositionValue calculates the total market value of all positions.
func calculateTotalPositionValue(portfolio *types.Portfolio) float64 {
	var total float64
	for _, pos := range portfolio.Positions {
		total += pos.CurrentPrice * float64(pos.Quantity)
	}
	return utils.RoundToCents(total)
}

// calculateTotalPL calculates the total unrealized P&L of all positions.
func calculateTotalPL(portfolio *types.Portfolio) float64 {
	var total float64
	for _, pos := range portfolio.Positions {
		total += (pos.CurrentPrice - pos.EntryPrice) * float64(pos.Quantity)
	}
	return utils.RoundToCents(total)
}

// calculatePLPercent calculates P&L as a percentage of initial balance.
func calculatePLPercent(totalPL, initialBalance float64) float64 {
	if initialBalance == 0 {
		return 0
	}
	return (totalPL / initialBalance) * 100
}

// calculateTotalExposure calculates total capital at risk.
func calculateTotalExposure(portfolio *types.Portfolio) float64 {
	return calculateTotalPositionValue(portfolio)
}

// calculateConcentrationByUnderlying calculates position concentration by underlying.
func calculateConcentrationByUnderlying(positions []*types.Position) map[string]float64 {
	concentrations := make(map[string]float64)
	valueByUnderlying := make(map[string]float64)
	var totalValue float64

	for _, pos := range positions {
		value := pos.CurrentPrice * float64(pos.Quantity)
		valueByUnderlying[pos.UnderlyingSymbol] += value
		totalValue += value
	}

	if totalValue == 0 {
		return concentrations
	}

	for underlying, value := range valueByUnderlying {
		concentrations[underlying] = (value / totalValue) * 100
	}

	return concentrations
}

// calculateMaxDrawdown calculates the maximum drawdown from a series of values.
func calculateMaxDrawdown(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	maxDrawdown := 0.0
	peak := values[0]

	for _, value := range values {
		if value > peak {
			peak = value
		}
		drawdown := 0.0
		if peak > 0 {
			drawdown = ((peak - value) / peak) * 100
		}
		if drawdown > maxDrawdown {
			maxDrawdown = drawdown
		}
	}

	return maxDrawdown
}

// calculateWinRate calculates the win rate percentage.
func calculateWinRate(stats *types.PortfolioStats) float64 {
	if stats.TotalTrades == 0 {
		return 0
	}
	return float64(stats.WinningTrades) / float64(stats.TotalTrades) * 100
}

// calculateProfitFactor calculates the profit factor.
func calculateProfitFactor(stats *types.PortfolioStats) float64 {
	if stats.TotalLosses == 0 {
		return 0 // Special case
	}
	return stats.TotalProfits / stats.TotalLosses
}

// calculateAvgWin calculates the average winning trade.
func calculateAvgWin(stats *types.PortfolioStats) float64 {
	if stats.WinningTrades == 0 {
		return 0
	}
	return utils.RoundToCents(stats.TotalProfits / float64(stats.WinningTrades))
}

// calculateAvgLoss calculates the average losing trade.
func calculateAvgLoss(stats *types.PortfolioStats) float64 {
	if stats.LosingTrades == 0 {
		return 0
	}
	return utils.RoundToCents(stats.TotalLosses / float64(stats.LosingTrades))
}
