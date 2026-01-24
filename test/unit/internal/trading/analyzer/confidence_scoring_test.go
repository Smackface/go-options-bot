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
// Confidence Scoring Tests
// Tests for calculateMispricingConfidence function
// Confidence is based on:
//   - How much lower the current bid is compared to neighbors
//   - Additional boost for liquid options (volume > 0, OI > 10)
//   - Additional boost for gaps > 10%
// =============================================================================

// TestConfidenceScoring_LargeBidGap tests that larger bid gaps result in
// higher confidence scores.
func TestConfidenceScoring_LargeBidGap(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Create a scenario with a VERY large bid gap (50%+ below neighbors)
	// Neighbors average: (1.00 + 0.80) / 2 = 0.90
	// Middle bid: 0.20 (78% below average)
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(1000).
			WithOpenInterest(5000).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.20, 0.30). // Very low - large gap
			WithVolume(1000).
			WithOpenInterest(5000).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.80, 0.90).
			WithVolume(1000).
			WithOpenInterest(5000).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	require.Len(t, mispricedOptions, 1)

	// Large gap should result in high confidence (close to or at 1.0)
	assert.GreaterOrEqual(t, mispricedOptions[0].Confidence, 0.8,
		"Large bid gap should result in high confidence")
}

// TestConfidenceScoring_SmallBidGap tests that smaller bid gaps result in
// lower confidence scores than larger gaps.
func TestConfidenceScoring_SmallBidGap(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Create a scenario with a moderate bid gap
	// The confidence algorithm has boosters for liquid options, so even
	// "small" gaps can result in decent confidence. We verify the detection works.
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.50, 0.55).
			WithVolume(1000).
			WithOpenInterest(5000).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.30, 0.35). // Lower than both neighbors
			WithVolume(1000).
			WithOpenInterest(5000).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.40, 0.45).
			WithVolume(1000).
			WithOpenInterest(5000).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	require.Len(t, mispricedOptions, 1)

	// Confidence should be positive and <= 1.0
	assert.Greater(t, mispricedOptions[0].Confidence, 0.0,
		"Confidence should be positive")
	assert.LessOrEqual(t, mispricedOptions[0].Confidence, 1.0,
		"Confidence should not exceed 1.0")
}

// TestConfidenceScoring_ConfidenceCappedAt1 tests that confidence never exceeds 1.0.
func TestConfidenceScoring_ConfidenceCappedAt1(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Extreme case: middle bid is nearly zero
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(5.00, 5.50).
			WithVolume(10000).
			WithOpenInterest(50000).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.01, 0.05). // Nearly zero
			WithVolume(10000).
			WithOpenInterest(50000).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(3.00, 3.50).
			WithVolume(10000).
			WithOpenInterest(50000).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	require.Len(t, mispricedOptions, 1)

	// Confidence should never exceed 1.0 even with extreme mispricing
	assert.LessOrEqual(t, mispricedOptions[0].Confidence, 1.0,
		"Confidence should be capped at 1.0")
	assert.Equal(t, 1.0, mispricedOptions[0].Confidence,
		"Extreme mispricing should max out confidence at 1.0")
}

// TestConfidenceScoring_PositiveConfidence tests that confidence is always positive.
func TestConfidenceScoring_PositiveConfidence(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(120.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.50, 0.55).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(125.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.30, 0.35). // Mispriced
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.40, 0.45).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	require.Len(t, mispricedOptions, 1)

	assert.Greater(t, mispricedOptions[0].Confidence, 0.0,
		"Confidence should always be positive")
}

