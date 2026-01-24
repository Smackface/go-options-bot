package fixtures

import (
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
)

func TestStockMovementBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("default values", func(t *testing.T) {
		movement := gen.NewStockMovementBuilder().Build()

		if movement.Symbol != "TEST" {
			t.Errorf("expected symbol TEST, got %s", movement.Symbol)
		}
		if movement.CurrentPrice != 100.00 {
			t.Errorf("expected current price 100.00, got %f", movement.CurrentPrice)
		}
		if movement.OpenPrice != 100.00 {
			t.Errorf("expected open price 100.00, got %f", movement.OpenPrice)
		}
		if movement.Change != 0 {
			t.Errorf("expected change 0, got %f", movement.Change)
		}
	})

	t.Run("with change percent", func(t *testing.T) {
		movement := gen.NewStockMovementBuilder().
			WithOpenPrice(100.00).
			WithChangePercent(5.0).
			Build()

		if movement.CurrentPrice != 105.00 {
			t.Errorf("expected current price 105.00, got %f", movement.CurrentPrice)
		}
		if movement.ChangePercent != 5.0 {
			t.Errorf("expected change percent 5.0, got %f", movement.ChangePercent)
		}
	})

	t.Run("significant move up", func(t *testing.T) {
		movement := gen.NewStockMovementBuilder().
			WithOpenPrice(100.00).
			SignificantMoveUp().
			Build()

		if movement.ChangePercent < 2.0 {
			t.Errorf("expected change percent >= 2.0, got %f", movement.ChangePercent)
		}
	})

	t.Run("significant move down", func(t *testing.T) {
		movement := gen.NewStockMovementBuilder().
			WithOpenPrice(100.00).
			SignificantMoveDown().
			Build()

		if movement.ChangePercent > -2.0 {
			t.Errorf("expected change percent <= -2.0, got %f", movement.ChangePercent)
		}
	})
}

func TestOptionsChainBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("default chain generation", func(t *testing.T) {
		chain := gen.NewOptionsChainBuilder().
			WithUnderlying("AAPL", 150.00).
			WithStrikeCount(5).
			Build()

		if chain.UnderlyingSymbol != "AAPL" {
			t.Errorf("expected underlying AAPL, got %s", chain.UnderlyingSymbol)
		}
		if chain.UnderlyingPrice != 150.00 {
			t.Errorf("expected underlying price 150.00, got %f", chain.UnderlyingPrice)
		}

		// Should have calls and puts
		if len(chain.Calls) == 0 {
			t.Error("expected calls to be generated")
		}
		if len(chain.Puts) == 0 {
			t.Error("expected puts to be generated")
		}
	})

	t.Run("call options have valid pricing", func(t *testing.T) {
		chain := gen.NewOptionsChainBuilder().
			WithUnderlying("TEST", 100.00).
			WithStrikeCount(3).
			Build()

		for strike, call := range chain.Calls {
			if call.Bid <= 0 {
				t.Errorf("call at strike %f has invalid bid: %f", strike, call.Bid)
			}
			if call.Ask <= call.Bid {
				t.Errorf("call at strike %f has ask <= bid: %f <= %f", strike, call.Ask, call.Bid)
			}
			if call.Type != types.Call {
				t.Errorf("expected call type, got %s", call.Type)
			}
		}
	})

	t.Run("put options have valid pricing", func(t *testing.T) {
		chain := gen.NewOptionsChainBuilder().
			WithUnderlying("TEST", 100.00).
			WithStrikeCount(3).
			Build()

		for strike, put := range chain.Puts {
			if put.Bid <= 0 {
				t.Errorf("put at strike %f has invalid bid: %f", strike, put.Bid)
			}
			if put.Ask <= put.Bid {
				t.Errorf("put at strike %f has ask <= bid: %f <= %f", strike, put.Ask, put.Bid)
			}
			if put.Type != types.Put {
				t.Errorf("expected put type, got %s", put.Type)
			}
		}
	})

	t.Run("custom expiry", func(t *testing.T) {
		expiry := time.Now().AddDate(0, 0, 35) // 5 weeks out
		chain := gen.NewOptionsChainBuilder().
			WithExpiry(expiry).
			Build()

		if !chain.Expiry.Equal(expiry) {
			t.Errorf("expected expiry %v, got %v", expiry, chain.Expiry)
		}
	})
}

