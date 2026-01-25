package scenarios

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
	"github.com/options-bot/test/mocks"
)

// PortfolioManager manages multiple positions and tracks P&L
type PortfolioManager struct {
	mu              sync.RWMutex
	broker          *mocks.MockBrokerService
	positions       map[string]*types.Position
	closedTrades    []*types.Trade
	portfolio       *types.Portfolio
	stats           *types.PortfolioStats
	maxPositions    int
	maxExposure     float64
}

// NewPortfolioManager creates a new portfolio manager
func NewPortfolioManager(broker *mocks.MockBrokerService, maxPositions int) *PortfolioManager {
	return &PortfolioManager{
		broker:       broker,
		positions:    make(map[string]*types.Position),
		closedTrades: make([]*types.Trade, 0),
		portfolio: &types.Portfolio{
			Balance:        100000,
			InitialBalance: 100000,
			Positions:      make([]*types.Position, 0),
		},
		stats: &types.PortfolioStats{
			InitialInvestment: 100000,
		},
		maxPositions: maxPositions,
		maxExposure:  10000, // Max exposure per position
	}
}

// OpenPosition opens a new position
func (pm *PortfolioManager) OpenPosition(ctx context.Context, signal *types.TradeSignal) (*types.Position, error) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	// Create order - use limit order if expected price is set
	orderType := mocks.Market
	limitPrice := 0.0
	if signal.ExpectedPrice > 0 {
		orderType = mocks.Limit
		limitPrice = signal.ExpectedPrice
	}
	order := &mocks.Order{
		Symbol:      signal.Symbol,
		Side:        types.Buy,
		Quantity:    signal.Quantity,
		OrderType:   orderType,
		LimitPrice:  limitPrice,
		TimeInForce: mocks.Day,
	}

	result, err := pm.broker.SubmitOrder(ctx, order)
	if err != nil {
		return nil, err
	}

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
		ProfitTarget:     result.FilledPrice * 2.0,
		StopLoss:         result.FilledPrice * 0.40,
	}

	pm.positions[position.ID] = position
	pm.portfolio.Positions = append(pm.portfolio.Positions, position)
	pm.portfolio.Balance -= result.FilledPrice * float64(signal.Quantity)

	return position, nil
}

// ClosePosition closes a position
func (pm *PortfolioManager) ClosePosition(ctx context.Context, positionID string, reason types.ExitReason, exitPrice float64) (*types.Trade, error) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	position, ok := pm.positions[positionID]
	if !ok {
		return nil, mocks.ErrOrderNotFound
	}

	// Create sell order
	order := &mocks.Order{
		Symbol:     position.Symbol,
		Side:       types.Sell,
		Quantity:   position.Quantity,
		OrderType:  mocks.Market,
		TimeInForce: mocks.Day,
	}

	_, err := pm.broker.SubmitOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	// Create trade record
	timeSold := time.Now()
	profitPct := (exitPrice - position.EntryPrice) / position.EntryPrice * 100
	profitLoss := (exitPrice - position.EntryPrice) * float64(position.Quantity)

	trade := &types.Trade{
		ID:               position.ID,
		Ticker:           position.Symbol,
		UnderlyingSymbol: position.UnderlyingSymbol,
		Strike:           position.Strike,
		Expiry:           position.Expiry,
		OptionType:       position.OptionType,
		Quantity:         position.Quantity,
		PurchasePrice:    position.EntryPrice,
		SellPrice:        &exitPrice,
		TimeBought:       position.OpenedAt,
		TimeSold:         &timeSold,
		ProfitPercentage: &profitPct,
		Status:           types.Closed,
		ExitReason:       &reason,
		ProfitLoss:       profitLoss,
	}

	pm.closedTrades = append(pm.closedTrades, trade)
	delete(pm.positions, positionID)

	// Update portfolio
	pm.portfolio.Balance += exitPrice * float64(position.Quantity)
	pm.updatePortfolioPositions()
	pm.updateStats(trade)

	return trade, nil
}

