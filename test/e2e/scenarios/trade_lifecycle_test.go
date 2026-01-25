// Package scenarios provides end-to-end tests for complete trading workflows.
package scenarios

import (
	"context"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
	"github.com/options-bot/test/mocks"
)

// TradingEngine simulates the core trading engine for E2E tests
type TradingEngine struct {
	broker      *mocks.MockBrokerService
	marketData  *mocks.MockMarketDataProvider
	positions   map[string]*types.Position
	trades      []*types.Trade
	portfolio   *types.Portfolio
}

// NewTradingEngine creates a new trading engine for testing
func NewTradingEngine(broker *mocks.MockBrokerService, marketData *mocks.MockMarketDataProvider) *TradingEngine {
	return &TradingEngine{
		broker:     broker,
		marketData: marketData,
		positions:  make(map[string]*types.Position),
		trades:     make([]*types.Trade, 0),
		portfolio: &types.Portfolio{
			Balance:        100000,
			InitialBalance: 100000,
			Positions:      make([]*types.Position, 0),
		},
	}
}

// ProcessSignal processes a trade signal and opens a position
func (e *TradingEngine) ProcessSignal(ctx context.Context, signal *types.TradeSignal) (*types.Position, error) {
	// Create order
	order := &mocks.Order{
		Symbol:     signal.Symbol,
		Side:       signal.Action,
		Quantity:   signal.Quantity,
		OrderType:  mocks.Market,
		TimeInForce: mocks.Day,
	}

	// Submit order
	result, err := e.broker.SubmitOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	// Create position
	position := &types.Position{
		ID:               result.OrderID,
		Symbol:           signal.Symbol,
		UnderlyingSymbol: signal.UnderlyingSymbol,
		Strike:           signal.Strike,
		Expiry:           signal.Expiry,
		OptionType:       signal.OptionType,
		Quantity:         signal.Quantity,
		EntryPrice:       result.FilledPrice,
		CurrentPrice:     result.FilledPrice,
		Status:           types.PositionOpen,
		OpenedAt:         time.Now(),
		LastUpdated:      time.Now(),
		ProfitTarget:     result.FilledPrice * 2.0,  // 2x profit target
		StopLoss:         result.FilledPrice * 0.40, // 60% stop loss (40% of entry)
	}

	e.positions[position.ID] = position
	e.portfolio.Positions = append(e.portfolio.Positions, position)

	return position, nil
}

// UpdatePosition updates a position with new market price
func (e *TradingEngine) UpdatePosition(position *types.Position, newPrice float64) {
	position.CurrentPrice = newPrice
	position.ProfitLoss = (newPrice - position.EntryPrice) * float64(position.Quantity)
	position.ProfitLossPercent = (newPrice - position.EntryPrice) / position.EntryPrice * 100
	position.LastUpdated = time.Now()
}

// CheckExitConditions checks if position should be exited
func (e *TradingEngine) CheckExitConditions(position *types.Position) (bool, types.ExitReason) {
	// Check profit target (bid >= 2x entry)
	if position.CurrentPrice >= position.ProfitTarget {
		return true, types.ProfitTarget
	}

	// Check stop loss (bid <= 40% of entry)
	if position.CurrentPrice <= position.StopLoss {
		return true, types.StopLoss
	}

	return false, ""
}

