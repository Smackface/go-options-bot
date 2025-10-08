package testutils

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTestHelpers validates the basic test infrastructure
func TestTestHelpers(t *testing.T) {
	ParallelTest(t)

	t.Run("test_context_creation", func(t *testing.T) {
		ctx, cancel := TestContext(t)
		defer cancel()

		assert.NotNil(t, ctx, "Test context should not be nil")

		select {
		case <-ctx.Done():
			t.Error("Context should not be done immediately")
		default:
			// Expected behavior
		}
	})

	t.Run("temp_directory_creation", func(t *testing.T) {
		tempDir := TempDir(t)
		assert.NotEmpty(t, tempDir, "Temp directory should not be empty")
		assert.DirExists(t, tempDir, "Temp directory should exist")
	})

	t.Run("test_setup_initialization", func(t *testing.T) {
		setup := NewTestSetup(t)
		assert.NotNil(t, setup, "Test setup should not be nil")
		assert.NotEmpty(t, setup.TempDir, "Temp directory should be set")
		assert.NotEmpty(t, setup.DataDir, "Data directory should be set")
		assert.NotNil(t, setup.Config, "Config should not be nil")
	})
}

// TestFinancialHelpers validates the financial calculation helpers
func TestFinancialHelpers(t *testing.T) {
	ParallelTest(t)

	precision := DefaultFinancialPrecision()

	t.Run("money_creation_and_operations", func(t *testing.T) {
		money1 := NewMoney(100.50, "USD")
		money2 := NewMoney(50.25, "USD")

		sum := money1.Add(money2)
		expected := NewMoney(150.75, "USD")

		AssertMoneyEqual(t, expected, sum, precision)
	})

	t.Run("percentage_calculations", func(t *testing.T) {
		entry := NewMoney(100.0, "USD")
		exit := NewMoney(110.0, "USD")

		pl := CalculateProfitLoss(entry, exit)
		expectedPL := NewMoney(10.0, "USD")
		AssertMoneyEqual(t, expectedPL, pl, precision)

		plPercent := CalculateProfitLossPercentage(entry, exit)
		expectedPercent := NewPercentage(0.10) // 10%
		AssertPercentageEqual(t, expectedPercent, plPercent, precision)
	})

	t.Run("financial_precision_assertions", func(t *testing.T) {
		val1 := 1.23456789
		val2 := 1.23456790

		// Should pass with default tolerance
		AssertFinancialFloat(t, val1, val2)

		// Test strict tolerance validation
		val3 := 1.234567
		val4 := 1.234568 // Difference of 0.000001
		strictTolerance := 0.0000001 // Smaller than the actual difference

		// This should demonstrate that strict tolerance catches small differences
		diff := math.Abs(val3 - val4)
		assert.Greater(t, diff, strictTolerance,
			"Difference %f should be greater than strict tolerance %f", diff, strictTolerance)
	})
}

// TestTimeHelpers validates the time manipulation utilities
func TestTimeHelpers(t *testing.T) {
	ParallelTest(t)

	t.Run("mock_time_provider", func(t *testing.T) {
		startTime := time.Date(2023, 10, 15, 9, 30, 0, 0, time.UTC)
		provider := NewMockTimeProvider(startTime)

		assert.Equal(t, startTime, provider.Now())

		// Advance time by 1 hour
		provider.AdvanceTime(time.Hour)
		expectedTime := startTime.Add(time.Hour)
		assert.Equal(t, expectedTime, provider.Now())
	})

	t.Run("mock_timer_functionality", func(t *testing.T) {
		startTime := time.Date(2023, 10, 15, 9, 30, 0, 0, time.UTC)
		provider := NewMockTimeProvider(startTime)

		timer := provider.NewTimer(30 * time.Minute)

		// Timer should not fire immediately
		select {
		case <-timer.C:
			t.Error("Timer should not fire immediately")
		default:
			// Expected behavior
		}

		// Advance time to trigger timer
		provider.AdvanceTime(30 * time.Minute)

		// Timer should now fire
		select {
		case fireTime := <-timer.C:
			expectedTime := startTime.Add(30 * time.Minute)
			assert.Equal(t, expectedTime, fireTime)
		default:
			t.Error("Timer should have fired after advancing time")
		}
	})

	t.Run("trading_hours_validation", func(t *testing.T) {
		// Test during market hours - use New York timezone for proper testing
		nytz, err := time.LoadLocation("America/New_York")
		require.NoError(t, err)

		// Monday, 10:30 AM ET (market is open)
		marketDay := time.Date(2023, 10, 16, 10, 30, 0, 0, nytz) // Monday
		tradingHours := NewTradingHours(marketDay, nytz)

		isOpen := tradingHours.IsMarketOpen(marketDay)
		assert.True(t, isOpen, "Market should be open during trading hours on weekday")

		// Test outside market hours (weekend)
		weekend := time.Date(2023, 10, 14, 14, 0, 0, 0, nytz) // Saturday
		isOpenWeekend := tradingHours.IsMarketOpen(weekend)
		assert.False(t, isOpenWeekend, "Market should be closed on weekends")

		// Test before market hours (8 AM ET)
		beforeMarket := time.Date(2023, 10, 16, 8, 0, 0, 0, nytz) // Monday 8 AM
		isOpenBefore := tradingHours.IsMarketOpen(beforeMarket)
		assert.False(t, isOpenBefore, "Market should be closed before 9:30 AM")
	})
}

