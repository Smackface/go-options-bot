package mocks

import (
	"context"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
)

func TestNewMockBrokerService(t *testing.T) {
	t.Run("creates with default config", func(t *testing.T) {
		m := NewMockBrokerService()

		if m.config == nil {
			t.Fatal("config should not be nil")
		}
		if m.callStats == nil {
			t.Fatal("callStats should not be nil")
		}
		if m.accountBalance == nil {
			t.Fatal("accountBalance should not be nil")
		}
		if m.accountBalance.Cash != 100000 {
			t.Errorf("expected default cash 100000, got %f", m.accountBalance.Cash)
		}
	})

	t.Run("creates with custom balance", func(t *testing.T) {
		balance := &AccountBalance{Cash: 50000, BuyingPower: 50000, TotalEquity: 50000}
		m := NewMockBrokerService(WithInitialBalance(balance))

		if m.accountBalance.Cash != 50000 {
			t.Errorf("expected cash 50000, got %f", m.accountBalance.Cash)
		}
	})

	t.Run("creates with slippage", func(t *testing.T) {
		m := NewMockBrokerService(WithSlippage(10)) // 10 bps

		if m.slippageBps != 10 {
			t.Errorf("expected slippage 10 bps, got %d", m.slippageBps)
		}
	})

	t.Run("creates with commission", func(t *testing.T) {
		m := NewMockBrokerService(WithCommission(0.001))

		if m.commissionRate != 0.001 {
			t.Errorf("expected commission 0.001, got %f", m.commissionRate)
		}
	})
}

func TestMockBrokerService_SubmitOrder(t *testing.T) {
	t.Run("submits order successfully", func(t *testing.T) {
		m := NewMockBrokerService()

		order := &Order{
			Symbol:     "AAPL",
			Side:       types.Buy,
			Quantity:   10,
			OrderType:  Limit,
			LimitPrice: 150.0,
			TimeInForce: Day,
		}

		result, err := m.SubmitOrder(context.Background(), order)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if result.OrderID == "" {
			t.Error("order ID should not be empty")
		}
		if result.FilledQty != 10 {
			t.Errorf("expected filled qty 10, got %d", result.FilledQty)
		}
		if result.FilledPrice != 150.0 {
			t.Errorf("expected filled price 150.0, got %f", result.FilledPrice)
		}
	})

	t.Run("applies slippage on buy", func(t *testing.T) {
		m := NewMockBrokerService(WithSlippage(100)) // 100 bps = 1%

		order := &Order{
			Symbol:      "AAPL",
			Side:        types.Buy,
			Quantity:    10,
			OrderType:   Limit,
			LimitPrice:  100.0,
			TimeInForce: Day,
		}

		result, err := m.SubmitOrder(context.Background(), order)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Buy with 1% slippage should be 101.0
		if result.FilledPrice != 101.0 {
			t.Errorf("expected filled price 101.0 (with slippage), got %f", result.FilledPrice)
		}
	})

	t.Run("applies slippage on sell", func(t *testing.T) {
		m := NewMockBrokerService(WithSlippage(100)) // 100 bps = 1%

		order := &Order{
			Symbol:      "AAPL",
			Side:        types.Sell,
			Quantity:    10,
			OrderType:   Limit,
			LimitPrice:  100.0,
			TimeInForce: Day,
		}

		result, err := m.SubmitOrder(context.Background(), order)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Sell with 1% slippage should be ~99.01
		expectedPrice := 100.0 / 1.01
		if result.FilledPrice < expectedPrice-0.01 || result.FilledPrice > expectedPrice+0.01 {
			t.Errorf("expected filled price ~%f (with slippage), got %f", expectedPrice, result.FilledPrice)
		}
	})

	t.Run("calculates commission", func(t *testing.T) {
		m := NewMockBrokerService(WithCommission(0.001)) // 0.1%

		order := &Order{
			Symbol:      "AAPL",
			Side:        types.Buy,
			Quantity:    10,
			OrderType:   Limit,
			LimitPrice:  100.0,
			TimeInForce: Day,
		}

		result, err := m.SubmitOrder(context.Background(), order)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Commission = 10 * 100 * 0.001 = 1.0
		if result.Commission != 1.0 {
			t.Errorf("expected commission 1.0, got %f", result.Commission)
		}
	})

	t.Run("tracks call statistics", func(t *testing.T) {
		m := NewMockBrokerService()

		order := &Order{Symbol: "AAPL", Quantity: 10, OrderType: Market}
		m.SubmitOrder(context.Background(), order)

		if m.GetCallStats().GetCallCount("SubmitOrder") != 1 {
			t.Errorf("expected 1 call, got %d", m.GetCallStats().GetCallCount("SubmitOrder"))
		}
	})

	t.Run("returns error on rate limit", func(t *testing.T) {
		config := DefaultMockConfig()
		config.RateLimitEnabled = true
		config.RateLimitPerSecond = 100
		config.RateLimitBurst = 1
		m := NewMockBrokerService(WithBrokerConfig(config))

		order := &Order{Symbol: "AAPL", Quantity: 10, OrderType: Market}

		// First should succeed
		_, err := m.SubmitOrder(context.Background(), order)
		if err != nil {
			t.Fatalf("first request should succeed: %v", err)
		}

		// Second should fail
		_, err = m.SubmitOrder(context.Background(), order)
		if err != ErrRateLimited {
			t.Errorf("expected ErrRateLimited, got %v", err)
		}
	})
}