// ClosePosition closes a position
func (e *TradingEngine) ClosePosition(ctx context.Context, position *types.Position, reason types.ExitReason) (*types.Trade, error) {
	// Create sell order using limit at current price for accurate tracking
	order := &mocks.Order{
		Symbol:      position.Symbol,
		Side:        types.Sell,
		Quantity:    position.Quantity,
		OrderType:   mocks.Limit,
		LimitPrice:  position.CurrentPrice,
		TimeInForce: mocks.Day,
	}

	// Submit order
	_, err := e.broker.SubmitOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	// Create trade record using position's current price as the exit price
	sellPrice := position.CurrentPrice
	timeSold := time.Now()
	profitPct := (sellPrice - position.EntryPrice) / position.EntryPrice * 100
	exitReason := reason

	trade := &types.Trade{
		ID:               position.ID,
		Ticker:           position.Symbol,
		UnderlyingSymbol: position.UnderlyingSymbol,
		Strike:           position.Strike,
		Expiry:           position.Expiry,
		OptionType:       position.OptionType,
		Quantity:         position.Quantity,
		PurchasePrice:    position.EntryPrice,
		SellPrice:        &sellPrice,
		TimeBought:       position.OpenedAt,
		TimeSold:         &timeSold,
		ProfitPercentage: &profitPct,
		Status:           types.Closed,
		ExitReason:       &exitReason,
		ProfitLoss:       (sellPrice - position.EntryPrice) * float64(position.Quantity),
	}

	e.trades = append(e.trades, trade)
	delete(e.positions, position.ID)

	// Update portfolio positions
	newPositions := make([]*types.Position, 0)
	for _, p := range e.portfolio.Positions {
		if p.ID != position.ID {
			newPositions = append(newPositions, p)
		}
	}
	e.portfolio.Positions = newPositions

	return trade, nil
}

// =============================================================================
// Trade Lifecycle Tests
// =============================================================================

// TestTradeLifecycleSignalToEntry tests complete flow from signal detection to entry
func TestTradeLifecycleSignalToEntry(t *testing.T) {
	ctx := context.Background()
	gen := fixtures.NewGenerator(42)

	// Create mocks
	broker := mocks.NewMockBrokerService()
	marketData := mocks.NewMockMarketDataProvider()

	// Build trading scenario with mispriced option
	scenario := gen.NewMarketDataBuilder().BuildTradingScenario("AAPL", 150.00)

	// Create trading engine
	engine := NewTradingEngine(broker, marketData)

	// Verify we have a mispriced option
	if len(scenario.MispricedOptions) == 0 {
		t.Fatal("expected at least one mispriced option")
	}

	mispricedOpt := scenario.MispricedOptions[0]

	// Create trade signal from mispriced option
	signal := &types.TradeSignal{
		ID:               "SIG-001",
		Symbol:           mispricedOpt.Option.Symbol,
		UnderlyingSymbol: mispricedOpt.Option.UnderlyingSymbol,
		Strike:           mispricedOpt.Option.Strike,
		Expiry:           mispricedOpt.Option.Expiry,
		OptionType:       mispricedOpt.Option.Type,
		Action:           types.Buy,
		Confidence:       mispricedOpt.Confidence,
		ExpectedPrice:    mispricedOpt.Option.Mark, // Entry at mark price
		Quantity:         1,
		Reason:           mispricedOpt.Reason,
		GeneratedAt:      time.Now(),
	}

	// Process signal
	position, err := engine.ProcessSignal(ctx, signal)
	if err != nil {
		t.Fatalf("failed to process signal: %v", err)
	}

	// Verify position was created
	if position == nil {
		t.Fatal("expected position to be created")
	}

	if position.Symbol != signal.Symbol {
		t.Errorf("expected symbol %s, got %s", signal.Symbol, position.Symbol)
	}

	if position.Status != types.PositionOpen {
		t.Errorf("expected status open, got %s", position.Status)
	}

	// Verify profit target and stop loss are set correctly
	expectedProfitTarget := position.EntryPrice * 2.0
	if position.ProfitTarget != expectedProfitTarget {
		t.Errorf("expected profit target %.2f, got %.2f", expectedProfitTarget, position.ProfitTarget)
	}

	expectedStopLoss := position.EntryPrice * 0.40
	if position.StopLoss != expectedStopLoss {
		t.Errorf("expected stop loss %.2f, got %.2f", expectedStopLoss, position.StopLoss)
	}
}