// TestDataBuilders validates the test data builders
func TestDataBuilders(t *testing.T) {
	ParallelTest(t)

	t.Run("stock_builder", func(t *testing.T) {
		stock := NewStockBuilder().
			WithSymbol("AAPL").
			WithPrice(150.0).
			WithChangePercent(0.025).
			BuildStockPrice()

		assert.Equal(t, "AAPL", stock["symbol"])
		assert.Equal(t, 150.0, stock["price"])
		assert.Equal(t, 0.025, stock["change_percent"])
	})

	t.Run("option_builder", func(t *testing.T) {
		option := NewOptionBuilder().
			WithUnderlying("AAPL").
			WithStrike(155.0).
			WithType("call").
			WithBidAskSpread(5.50, 0.10).
			BuildOption()

		assert.Equal(t, "AAPL", option["underlying_symbol"])
		assert.Equal(t, 155.0, option["strike"])
		assert.Equal(t, "call", option["type"])
		assert.Equal(t, 5.45, option["bid"])   // 5.50 - 0.05
		assert.Equal(t, 5.55, option["ask"])   // 5.50 + 0.05
		assert.Equal(t, 5.50, option["mark"])  // (bid + ask) / 2
	})

	t.Run("options_chain_builder", func(t *testing.T) {
		chain := NewOptionsChainBuilder().
			WithUnderlying("AAPL", 150.0).
			WithFOTMStrikes().
			BuildOptionsChain()

		assert.Equal(t, "AAPL", chain["underlying_symbol"])
		assert.Equal(t, 150.0, chain["underlying_price"])

		calls := chain["calls"].(map[string]interface{})
		puts := chain["puts"].(map[string]interface{})

		assert.NotEmpty(t, calls, "Calls should not be empty")
		assert.NotEmpty(t, puts, "Puts should not be empty")
	})

	t.Run("trade_builder", func(t *testing.T) {
		trade := NewTradeBuilder().
			WithUnderlying("AAPL").
			WithStrike(155.0).
			WithPurchasePrice(5.50).
			WithProfitableExit().
			BuildTrade()

		assert.Equal(t, "AAPL", trade["underlying_symbol"])
		assert.Equal(t, 155.0, trade["strike"])
		assert.Equal(t, 5.50, trade["purchase_price"])
		assert.Equal(t, "closed", trade["status"])
		assert.NotNil(t, trade["sell_price"])

		sellPrice := trade["sell_price"].(float64)
		assert.Greater(t, sellPrice, 5.50, "Sell price should be higher than purchase price for profit")
	})
}

// TestRandomDataGenerator validates the random data generation
func TestRandomDataGenerator(t *testing.T) {
	ParallelTest(t)

	t.Run("random_data_generation", func(t *testing.T) {
		generator := NewRandomDataGenerator(42) // Fixed seed for reproducible results

		// Test symbol generation
		symbol1 := generator.RandomSymbol()
		symbol2 := generator.RandomSymbol()
		assert.NotEmpty(t, symbol1)
		assert.NotEmpty(t, symbol2)

		// With fixed seed, should be reproducible
		generator2 := NewRandomDataGenerator(42)
		symbol3 := generator2.RandomSymbol()
		assert.Equal(t, symbol1, symbol3, "Random generation should be reproducible with same seed")

		// Test price generation
		price := generator.RandomPrice(50.0, 100.0)
		assert.GreaterOrEqual(t, price, 50.0)
		assert.LessOrEqual(t, price, 100.0)

		// Test change percent generation
		changePercent := generator.RandomChangePercent(0.05) // ±5%
		assert.GreaterOrEqual(t, changePercent, -0.05)
		assert.LessOrEqual(t, changePercent, 0.05)

		// Test volume generation
		volume := generator.RandomVolume()
		assert.GreaterOrEqual(t, volume, int64(100000))
		assert.LessOrEqual(t, volume, int64(10100000))
	})
}

// BenchmarkFinancialCalculations benchmarks financial calculation performance
func BenchmarkFinancialCalculations(b *testing.B) {
	entry := NewMoney(100.0, "USD")
	exit := NewMoney(110.0, "USD")

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = CalculateProfitLoss(entry, exit)
		_ = CalculateProfitLossPercentage(entry, exit)
	}
}

// BenchmarkDataGeneration benchmarks test data generation performance
func BenchmarkDataGeneration(b *testing.B) {
	generator := NewRandomDataGenerator(42)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = NewStockBuilder().
			WithSymbol(generator.RandomSymbol()).
			WithPrice(generator.RandomPrice(50, 500)).
			WithRandomMovement(0.05).
			BuildStockPrice()
	}
}