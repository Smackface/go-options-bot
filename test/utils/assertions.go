// Package utils provides testing utilities for the options trading bot.
// This package contains custom assertions specifically designed for financial
// calculations, ensuring precision and correctness in monetary operations.
package utils

import (
	"fmt"
	"math"
	"testing"
)

// DefaultPricePrecision is the default number of decimal places for price comparisons (cents).
const DefaultPricePrecision = 2

// DefaultPercentPrecision is the default number of decimal places for percentage comparisons.
const DefaultPercentPrecision = 4

// AssertPriceEqual asserts that two prices are equal within penny precision.
// This is critical for financial calculations where we must be accurate to the cent.
func AssertPriceEqual(t *testing.T, expected, actual float64, msgAndArgs ...interface{}) bool {
	t.Helper()
	return AssertFloatEqual(t, expected, actual, DefaultPricePrecision, msgAndArgs...)
}

// AssertPriceNotEqual asserts that two prices are not equal within penny precision.
func AssertPriceNotEqual(t *testing.T, expected, actual float64, msgAndArgs ...interface{}) bool {
	t.Helper()
	return AssertFloatNotEqual(t, expected, actual, DefaultPricePrecision, msgAndArgs...)
}

// AssertPercentEqual asserts that two percentages are equal within 4 decimal places (0.01%).
func AssertPercentEqual(t *testing.T, expected, actual float64, msgAndArgs ...interface{}) bool {
	t.Helper()
	return AssertFloatEqual(t, expected, actual, DefaultPercentPrecision, msgAndArgs...)
}

// AssertFloatEqual asserts that two floats are equal within specified decimal precision.
func AssertFloatEqual(t *testing.T, expected, actual float64, precision int, msgAndArgs ...interface{}) bool {
	t.Helper()

	tolerance := math.Pow(10, float64(-precision))
	diff := math.Abs(expected - actual)

	if diff > tolerance {
		msg := formatMessage(msgAndArgs...)
		t.Errorf("Float values not equal within precision %d:\n"+
			"  Expected: %.*f\n"+
			"  Actual:   %.*f\n"+
			"  Diff:     %.*f (tolerance: %.*f)%s",
			precision,
			precision, expected,
			precision, actual,
			precision+2, diff,
			precision+2, tolerance,
			msg)
		return false
	}
	return true
}

// AssertFloatNotEqual asserts that two floats are not equal within specified decimal precision.
func AssertFloatNotEqual(t *testing.T, expected, actual float64, precision int, msgAndArgs ...interface{}) bool {
	t.Helper()

	tolerance := math.Pow(10, float64(-precision))
	diff := math.Abs(expected - actual)

	if diff <= tolerance {
		msg := formatMessage(msgAndArgs...)
		t.Errorf("Float values should not be equal within precision %d:\n"+
			"  Expected: %.*f\n"+
			"  Actual:   %.*f\n"+
			"  Diff:     %.*f (tolerance: %.*f)%s",
			precision,
			precision, expected,
			precision, actual,
			precision+2, diff,
			precision+2, tolerance,
			msg)
		return false
	}
	return true
}

// AssertPriceInRange asserts that a price falls within an expected range (inclusive).
func AssertPriceInRange(t *testing.T, value, min, max float64, msgAndArgs ...interface{}) bool {
	t.Helper()

	// Apply precision tolerance to the bounds
	tolerance := math.Pow(10, float64(-DefaultPricePrecision))

	if value < min-tolerance || value > max+tolerance {
		msg := formatMessage(msgAndArgs...)
		t.Errorf("Price not in expected range:\n"+
			"  Value: %.2f\n"+
			"  Range: [%.2f, %.2f]%s",
			value, min, max, msg)
		return false
	}
	return true
}

// AssertPositivePrice asserts that a price is positive (greater than zero).
func AssertPositivePrice(t *testing.T, price float64, msgAndArgs ...interface{}) bool {
	t.Helper()

	if price <= 0 {
		msg := formatMessage(msgAndArgs...)
		t.Errorf("Price should be positive:\n"+
			"  Value: %.2f%s",
			price, msg)
		return false
	}
	return true
}