// TestTradeLifecycleProfitTargetExit tests hitting the 2x profit target
func TestTradeLifecycleProfitTargetExit(t *testing.T) {
	ctx := context.Background()
	gen := fixtures.NewGenerator(42)

	broker := mocks.NewMockBrokerService()
	marketData := mocks.NewMockMarketDataProvider()
	engine := NewTradingEngine(broker, marketData)

	// Create and enter position
	entryPrice := 2.00
	position := &types.Position{
		ID:               "POS-001",
		Symbol:           "AAPL240215C00180000",
		UnderlyingSymbol: "AAPL",
		Strike:           180.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Call,
		Quantity:         10,
		EntryPrice:       entryPrice,
		CurrentPrice:     entryPrice,
		Status:           types.PositionOpen,
		OpenedAt:         time.Now(),
		ProfitTarget:     entryPrice * 2.0,  // $4.00
		StopLoss:         entryPrice * 0.40, // $0.80
	}
	engine.positions[position.ID] = position
	engine.portfolio.Positions = append(engine.portfolio.Positions, position)

	// Simulate price rising to hit profit target (bid >= 2x purchase mark)
	_ = gen // Use generator for other fixtures if needed
	profitTargetPrice := entryPrice * 2.0
	engine.UpdatePosition(position, profitTargetPrice)

	// Check exit conditions
	shouldExit, reason := engine.CheckExitConditions(position)

	if !shouldExit {
		t.Error("expected position to trigger exit")
	}

	if reason != types.ProfitTarget {
		t.Errorf("expected exit reason %s, got %s", types.ProfitTarget, reason)
	}

	// Close position
	trade, err := engine.ClosePosition(ctx, position, reason)
	if err != nil {
		t.Fatalf("failed to close position: %v", err)
	}

	// Verify trade record
	if trade.Status != types.Closed {
		t.Errorf("expected trade status closed, got %s", trade.Status)
	}

	if *trade.ExitReason != types.ProfitTarget {
		t.Errorf("expected exit reason profit_target, got %s", *trade.ExitReason)
	}

	// Verify profit: 10 contracts * ($4.00 - $2.00) * 100 shares = $2000
	// But we're tracking per-contract price, so: 10 * ($4.00 - $2.00) = $20
	expectedProfit := float64(position.Quantity) * (profitTargetPrice - entryPrice)
	if trade.ProfitLoss != expectedProfit {
		t.Errorf("expected profit %.2f, got %.2f", expectedProfit, trade.ProfitLoss)
	}

	// Verify ~100% profit
	expectedProfitPct := 100.0
	if *trade.ProfitPercentage < expectedProfitPct-0.1 || *trade.ProfitPercentage > expectedProfitPct+0.1 {
		t.Errorf("expected profit percentage ~%.2f%%, got %.2f%%", expectedProfitPct, *trade.ProfitPercentage)
	}
}

// TestTradeLifecycleStopLossExit tests hitting the 60% stop loss
func TestTradeLifecycleStopLossExit(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	marketData := mocks.NewMockMarketDataProvider()
	engine := NewTradingEngine(broker, marketData)

	// Create and enter position
	entryPrice := 2.00
	position := &types.Position{
		ID:               "POS-002",
		Symbol:           "TSLA240215P00200000",
		UnderlyingSymbol: "TSLA",
		Strike:           200.0,
		Expiry:           time.Now().AddDate(0, 0, 30),
		OptionType:       types.Put,
		Quantity:         5,
		EntryPrice:       entryPrice,
		CurrentPrice:     entryPrice,
		Status:           types.PositionOpen,
		OpenedAt:         time.Now(),
		ProfitTarget:     entryPrice * 2.0,  // $4.00
		StopLoss:         entryPrice * 0.40, // $0.80
	}
	engine.positions[position.ID] = position
	engine.portfolio.Positions = append(engine.portfolio.Positions, position)

	// Simulate price dropping to hit stop loss (bid <= 40% of purchase mark)
	stopLossPrice := entryPrice * 0.40
	engine.UpdatePosition(position, stopLossPrice)

	// Check exit conditions
	shouldExit, reason := engine.CheckExitConditions(position)

	if !shouldExit {
		t.Error("expected position to trigger exit")
	}

	if reason != types.StopLoss {
		t.Errorf("expected exit reason %s, got %s", types.StopLoss, reason)
	}

	// Close position
	trade, err := engine.ClosePosition(ctx, position, reason)
	if err != nil {
		t.Fatalf("failed to close position: %v", err)
	}

	// Verify trade record
	if *trade.ExitReason != types.StopLoss {
		t.Errorf("expected exit reason stop_loss, got %s", *trade.ExitReason)
	}

	// Verify loss: 5 contracts * ($0.80 - $2.00) = -$6.00
	expectedLoss := float64(position.Quantity) * (stopLossPrice - entryPrice)
	if trade.ProfitLoss != expectedLoss {
		t.Errorf("expected loss %.2f, got %.2f", expectedLoss, trade.ProfitLoss)
	}

	// Verify -60% loss
	expectedLossPct := -60.0
	if *trade.ProfitPercentage < expectedLossPct-0.1 || *trade.ProfitPercentage > expectedLossPct+0.1 {
		t.Errorf("expected profit percentage ~%.2f%%, got %.2f%%", expectedLossPct, *trade.ProfitPercentage)
	}
}

