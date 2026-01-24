package fixtures

import (
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
)

func TestStockPriceBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("default values", func(t *testing.T) {
		price := gen.NewStockPriceBuilder().Build()

		if price.Symbol != "TEST" {
			t.Errorf("expected symbol TEST, got %s", price.Symbol)
		}
		if price.Price != 100.00 {
			t.Errorf("expected price 100.00, got %f", price.Price)
		}
	})

	t.Run("custom values", func(t *testing.T) {
		price := gen.NewStockPriceBuilder().
			WithSymbol("AAPL").
			WithPrice(150.00).
			WithChange(5.00).
			WithVolume(2000000).
			Build()

		if price.Symbol != "AAPL" {
			t.Errorf("expected symbol AAPL, got %s", price.Symbol)
		}
		if price.Price != 150.00 {
			t.Errorf("expected price 150.00, got %f", price.Price)
		}
		if price.Change != 5.00 {
			t.Errorf("expected change 5.00, got %f", price.Change)
		}
		if price.Volume != 2000000 {
			t.Errorf("expected volume 2000000, got %d", price.Volume)
		}
	})

	t.Run("change percent calculation", func(t *testing.T) {
		// Price is 105, change is 5, so previous was 100
		// Change percent = 5/100 * 100 = 5%
		price := gen.NewStockPriceBuilder().
			WithPrice(105.00).
			WithChange(5.00).
			Build()

		expectedPercent := 5.0
		if price.ChangePercent != expectedPercent {
			t.Errorf("expected change percent %f, got %f", expectedPercent, price.ChangePercent)
		}
	})
}

func TestOptionBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("default values", func(t *testing.T) {
		opt := gen.NewOptionBuilder().Build()

		if opt.Type != types.Call {
			t.Errorf("expected call option, got %s", opt.Type)
		}
		if opt.Bid != 2.00 {
			t.Errorf("expected bid 2.00, got %f", opt.Bid)
		}
		if opt.Ask != 2.20 {
			t.Errorf("expected ask 2.20, got %f", opt.Ask)
		}
		if opt.Mark != 2.10 {
			t.Errorf("expected mark 2.10 (midpoint), got %f", opt.Mark)
		}
	})

	t.Run("custom bid/ask", func(t *testing.T) {
		opt := gen.NewOptionBuilder().
			WithBidAsk(1.50, 1.70).
			Build()

		if opt.Bid != 1.50 {
			t.Errorf("expected bid 1.50, got %f", opt.Bid)
		}
		if opt.Ask != 1.70 {
			t.Errorf("expected ask 1.70, got %f", opt.Ask)
		}
		if opt.Mark != 1.60 {
			t.Errorf("expected mark 1.60, got %f", opt.Mark)
		}
	})

	t.Run("put option", func(t *testing.T) {
		opt := gen.NewOptionBuilder().
			WithType(types.Put).
			Build()

		if opt.Type != types.Put {
			t.Errorf("expected put option, got %s", opt.Type)
		}
	})

	t.Run("with Greeks", func(t *testing.T) {
		opt := gen.NewOptionBuilder().
			WithGreeks(0.45, 0.08, -0.03, 0.15).
			Build()

		if opt.Delta != 0.45 {
			t.Errorf("expected delta 0.45, got %f", opt.Delta)
		}
		if opt.Gamma != 0.08 {
			t.Errorf("expected gamma 0.08, got %f", opt.Gamma)
		}
		if opt.Theta != -0.03 {
			t.Errorf("expected theta -0.03, got %f", opt.Theta)
		}
		if opt.Vega != 0.15 {
			t.Errorf("expected vega 0.15, got %f", opt.Vega)
		}
	})
}

func TestTradeBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("default open trade", func(t *testing.T) {
		trade := gen.NewTradeBuilder().Build()

		if trade.Status != types.Open {
			t.Errorf("expected open status, got %s", trade.Status)
		}
		if trade.SellPrice != nil {
			t.Errorf("expected nil sell price for open trade")
		}
		if trade.TimeSold != nil {
			t.Errorf("expected nil time sold for open trade")
		}
	})

	t.Run("closed trade with profit", func(t *testing.T) {
		trade := gen.NewTradeBuilder().
			WithPurchasePrice(2.00).
			AsClosed(4.00, types.ProfitTarget).
			Build()

		if trade.Status != types.Closed {
			t.Errorf("expected closed status, got %s", trade.Status)
		}
		if trade.SellPrice == nil || *trade.SellPrice != 4.00 {
			t.Errorf("expected sell price 4.00")
		}
		if trade.ProfitPercentage == nil || *trade.ProfitPercentage != 100.0 {
			t.Errorf("expected 100%% profit, got %v", trade.ProfitPercentage)
		}
		if trade.ExitReason == nil || *trade.ExitReason != types.ProfitTarget {
			t.Errorf("expected profit target exit reason")
		}
	})

	t.Run("closed trade with stop loss", func(t *testing.T) {
		trade := gen.NewTradeBuilder().
			WithPurchasePrice(2.50).
			AsClosed(1.00, types.StopLoss).
			Build()

		if trade.Status != types.Closed {
			t.Errorf("expected closed status, got %s", trade.Status)
		}
		if trade.ProfitPercentage == nil || *trade.ProfitPercentage != -60.0 {
			t.Errorf("expected -60%% loss (stop loss), got %v", trade.ProfitPercentage)
		}
		if trade.ExitReason == nil || *trade.ExitReason != types.StopLoss {
			t.Errorf("expected stop loss exit reason")
		}
	})

	t.Run("trade P&L calculation", func(t *testing.T) {
		trade := gen.NewTradeBuilder().
			WithPurchasePrice(2.00).
			WithQuantity(10).
			AsClosed(4.00, types.ProfitTarget).
			Build()

		expectedPL := (4.00 - 2.00) * 10.0
		if trade.ProfitLoss != expectedPL {
			t.Errorf("expected P&L %f, got %f", expectedPL, trade.ProfitLoss)
		}
	})
}

