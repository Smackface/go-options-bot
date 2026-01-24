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
// Mispricing Detection Tests
// Tests for DetectMispricing function
// Rule: For a given strike S, option is mispriced if:
//   Bid(S-1) > Bid(S) AND Bid(S+1) > Bid(S)
// =============================================================================

// TestDetectMispricing_BasicMispricingExists tests the core mispricing rule:
// middle option has lower bid than both neighbors.
func TestDetectMispricing_BasicMispricingExists(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Create three options where the middle one is mispriced
	// Lower strike (S-1): bid = 1.00
	// Middle strike (S): bid = 0.50 (MISPRICED - lower than both neighbors)
	// Higher strike (S+1): bid = 0.80
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00). // Middle - mispriced
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.50, 0.60). // Lower than both neighbors
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.80, 0.90).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Len(t, mispricedOptions, 1, "Should detect exactly 1 mispriced option")

	if len(mispricedOptions) > 0 {
		mispriced := mispricedOptions[0]
		assert.Equal(t, 125.00, mispriced.Option.Strike, "Mispriced option should be at strike 125")
		assert.Equal(t, 0.50, mispriced.ActualBid, "Actual bid should be 0.50")
		assert.Greater(t, mispriced.ExpectedBid, mispriced.ActualBid, "Expected bid should be > actual")
		assert.Greater(t, mispriced.PricingGap, 0.0, "Pricing gap should be positive")
		assert.Greater(t, mispriced.Confidence, 0.0, "Confidence should be positive")
		assert.Contains(t, mispriced.Reason, "Bid relationship violation")
	}
}

// TestDetectMispricing_NoMispricingExists tests case where no mispricing exists
// (bids decrease monotonically as expected).
func TestDetectMispricing_NoMispricingExists(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Create options with properly decreasing bids (no mispricing)
	// For calls: as strike increases, bid should decrease
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.80, 0.90). // Normal decrease
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.60, 0.70). // Normal decrease
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Empty(t, mispricedOptions, "Should not detect any mispricing with monotonic bids")
}

// TestDetectMispricing_EqualBids tests edge case where bids are equal.
func TestDetectMispricing_EqualBids(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// All options have equal bids
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10). // Same bid
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10). // Same bid
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	// Equal bids should NOT trigger mispricing (rule is STRICTLY greater)
	assert.Empty(t, mispricedOptions, "Equal bids should not trigger mispricing detection")
}

// TestDetectMispricing_OnlyOneSideHigher tests that both neighbors must have
// higher bids for mispricing detection.
func TestDetectMispricing_OnlyOneSideHigher(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Only lower strike has higher bid - should NOT be mispriced
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10). // Higher than middle
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.50, 0.60). // Low bid
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.30, 0.40). // LOWER than middle - breaks rule
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Empty(t, mispricedOptions, "Should not detect mispricing if only one neighbor has higher bid")
}

// TestDetectMispricing_MultipleMispriced tests detection of multiple mispriced options.
func TestDetectMispricing_MultipleMispriced(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Create 5 options with 2 mispriced (at positions 2 and 4)
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(115.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.50, 1.60).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00). // MISPRICED - position 2
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.50, 0.60). // Lower than both neighbors
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00). // MISPRICED - position 4
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.40, 0.50). // Lower than both neighbors
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(135.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.80, 0.90).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Len(t, mispricedOptions, 2, "Should detect 2 mispriced options")

	// Verify the specific strikes
	strikes := make([]float64, len(mispricedOptions))
	for i, m := range mispricedOptions {
		strikes[i] = m.Option.Strike
	}
	assert.Contains(t, strikes, 120.00, "Strike 120 should be mispriced")
	assert.Contains(t, strikes, 130.00, "Strike 130 should be mispriced")
}