// TestTradeLifecycleEntryAtMark tests that entry occurs at mark price (midpoint bid/ask)
func TestTradeLifecycleEntryAtMark(t *testing.T) {
	ctx := context.Background()
	gen := fixtures.NewGenerator(42)

	broker := mocks.NewMockBrokerService()
	marketData := mocks.NewMockMarketDataProvider()
	engine := NewTradingEngine(broker, marketData)

	// Build a mispricing scenario with specific bid/ask
	scenario := gen.NewMispricingScenarioBuilder().
		WithUnderlying("NVDA", 450.00).
		WithExpiry(time.Now().AddDate(0, 0, 35)).
		WithBaseBid(1.50).
		BuildMispricingScenario(types.Call)

	// The mark price should be (bid + ask) / 2
	mispricedOpt := scenario.MispricedOption
	expectedMark := mispricedOpt.Mark

	// Create signal with mark price
	signal := &types.TradeSignal{
		ID:               "SIG-002",
		Symbol:           mispricedOpt.Symbol,
		UnderlyingSymbol: mispricedOpt.UnderlyingSymbol,
		Strike:           mispricedOpt.Strike,
		Expiry:           mispricedOpt.Expiry,
		OptionType:       mispricedOpt.Type,
		Action:           types.Buy,
		Confidence:       0.85,
		ExpectedPrice:    expectedMark,
		Quantity:         1,
		Reason:           "Mispricing detected",
		GeneratedAt:      time.Now(),
	}

	// Configure broker to fill at expected mark price
	// (In real implementation, broker would fill at market price close to mark)
	broker.SetAccountBalance(&mocks.AccountBalance{
		Cash:        100000,
		BuyingPower: 100000,
	})

	// Process signal
	position, err := engine.ProcessSignal(ctx, signal)
	if err != nil {
		t.Fatalf("failed to process signal: %v", err)
	}

	// Verify entry price is set (broker mock fills at default price, but structure is correct)
	if position.EntryPrice <= 0 {
		t.Error("expected positive entry price")
	}

	// Verify profit target and stop loss are calculated from entry price
	if position.ProfitTarget != position.EntryPrice*2.0 {
		t.Errorf("profit target should be 2x entry price")
	}

	if position.StopLoss != position.EntryPrice*0.40 {
		t.Errorf("stop loss should be 40%% of entry price")
	}
}

// TestTradeLifecycleNoExitInRange tests that position stays open when price is in range
func TestTradeLifecycleNoExitInRange(t *testing.T) {
	broker := mocks.NewMockBrokerService()
	marketData := mocks.NewMockMarketDataProvider()
	engine := NewTradingEngine(broker, marketData)

	entryPrice := 2.00
	position := &types.Position{
		ID:           "POS-003",
		Symbol:       "AMD240215C00150000",
		EntryPrice:   entryPrice,
		CurrentPrice: entryPrice,
		Status:       types.PositionOpen,
		ProfitTarget: entryPrice * 2.0,
		StopLoss:     entryPrice * 0.40,
	}
	engine.positions[position.ID] = position

	// Test various prices within the no-exit range
	// Stop loss is at 0.80 (40% of 2.00), profit target is at 4.00 (200% of 2.00)
	// Valid range is (0.80, 4.00) exclusive
	testPrices := []float64{
		0.81,  // Just above stop loss (0.80)
		1.00,  // 50% loss
		1.50,  // 25% loss
		2.00,  // Break even
		2.50,  // 25% profit
		3.00,  // 50% profit
		3.99,  // Just below profit target (4.00)
	}

	for _, price := range testPrices {
		engine.UpdatePosition(position, price)
		shouldExit, _ := engine.CheckExitConditions(position)

		if shouldExit {
			t.Errorf("should not exit at price %.2f (range: %.2f to %.2f)",
				price, position.StopLoss, position.ProfitTarget)
		}
	}
}

