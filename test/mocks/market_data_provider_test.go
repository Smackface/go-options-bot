package mocks

import (
	"context"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
)

func TestNewMockMarketDataProvider(t *testing.T) {
	t.Run("creates with default config", func(t *testing.T) {
		m := NewMockMarketDataProvider()

		if m.config == nil {
			t.Fatal("config should not be nil")
		}
		if m.callStats == nil {
			t.Fatal("callStats should not be nil")
		}
	})

	t.Run("creates with custom delay", func(t *testing.T) {
		m := NewMockMarketDataProvider(WithResponseDelay(100 * time.Millisecond))

		if m.config.ResponseDelay != 100*time.Millisecond {
			t.Errorf("expected delay 100ms, got %v", m.config.ResponseDelay)
		}
	})

	t.Run("creates with rate limiting", func(t *testing.T) {
		m := NewMockMarketDataProvider(WithRateLimiting(10, 5))

		if m.rateLimiter == nil {
			t.Fatal("rate limiter should be initialized")
		}
	})

	t.Run("creates with failure rate", func(t *testing.T) {
		m := NewMockMarketDataProvider(WithFailureRate(0.5, ErrNetworkFailure))

		if m.failureInjector == nil {
			t.Fatal("failure injector should be initialized")
		}
	})
}