// TestDetectMispricing_LessThan3Options tests that mispricing detection requires
// at least 3 options to check relationships.
func TestDetectMispricing_LessThan3Options(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Only 2 options - cannot detect mispricing
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.50, 0.60).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Empty(t, mispricedOptions, "Cannot detect mispricing with less than 3 options")
}

// TestDetectMispricing_SingleOption tests handling of single option.
func TestDetectMispricing_SingleOption(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Empty(t, mispricedOptions)
}

// TestDetectMispricing_EmptyOptions tests handling of empty options list.
func TestDetectMispricing_EmptyOptions(t *testing.T) {
	a := analyzer.NewOptionsAnalyzer(0.20)

	options := []*types.Option{}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Empty(t, mispricedOptions)
}

// TestDetectMispricing_NilOptions tests handling of nil options list.
func TestDetectMispricing_NilOptions(t *testing.T) {
	a := analyzer.NewOptionsAnalyzer(0.20)

	mispricedOptions, err := a.DetectMispricing(context.Background(), nil)

	require.NoError(t, err)
	assert.Empty(t, mispricedOptions)
}

// TestDetectMispricing_ZeroBid tests edge case with zero bid option.
func TestDetectMispricing_ZeroBid(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Middle option has zero bid
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.00, 0.10). // Zero bid
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.80, 0.90).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	// Zero bid means both neighbors have higher bids - this IS mispricing
	assert.Len(t, mispricedOptions, 1, "Zero bid option should be detected as mispriced")
}

// TestDetectMispricing_NonConsecutiveStrikes tests with non-$5 strike intervals.
func TestDetectMispricing_NonConsecutiveStrikes(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Use $2.50 strike intervals (common for lower-priced stocks)
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(17.50).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.50, 0.55).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(20.00). // MISPRICED
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.20, 0.25). // Lower than both neighbors
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(22.50).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.40, 0.45).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Len(t, mispricedOptions, 1, "Should detect mispricing with $2.50 intervals")
	if len(mispricedOptions) > 0 {
		assert.Equal(t, 20.00, mispricedOptions[0].Option.Strike)
	}
}

// TestDetectMispricing_GroupsByTypeAndExpiry tests that options are grouped
// by type and expiry for analysis.
func TestDetectMispricing_GroupsByTypeAndExpiry(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry1 := time.Now().AddDate(0, 1, 0)
	expiry2 := time.Now().AddDate(0, 2, 0)

	// Mix of calls and puts, different expiries
	// Should only find mispricing within same type+expiry groups
	options := []*types.Option{
		// Calls expiry1 - has mispricing
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry1).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry1).
			WithBidAsk(0.30, 0.40). // Mispriced
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry1).
			WithBidAsk(0.70, 0.80).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),

		// Puts expiry1 - no mispricing
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(80.00).
			WithType(types.Put).
			WithExpiry(expiry1).
			WithBidAsk(0.80, 0.90).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(75.00).
			WithType(types.Put).
			WithExpiry(expiry1).
			WithBidAsk(0.60, 0.70). // Normal decrease
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(70.00).
			WithType(types.Put).
			WithExpiry(expiry1).
			WithBidAsk(0.40, 0.50). // Normal decrease
			WithVolume(100).
			WithOpenInterest(500).
			Build(),

		// Calls expiry2 - no mispricing
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry2).
			WithBidAsk(1.20, 1.30). // Normal pricing
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry2).
			WithBidAsk(0.90, 1.00). // Normal decrease
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry2).
			WithBidAsk(0.60, 0.70). // Normal decrease
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Len(t, mispricedOptions, 1, "Should find only 1 mispricing (in calls expiry1)")
	if len(mispricedOptions) > 0 {
		assert.Equal(t, types.Call, mispricedOptions[0].Option.Type)
		assert.Equal(t, 125.00, mispricedOptions[0].Option.Strike)
	}
}

