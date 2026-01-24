// Package analyzer_test contains unit tests for the options analyzer package.
package analyzer_test

import (
	"context"
	"testing"
	"time"

	"github.com/options-bot/internal/trading/analyzer"
	"github.com/options-bot/pkg/types"
	"github.com/options-bot/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// =============================================================================
// FOTM Option Identification Tests
// Tests for IdentifyFOTM function which identifies far out-of-the-money options
// FOTM Definition: Strike price requires ≥20% move in underlying to reach ATM
// =============================================================================

// TestIdentifyFOTM_CallAbove20Percent tests that calls requiring ≥20% upward move
// are correctly identified as FOTM.
func TestIdentifyFOTM_CallAbove20Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	// Create analyzer with 20% FOTM threshold
	a := analyzer.NewOptionsAnalyzer(0.20)

	// Underlying price is $100
	// For calls, FOTM means strike ≥ $120 (requiring 20%+ move up)
	underlyingPrice := 100.00
	expiry := time.Now().AddDate(0, 1, 0)

	// Build options chain with various strikes
	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  underlyingPrice,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	// Add calls at different strikes
	strikes := []float64{90, 100, 110, 115, 120, 125, 130, 140, 150}
	for _, strike := range strikes {
		opt := gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(strike).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build()
		chain.Calls[strike] = *opt
	}

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, underlyingPrice)

	require.NoError(t, err)
	assert.NotEmpty(t, fotmOptions)

	// Only strikes >= 120 should be FOTM (120/100 = 1.20 = 20% move required)
	for _, opt := range fotmOptions {
		if opt.Type == types.Call {
			assert.GreaterOrEqual(t, opt.Strike, 120.00,
				"FOTM call should have strike >= 120 (20%+ above $100)")
		}
	}
}

// TestIdentifyFOTM_CallJustUnder20Percent tests that calls requiring just under 20%
// move are NOT identified as FOTM.
func TestIdentifyFOTM_CallJustUnder20Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	underlyingPrice := 100.00
	expiry := time.Now().AddDate(0, 1, 0)

	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  underlyingPrice,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	// Strike at $119 requires only 19% move - should NOT be FOTM
	opt := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(119.00).
		WithType(types.Call).
		WithExpiry(expiry).
		WithBidAsk(1.00, 1.10).
		WithVolume(100).
		WithOpenInterest(500).
		Build()
	chain.Calls[119.00] = *opt

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, underlyingPrice)

	require.NoError(t, err)

	// $119 strike should NOT be in the FOTM list (only 19% OTM)
	for _, fotmOpt := range fotmOptions {
		assert.NotEqual(t, 119.00, fotmOpt.Strike,
			"Strike at 119 should not be FOTM (only 19% above $100)")
	}
}

// TestIdentifyFOTM_CallExactly20Percent tests the edge case where strike requires
// exactly 20% move.
func TestIdentifyFOTM_CallExactly20Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	underlyingPrice := 100.00
	expiry := time.Now().AddDate(0, 1, 0)

	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  underlyingPrice,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	// Strike at $120 requires exactly 20% move - should be FOTM (>=)
	opt := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(120.00).
		WithType(types.Call).
		WithExpiry(expiry).
		WithBidAsk(1.00, 1.10).
		WithVolume(100).
		WithOpenInterest(500).
		Build()
	chain.Calls[120.00] = *opt

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, underlyingPrice)

	require.NoError(t, err)

	// $120 strike SHOULD be FOTM (exactly 20% threshold)
	found := false
	for _, fotmOpt := range fotmOptions {
		if fotmOpt.Strike == 120.00 && fotmOpt.Type == types.Call {
			found = true
			break
		}
	}
	assert.True(t, found, "Strike at 120 should be FOTM (exactly 20% above $100)")
}

// TestIdentifyFOTM_PutBelow20Percent tests that puts requiring ≥20% downward move
// are correctly identified as FOTM.
func TestIdentifyFOTM_PutBelow20Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	// Underlying price is $100
	// For puts, FOTM means strike ≤ $80 (requiring 20%+ move down)
	underlyingPrice := 100.00
	expiry := time.Now().AddDate(0, 1, 0)

	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  underlyingPrice,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	// Add puts at different strikes
	strikes := []float64{50, 60, 70, 75, 80, 85, 90, 100, 110}
	for _, strike := range strikes {
		opt := gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(strike).
			WithType(types.Put).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build()
		chain.Puts[strike] = *opt
	}

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, underlyingPrice)

	require.NoError(t, err)
	assert.NotEmpty(t, fotmOptions)

	// Only strikes <= 80 should be FOTM (80/100 = 0.80 = 20% move down required)
	for _, opt := range fotmOptions {
		if opt.Type == types.Put {
			assert.LessOrEqual(t, opt.Strike, 80.00,
				"FOTM put should have strike <= 80 (20%+ below $100)")
		}
	}
}