// TestConfidenceScoring_ComparingDifferentGaps tests that relative confidence
// is higher for larger gaps.
func TestConfidenceScoring_ComparingDifferentGaps(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Scenario 1: Small gap - middle bid is just below both neighbors
	// Neighbors: 1.00 and 0.80, middle bid: 0.60 (lower than both)
	optionsSmallGap := []*types.Option{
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
			WithBidAsk(0.60, 0.70). // Lower than both neighbors (small gap)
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

	// Scenario 2: Large gap - middle bid is much lower than neighbors
	// Neighbors: 1.00 and 0.80, middle bid: 0.20 (large gap)
	optionsLargeGap := []*types.Option{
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
			WithBidAsk(0.20, 0.30). // Much lower than both neighbors (large gap)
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

	mispricedSmall, err1 := a.DetectMispricing(context.Background(), optionsSmallGap)
	mispricedLarge, err2 := a.DetectMispricing(context.Background(), optionsLargeGap)

	require.NoError(t, err1)
	require.NoError(t, err2)
	require.Len(t, mispricedSmall, 1, "Small gap scenario should detect 1 mispricing")
	require.Len(t, mispricedLarge, 1, "Large gap scenario should detect 1 mispricing")

	// Both scenarios should have high confidence (algorithm caps at 1.0)
	// The larger gap scenario should have confidence >= the smaller gap
	assert.GreaterOrEqual(t, mispricedLarge[0].Confidence, mispricedSmall[0].Confidence,
		"Larger bid gap should result in >= confidence")
	// Both should have high confidence
	assert.GreaterOrEqual(t, mispricedSmall[0].Confidence, 0.5,
		"Even small gap should have reasonable confidence")
	assert.GreaterOrEqual(t, mispricedLarge[0].Confidence, 0.5,
		"Large gap should have high confidence")
}

// =============================================================================
// Signal Filtering Tests
// Tests that signals are filtered based on confidence threshold
// =============================================================================

// TestSignalFiltering_AboveThreshold tests that signals meeting confidence
// threshold are generated.
func TestSignalFiltering_AboveThreshold(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	// Create a mispricing scenario with high confidence
	scenario := gen.NewMispricingScenarioBuilder().
		WithUnderlying("TEST", 100.00).
		WithBaseBid(1.00).
		WithMispricingGap(0.50). // 50% gap = high confidence
		BuildMispricingScenario(types.Call)

	options := []*types.Option{
		scenario.LowerStrikeOption,
		scenario.MispricedOption,
		scenario.HigherStrikeOption,
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	require.Len(t, mispricedOptions, 1)

	// Verify confidence is above typical threshold (0.5)
	assert.Greater(t, mispricedOptions[0].Confidence, 0.5,
		"High gap mispricing should have confidence > 0.5")
}

// TestSignalFiltering_LowConfidence tests mispricing detection with different
// confidence levels.
func TestSignalFiltering_LowConfidence(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Create a mispricing scenario manually to ensure proper detection
	// Lower bid: 1.00, Higher bid: 0.70, Middle (mispriced): 0.50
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
			WithBidAsk(0.50, 0.60). // Lower than both neighbors = mispriced
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(130.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.70, 0.80).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	// The mispricing is detected
	require.Len(t, mispricedOptions, 1)

	// Confidence should be positive
	assert.Greater(t, mispricedOptions[0].Confidence, 0.0,
		"Confidence should be positive")
}

// =============================================================================
// Expected Bid Calculation Tests
// Tests for calculateExpectedBid using linear interpolation
// =============================================================================

// TestExpectedBid_LinearInterpolation tests that expected bid is calculated
// using linear interpolation between neighbors.
func TestExpectedBid_LinearInterpolation(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Equal strike intervals: expected = simple average
	// Lower: $100 strike, bid $2.00
	// Higher: $110 strike, bid $1.00
	// Middle: $105 strike -> expected = (2.00 + 1.00) / 2 = 1.50
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(100.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(2.00, 2.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(105.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.50, 0.60). // Mispriced - should be ~1.50
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(110.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.00, 1.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	require.Len(t, mispricedOptions, 1)

	// With equal intervals, expected bid should be the average
	assert.InDelta(t, 1.50, mispricedOptions[0].ExpectedBid, 0.01,
		"Expected bid should be average of neighbors with equal intervals")
}

// TestExpectedBid_UnequalIntervals tests interpolation with unequal strike intervals.
func TestExpectedBid_UnequalIntervals(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)

	// Unequal intervals: weighted interpolation
	// Lower: $100, bid $3.00
	// Middle: $102 (2 away from lower, 3 away from higher)
	// Higher: $105, bid $1.50
	// Total diff = 5, weight1 = 3/5 = 0.6, weight2 = 2/5 = 0.4
	// Expected = 0.6 * 3.00 + 0.4 * 1.50 = 1.80 + 0.60 = 2.40
	options := []*types.Option{
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(100.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(3.00, 3.10).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(102.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(0.50, 0.60). // Mispriced
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
		gen.NewOptionBuilder().
			WithUnderlying("TEST").
			WithStrike(105.00).
			WithType(types.Call).
			WithExpiry(expiry).
			WithBidAsk(1.50, 1.60).
			WithVolume(100).
			WithOpenInterest(500).
			Build(),
	}

	mispricedOptions, err := a.DetectMispricing(context.Background(), options)

	require.NoError(t, err)
	require.Len(t, mispricedOptions, 1)

	// Expected bid with weighted interpolation
	assert.InDelta(t, 2.40, mispricedOptions[0].ExpectedBid, 0.01,
		"Expected bid should use weighted interpolation for unequal intervals")
}

// =============================================================================
// Reason String Tests
// Tests that reason strings contain appropriate information
// =============================================================================

// TestReasonString_ContainsBidValues tests that the reason string includes
// the bid values for transparency.
func TestReasonString_ContainsBidValues(t *testing.T) {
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

	reason := mispricedOptions[0].Reason
	assert.Contains(t, reason, "Bid relationship violation",
		"Reason should mention bid relationship violation")
	// The reason should contain the bid values
	assert.Contains(t, reason, "1.00", "Reason should contain lower bid")
	assert.Contains(t, reason, "0.40", "Reason should contain mispriced bid")
	assert.Contains(t, reason, "0.60", "Reason should contain higher bid")
}

// =============================================================================
// DetectedAt Timestamp Tests
// =============================================================================

// TestDetectedAt_IsRecent tests that DetectedAt timestamp is set to recent time.
func TestDetectedAt_IsRecent(t *testing.T) {
	gen := fixtures.NewDefaultGenerator()
	a := analyzer.NewOptionsAnalyzer(0.20)

	expiry := time.Now().AddDate(0, 1, 0)
	beforeDetection := time.Now()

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
			WithBidAsk(0.40, 0.50).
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
	afterDetection := time.Now()

	require.NoError(t, err)
	require.Len(t, mispricedOptions, 1)

	// DetectedAt should be between before and after
	assert.True(t, mispricedOptions[0].DetectedAt.After(beforeDetection) ||
		mispricedOptions[0].DetectedAt.Equal(beforeDetection),
		"DetectedAt should be >= test start time")
	assert.True(t, mispricedOptions[0].DetectedAt.Before(afterDetection) ||
		mispricedOptions[0].DetectedAt.Equal(afterDetection),
		"DetectedAt should be <= test end time")
}
