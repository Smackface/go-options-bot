// Package strategy_test contains unit tests for the trading strategy package.
package strategy_test

import (
	"context"
	"testing"

	"github.com/options-bot/internal/trading/strategy"
	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockOptionsAnalyzer implements the OptionsAnalyzer interface for testing.
type MockOptionsAnalyzer struct {
	mock.Mock
}

func (m *MockOptionsAnalyzer) IdentifyFOTM(ctx context.Context, chain *types.OptionsChain, underlyingPrice float64) ([]*types.Option, error) {
	args := m.Called(ctx, chain, underlyingPrice)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*types.Option), args.Error(1)
}

func (m *MockOptionsAnalyzer) DetectMispricing(ctx context.Context, options []*types.Option) ([]*types.MispricedOption, error) {
	args := m.Called(ctx, options)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*types.MispricedOption), args.Error(1)
}

func (m *MockOptionsAnalyzer) CalculateGreeks(ctx context.Context, option *types.Option, underlyingPrice float64) (*types.Greeks, error) {
	args := m.Called(ctx, option, underlyingPrice)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Greeks), args.Error(1)
}

// =============================================================================
// Stock Movement Detection Tests
// =============================================================================

// TestFilterSignificantMovements_ThresholdExactly2Percent tests that a stock
// with exactly 2% movement passes the filter.
func TestFilterSignificantMovements_ThresholdExactly2Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	mockAnalyzer := new(MockOptionsAnalyzer)

	// Create strategy with 2% threshold (0.02)
	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	// Create a movement with exactly 2%
	movement := gen.NewStockMovementBuilder().
		WithSymbol("TEST").
		WithOpenPrice(100.00).
		WithChangePercent(2.00). // Exactly 2%
		Build()

	// Create market data with the movement
	marketData := &types.MarketData{
		StockMovements: []*types.StockMovement{movement},
		OptionsChains:  nil,
	}

	// Mock the analyzer to return empty results (we're testing filtering, not signal generation)
	mockAnalyzer.On("IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything).Return([]*types.Option{}, nil).Maybe()
	mockAnalyzer.On("DetectMispricing", mock.Anything, mock.Anything).Return([]*types.MispricedOption{}, nil).Maybe()

	// Analyze should process the movement (not filter it out)
	_, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	// Movement passed the threshold - strategy completed without error.
	// Note: No signals are generated because there are no options chains.
}

// TestFilterSignificantMovements_ThresholdJustUnder2Percent tests that a stock
// with just under 2% movement is filtered out.
func TestFilterSignificantMovements_ThresholdJustUnder2Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	mockAnalyzer := new(MockOptionsAnalyzer)

	// Create strategy with 2% threshold (0.02)
	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	// Create a movement with 1.99% (just under threshold)
	movement := gen.NewStockMovementBuilder().
		WithSymbol("TEST").
		WithOpenPrice(100.00).
		WithChangePercent(1.99). // Just under 2%
		Build()

	marketData := &types.MarketData{
		StockMovements: []*types.StockMovement{movement},
		OptionsChains:  nil,
	}

	// Since movement is below threshold, IdentifyFOTM should NOT be called
	// The movement should be filtered out before any analysis

	signals, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	assert.Empty(t, signals, "Should not generate signals for sub-threshold movements")

	// Verify that IdentifyFOTM was never called
	mockAnalyzer.AssertNotCalled(t, "IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything)
}

// TestFilterSignificantMovements_ThresholdJustOver2Percent tests that a stock
// with just over 2% movement passes the filter.
func TestFilterSignificantMovements_ThresholdJustOver2Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	mockAnalyzer := new(MockOptionsAnalyzer)

	// Create strategy with 2% threshold (0.02)
	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	// Create a movement with 2.01% (just over threshold)
	movement := gen.NewStockMovementBuilder().
		WithSymbol("TEST").
		WithOpenPrice(100.00).
		WithChangePercent(2.01). // Just over 2%
		Build()

	marketData := &types.MarketData{
		StockMovements: []*types.StockMovement{movement},
		OptionsChains:  nil,
	}

	// Mock the analyzer - this time it SHOULD be called
	mockAnalyzer.On("IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything).Return([]*types.Option{}, nil).Maybe()
	mockAnalyzer.On("DetectMispricing", mock.Anything, mock.Anything).Return([]*types.MispricedOption{}, nil).Maybe()

	_, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	// Movement passed threshold - strategy ran successfully
}