// TestIdentifyFOTM_PutJustAbove20Percent tests that puts requiring just under 20%
// move are NOT identified as FOTM.
func TestIdentifyFOTM_PutJustAbove20Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	underlyingPrice := 100.00
	expiry := time.Now().AddDate(0, 1, 0)

	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  underlyingPrice,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	// Strike at $81 requires only 19% down move - should NOT be FOTM
	opt := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(81.00).
		WithType(types.Put).
		WithExpiry(expiry).
		WithBidAsk(1.00, 1.10).
		WithVolume(100).
		WithOpenInterest(500).
		Build()
	chain.Puts[81.00] = *opt

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, underlyingPrice)

	require.NoError(t, err)

	// $81 strike should NOT be in the FOTM list (only 19% OTM)
	for _, fotmOpt := range fotmOptions {
		if fotmOpt.Type == types.Put {
			assert.NotEqual(t, 81.00, fotmOpt.Strike,
				"Strike at 81 should not be FOTM (only 19% below $100)")
		}
	}
}

// TestIdentifyFOTM_PutExactly20Percent tests the edge case where put strike requires
// exactly 20% downward move.
func TestIdentifyFOTM_PutExactly20Percent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	underlyingPrice := 100.00
	expiry := time.Now().AddDate(0, 1, 0)

	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  underlyingPrice,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	// Strike at $80 requires exactly 20% down move - should be FOTM (<=)
	opt := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(80.00).
		WithType(types.Put).
		WithExpiry(expiry).
		WithBidAsk(1.00, 1.10).
		WithVolume(100).
		WithOpenInterest(500).
		Build()
	chain.Puts[80.00] = *opt

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, underlyingPrice)

	require.NoError(t, err)

	// $80 strike SHOULD be FOTM (exactly 20% threshold)
	found := false
	for _, fotmOpt := range fotmOptions {
		if fotmOpt.Strike == 80.00 && fotmOpt.Type == types.Put {
			found = true
			break
		}
	}
	assert.True(t, found, "Strike at 80 should be FOTM (exactly 20% below $100)")
}

// TestIdentifyFOTM_FilterInvalidOptions tests that options with no liquidity
// are filtered out.
func TestIdentifyFOTM_FilterInvalidOptions(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	underlyingPrice := 100.00
	expiry := time.Now().AddDate(0, 1, 0)

	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  underlyingPrice,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	// Valid FOTM call with good liquidity
	validOpt := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(125.00).
		WithType(types.Call).
		WithExpiry(expiry).
		WithBidAsk(1.00, 1.10).
		WithVolume(100).
		WithOpenInterest(500).
		Build()
	chain.Calls[125.00] = *validOpt

	// Invalid FOTM call - zero bid
	invalidOpt1 := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(130.00).
		WithType(types.Call).
		WithExpiry(expiry).
		WithBidAsk(0.00, 0.10). // Zero bid
		WithVolume(100).
		WithOpenInterest(500).
		Build()
	chain.Calls[130.00] = *invalidOpt1

	// Invalid FOTM call - zero volume
	invalidOpt2 := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(135.00).
		WithType(types.Call).
		WithExpiry(expiry).
		WithBidAsk(1.00, 1.10).
		WithVolume(0). // Zero volume
		WithOpenInterest(500).
		Build()
	chain.Calls[135.00] = *invalidOpt2

	// Invalid FOTM call - zero open interest
	invalidOpt3 := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(140.00).
		WithType(types.Call).
		WithExpiry(expiry).
		WithBidAsk(1.00, 1.10).
		WithVolume(100).
		WithOpenInterest(0). // Zero OI
		Build()
	chain.Calls[140.00] = *invalidOpt3

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, underlyingPrice)

	require.NoError(t, err)

	// Only the valid option at $125 should be identified
	assert.Len(t, fotmOptions, 1, "Only 1 valid FOTM option should be identified")
	if len(fotmOptions) > 0 {
		assert.Equal(t, 125.00, fotmOptions[0].Strike)
	}
}