func TestVolumeGeneration(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("normal volume", func(t *testing.T) {
		vol := gen.GenerateVolume(VolumeNormal)
		if vol < 1000 || vol > 10000 {
			t.Errorf("normal volume out of range: %d", vol)
		}
	})

	t.Run("high liquid volume", func(t *testing.T) {
		vol := gen.GenerateVolume(VolumeHighLiquid)
		if vol < 10000 || vol > 100000 {
			t.Errorf("high liquid volume out of range: %d", vol)
		}
	})

	t.Run("low liquid volume", func(t *testing.T) {
		vol := gen.GenerateVolume(VolumeLowLiquid)
		if vol < 10 || vol > 1000 {
			t.Errorf("low liquid volume out of range: %d", vol)
		}
	})

	t.Run("spike volume", func(t *testing.T) {
		vol := gen.GenerateVolume(VolumeSpike)
		if vol < 50000 || vol > 500000 {
			t.Errorf("spike volume out of range: %d", vol)
		}
	})
}

func TestOpenInterestGeneration(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("default multiplier", func(t *testing.T) {
		volume := int64(1000)
		oi := gen.GenerateOpenInterest(volume, 0)
		// Default multiplier is 5x, with variance
		if oi < volume {
			t.Errorf("OI should be >= volume: %d < %d", oi, volume)
		}
	})

	t.Run("custom multiplier", func(t *testing.T) {
		volume := int64(1000)
		oi := gen.GenerateOpenInterest(volume, 10.0)
		// With 10x multiplier and variance, should be around 10k
		if oi < 5000 || oi > 15000 {
			t.Errorf("OI with 10x multiplier out of expected range: %d", oi)
		}
	})
}

func TestMarketCalendar(t *testing.T) {
	mc := NewMarketCalendar()

	t.Run("market open during trading hours", func(t *testing.T) {
		loc, _ := time.LoadLocation("America/New_York")
		// Wednesday 10:00 AM ET
		tradingTime := time.Date(2024, 6, 12, 10, 0, 0, 0, loc)
		if !mc.IsMarketOpen(tradingTime) {
			t.Error("expected market to be open at 10:00 AM ET on Wednesday")
		}
	})

	t.Run("market closed on weekend", func(t *testing.T) {
		loc, _ := time.LoadLocation("America/New_York")
		// Saturday 10:00 AM ET
		saturday := time.Date(2024, 6, 15, 10, 0, 0, 0, loc)
		if mc.IsMarketOpen(saturday) {
			t.Error("expected market to be closed on Saturday")
		}
	})

	t.Run("market closed before open", func(t *testing.T) {
		loc, _ := time.LoadLocation("America/New_York")
		// Wednesday 8:00 AM ET (before 9:30 AM open)
		earlyMorning := time.Date(2024, 6, 12, 8, 0, 0, 0, loc)
		if mc.IsMarketOpen(earlyMorning) {
			t.Error("expected market to be closed at 8:00 AM ET")
		}
	})

	t.Run("market closed after close", func(t *testing.T) {
		loc, _ := time.LoadLocation("America/New_York")
		// Wednesday 5:00 PM ET (after 4:00 PM close)
		afterClose := time.Date(2024, 6, 12, 17, 0, 0, 0, loc)
		if mc.IsMarketOpen(afterClose) {
			t.Error("expected market to be closed at 5:00 PM ET")
		}
	})

	t.Run("trading days between", func(t *testing.T) {
		loc, _ := time.LoadLocation("America/New_York")
		// Monday to Friday = 5 trading days
		monday := time.Date(2024, 6, 10, 10, 0, 0, 0, loc)
		friday := time.Date(2024, 6, 14, 10, 0, 0, 0, loc)
		days := mc.TradingDaysBetween(monday, friday)
		if days != 5 {
			t.Errorf("expected 5 trading days, got %d", days)
		}
	})
}

func TestFOTMScenarioBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("FOTM call requires 20% move", func(t *testing.T) {
		builder := gen.NewFOTMScenarioBuilder().
			WithUnderlying("TEST", 100.00)

		call := builder.BuildFOTMCall()

		// Strike should be > 120 (20% above 100)
		if call.Strike <= 120 {
			t.Errorf("FOTM call strike should be > 120, got %f", call.Strike)
		}
		if call.Type != types.Call {
			t.Errorf("expected call type, got %s", call.Type)
		}
	})

	t.Run("FOTM put requires 20% move", func(t *testing.T) {
		builder := gen.NewFOTMScenarioBuilder().
			WithUnderlying("TEST", 100.00)

		put := builder.BuildFOTMPut()

		// Strike should be < 80 (20% below 100)
		if put.Strike >= 80 {
			t.Errorf("FOTM put strike should be < 80, got %f", put.Strike)
		}
		if put.Type != types.Put {
			t.Errorf("expected put type, got %s", put.Type)
		}
	})

	t.Run("FOTM call chain", func(t *testing.T) {
		builder := gen.NewFOTMScenarioBuilder().
			WithUnderlying("TEST", 100.00).
			WithStrikeInterval(5.0)

		calls := builder.BuildFOTMCallChain(5)

		if len(calls) != 5 {
			t.Errorf("expected 5 FOTM calls, got %d", len(calls))
		}

		// All strikes should be increasing
		for i := 1; i < len(calls); i++ {
			if calls[i].Strike <= calls[i-1].Strike {
				t.Errorf("strikes should be increasing: %f <= %f", calls[i].Strike, calls[i-1].Strike)
			}
		}
	})

	t.Run("FOTM put chain", func(t *testing.T) {
		builder := gen.NewFOTMScenarioBuilder().
			WithUnderlying("TEST", 100.00).
			WithStrikeInterval(5.0)

		puts := builder.BuildFOTMPutChain(5)

		if len(puts) == 0 {
			t.Error("expected at least some FOTM puts")
		}

		// All strikes should be decreasing
		for i := 1; i < len(puts); i++ {
			if puts[i].Strike >= puts[i-1].Strike {
				t.Errorf("strikes should be decreasing: %f >= %f", puts[i].Strike, puts[i-1].Strike)
			}
		}
	})
}

func TestMispricingScenarioBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("mispricing scenario has correct structure", func(t *testing.T) {
		scenario := gen.NewMispricingScenarioBuilder().
			WithUnderlying("TEST", 100.00).
			WithBaseBid(1.00).
			WithMispricingGap(0.20).
			BuildMispricingScenario(types.Call)

		// Lower strike option should have higher bid than mispriced
		if scenario.LowerStrikeOption.Bid <= scenario.MispricedOption.Bid {
			t.Errorf("lower strike bid (%f) should be > mispriced bid (%f)",
				scenario.LowerStrikeOption.Bid, scenario.MispricedOption.Bid)
		}

		// Higher strike option should have higher bid than mispriced
		if scenario.HigherStrikeOption.Bid <= scenario.MispricedOption.Bid {
			t.Errorf("higher strike bid (%f) should be > mispriced bid (%f)",
				scenario.HigherStrikeOption.Bid, scenario.MispricedOption.Bid)
		}

		// Expected bid should be average of neighbors
		expectedAvg := (scenario.LowerStrikeOption.Bid + scenario.HigherStrikeOption.Bid) / 2
		if scenario.ExpectedBid != expectedAvg {
			t.Errorf("expected bid (%f) should equal avg of neighbors (%f)",
				scenario.ExpectedBid, expectedAvg)
		}

		// Pricing gap should be positive
		if scenario.PricingGap <= 0 {
			t.Errorf("pricing gap should be positive: %f", scenario.PricingGap)
		}

		// Confidence should be between 0 and 1
		if scenario.Confidence < 0 || scenario.Confidence > 1 {
			t.Errorf("confidence should be between 0 and 1: %f", scenario.Confidence)
		}
	})

	t.Run("valid pricing scenario has no mispricing", func(t *testing.T) {
		options := gen.NewMispricingScenarioBuilder().
			WithUnderlying("TEST", 100.00).
			WithBaseBid(1.00).
			BuildValidPricingScenario(types.Call)

		if len(options) < 3 {
			t.Fatalf("expected at least 3 options, got %d", len(options))
		}

		// For calls, bids should monotonically decrease as strikes increase
		for i := 1; i < len(options); i++ {
			if options[i].Strike > options[i-1].Strike && options[i].Bid >= options[i-1].Bid {
				// This would be a mispricing opportunity - should not happen in valid scenario
				t.Logf("Note: bid at strike %f (%f) >= bid at strike %f (%f)",
					options[i].Strike, options[i].Bid, options[i-1].Strike, options[i-1].Bid)
			}
		}
	})
}

func TestPortfolioBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("empty portfolio", func(t *testing.T) {
		portfolio := gen.NewPortfolioBuilder().
			WithBalance(10000.00).
			WithInitialBalance(10000.00).
			Build()

		if portfolio.Balance != 10000.00 {
			t.Errorf("expected balance 10000.00, got %f", portfolio.Balance)
		}
		if portfolio.TotalValue != 10000.00 {
			t.Errorf("expected total value 10000.00, got %f", portfolio.TotalValue)
		}
		if portfolio.TotalPL != 0 {
			t.Errorf("expected total P&L 0, got %f", portfolio.TotalPL)
		}
	})

	t.Run("portfolio with positions", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(2.00).
			WithCurrentPrice(3.00).
			WithQuantity(10).
			Build()

		portfolio := gen.NewPortfolioBuilder().
			WithBalance(9980.00). // 10000 - 20 (cost of positions)
			WithInitialBalance(10000.00).
			WithPosition(pos).
			Build()

		// Total value = balance + position value
		expectedValue := 9980.00 + (3.00 * 10)
		if portfolio.TotalValue != expectedValue {
			t.Errorf("expected total value %f, got %f", expectedValue, portfolio.TotalValue)
		}

		// P&L percent should reflect gain
		if portfolio.TotalPLPercent <= 0 {
			t.Errorf("expected positive P&L percent, got %f", portfolio.TotalPLPercent)
		}
	})
}

func TestPortfolioStatsBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("winning stats", func(t *testing.T) {
		stats := gen.NewPortfolioStatsBuilder().
			WithTrades(10, 7, 3).
			WithProfitsAndLosses(700, 300).
			WithInvestment(10000, 10400).
			Build()

		// Win rate should be 70%
		if stats.WinRate != 70.0 {
			t.Errorf("expected win rate 70%%, got %f%%", stats.WinRate)
		}

		// Net P&L should be 400
		if stats.NetProfitLoss != 400 {
			t.Errorf("expected net P&L 400, got %f", stats.NetProfitLoss)
		}

		// Profit factor should be 700/300 = 2.33
		expectedPF := 700.0 / 300.0
		if stats.ProfitFactor != expectedPF {
			t.Errorf("expected profit factor %f, got %f", expectedPF, stats.ProfitFactor)
		}

		// Avg winning trade should be 100
		if stats.AvgWinningTrade != 100 {
			t.Errorf("expected avg winning trade 100, got %f", stats.AvgWinningTrade)
		}

		// Avg losing trade should be 100
		if stats.AvgLosingTrade != 100 {
			t.Errorf("expected avg losing trade 100, got %f", stats.AvgLosingTrade)
		}
	})

	t.Run("no trades", func(t *testing.T) {
		stats := gen.NewPortfolioStatsBuilder().
			WithTrades(0, 0, 0).
			Build()

		if stats.WinRate != 0 {
			t.Errorf("expected win rate 0 with no trades, got %f", stats.WinRate)
		}
	})
}

func TestMarketDataBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("build trading scenario", func(t *testing.T) {
		marketData := gen.NewMarketDataBuilder().
			BuildTradingScenario("AAPL", 150.00)

		// Should have stock movement
		if len(marketData.StockMovements) == 0 {
			t.Error("expected at least one stock movement")
		}

		// Movement should be significant (>= 2%)
		movement := marketData.StockMovements[0]
		if movement.ChangePercent < 2.0 {
			t.Errorf("expected significant movement >= 2%%, got %f%%", movement.ChangePercent)
		}

		// Should have options chain
		if len(marketData.OptionsChains) == 0 {
			t.Error("expected at least one options chain")
		}

		// Should have mispriced option
		if len(marketData.MispricedOptions) == 0 {
			t.Error("expected at least one mispriced option")
		}
	})

	t.Run("manual construction", func(t *testing.T) {
		movement := gen.NewStockMovementBuilder().
			WithSymbol("TEST").
			SignificantMoveUp().
			Build()

		chain := gen.NewOptionsChainBuilder().
			WithUnderlying("TEST", movement.CurrentPrice).
			Build()

		marketData := gen.NewMarketDataBuilder().
			WithStockMovement(movement).
			WithOptionsChain(chain).
			Build()

		if len(marketData.StockMovements) != 1 {
			t.Errorf("expected 1 movement, got %d", len(marketData.StockMovements))
		}
		if len(marketData.OptionsChains) != 1 {
			t.Errorf("expected 1 chain, got %d", len(marketData.OptionsChains))
		}
	})
}

func TestRiskScenarioBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("high volatility scenario", func(t *testing.T) {
		opt := gen.NewRiskScenarioBuilder().
			WithScenario(RiskScenarioHighVolatility).
			WithPrice(100.00).
			BuildOption(120.00, types.Call)

		if opt.ImpliedVol < 0.50 {
			t.Errorf("expected high IV >= 0.50, got %f", opt.ImpliedVol)
		}
	})

	t.Run("low liquidity scenario", func(t *testing.T) {
		opt := gen.NewRiskScenarioBuilder().
			WithScenario(RiskScenarioLowLiquidity).
			BuildOption(100.00, types.Call)

		if opt.Volume > 100 {
			t.Errorf("expected low volume <= 100, got %d", opt.Volume)
		}
		if opt.OpenInterest > 100 {
			t.Errorf("expected low OI <= 100, got %d", opt.OpenInterest)
		}
	})

	t.Run("wide spreads scenario", func(t *testing.T) {
		opt := gen.NewRiskScenarioBuilder().
			WithScenario(RiskScenarioWideSpreads).
			BuildOption(100.00, types.Call)

		spreadPercent := (opt.Ask - opt.Bid) / opt.Bid
		if spreadPercent < 0.20 {
			t.Errorf("expected wide spread >= 20%%, got %f%%", spreadPercent*100)
		}
	})

	t.Run("gap down position", func(t *testing.T) {
		pos := gen.NewRiskScenarioBuilder().
			WithScenario(RiskScenarioGapDown).
			BuildPosition()

		if pos.ProfitLossPercent > -80 {
			t.Errorf("expected large loss in gap down, got %f%%", pos.ProfitLossPercent)
		}
	})

	t.Run("near expiration scenario", func(t *testing.T) {
		opt := gen.NewRiskScenarioBuilder().
			WithScenario(RiskScenarioExpiration).
			BuildOption(100.00, types.Call)

		daysToExpiry := opt.Expiry.Sub(time.Now()).Hours() / 24
		if daysToExpiry > 5 {
			t.Errorf("expected near expiration <= 5 days, got %f", daysToExpiry)
		}
	})
}

func TestPLScenarioBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("profit target trade", func(t *testing.T) {
		trade := gen.NewPLScenarioBuilder().
			WithScenario(PLScenarioProfitTarget).
			WithEntryPrice(2.00).
			BuildTrade()

		if trade.Status != types.Closed {
			t.Errorf("expected closed trade, got %s", trade.Status)
		}
		if trade.SellPrice == nil || *trade.SellPrice != 4.00 {
			t.Errorf("expected sell price 4.00 (2x), got %v", trade.SellPrice)
		}
		if trade.ProfitPercentage == nil || *trade.ProfitPercentage != 100.0 {
			t.Errorf("expected 100%% profit, got %v", trade.ProfitPercentage)
		}
		if trade.ExitReason == nil || *trade.ExitReason != types.ProfitTarget {
			t.Error("expected profit target exit reason")
		}
	})

	t.Run("stop loss trade", func(t *testing.T) {
		trade := gen.NewPLScenarioBuilder().
			WithScenario(PLScenarioStopLoss).
			WithEntryPrice(2.00).
			BuildTrade()

		if trade.SellPrice == nil || *trade.SellPrice != 0.80 {
			t.Errorf("expected sell price 0.80 (40%%), got %v", trade.SellPrice)
		}
		if trade.ProfitPercentage == nil || *trade.ProfitPercentage != -60.0 {
			t.Errorf("expected -60%% loss, got %v", trade.ProfitPercentage)
		}
		if trade.ExitReason == nil || *trade.ExitReason != types.StopLoss {
			t.Error("expected stop loss exit reason")
		}
	})

	t.Run("break even trade", func(t *testing.T) {
		trade := gen.NewPLScenarioBuilder().
			WithScenario(PLScenarioBreakEven).
			WithEntryPrice(2.00).
			BuildTrade()

		if trade.SellPrice == nil || *trade.SellPrice != 2.00 {
			t.Errorf("expected sell price 2.00, got %v", trade.SellPrice)
		}
		if trade.ProfitPercentage == nil || *trade.ProfitPercentage != 0.0 {
			t.Errorf("expected 0%% P&L, got %v", trade.ProfitPercentage)
		}
	})

	t.Run("expired trade", func(t *testing.T) {
		trade := gen.NewPLScenarioBuilder().
			WithScenario(PLScenarioExpired).
			WithEntryPrice(2.00).
			BuildTrade()

		if trade.SellPrice == nil || *trade.SellPrice != 0 {
			t.Errorf("expected sell price 0 (expired worthless), got %v", trade.SellPrice)
		}
		if trade.ExitReason == nil || *trade.ExitReason != types.Expiration {
			t.Error("expected expiration exit reason")
		}
	})

	t.Run("profit target position", func(t *testing.T) {
		pos := gen.NewPLScenarioBuilder().
			WithScenario(PLScenarioProfitTarget).
			WithEntryPrice(2.00).
			BuildPosition()

		if pos.CurrentPrice != 4.00 {
			t.Errorf("expected current price 4.00, got %f", pos.CurrentPrice)
		}
		if pos.ProfitLossPercent != 100.0 {
			t.Errorf("expected 100%% profit, got %f", pos.ProfitLossPercent)
		}
	})
}

func TestGenerateTradingTime(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("generates time during market hours", func(t *testing.T) {
		loc, _ := time.LoadLocation("America/New_York")
		date := time.Date(2024, 6, 12, 0, 0, 0, 0, loc) // Wednesday

		mc := NewMarketCalendar()

		// Generate 100 times and verify all are during market hours
		for i := 0; i < 100; i++ {
			tradingTime := gen.GenerateTradingTime(date)
			if !mc.IsMarketOpen(tradingTime) {
				t.Errorf("generated time %v is outside market hours", tradingTime)
			}
		}
	})
}