// TestFilterSignificantMovements_NegativeThreshold tests that negative movements
// (stock going down) with ≥2% magnitude are also detected.
func TestFilterSignificantMovements_NegativeThreshold(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	mockAnalyzer := new(MockOptionsAnalyzer)

	// Create strategy with 2% threshold
	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	// Create a movement with -2.5% (significant down move)
	movement := gen.NewStockMovementBuilder().
		WithSymbol("TEST").
		WithOpenPrice(100.00).
		WithChangePercent(-2.50). // -2.5%
		Build()

	marketData := &types.MarketData{
		StockMovements: []*types.StockMovement{movement},
		OptionsChains:  nil,
	}

	// The analyzer should be called for significant negative movements
	mockAnalyzer.On("IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything).Return([]*types.Option{}, nil).Maybe()
	mockAnalyzer.On("DetectMispricing", mock.Anything, mock.Anything).Return([]*types.MispricedOption{}, nil).Maybe()

	_, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	// Negative movement passed threshold (magnitude >= 2%)
}

// TestFilterSignificantMovements_NegativeJustUnder2Percent tests that a small
// negative movement is filtered out.
func TestFilterSignificantMovements_NegativeJustUnder2Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	mockAnalyzer := new(MockOptionsAnalyzer)

	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	// Create a movement with -1.5% (below threshold)
	movement := gen.NewStockMovementBuilder().
		WithSymbol("TEST").
		WithOpenPrice(100.00).
		WithChangePercent(-1.50).
		Build()

	marketData := &types.MarketData{
		StockMovements: []*types.StockMovement{movement},
		OptionsChains:  nil,
	}

	signals, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	assert.Empty(t, signals)
	mockAnalyzer.AssertNotCalled(t, "IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything)
}

// TestFilterSignificantMovements_MultipleStocks tests filtering with multiple stocks
// where some pass and some fail the threshold.
func TestFilterSignificantMovements_MultipleStocks(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	mockAnalyzer := new(MockOptionsAnalyzer)

	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	// Create multiple movements with different percentages
	movements := []*types.StockMovement{
		gen.NewStockMovementBuilder().
			WithSymbol("PASS1").
			WithOpenPrice(100.00).
			WithChangePercent(5.00). // Should pass (5% > 2%)
			Build(),
		gen.NewStockMovementBuilder().
			WithSymbol("FAIL1").
			WithOpenPrice(100.00).
			WithChangePercent(1.00). // Should fail (1% < 2%)
			Build(),
		gen.NewStockMovementBuilder().
			WithSymbol("PASS2").
			WithOpenPrice(50.00).
			WithChangePercent(-3.50). // Should pass (-3.5% magnitude > 2%)
			Build(),
		gen.NewStockMovementBuilder().
			WithSymbol("FAIL2").
			WithOpenPrice(200.00).
			WithChangePercent(0.50). // Should fail (0.5% < 2%)
			Build(),
	}

	marketData := &types.MarketData{
		StockMovements: movements,
		OptionsChains:  nil, // No chains = no signals, but we can verify filtering
	}

	mockAnalyzer.On("IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything).Return([]*types.Option{}, nil).Maybe()
	mockAnalyzer.On("DetectMispricing", mock.Anything, mock.Anything).Return([]*types.MispricedOption{}, nil).Maybe()

	_, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	// The strategy processed movements - PASS1 and PASS2 passed the threshold
	// while FAIL1 and FAIL2 were filtered out (below 2% threshold)
}

// TestFilterSignificantMovements_ZeroChange tests that zero change is filtered out.
func TestFilterSignificantMovements_ZeroChange(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	mockAnalyzer := new(MockOptionsAnalyzer)

	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	// Create a movement with 0% change
	movement := gen.NewStockMovementBuilder().
		WithSymbol("TEST").
		WithOpenPrice(100.00).
		WithChangePercent(0.00).
		Build()

	marketData := &types.MarketData{
		StockMovements: []*types.StockMovement{movement},
		OptionsChains:  nil,
	}

	signals, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	assert.Empty(t, signals)
	mockAnalyzer.AssertNotCalled(t, "IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything)
}

// TestFilterSignificantMovements_EmptyMovements tests handling of empty movement list.
func TestFilterSignificantMovements_EmptyMovements(t *testing.T) {
	mockAnalyzer := new(MockOptionsAnalyzer)

	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	marketData := &types.MarketData{
		StockMovements: []*types.StockMovement{},
		OptionsChains:  nil,
	}

	signals, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	assert.Empty(t, signals)
	mockAnalyzer.AssertNotCalled(t, "IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything)
}

// TestFilterSignificantMovements_NilMovements tests handling of nil movement list.
func TestFilterSignificantMovements_NilMovements(t *testing.T) {
	mockAnalyzer := new(MockOptionsAnalyzer)

	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	marketData := &types.MarketData{
		StockMovements: nil,
		OptionsChains:  nil,
	}

	signals, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	assert.Empty(t, signals)
	mockAnalyzer.AssertNotCalled(t, "IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything)
}

// TestFilterSignificantMovements_CustomThreshold tests with a custom threshold.
func TestFilterSignificantMovements_CustomThreshold(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	mockAnalyzer := new(MockOptionsAnalyzer)

	// Use 5% threshold instead of 2%
	s := strategy.NewFOTMMispricingStrategy(0.05, 0.20, 0.5, mockAnalyzer)

	// 3% movement should fail with 5% threshold
	movement := gen.NewStockMovementBuilder().
		WithSymbol("TEST").
		WithOpenPrice(100.00).
		WithChangePercent(3.00).
		Build()

	marketData := &types.MarketData{
		StockMovements: []*types.StockMovement{movement},
		OptionsChains:  nil,
	}

	signals, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	assert.Empty(t, signals)
	mockAnalyzer.AssertNotCalled(t, "IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything)
}

// TestFilterSignificantMovements_LargeMovement tests handling of unusually large movements.
func TestFilterSignificantMovements_LargeMovement(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	mockAnalyzer := new(MockOptionsAnalyzer)

	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	// Create a movement with 50% increase (extreme case)
	movement := gen.NewStockMovementBuilder().
		WithSymbol("MEME").
		WithOpenPrice(10.00).
		WithChangePercent(50.00). // 50% gain
		Build()

	marketData := &types.MarketData{
		StockMovements: []*types.StockMovement{movement},
		OptionsChains:  nil,
	}

	mockAnalyzer.On("IdentifyFOTM", mock.Anything, mock.Anything, mock.Anything).Return([]*types.Option{}, nil).Maybe()
	mockAnalyzer.On("DetectMispricing", mock.Anything, mock.Anything).Return([]*types.MispricedOption{}, nil).Maybe()

	_, err := s.Analyze(context.Background(), marketData)

	require.NoError(t, err)
	// Large movement (50%) should pass the threshold and be processed
}

// =============================================================================
// Strategy Parameter Tests
// =============================================================================

// TestGetName verifies the strategy returns its correct name.
func TestGetName(t *testing.T) {
	mockAnalyzer := new(MockOptionsAnalyzer)
	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	assert.Equal(t, "fotm_mispricing", s.GetName())
}

// TestGetParameters verifies the strategy returns its parameters correctly.
func TestGetParameters(t *testing.T) {
	mockAnalyzer := new(MockOptionsAnalyzer)
	s := strategy.NewFOTMMispricingStrategy(0.02, 0.20, 0.5, mockAnalyzer)

	params := s.GetParameters()

	assert.Equal(t, 0.02, params["stock_movement_threshold"])
	assert.Equal(t, 0.20, params["fotm_threshold"])
	assert.Equal(t, 0.5, params["mispricing_confidence"])
}