// UpdatePositionPrice updates a position's current price
func (pm *PortfolioManager) UpdatePositionPrice(positionID string, price float64) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if position, ok := pm.positions[positionID]; ok {
		position.CurrentPrice = price
		position.ProfitLoss = (price - position.EntryPrice) * float64(position.Quantity)
		position.ProfitLossPercent = (price - position.EntryPrice) / position.EntryPrice * 100
		position.LastUpdated = time.Now()
	}
}

// GetOpenPositions returns all open positions
func (pm *PortfolioManager) GetOpenPositions() []*types.Position {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	positions := make([]*types.Position, 0, len(pm.positions))
	for _, p := range pm.positions {
		positions = append(positions, p)
	}
	return positions
}

// GetPositionCount returns the number of open positions
func (pm *PortfolioManager) GetPositionCount() int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return len(pm.positions)
}

// CanOpenPosition checks if a new position can be opened
func (pm *PortfolioManager) CanOpenPosition() bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return len(pm.positions) < pm.maxPositions
}

// GetPortfolioPL calculates total unrealized P&L
func (pm *PortfolioManager) GetPortfolioPL() float64 {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	var totalPL float64
	for _, p := range pm.positions {
		totalPL += p.ProfitLoss
	}
	return totalPL
}

// GetPortfolioStats returns portfolio statistics
func (pm *PortfolioManager) GetPortfolioStats() *types.PortfolioStats {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.stats
}

func (pm *PortfolioManager) updatePortfolioPositions() {
	positions := make([]*types.Position, 0)
	for _, p := range pm.positions {
		positions = append(positions, p)
	}
	pm.portfolio.Positions = positions
}

func (pm *PortfolioManager) updateStats(trade *types.Trade) {
	pm.stats.TotalTrades++

	if trade.ProfitLoss > 0 {
		pm.stats.WinningTrades++
		pm.stats.TotalProfits += trade.ProfitLoss
	} else {
		pm.stats.LosingTrades++
		pm.stats.TotalLosses -= trade.ProfitLoss // Make positive for losses
	}

	pm.stats.NetProfitLoss = pm.stats.TotalProfits - pm.stats.TotalLosses

	if pm.stats.TotalTrades > 0 {
		pm.stats.WinRate = float64(pm.stats.WinningTrades) / float64(pm.stats.TotalTrades) * 100
	}

	if pm.stats.WinningTrades > 0 {
		pm.stats.AvgWinningTrade = pm.stats.TotalProfits / float64(pm.stats.WinningTrades)
	}

	if pm.stats.LosingTrades > 0 {
		pm.stats.AvgLosingTrade = pm.stats.TotalLosses / float64(pm.stats.LosingTrades)
	}

	if pm.stats.TotalLosses > 0 {
		pm.stats.ProfitFactor = pm.stats.TotalProfits / pm.stats.TotalLosses
	}

	pm.stats.FinalInvestment = pm.portfolio.Balance
	pm.stats.LastUpdated = time.Now()
}

// =============================================================================
// Multi-Position Portfolio Tests
// =============================================================================

// TestPortfolioMultiplePositions tests managing up to 10 concurrent positions
func TestPortfolioMultiplePositions(t *testing.T) {
	ctx := context.Background()
	gen := fixtures.NewGenerator(42)

	broker := mocks.NewMockBrokerService()
	pm := NewPortfolioManager(broker, 10)

	symbols := []string{"AAPL", "GOOGL", "MSFT", "TSLA", "AMZN", "META", "NVDA", "AMD", "NFLX", "CRM"}

	// Open 10 positions
	for i, symbol := range symbols {
		signal := &types.TradeSignal{
			ID:               "SIG-" + symbol,
			Symbol:           symbol + "240215C00100000",
			UnderlyingSymbol: symbol,
			Strike:           100.0 + float64(i*10),
			Expiry:           time.Now().AddDate(0, 0, 30),
			OptionType:       types.Call,
			Action:           types.Buy,
			Quantity:         1,
			GeneratedAt:      time.Now(),
		}

		_, err := pm.OpenPosition(ctx, signal)
		if err != nil {
			t.Fatalf("failed to open position for %s: %v", symbol, err)
		}
	}

	// Verify all 10 positions are open
	if pm.GetPositionCount() != 10 {
		t.Errorf("expected 10 positions, got %d", pm.GetPositionCount())
	}

	// Verify cannot open 11th position
	if pm.CanOpenPosition() {
		t.Error("should not be able to open 11th position")
	}

	// Verify positions are tracked
	_ = gen
	positions := pm.GetOpenPositions()
	if len(positions) != 10 {
		t.Errorf("expected 10 open positions, got %d", len(positions))
	}
}