func TestMockBrokerService_CancelOrder(t *testing.T) {
	t.Run("cancels existing order", func(t *testing.T) {
		m := NewMockBrokerService()

		order := &Order{ID: "TEST-001", Symbol: "AAPL", Quantity: 10}
		m.SubmitOrder(context.Background(), order)

		err := m.CancelOrder(context.Background(), "TEST-001")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Check status is cancelled
		status, _ := m.GetOrderStatus(context.Background(), "TEST-001")
		if status.Status != "cancelled" {
			t.Errorf("expected status cancelled, got %s", status.Status)
		}
	})

	t.Run("returns error for unknown order", func(t *testing.T) {
		m := NewMockBrokerService()

		err := m.CancelOrder(context.Background(), "UNKNOWN")
		if err != ErrOrderNotFound {
			t.Errorf("expected ErrOrderNotFound, got %v", err)
		}
	})
}

func TestMockBrokerService_GetOrderStatus(t *testing.T) {
	t.Run("returns status for existing order", func(t *testing.T) {
		m := NewMockBrokerService()

		order := &Order{ID: "TEST-002", Symbol: "AAPL", Quantity: 10, OrderType: Market}
		m.SubmitOrder(context.Background(), order)

		status, err := m.GetOrderStatus(context.Background(), "TEST-002")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if status.OrderID != "TEST-002" {
			t.Errorf("expected order ID TEST-002, got %s", status.OrderID)
		}
		if status.Status != "filled" {
			t.Errorf("expected status filled, got %s", status.Status)
		}
		if status.FilledQty != 10 {
			t.Errorf("expected filled qty 10, got %d", status.FilledQty)
		}
	})

	t.Run("returns error for unknown order", func(t *testing.T) {
		m := NewMockBrokerService()

		_, err := m.GetOrderStatus(context.Background(), "UNKNOWN")
		if err != ErrOrderNotFound {
			t.Errorf("expected ErrOrderNotFound, got %v", err)
		}
	})
}

func TestMockBrokerService_GetPositions(t *testing.T) {
	t.Run("returns configured positions", func(t *testing.T) {
		m := NewMockBrokerService()

		positions := []*types.Position{
			{ID: "POS-1", Symbol: "AAPL", Quantity: 10, EntryPrice: 150},
			{ID: "POS-2", Symbol: "GOOGL", Quantity: 5, EntryPrice: 100},
		}
		m.SetPositions(positions)

		result, err := m.GetPositions(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result) != 2 {
			t.Errorf("expected 2 positions, got %d", len(result))
		}
	})

	t.Run("returns empty slice by default", func(t *testing.T) {
		m := NewMockBrokerService()

		result, err := m.GetPositions(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result) != 0 {
			t.Errorf("expected 0 positions, got %d", len(result))
		}
	})
}

func TestMockBrokerService_GetAccountBalance(t *testing.T) {
	t.Run("returns configured balance", func(t *testing.T) {
		balance := &AccountBalance{
			Cash:           50000,
			BuyingPower:    100000,
			PortfolioValue: 75000,
			TotalEquity:    125000,
			Timestamp:      time.Now(),
		}
		m := NewMockBrokerService(WithInitialBalance(balance))

		result, err := m.GetAccountBalance(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if result.Cash != 50000 {
			t.Errorf("expected cash 50000, got %f", result.Cash)
		}
		if result.TotalEquity != 125000 {
			t.Errorf("expected equity 125000, got %f", result.TotalEquity)
		}
	})

	t.Run("can update balance", func(t *testing.T) {
		m := NewMockBrokerService()

		newBalance := &AccountBalance{Cash: 75000, TotalEquity: 75000}
		m.SetAccountBalance(newBalance)

		result, _ := m.GetAccountBalance(context.Background())
		if result.Cash != 75000 {
			t.Errorf("expected updated cash 75000, got %f", result.Cash)
		}
	})
}

func TestMockBrokerService_Reset(t *testing.T) {
	t.Run("clears all state", func(t *testing.T) {
		m := NewMockBrokerService()

		// Set up state
		order := &Order{ID: "TEST", Symbol: "AAPL", Quantity: 10}
		m.SubmitOrder(context.Background(), order)
		m.SetPositions([]*types.Position{{ID: "POS-1"}})
		m.SetAccountBalance(&AccountBalance{Cash: 50000})

		// Reset
		m.Reset()

		// Verify cleared
		positions, _ := m.GetPositions(context.Background())
		if len(positions) != 0 {
			t.Error("positions should be cleared after reset")
		}

		balance, _ := m.GetAccountBalance(context.Background())
		if balance.Cash != 100000 {
			t.Errorf("balance should be reset to default, got %f", balance.Cash)
		}
	})
}