// TestDetectMispricing_UseScenarioBuilder tests using the MispricingScenarioBuilder.
func TestDetectMispricing_UseScenarioBuilder(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	// Use the mispricing scenario builder to generate a known mispricing scenario
	scenario := gen.NewMispricingScenarioBuilder().
		WithUnderlying("TEST", 100.00).
		WithBaseBid(1.00).
		WithMispricingGap(0.30). // 30% mispricing gap
		BuildMispricingScenario(types.Call)

	options := []*types.Option{
		scenario.LowerStrikeOption,
		scenario.MispricedOption,
		scenario.HigherStrikeOption,
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Len(t, mispricedOptions, 1, "Should detect the mispriced option")

	if len(mispricedOptions) > 0 {
		mispriced := mispricedOptions[0]
		assert.Equal(t, scenario.MispricedOption.Strike, mispriced.Option.Strike)
		assert.Equal(t, scenario.MispricedOption.Bid, mispriced.ActualBid)
	}
}

// TestDetectMispricing_ValidPricingScenario tests using BuildValidPricingScenario.
func TestDetectMispricing_ValidPricingScenario(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	// Build a scenario with valid (no mispricing) pricing
	options := gen.NewMispricingScenarioBuilder().
		WithUnderlying("TEST", 100.00).
		WithBaseBid(1.00).
		BuildValidPricingScenario(types.Call)

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Empty(t, mispricedOptions, "Should not detect mispricing in valid pricing scenario")
}

// TestDetectMispricing_PricingGapCalculation tests that the pricing gap is
// calculated correctly.
func TestDetectMispricing_PricingGapCalculation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Create known scenario for pricing gap calculation
	// Lower strike bid: 1.00
	// Higher strike bid: 0.60
	// Expected middle bid: (1.00 + 0.60) / 2 = 0.80 (linear interpolation)
	// Actual middle bid: 0.40
	// Pricing gap: 0.80 - 0.40 = 0.40
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.40, 0.50). // Mispriced
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.60, 0.70).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	require.Len(t, mispricedOptions, 1)

	mispriced := mispricedOptions[0]
	assert.Equal(t, 0.40, mispriced.ActualBid)
	// Expected bid is interpolated: (1.00 + 0.60) / 2 = 0.80
	assert.InDelta(t, 0.80, mispriced.ExpectedBid, 0.01)
	// Pricing gap: 0.80 - 0.40 = 0.40
	assert.InDelta(t, 0.40, mispriced.PricingGap, 0.01)
}

// TestDetectMispricing_EdgeAtEndOfStrikes tests that first and last strikes
// cannot be detected as mispriced (no both neighbors).
func TestDetectMispricing_EdgeAtEndOfStrikes(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Even if first/last have low bids, they cannot be mispriced
	// because they don't have neighbors on both sides
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00). // First - low bid but can't be mispriced
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.10, 0.15). // Very low
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10). // High
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00). // Last - low bid but can't be mispriced
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.10, 0.15). // Very low
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	// Neither first nor last should be detected despite having low bids
	assert.Empty(t, mispricedOptions, "Edge strikes should not be detected as mispriced")
}

// TestDetectMispricing_PutsFollowSameRule tests that the mispricing rule
// applies equally to puts.
func TestDetectMispricing_PutsFollowSameRule(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Puts with mispricing in the middle
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(70.00).
			WithType(types.Put).
			WithExpiry(expiry).
			WithBidAsk(0.80, 0.90).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(75.00). // Mispriced put
			WithType(types.Put).
			WithExpiry(expiry).
			WithBidAsk(0.30, 0.40). // Lower than both neighbors
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(80.00).
			WithType(types.Put).
			WithExpiry(expiry).
			WithBidAsk(0.60, 0.70).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	assert.Len(t, mispricedOptions, 1)
	if len(mispricedOptions) > 0 {
		assert.Equal(t, types.Put, mispricedOptions[0].Option.Type)
		assert.Equal(t, 75.00, mispricedOptions[0].Option.Strike)
	}
}