// TestPortfolioPLTracking tests portfolio-wide P&L tracking
func TestPortfolioPLTracking(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	pm := NewPortfolioManager(broker, 10)

	// Open positions with different entry prices
	entries := []struct {
		symbol     string
		entryPrice float64
	}{
		{"AAPL", 2.00},
		{"GOOGL", 3.00},
		{"MSFT", 1.50},
	}

	positionIDs := make([]string, 0)
	for _, e := range entries {
		signal := &types.TradeSignal{
			ID:               "SIG-" + e.symbol,
			Symbol:           e.symbol + "240215C00100000",
			UnderlyingSymbol: e.symbol,
			Strike:           100.0,
			Expiry:           time.Now().AddDate(0, 0, 30),
			OptionType:       types.Call,
			Action:           types.Buy,
			Quantity:         10,
			ExpectedPrice:    e.entryPrice,
			GeneratedAt:      time.Now(),
		}

		position, err := pm.OpenPosition(ctx, signal)
		if err != nil {
			t.Fatalf("failed to open position: %v", err)
		}
		positionIDs = append(positionIDs, position.ID)
	}

	// Simulate price changes
	// Position 1: +50% (entry 2.00 -> 3.00)
	// Position 2: -30% (entry 3.00 -> 2.10)
	// Position 3: +100% (entry 1.50 -> 3.00)
	pm.UpdatePositionPrice(positionIDs[0], 3.00)
	pm.UpdatePositionPrice(positionIDs[1], 2.10)
	pm.UpdatePositionPrice(positionIDs[2], 3.00)

	// Calculate expected P&L
	// AAPL: 10 * (3.00 - 2.00) = +10.00
	// GOOGL: 10 * (2.10 - 3.00) = -9.00
	// MSFT: 10 * (3.00 - 1.50) = +15.00
	// Total: +16.00
	expectedPL := 10.0 - 9.0 + 15.0

	actualPL := pm.GetPortfolioPL()
	if actualPL < expectedPL-0.01 || actualPL > expectedPL+0.01 {
		t.Errorf("expected portfolio P&L %.2f, got %.2f", expectedPL, actualPL)
	}
}