// TestIdentifyFOTM_DifferentUnderlyingPrices tests FOTM identification with
// various underlying prices.
func TestIdentifyFOTM_DifferentUnderlyingPrices(t *testing.T) {
	testCases := []struct {
		name            string
		underlyingPrice float64
		callThreshold   float64 // Minimum call strike to be FOTM
		putThreshold    float64 // Maximum put strike to be FOTM
	}{
		{
			name:            "Low price stock ($10)",
			underlyingPrice: 10.00,
			callThreshold:   12.00, // 10 * 1.20
			putThreshold:    8.00,  // 10 * 0.80
		},
		{
			name:            "Medium price stock ($50)",
			underlyingPrice: 50.00,
			callThreshold:   60.00, // 50 * 1.20
			putThreshold:    40.00, // 50 * 0.80
		},
		{
			name:            "High price stock ($500)",
			underlyingPrice: 500.00,
			callThreshold:   600.00, // 500 * 1.20
			putThreshold:    400.00, // 500 * 0.80
		},
		{
			name:            "Very high price stock ($3000 - like AMZN pre-split)",
			underlyingPrice: 3000.00,
			callThreshold:   3600.00, // 3000 * 1.20
			putThreshold:    2400.00, // 3000 * 0.80
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gen := fixtures.NewDefaultGenerator()
			a := analyzer.NewOptionsAnalyzer(0.20)

			expiry := time.Now().AddDate(0, 1, 0)
			chain := &types.OptionsChain{
				UnderlyingSymbol: "TEST",
				UnderlyingPrice:  tc.underlyingPrice,
				Expiry:           expiry,
				Calls:            make(map[float64]types.Option),
				Puts:             make(map[float64]types.Option),
				FetchedAt:        time.Now(),
			}

			// Add call at FOTM threshold
			callOpt := gen.NewOptionBuilder().
				WithUnderlying("TEST").
				WithStrike(tc.callThreshold).
				WithType(types.Call).
				WithExpiry(expiry).
				WithBidAsk(1.00, 1.10).
				WithVolume(100).
				WithOpenInterest(500).
				Build()
			chain.Calls[tc.callThreshold] = *callOpt

			// Add put at FOTM threshold
			putOpt := gen.NewOptionBuilder().
				WithUnderlying("TEST").
				WithStrike(tc.putThreshold).
				WithType(types.Put).
				WithExpiry(expiry).
				WithBidAsk(1.00, 1.10).
				WithVolume(100).
				WithOpenInterest(500).
				Build()
			chain.Puts[tc.putThreshold] = *putOpt

			fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, tc.underlyingPrice)

			require.NoError(t, err)
			assert.Len(t, fotmOptions, 2, "Should identify both call and put at threshold")
		})
	}
}

// TestIdentifyFOTM_EmptyChain tests handling of empty options chain.
func TestIdentifyFOTM_EmptyChain(t *testing.T) {
	a := analyzer.NewOptionsAnalyzer(0.20)

	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  100.00,
		Expiry:           time.Now().AddDate(0, 1, 0),
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, 100.00)

	require.NoError(t, err)
	assert.Empty(t, fotmOptions)
}

// TestIdentifyFOTM_CustomThreshold tests with a custom FOTM threshold.
func TestIdentifyFOTM_CustomThreshold(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()

	// Use 30% threshold instead of 20%
	a := analyzer.NewOptionsAnalyzer(0.30)

	underlyingPrice := 100.00
	expiry := time.Now().AddDate(0, 1, 0)

	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  underlyingPrice,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	// $125 call should NOT be FOTM with 30% threshold (only 25% OTM)
	opt125 := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(125.00).
		WithType(types.Call).
		WithExpiry(expiry).
		WithBidAsk(1.00, 1.10).
		WithVolume(100).
		WithOpenInterest(500).
		Build()
	chain.Calls[125.00] = *opt125

	// $130 call SHOULD be FOTM with 30% threshold (exactly 30% OTM)
	opt130 := gen.NewOptionBuilder().
		WithUnderlying("TEST").
		WithStrike(130.00).
		WithType(types.Call).
		WithExpiry(expiry).
		WithBidAsk(1.00, 1.10).
		WithVolume(100).
		WithOpenInterest(500).
		Build()
	chain.Calls[130.00] = *opt130

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, underlyingPrice)

	require.NoError(t, err)
	assert.Len(t, fotmOptions, 1, "Only $130 call should be FOTM with 30% threshold")
	if len(fotmOptions) > 0 {
		assert.Equal(t, 130.00, fotmOptions[0].Strike)
	}
}

// TestIdentifyFOTM_UseFOTMScenarioBuilder tests using the FOTMScenarioBuilder
// from fixtures.
func TestIdentifyFOTM_UseFOTMScenarioBuilder(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	underlyingPrice := 100.00
	expiry := time.Now().AddDate(0, 1, 0)

	// Use the FOTM scenario builder
	fotmBuilder := gen.NewFOTMScenarioBuilder().
		WithUnderlying("TEST", underlyingPrice).
		WithExpiry(expiry).
		WithFOTMThreshold(0.20)

	// Build FOTM call - should be identified
	fotmCall := fotmBuilder.BuildFOTMCall()

	// Build FOTM put - should be identified
	fotmPut := fotmBuilder.BuildFOTMPut()

	chain := &types.OptionsChain{
		UnderlyingSymbol: "TEST",
		UnderlyingPrice:  underlyingPrice,
		Expiry:           expiry,
		Calls:            make(map[float64]types.Option),
		Puts:             make(map[float64]types.Option),
		FetchedAt:        time.Now(),
	}

	chain.Calls[fotmCall.Strike] = *fotmCall
	chain.Puts[fotmPut.Strike] = *fotmPut

	fotmOptions, err := a.IdentifyFOTM(context.Background(), chain, underlyingPrice)

	require.NoError(t, err)
	assert.Len(t, fotmOptions, 2, "Should identify both FOTM call and put from builder")
}