func TestMockMarketDataProvider_GetStockPrice(t *testing.T) {
	t.Run("returns configured price", func(t *testing.T) {
		m := NewMockMarketDataProvider()
		expectedPrice := &types.StockPrice{
			Symbol:        "AAPL",
			Price:         150.0,
			Change:        2.5,
			ChangePercent: 1.7,
			Volume:        1000000,
			Timestamp:     time.Now(),
		}
		m.SetStockPrice("AAPL", expectedPrice)

		price, err := m.GetStockPrice(context.Background(), "AAPL")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if price.Symbol != expectedPrice.Symbol {
			t.Errorf("expected symbol %s, got %s", expectedPrice.Symbol, price.Symbol)
		}
		if price.Price != expectedPrice.Price {
			t.Errorf("expected price %f, got %f", expectedPrice.Price, price.Price)
		}
	})

	t.Run("returns default price for unconfigured symbol", func(t *testing.T) {
		m := NewMockMarketDataProvider()

		price, err := m.GetStockPrice(context.Background(), "UNKNOWN")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if price.Symbol != "UNKNOWN" {
			t.Errorf("expected symbol UNKNOWN, got %s", price.Symbol)
		}
		if price.Price != 100.0 {
			t.Errorf("expected default price 100.0, got %f", price.Price)
		}
	})

	t.Run("respects context cancellation", func(t *testing.T) {
		m := NewMockMarketDataProvider(WithResponseDelay(1 * time.Second))

		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		_, err := m.GetStockPrice(ctx, "AAPL")
		if err != context.Canceled {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("tracks call statistics", func(t *testing.T) {
		m := NewMockMarketDataProvider()

		m.GetStockPrice(context.Background(), "AAPL")
		m.GetStockPrice(context.Background(), "GOOGL")

		if m.GetCallStats().GetCallCount("GetStockPrice") != 2 {
			t.Errorf("expected 2 calls, got %d", m.GetCallStats().GetCallCount("GetStockPrice"))
		}
	})

	t.Run("applies response delay", func(t *testing.T) {
		m := NewMockMarketDataProvider(WithResponseDelay(50 * time.Millisecond))

		start := time.Now()
		_, err := m.GetStockPrice(context.Background(), "AAPL")
		elapsed := time.Since(start)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if elapsed < 50*time.Millisecond {
			t.Errorf("expected at least 50ms delay, got %v", elapsed)
		}
	})

	t.Run("returns error on rate limit", func(t *testing.T) {
		m := NewMockMarketDataProvider(WithRateLimiting(100, 1))

		// First request should succeed
		_, err := m.GetStockPrice(context.Background(), "AAPL")
		if err != nil {
			t.Fatalf("first request should succeed: %v", err)
		}

		// Second request should fail (burst exhausted)
		_, err = m.GetStockPrice(context.Background(), "AAPL")
		if err != ErrRateLimited {
			t.Errorf("expected ErrRateLimited, got %v", err)
		}
	})

	t.Run("returns error on injected failure", func(t *testing.T) {
		pattern := []bool{false, true} // second request fails
		m := NewMockMarketDataProvider(WithDeterministicFailures(pattern, ErrNetworkFailure))

		// First request succeeds
		_, err := m.GetStockPrice(context.Background(), "AAPL")
		if err != nil {
			t.Fatalf("first request should succeed: %v", err)
		}

		// Second request fails
		_, err = m.GetStockPrice(context.Background(), "AAPL")
		if err != ErrNetworkFailure {
			t.Errorf("expected ErrNetworkFailure, got %v", err)
		}
	})
}

func TestMockMarketDataProvider_GetOptionsChain(t *testing.T) {
	t.Run("returns configured chain", func(t *testing.T) {
		m := NewMockMarketDataProvider()
		expiry := time.Now().AddDate(0, 1, 0)
		expectedChain := &types.OptionsChain{
			UnderlyingSymbol: "AAPL",
			UnderlyingPrice:  150.0,
			Expiry:           expiry,
			Calls:            map[float64]types.Option{160: {Strike: 160, Bid: 1.5, Ask: 1.7}},
			Puts:             map[float64]types.Option{140: {Strike: 140, Bid: 2.0, Ask: 2.2}},
			FetchedAt:        time.Now(),
		}
		m.SetOptionsChain("AAPL", expectedChain)

		chain, err := m.GetOptionsChain(context.Background(), "AAPL", expiry)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if chain.UnderlyingSymbol != expectedChain.UnderlyingSymbol {
			t.Errorf("expected symbol %s, got %s", expectedChain.UnderlyingSymbol, chain.UnderlyingSymbol)
		}
		if len(chain.Calls) != 1 {
			t.Errorf("expected 1 call, got %d", len(chain.Calls))
		}
	})

	t.Run("returns empty chain for unconfigured", func(t *testing.T) {
		m := NewMockMarketDataProvider()
		expiry := time.Now().AddDate(0, 1, 0)

		chain, err := m.GetOptionsChain(context.Background(), "UNKNOWN", expiry)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if chain.UnderlyingSymbol != "UNKNOWN" {
			t.Errorf("expected symbol UNKNOWN, got %s", chain.UnderlyingSymbol)
		}
		if len(chain.Calls) != 0 {
			t.Errorf("expected empty calls, got %d", len(chain.Calls))
		}
	})
}

func TestMockMarketDataProvider_StreamPrices(t *testing.T) {
	t.Run("creates stream channel", func(t *testing.T) {
		m := NewMockMarketDataProvider()

		ch, err := m.StreamPrices(context.Background(), []string{"AAPL", "GOOGL"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ch == nil {
			t.Fatal("channel should not be nil")
		}

		m.CloseStream()
	})

	t.Run("receives price updates", func(t *testing.T) {
		m := NewMockMarketDataProvider()

		ch, _ := m.StreamPrices(context.Background(), []string{"AAPL"})

		update := &types.PriceUpdate{
			Symbol:    "AAPL",
			Price:     152.0,
			Bid:       151.9,
			Ask:       152.1,
			Volume:    1000,
			Timestamp: time.Now(),
		}

		sent := m.SendPriceUpdate(update)
		if !sent {
			t.Fatal("failed to send update")
		}

		select {
		case received := <-ch:
			if received.Symbol != update.Symbol {
				t.Errorf("expected symbol %s, got %s", update.Symbol, received.Symbol)
			}
			if received.Price != update.Price {
				t.Errorf("expected price %f, got %f", update.Price, received.Price)
			}
		case <-time.After(100 * time.Millisecond):
			t.Fatal("timeout waiting for update")
		}

		m.CloseStream()
	})

	t.Run("closes on context cancel", func(t *testing.T) {
		m := NewMockMarketDataProvider()
		ctx, cancel := context.WithCancel(context.Background())

		ch, _ := m.StreamPrices(ctx, []string{"AAPL"})

		cancel()

		// Give time for goroutine to close channel
		time.Sleep(10 * time.Millisecond)

		// Channel should be closed
		select {
		case _, ok := <-ch:
			if ok {
				// Might get buffered data, try again
				select {
				case _, ok := <-ch:
					if ok {
						t.Error("channel should be closed after context cancel")
					}
				case <-time.After(50 * time.Millisecond):
					t.Error("channel should be closed")
				}
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("should not timeout reading from closed channel")
		}
	})

	t.Run("returns false when stream not active", func(t *testing.T) {
		m := NewMockMarketDataProvider()

		update := &types.PriceUpdate{Symbol: "AAPL", Price: 100}
		sent := m.SendPriceUpdate(update)

		if sent {
			t.Error("should return false when no stream is active")
		}
	})
}

func TestMockMarketDataProvider_IsMarketOpen(t *testing.T) {
	t.Run("returns configured value", func(t *testing.T) {
		m := NewMockMarketDataProvider()

		// Default is open
		open, err := m.IsMarketOpen(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !open {
			t.Error("expected market to be open by default")
		}

		// Set to closed
		m.SetMarketOpen(false)
		open, err = m.IsMarketOpen(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if open {
			t.Error("expected market to be closed")
		}
	})
}

func TestMockMarketDataProvider_Reset(t *testing.T) {
	t.Run("clears all state", func(t *testing.T) {
		m := NewMockMarketDataProvider(WithRateLimiting(10, 1))

		// Set up some state
		m.SetStockPrice("AAPL", &types.StockPrice{Symbol: "AAPL", Price: 150})
		m.SetMarketOpen(false)
		m.GetStockPrice(context.Background(), "AAPL") // Exhaust rate limit

		// Reset
		m.Reset()

		// Verify state is cleared
		open, _ := m.IsMarketOpen(context.Background())
		if !open {
			t.Error("market should be open after reset")
		}

		if m.GetCallStats().GetTotalCalls() != 1 { // Only the IsMarketOpen call
			t.Errorf("call stats should be cleared, got %d calls", m.GetCallStats().GetTotalCalls())
		}
	})
}

func TestMockMarketDataProvider_FailureStats(t *testing.T) {
	t.Run("returns zero when no injector", func(t *testing.T) {
		m := NewMockMarketDataProvider()

		req, fail, consec := m.GetFailureStats()
		if req != 0 || fail != 0 || consec != 0 {
			t.Errorf("expected all zeros, got %d, %d, %d", req, fail, consec)
		}
	})

	t.Run("returns stats from injector", func(t *testing.T) {
		pattern := []bool{true, true, false}
		m := NewMockMarketDataProvider(WithDeterministicFailures(pattern, nil))

		m.GetStockPrice(context.Background(), "A")
		m.GetStockPrice(context.Background(), "B")
		m.GetStockPrice(context.Background(), "C")

		req, fail, _ := m.GetFailureStats()
		if req != 3 {
			t.Errorf("expected 3 requests, got %d", req)
		}
		if fail != 2 {
			t.Errorf("expected 2 failures, got %d", fail)
		}
	})
}