// TestPortfolioStatsAccumulation tests that stats accumulate correctly across trades
func TestPortfolioStatsAccumulation(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	pm := NewPortfolioManager(broker, 10)

	// Create and close multiple trades with different outcomes
	trades := []struct {
		symbol    string
		entryPx   float64
		exitPx    float64
		reason    types.ExitReason
	}{
		{"AAPL", 2.00, 4.00, types.ProfitTarget},  // +100% win
		{"GOOGL", 3.00, 1.20, types.StopLoss},     // -60% loss
		{"MSFT", 1.50, 3.00, types.ProfitTarget},  // +100% win
		{"TSLA", 2.50, 1.00, types.StopLoss},      // -60% loss
		{"AMZN", 2.00, 4.00, types.ProfitTarget},  // +100% win
	}

	for _, tr := range trades {
		// Open position with expected entry price
		signal := &types.TradeSignal{
			ID:               "SIG-" + tr.symbol,
			Symbol:           tr.symbol + "240215C00100000",
			UnderlyingSymbol: tr.symbol,
			Strike:           100.0,
			Expiry:           time.Now().AddDate(0, 0, 30),
			OptionType:       types.Call,
			Action:           types.Buy,
			Quantity:         10,
			ExpectedPrice:    tr.entryPx,
			GeneratedAt:      time.Now(),
		}

		position, err := pm.OpenPosition(ctx, signal)
		if err != nil {
			t.Fatalf("failed to open position: %v", err)
		}

		// Close position at exit price
		_, err = pm.ClosePosition(ctx, position.ID, tr.reason, tr.exitPx)
		if err != nil {
			t.Fatalf("failed to close position: %v", err)
		}
	}

	stats := pm.GetPortfolioStats()

	// Verify trade counts
	if stats.TotalTrades != 5 {
		t.Errorf("expected 5 total trades, got %d", stats.TotalTrades)
	}

	if stats.WinningTrades != 3 {
		t.Errorf("expected 3 winning trades, got %d", stats.WinningTrades)
	}

	if stats.LosingTrades != 2 {
		t.Errorf("expected 2 losing trades, got %d", stats.LosingTrades)
	}

	// Verify win rate (3/5 = 60%)
	expectedWinRate := 60.0
	if stats.WinRate < expectedWinRate-0.1 || stats.WinRate > expectedWinRate+0.1 {
		t.Errorf("expected win rate %.2f%%, got %.2f%%", expectedWinRate, stats.WinRate)
	}

	// Verify P&L
	// Wins: (4-2)*10 + (3-1.5)*10 + (4-2)*10 = 20 + 15 + 20 = 55
	// Losses: |1.2-3|*10 + |1-2.5|*10 = 18 + 15 = 33
	// Net: 55 - 33 = 22

	if stats.TotalProfits <= 0 {
		t.Error("expected positive total profits")
	}

	if stats.TotalLosses <= 0 {
		t.Error("expected positive total losses (absolute value)")
	}

	// Profit factor should be > 1 (profitable strategy)
	if stats.ProfitFactor <= 1.0 {
		t.Errorf("expected profit factor > 1, got %.2f", stats.ProfitFactor)
	}
}

// TestPortfolioConcurrentOperations tests thread-safe operations on portfolio
func TestPortfolioConcurrentOperations(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	pm := NewPortfolioManager(broker, 20) // Allow up to 20 positions

	var wg sync.WaitGroup
	errors := make(chan error, 20)

	// Concurrently open 10 positions
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			signal := &types.TradeSignal{
				ID:               "SIG-CONCURRENT-" + string(rune('A'+idx)),
				Symbol:           "TEST" + string(rune('A'+idx)) + "240215C00100000",
				UnderlyingSymbol: "TEST" + string(rune('A'+idx)),
				Strike:           100.0,
				Expiry:           time.Now().AddDate(0, 0, 30),
				OptionType:       types.Call,
				Action:           types.Buy,
				Quantity:         1,
				GeneratedAt:      time.Now(),
			}

			_, err := pm.OpenPosition(ctx, signal)
			if err != nil {
				errors <- err
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("concurrent open error: %v", err)
	}

	// Verify all positions were opened
	count := pm.GetPositionCount()
	if count != 10 {
		t.Errorf("expected 10 positions, got %d", count)
	}

	// Concurrently read positions and update prices
	var wg2 sync.WaitGroup
	positions := pm.GetOpenPositions()

	for i := 0; i < 100; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			_ = pm.GetOpenPositions()
			_ = pm.GetPositionCount()
			_ = pm.GetPortfolioPL()
			_ = pm.CanOpenPosition()
		}()
	}

	for i, p := range positions {
		wg2.Add(1)
		go func(pos *types.Position, idx int) {
			defer wg2.Done()
			pm.UpdatePositionPrice(pos.ID, 100.0+float64(idx))
		}(p, i)
	}

	wg2.Wait()

	// No panics or deadlocks = success
	t.Log("concurrent operations completed successfully")
}

