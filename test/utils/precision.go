// Package utils provides testing utilities for the options trading bot.
package utils

import (
	"math"
)

// RoundToDecimal rounds a float64 to the specified number of decimal places.
// Uses Go's standard rounding (round half away from zero).
func RoundToDecimal(value float64, decimals int) float64 {
	multiplier := math.Pow(10, float64(decimals))
	return math.Round(value*multiplier) / multiplier
}

// RoundToCents rounds a price to the nearest cent (2 decimal places).
func RoundToCents(price float64) float64 {
	return RoundToDecimal(price, 2)
}

// RoundToNickel rounds a price to the nearest nickel (0.05).
// Common in options pricing.
func RoundToNickel(price float64) float64 {
	return math.Round(price*20) / 20
}

// RoundToDime rounds a price to the nearest dime (0.10).
// Common in options pricing for higher-priced options.
func RoundToDime(price float64) float64 {
	return math.Round(price*10) / 10
}

// TruncateToDecimal truncates a float64 to the specified number of decimal places.
// Always rounds toward zero (no rounding).
func TruncateToDecimal(value float64, decimals int) float64 {
	multiplier := math.Pow(10, float64(decimals))
	return math.Trunc(value*multiplier) / multiplier
}

// TruncateToCents truncates a price to cents (2 decimal places).
func TruncateToCents(price float64) float64 {
	return TruncateToDecimal(price, 2)
}

// FloorToDecimal floors a float64 to the specified number of decimal places.
// Always rounds down (toward negative infinity).
func FloorToDecimal(value float64, decimals int) float64 {
	multiplier := math.Pow(10, float64(decimals))
	return math.Floor(value*multiplier) / multiplier
}

// CeilToDecimal ceils a float64 to the specified number of decimal places.
// Always rounds up (toward positive infinity).
func CeilToDecimal(value float64, decimals int) float64 {
	multiplier := math.Pow(10, float64(decimals))
	return math.Ceil(value*multiplier) / multiplier
}

// CalculateMidpoint calculates the midpoint between two values.
// Commonly used for mark price calculation (midpoint of bid/ask).
func CalculateMidpoint(a, b float64) float64 {
	return (a + b) / 2
}

// CalculateMarkPrice calculates mark price from bid and ask.
// Returns the midpoint rounded to cents.
func CalculateMarkPrice(bid, ask float64) float64 {
	return RoundToCents(CalculateMidpoint(bid, ask))
}

// CalculateSpread calculates the bid-ask spread.
func CalculateSpread(bid, ask float64) float64 {
	return ask - bid
}

// CalculateSpreadPercent calculates the bid-ask spread as a percentage of midpoint.
func CalculateSpreadPercent(bid, ask float64) float64 {
	mid := CalculateMidpoint(bid, ask)
	if mid == 0 {
		return 0
	}
	return (CalculateSpread(bid, ask) / mid) * 100
}

// CalculateProfitLoss calculates the profit/loss from a trade.
func CalculateProfitLoss(entryPrice, exitPrice float64, quantity int) float64 {
	return RoundToCents((exitPrice - entryPrice) * float64(quantity))
}

// CalculateProfitLossPercent calculates the profit/loss as a percentage.
func CalculateProfitLossPercent(entryPrice, exitPrice float64) float64 {
	if entryPrice == 0 {
		return 0
	}
	return ((exitPrice - entryPrice) / entryPrice) * 100
}

// CalculatePositionValue calculates the total value of a position.
func CalculatePositionValue(price float64, quantity int) float64 {
	return RoundToCents(price * float64(quantity))
}

// IsWithinTolerance checks if two values are within a specified tolerance.
func IsWithinTolerance(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

// IsPriceEqual checks if two prices are equal within penny tolerance.
func IsPriceEqual(a, b float64) bool {
	return IsWithinTolerance(a, b, 0.01)
}

// IsPercentEqual checks if two percentages are equal within 0.01% tolerance.
func IsPercentEqual(a, b float64) bool {
	return IsWithinTolerance(a, b, 0.0001)
}

// FloatEquals checks if two floats are equal within the specified decimal precision.
// For example, precision=2 means equal within 0.01, precision=4 means within 0.0001.
func FloatEquals(a, b float64, precision int) bool {
	tolerance := math.Pow(10, float64(-precision))
	return math.Abs(a-b) <= tolerance
}

// NormalizePrice ensures a price is non-negative and rounded to cents.
func NormalizePrice(price float64) float64 {
	if price < 0 {
		return 0
	}
	return RoundToCents(price)
}

// ClampPrice clamps a price to a specified range.
func ClampPrice(price, min, max float64) float64 {
	if price < min {
		return min
	}
	if price > max {
		return max
	}
	return price
}