func TestPositionBuilder(t *testing.T) {
	gen := NewDefaultGenerator()

	t.Run("default position", func(t *testing.T) {
		pos := gen.NewPositionBuilder().Build()

		if pos.Status != types.PositionOpen {
			t.Errorf("expected open status, got %s", pos.Status)
		}
		if pos.EntryPrice != 2.10 {
			t.Errorf("expected entry price 2.10, got %f", pos.EntryPrice)
		}
		// Default profit target is 2x entry
		if pos.ProfitTarget != 4.20 {
			t.Errorf("expected profit target 4.20, got %f", pos.ProfitTarget)
		}
		// Default stop loss is 40% of entry (60% loss)
		expectedStopLoss := 2.10 * 0.4 // 0.84
		if pos.StopLoss < expectedStopLoss-0.01 || pos.StopLoss > expectedStopLoss+0.01 {
			t.Errorf("expected stop loss ~0.84, got %f", pos.StopLoss)
		}
	})

	t.Run("position with profit", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(2.00).
			WithCurrentPrice(4.00).
			WithQuantity(10).
			Build()

		expectedPL := (4.00 - 2.00) * 10.0
		if pos.ProfitLoss != expectedPL {
			t.Errorf("expected P&L %f, got %f", expectedPL, pos.ProfitLoss)
		}

		expectedPLPercent := 100.0
		if pos.ProfitLossPercent != expectedPLPercent {
			t.Errorf("expected P&L percent %f, got %f", expectedPLPercent, pos.ProfitLossPercent)
		}
	})

	t.Run("position with loss", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(2.50).
			WithCurrentPrice(1.00).
			WithQuantity(5).
			Build()

		expectedPL := (1.00 - 2.50) * 5.0 // -7.50
		if pos.ProfitLoss != expectedPL {
			t.Errorf("expected P&L %f, got %f", expectedPL, pos.ProfitLoss)
		}

		expectedPLPercent := -60.0
		if pos.ProfitLossPercent != expectedPLPercent {
			t.Errorf("expected P&L percent %f, got %f", expectedPLPercent, pos.ProfitLossPercent)
		}
	})

	t.Run("custom targets", func(t *testing.T) {
		pos := gen.NewPositionBuilder().
			WithEntryPrice(3.00).
			WithProfitTarget(6.00).
			WithStopLoss(1.20).
			Build()

		if pos.ProfitTarget != 6.00 {
			t.Errorf("expected profit target 6.00, got %f", pos.ProfitTarget)
		}
		if pos.StopLoss != 1.20 {
			t.Errorf("expected stop loss 1.20, got %f", pos.StopLoss)
		}
	})
}

func TestGeneratorReproducibility(t *testing.T) {
	// Two generators with the same seed should produce the same values
	gen1 := NewGenerator(12345)
	gen2 := NewGenerator(12345)

	trade1 := gen1.NewTradeBuilder().Build()
	trade2 := gen2.NewTradeBuilder().Build()

	if trade1.ID != trade2.ID {
		t.Errorf("generators with same seed should produce same IDs: %s vs %s",
			trade1.ID, trade2.ID)
	}
}

func TestGeneratorDifferentSeeds(t *testing.T) {
	// Two generators with different seeds should produce different values
	gen1 := NewGenerator(12345)
	gen2 := NewGenerator(54321)

	trade1 := gen1.NewTradeBuilder().Build()
	trade2 := gen2.NewTradeBuilder().Build()

	if trade1.ID == trade2.ID {
		t.Errorf("generators with different seeds should produce different IDs")
	}
}

func TestBuilderChaining(t *testing.T) {
	gen := NewDefaultGenerator()

	// Test that builder chaining works correctly
	expiry := time.Now().AddDate(0, 0, 45) // 45 days out

	pos := gen.NewPositionBuilder().
		WithID("test-pos-1").
		WithSymbol("AAPL240315C00200000").
		WithUnderlying("AAPL").
		WithStrike(200.00).
		WithExpiry(expiry).
		WithType(types.Call).
		WithQuantity(5).
		WithEntryPrice(3.50).
		WithCurrentPrice(5.00).
		WithProfitTarget(7.00).
		WithStopLoss(1.40).
		Build()

	if pos.ID != "test-pos-1" {
		t.Errorf("expected ID test-pos-1, got %s", pos.ID)
	}
	if pos.Symbol != "AAPL240315C00200000" {
		t.Errorf("expected symbol AAPL240315C00200000, got %s", pos.Symbol)
	}
	if pos.UnderlyingSymbol != "AAPL" {
		t.Errorf("expected underlying AAPL, got %s", pos.UnderlyingSymbol)
	}
	if pos.Strike != 200.00 {
		t.Errorf("expected strike 200.00, got %f", pos.Strike)
	}
	if pos.OptionType != types.Call {
		t.Errorf("expected call, got %s", pos.OptionType)
	}
	if pos.Quantity != 5 {
		t.Errorf("expected quantity 5, got %d", pos.Quantity)
	}
	if pos.EntryPrice != 3.50 {
		t.Errorf("expected entry price 3.50, got %f", pos.EntryPrice)
	}
	if pos.CurrentPrice != 5.00 {
		t.Errorf("expected current price 5.00, got %f", pos.CurrentPrice)
	}
	if pos.ProfitTarget != 7.00 {
		t.Errorf("expected profit target 7.00, got %f", pos.ProfitTarget)
	}
	if pos.StopLoss != 1.40 {
		t.Errorf("expected stop loss 1.40, got %f", pos.StopLoss)
	}
}