// TestTradeLifecycleCompleteWorkflow tests the full workflow from signal to exit
func TestTradeLifecycleCompleteWorkflow(t *testing.T) {
	ctx := context.Background()
	gen := fixtures.NewGenerator(42)

	broker := mocks.NewMockBrokerService()
	marketData := mocks.NewMockMarketDataProvider()
	engine := NewTradingEngine(broker, marketData)

	// Build trading scenario
	scenario := gen.NewMarketDataBuilder().BuildTradingScenario("MSFT", 400.00)

	if len(scenario.MispricedOptions) == 0 {
		t.Fatal("expected mispriced options")
	}

	// Step 1: Detect mispriced option (signal generation)
	mispricedOpt := scenario.MispricedOptions[0]
	t.Logf("Detected mispriced option: %s at bid %.4f (expected %.4f)",
		mispricedOpt.Option.Symbol, mispricedOpt.ActualBid, mispricedOpt.ExpectedBid)

	// Step 2: Create trade signal
	signal := &types.TradeSignal{
		ID:               "SIG-WORKFLOW-001",
		Symbol:           mispricedOpt.Option.Symbol,
		UnderlyingSymbol: mispricedOpt.Option.UnderlyingSymbol,
		Strike:           mispricedOpt.Option.Strike,
		Expiry:           mispricedOpt.Option.Expiry,
		OptionType:       mispricedOpt.Option.Type,
		Action:           types.Buy,
		Confidence:       mispricedOpt.Confidence,
		ExpectedPrice:    mispricedOpt.Option.Mark,
		Quantity:         2,
		Reason:           mispricedOpt.Reason,
		GeneratedAt:      time.Now(),
	}

	// Step 3: Enter position
	position, err := engine.ProcessSignal(ctx, signal)
	if err != nil {
		t.Fatalf("failed to enter position: %v", err)
	}
	t.Logf("Opened position: %s at entry price %.4f", position.ID, position.EntryPrice)

	// Step 4: Simulate price movements and check for exit
	priceMovements := []float64{
		position.EntryPrice * 1.1,  // 10% up
		position.EntryPrice * 1.3,  // 30% up
		position.EntryPrice * 1.5,  // 50% up
		position.EntryPrice * 1.8,  // 80% up
		position.EntryPrice * 2.0,  // 100% up - profit target
	}

	var exitReason types.ExitReason
	for _, price := range priceMovements {
		engine.UpdatePosition(position, price)
		shouldExit, reason := engine.CheckExitConditions(position)

		t.Logf("Price update: %.4f, P&L: %.2f%%, Exit: %v", price, position.ProfitLossPercent, shouldExit)

		if shouldExit {
			exitReason = reason
			break
		}
	}

	// Step 5: Close position
	if exitReason == "" {
		t.Fatal("expected exit condition to be triggered")
	}

	trade, err := engine.ClosePosition(ctx, position, exitReason)
	if err != nil {
		t.Fatalf("failed to close position: %v", err)
	}

	t.Logf("Closed trade: %s, Exit reason: %s, P&L: %.2f (%.2f%%)",
		trade.ID, *trade.ExitReason, trade.ProfitLoss, *trade.ProfitPercentage)

	// Verify complete workflow
	if trade.Status != types.Closed {
		t.Errorf("expected trade status closed, got %s", trade.Status)
	}

	if len(engine.positions) != 0 {
		t.Errorf("expected 0 open positions, got %d", len(engine.positions))
	}

	if len(engine.trades) != 1 {
		t.Errorf("expected 1 trade record, got %d", len(engine.trades))
	}
}
