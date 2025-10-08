package analyzer

import (
	"context"
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"github.com/options-bot/pkg/interfaces"
	"github.com/options-bot/pkg/types"
)

// OptionsAnalyzer implements the OptionsAnalyzer interface
type OptionsAnalyzer struct {
	fotmThreshold float64 // Percentage move required to reach ATM (e.g., 0.20 for 20%)
}

// NewOptionsAnalyzer creates a new options analyzer
func NewOptionsAnalyzer(fotmThreshold float64) interfaces.OptionsAnalyzer {
	return &OptionsAnalyzer{
		fotmThreshold: fotmThreshold,
	}
}

// IdentifyFOTM identifies far out-of-the-money options
func (a *OptionsAnalyzer) IdentifyFOTM(ctx context.Context, chain *types.OptionsChain, underlyingPrice float64) ([]*types.Option, error) {
	var fotmOptions []*types.Option

	// Calculate the price range that would be considered "far" OTM
	// FOTM requires ≥20% move to reach ATM
	callThreshold := underlyingPrice * (1 + a.fotmThreshold)  // Calls above this strike
	putThreshold := underlyingPrice * (1 - a.fotmThreshold)   // Puts below this strike

	// Check calls
	for strike, option := range chain.Calls {
		if strike >= callThreshold && a.isValidOption(&option) {
			opt := option // Create a copy
			fotmOptions = append(fotmOptions, &opt)
		}
	}

	// Check puts
	for strike, option := range chain.Puts {
		if strike <= putThreshold && a.isValidOption(&option) {
			opt := option // Create a copy
			fotmOptions = append(fotmOptions, &opt)
		}
	}

	log.Printf("Identified %d FOTM options for %s (underlying: $%.2f, call threshold: $%.2f, put threshold: $%.2f)",
		len(fotmOptions), chain.UnderlyingSymbol, underlyingPrice, callThreshold, putThreshold)

	return fotmOptions, nil
}

// DetectMispricing detects mispricing in options using the bid relationship rules
func (a *OptionsAnalyzer) DetectMispricing(ctx context.Context, options []*types.Option) ([]*types.MispricedOption, error) {
	var mispricedOptions []*types.MispricedOption

	// Group options by type (calls/puts) and expiry for analysis
	optionGroups := a.groupOptionsByTypeAndExpiry(options)

	for key, group := range optionGroups {
		mispriced := a.analyzeBidRelationships(group)
		mispricedOptions = append(mispricedOptions, mispriced...)

		if len(mispriced) > 0 {
			log.Printf("Found %d mispriced options in group %s", len(mispriced), key)
		}
	}

	return mispricedOptions, nil
}

// CalculateGreeks calculates option Greeks (placeholder implementation)
func (a *OptionsAnalyzer) CalculateGreeks(ctx context.Context, option *types.Option, underlyingPrice float64) (*types.Greeks, error) {
	// This is a placeholder implementation
	// In a real implementation, you would use a proper options pricing model
	// like Black-Scholes or binomial trees

	timeToExpiry := option.Expiry.Sub(time.Now()).Hours() / (24 * 365.25) // Years

	// Simple approximations (not accurate, for demonstration only)
	moneyness := underlyingPrice / option.Strike

	var delta, gamma, theta, vega, rho float64

	if option.Type == types.Call {
		delta = a.approximateCallDelta(moneyness, timeToExpiry)
	} else {
		delta = a.approximatePutDelta(moneyness, timeToExpiry)
	}

	gamma = a.approximateGamma(moneyness, timeToExpiry)
	theta = a.approximateTheta(option.Mark, timeToExpiry)
	vega = a.approximateVega(underlyingPrice, timeToExpiry)
	rho = a.approximateRho(option.Strike, timeToExpiry, option.Type)

	return &types.Greeks{
		Delta: delta,
		Gamma: gamma,
		Theta: theta,
		Vega:  vega,
		Rho:   rho,
	}, nil
}

// isValidOption checks if an option meets basic validity criteria
func (a *OptionsAnalyzer) isValidOption(option *types.Option) bool {
	return option.Bid > 0 &&
		   option.Ask > option.Bid &&
		   option.Volume > 0 &&
		   option.OpenInterest > 0
}

// groupOptionsByTypeAndExpiry groups options for mispricing analysis
func (a *OptionsAnalyzer) groupOptionsByTypeAndExpiry(options []*types.Option) map[string][]*types.Option {
	groups := make(map[string][]*types.Option)

	for _, option := range options {
		key := fmt.Sprintf("%s_%s", option.Type, option.Expiry.Format("20060102"))
		groups[key] = append(groups[key], option)
	}

	// Sort each group by strike price for analysis
	for _, group := range groups {
		sort.Slice(group, func(i, j int) bool {
			return group[i].Strike < group[j].Strike
		})
	}

	return groups
}