// AssertNonNegativePrice asserts that a price is non-negative (>= 0).
func AssertNonNegativePrice(t *testing.T, price float64, msgAndArgs ...interface{}) bool {
	t.Helper()

	if price < 0 {
		msg := formatMessage(msgAndArgs...)
		t.Errorf("Price should be non-negative:\n"+
			"  Value: %.2f%s",
			price, msg)
		return false
	}
	return true
}

// AssertProfitLoss asserts that calculated P&L matches expected within precision.
// It also validates that the P&L calculation is internally consistent:
// P&L = (sellPrice - buyPrice) * quantity
func AssertProfitLoss(t *testing.T, buyPrice, sellPrice float64, quantity int, expectedPL float64, msgAndArgs ...interface{}) bool {
	t.Helper()

	calculatedPL := (sellPrice - buyPrice) * float64(quantity)

	if !AssertPriceEqual(t, expectedPL, calculatedPL, msgAndArgs...) {
		return false
	}

	return true
}

// AssertProfitLossPercent asserts that calculated P&L percentage matches expected.
// P&L% = ((sellPrice - buyPrice) / buyPrice) * 100
func AssertProfitLossPercent(t *testing.T, buyPrice, sellPrice, expectedPercent float64, msgAndArgs ...interface{}) bool {
	t.Helper()

	if buyPrice == 0 {
		t.Errorf("Cannot calculate P&L percentage with zero buy price")
		return false
	}

	calculatedPercent := ((sellPrice - buyPrice) / buyPrice) * 100

	return AssertPercentEqual(t, expectedPercent, calculatedPercent, msgAndArgs...)
}

// AssertBidAskValid asserts that bid/ask spread is valid (bid <= ask, both non-negative).
func AssertBidAskValid(t *testing.T, bid, ask float64, msgAndArgs ...interface{}) bool {
	t.Helper()

	valid := true
	var errors []string

	if bid < 0 {
		errors = append(errors, fmt.Sprintf("bid should be non-negative: %.2f", bid))
		valid = false
	}

	if ask < 0 {
		errors = append(errors, fmt.Sprintf("ask should be non-negative: %.2f", ask))
		valid = false
	}

	// Bid can equal ask (locked market), but bid should not exceed ask
	tolerance := math.Pow(10, float64(-DefaultPricePrecision))
	if bid > ask+tolerance {
		errors = append(errors, fmt.Sprintf("bid (%.2f) should not exceed ask (%.2f)", bid, ask))
		valid = false
	}

	if !valid {
		msg := formatMessage(msgAndArgs...)
		t.Errorf("Invalid bid/ask:\n  %s%s", errors[0], msg)
		for i := 1; i < len(errors); i++ {
			t.Errorf("  %s", errors[i])
		}
	}

	return valid
}

// AssertMarkPrice asserts that mark price is the midpoint of bid and ask.
func AssertMarkPrice(t *testing.T, bid, ask, mark float64, msgAndArgs ...interface{}) bool {
	t.Helper()

	expectedMark := (bid + ask) / 2

	return AssertPriceEqual(t, expectedMark, mark, msgAndArgs...)
}

// formatMessage formats optional message arguments for error output.
func formatMessage(msgAndArgs ...interface{}) string {
	if len(msgAndArgs) == 0 {
		return ""
	}

	if len(msgAndArgs) == 1 {
		if msg, ok := msgAndArgs[0].(string); ok {
			return "\n  Message: " + msg
		}
		return fmt.Sprintf("\n  Message: %v", msgAndArgs[0])
	}

	if format, ok := msgAndArgs[0].(string); ok {
		return "\n  Message: " + fmt.Sprintf(format, msgAndArgs[1:]...)
	}

	return fmt.Sprintf("\n  Message: %v", msgAndArgs)
}