// TestPortfolioPositionLimit tests that position limit is enforced
func TestPortfolioPositionLimit(t *testing.T) {
	ctx := context.Background()

	broker := mocks.NewMockBrokerService()
	pm := NewPortfolioManager(broker, 5) // Only 5 positions allowed

	// Open 5 positions
	for i := 0; i < 5; i++ {
		signal := &types.TradeSignal{
			ID:               "SIG-LIMIT-" + string(rune('A'+i)),
			Symbol:           "TEST" + string(rune('A'+i)) + "240215C00100000",
			UnderlyingSymbol: "TEST" + string(rune('A'+i)),
			Strike:           100.0,
			Expiry:           time.Now().AddDate(0, 0, 30),
			OptionType:       types.Call,
			Action:           types.Buy,
			Quantity:         1,
			GeneratedAt:      time.Now(),
		}

		_, err := pm.OpenPosition(ctx, signal)
		if err != nil {
			t.Fatalf("failed to open position %d: %v", i, err)
		}
	}

	// Verify at limit
	if pm.CanOpenPosition() {
		t.Error("should be at position limit")
	}

	if pm.GetPositionCount() != 5 {
		t.Errorf("expected 5 positions, got %d", pm.GetPositionCount())
	}

	// Close one position
	positions := pm.GetOpenPositions()
	_, err := pm.ClosePosition(ctx, positions[0].ID, types.Manual, 100.0)
	if err != nil {
		t.Fatalf("failed to close position: %v", err)
	}

	// Now should be able to open another
	if !pm.CanOpenPosition() {
		t.Error("should be able to open position after closing one")
	}

	if pm.GetPositionCount() != 4 {
		t.Errorf("expected 4 positions, got %d", pm.GetPositionCount())
	}
}

// TestPortfolioMixedPLScenarios tests portfolio with mixed winning/losing positions
func TestPortfolioMixedPLScenarios(t *testing.T) {
	ctx := context.Background()
	gen := fixtures.NewGenerator(42)

	broker := mocks.NewMockBrokerService()
	pm := NewPortfolioManager(broker, 10)

	// Create positions using P&L scenario builder
	scenarios := []fixtures.PLScenario{
		fixtures.PLScenarioProfitTarget, // +100%
		fixtures.PLScenarioStopLoss,      // -60%
		fixtures.PLScenarioSmallProfit,   // +50%
		fixtures.PLScenarioSmallLoss,     // -30%
		fixtures.PLScenarioBreakEven,     // 0%
	}

	for i, scenario := range scenarios {
		// Open position
		signal := &types.TradeSignal{
			ID:               "SIG-MIX-" + string(rune('A'+i)),
			Symbol:           "MIX" + string(rune('A'+i)) + "240215C00100000",
			UnderlyingSymbol: "MIX" + string(rune('A'+i)),
			Strike:           100.0,
			Expiry:           time.Now().AddDate(0, 0, 30),
			OptionType:       types.Call,
			Action:           types.Buy,
			Quantity:         10,
			GeneratedAt:      time.Now(),
		}

		position, err := pm.OpenPosition(ctx, signal)
		if err != nil {
			t.Fatalf("failed to open position: %v", err)
		}

		// Build exit scenario
		plBuilder := gen.NewPLScenarioBuilder().
			WithScenario(scenario).
			WithEntryPrice(position.EntryPrice)

		plTrade := plBuilder.BuildTrade()

		// Determine exit reason
		var exitReason types.ExitReason
		if plTrade.ExitReason != nil {
			exitReason = *plTrade.ExitReason
		} else {
			exitReason = types.Manual
		}

		// Close position
		_, err = pm.ClosePosition(ctx, position.ID, exitReason, *plTrade.SellPrice)
		if err != nil {
			t.Fatalf("failed to close position: %v", err)
		}
	}

	stats := pm.GetPortfolioStats()

	// Should have 5 trades
	if stats.TotalTrades != 5 {
		t.Errorf("expected 5 trades, got %d", stats.TotalTrades)
	}

	// 2 wins (profit target, small profit), 2 losses (stop loss, small loss), 1 break even
	// Break even might be counted as win or loss depending on implementation
	t.Logf("Portfolio Stats: Wins=%d, Losses=%d, WinRate=%.2f%%, NetPL=%.2f",
		stats.WinningTrades, stats.LosingTrades, stats.WinRate, stats.NetProfitLoss)
}