// analyzeBidRelationships analyzes bid relationships to detect mispricing
// Rule: For a given strike S, if Bid(S-1) > Bid(S) AND Bid(S+1) > Bid(S), then S is mispriced
func (a *OptionsAnalyzer) analyzeBidRelationships(options []*types.Option) []*types.MispricedOption {
	var mispriced []*types.MispricedOption

	if len(options) < 3 {
		return mispriced // Need at least 3 options to check relationships
	}

	// Create a map of strike -> option for easier lookup
	strikeMap := make(map[float64]*types.Option)
	var strikes []float64

	for _, option := range options {
		strikeMap[option.Strike] = option
		strikes = append(strikes, option.Strike)
	}

	sort.Float64s(strikes)

	// Check each option (except first and last) for mispricing
	for i := 1; i < len(strikes)-1; i++ {
		currentStrike := strikes[i]
		prevStrike := strikes[i-1]
		nextStrike := strikes[i+1]

		currentOption := strikeMap[currentStrike]
		prevOption := strikeMap[prevStrike]
		nextOption := strikeMap[nextStrike]

		// Check the mispricing condition
		if a.isMispriced(prevOption, currentOption, nextOption) {
			confidence := a.calculateMispricingConfidence(prevOption, currentOption, nextOption)
			expectedBid := a.calculateExpectedBid(prevOption, currentOption, nextOption)
			pricingGap := expectedBid - currentOption.Bid

			mispricedOption := &types.MispricedOption{
				Option:      currentOption,
				Reason:      fmt.Sprintf("Bid relationship violation: %.4f > %.4f < %.4f", prevOption.Bid, currentOption.Bid, nextOption.Bid),
				Confidence:  confidence,
				ExpectedBid: expectedBid,
				ActualBid:   currentOption.Bid,
				PricingGap:  pricingGap,
				DetectedAt:  time.Now(),
			}

			mispriced = append(mispriced, mispricedOption)
		}
	}

	return mispriced
}

// isMispriced checks if an option is mispriced based on bid relationships
func (a *OptionsAnalyzer) isMispriced(prev, current, next *types.Option) bool {
	return prev.Bid > current.Bid && next.Bid > current.Bid
}

// calculateMispricingConfidence calculates confidence in the mispricing detection
func (a *OptionsAnalyzer) calculateMispricingConfidence(prev, current, next *types.Option) float64 {
	// Calculate how much lower the current bid is compared to neighbors
	avgNeighborBid := (prev.Bid + next.Bid) / 2
	bidGap := (avgNeighborBid - current.Bid) / avgNeighborBid

	// Higher gap = higher confidence, capped at 1.0
	confidence := math.Min(bidGap * 5, 1.0) // Multiply by 5 to scale up small gaps

	// Additional confidence factors
	if current.Volume > 0 && current.OpenInterest > 10 {
		confidence *= 1.1 // Boost confidence for liquid options
	}

	if bidGap > 0.1 { // More than 10% gap
		confidence *= 1.2
	}

	return math.Min(confidence, 1.0)
}

// calculateExpectedBid estimates what the bid should be based on neighbors
func (a *OptionsAnalyzer) calculateExpectedBid(prev, current, next *types.Option) float64 {
	// Simple linear interpolation between neighboring strikes
	strikeDiff1 := current.Strike - prev.Strike
	strikeDiff2 := next.Strike - current.Strike
	totalDiff := next.Strike - prev.Strike

	weight1 := strikeDiff2 / totalDiff
	weight2 := strikeDiff1 / totalDiff

	expectedBid := weight1*prev.Bid + weight2*next.Bid

	return expectedBid
}

// Simplified Greek approximations (not for production use)
func (a *OptionsAnalyzer) approximateCallDelta(moneyness, timeToExpiry float64) float64 {
	if moneyness > 1.2 {
		return 0.1 * timeToExpiry // Deep OTM
	}
	if moneyness > 1.1 {
		return 0.3 * timeToExpiry // OTM
	}
	return 0.5 // ATM
}

func (a *OptionsAnalyzer) approximatePutDelta(moneyness, timeToExpiry float64) float64 {
	if moneyness < 0.8 {
		return -0.1 * timeToExpiry // Deep OTM
	}
	if moneyness < 0.9 {
		return -0.3 * timeToExpiry // OTM
	}
	return -0.5 // ATM
}

func (a *OptionsAnalyzer) approximateGamma(moneyness, timeToExpiry float64) float64 {
	return 0.1 / timeToExpiry // Simplified
}

func (a *OptionsAnalyzer) approximateTheta(price, timeToExpiry float64) float64 {
	return -price / (timeToExpiry * 365) // Time decay
}

func (a *OptionsAnalyzer) approximateVega(underlyingPrice, timeToExpiry float64) float64 {
	return underlyingPrice * timeToExpiry * 0.01 // Simplified
}

func (a *OptionsAnalyzer) approximateRho(strike, timeToExpiry float64, optionType types.OptionType) float64 {
	rho := strike * timeToExpiry * 0.01
	if optionType == types.Put {
		rho = -rho
	}
	return rho
}