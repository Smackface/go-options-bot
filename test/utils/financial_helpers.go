package testutils

import (
	"math"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FinancialPrecision defines standard precision levels for financial calculations
type FinancialPrecision struct {
	PricePrecision      int32   // Decimal places for prices (typically 2-4)
	PercentagePrecision int32   // Decimal places for percentages (typically 4-6)
	CurrencyPrecision   int32   // Decimal places for currency (typically 2)
	Tolerance           float64 // Tolerance for floating point comparisons
}

// DefaultFinancialPrecision returns standard financial precision settings
func DefaultFinancialPrecision() *FinancialPrecision {
	return &FinancialPrecision{
		PricePrecision:      4, // $1.2345
		PercentagePrecision: 6, // 12.345678%
		CurrencyPrecision:   2, // $1.23
		Tolerance:           0.0001,
	}
}

// StrictFinancialPrecision returns high-precision settings for critical calculations
func StrictFinancialPrecision() *FinancialPrecision {
	return &FinancialPrecision{
		PricePrecision:      8, // $1.23456789
		PercentagePrecision: 8, // 12.34567890%
		CurrencyPrecision:   2, // $1.23
		Tolerance:           0.00000001,
	}
}

// Money represents a monetary value with precise decimal arithmetic
type Money struct {
	decimal.Decimal
	Currency string
}

// NewMoney creates a new Money value from a float64
func NewMoney(amount float64, currency string) Money {
	return Money{
		Decimal:  decimal.NewFromFloat(amount),
		Currency: currency,
	}
}

// NewMoneyFromString creates a new Money value from a string
func NewMoneyFromString(amount string, currency string) (Money, error) {
	d, err := decimal.NewFromString(amount)
	if err != nil {
		return Money{}, err
	}
	return Money{
		Decimal:  d,
		Currency: currency,
	}, nil
}

// ToFloat returns the money value as float64 (use carefully)
func (m Money) ToFloat() float64 {
	f, _ := m.Decimal.Float64()
	return f
}

// Round rounds the money to the specified decimal places
func (m Money) Round(places int32) Money {
	return Money{
		Decimal:  m.Decimal.Round(places),
		Currency: m.Currency,
	}
}

// Add adds two money values (must be same currency)
func (m Money) Add(other Money) Money {
	if m.Currency != other.Currency {
		panic("currency mismatch in money addition")
	}
	return Money{
		Decimal:  m.Decimal.Add(other.Decimal),
		Currency: m.Currency,
	}
}

// Sub subtracts two money values (must be same currency)
func (m Money) Sub(other Money) Money {
	if m.Currency != other.Currency {
		panic("currency mismatch in money subtraction")
	}
	return Money{
		Decimal:  m.Decimal.Sub(other.Decimal),
		Currency: m.Currency,
	}
}

// Mul multiplies money by a decimal factor
func (m Money) Mul(factor decimal.Decimal) Money {
	return Money{
		Decimal:  m.Decimal.Mul(factor),
		Currency: m.Currency,
	}
}

// Div divides money by a decimal factor
func (m Money) Div(factor decimal.Decimal) Money {
	return Money{
		Decimal:  m.Decimal.Div(factor),
		Currency: m.Currency,
	}
}

// Percentage represents a percentage value with precise arithmetic
type Percentage struct {
	decimal.Decimal
}

// NewPercentage creates a new Percentage from a float64 (0.25 = 25%)
func NewPercentage(value float64) Percentage {
	return Percentage{
		Decimal: decimal.NewFromFloat(value),
	}
}

// NewPercentageFromString creates a Percentage from a string
func NewPercentageFromString(value string) (Percentage, error) {
	d, err := decimal.NewFromString(value)
	if err != nil {
		return Percentage{}, err
	}
	return Percentage{Decimal: d}, nil
}

// ToFloat returns the percentage as float64 (0.25 for 25%)
func (p Percentage) ToFloat() float64 {
	f, _ := p.Decimal.Float64()
	return f
}

// ToPercent returns the percentage as a percentage value (25.0 for 25%)
func (p Percentage) ToPercent() float64 {
	return p.ToFloat() * 100.0
}

// String returns the percentage as a formatted string
func (p Percentage) String() string {
	return p.Decimal.Mul(decimal.NewFromInt(100)).String() + "%"
}

// CalculateProfitLoss calculates profit/loss between two money values
func CalculateProfitLoss(entry, exit Money) Money {
	return exit.Sub(entry)
}

// CalculateProfitLossPercentage calculates profit/loss percentage
func CalculateProfitLossPercentage(entry, exit Money) Percentage {
	if entry.IsZero() {
		return NewPercentage(0)
	}

	profit := exit.Sub(entry)
	percentage := profit.Decimal.Div(entry.Decimal)
	return Percentage{Decimal: percentage}
}

// AssertMoneyEqual asserts that two Money values are equal within tolerance
func AssertMoneyEqual(t *testing.T, expected, actual Money, precision *FinancialPrecision, msgAndArgs ...interface{}) {
	assert.Equal(t, expected.Currency, actual.Currency, "Currency mismatch")

	expectedRounded := expected.Round(precision.CurrencyPrecision)
	actualRounded := actual.Round(precision.CurrencyPrecision)

	assert.True(t, expectedRounded.Equal(actualRounded.Decimal),
		"Money values not equal: expected %s, got %s", expectedRounded.String(), actualRounded.String())
}

// RequireMoneyEqual requires that two Money values are equal within tolerance
func RequireMoneyEqual(t *testing.T, expected, actual Money, precision *FinancialPrecision, msgAndArgs ...interface{}) {
	require.Equal(t, expected.Currency, actual.Currency, "Currency mismatch")

	expectedRounded := expected.Round(precision.CurrencyPrecision)
	actualRounded := actual.Round(precision.CurrencyPrecision)

	require.True(t, expectedRounded.Equal(actualRounded.Decimal),
		"Money values not equal: expected %s, got %s", expectedRounded.String(), actualRounded.String())
}

// AssertPercentageEqual asserts that two Percentage values are equal within tolerance
func AssertPercentageEqual(t *testing.T, expected, actual Percentage, precision *FinancialPrecision, msgAndArgs ...interface{}) {
	expectedRounded := expected.Decimal.Round(precision.PercentagePrecision)
	actualRounded := actual.Decimal.Round(precision.PercentagePrecision)

	assert.True(t, expectedRounded.Equal(actualRounded),
		"Percentage values not equal: expected %s%%, got %s%%",
		expectedRounded.Mul(decimal.NewFromInt(100)).String(),
		actualRounded.Mul(decimal.NewFromInt(100)).String())
}

// RequirePercentageEqual requires that two Percentage values are equal within tolerance
func RequirePercentageEqual(t *testing.T, expected, actual Percentage, precision *FinancialPrecision, msgAndArgs ...interface{}) {
	expectedRounded := expected.Decimal.Round(precision.PercentagePrecision)
	actualRounded := actual.Decimal.Round(precision.PercentagePrecision)

	require.True(t, expectedRounded.Equal(actualRounded),
		"Percentage values not equal: expected %s%%, got %s%%",
		expectedRounded.Mul(decimal.NewFromInt(100)).String(),
		actualRounded.Mul(decimal.NewFromInt(100)).String())
}

// AssertFloatWithinTolerance asserts that two float64 values are within tolerance
func AssertFloatWithinTolerance(t *testing.T, expected, actual float64, tolerance float64, msgAndArgs ...interface{}) {
	diff := math.Abs(expected - actual)
	assert.True(t, diff <= tolerance,
		"Float values not within tolerance: expected %f, got %f, tolerance %f, diff %f",
		expected, actual, tolerance, diff)
}

// RequireFloatWithinTolerance requires that two float64 values are within tolerance
func RequireFloatWithinTolerance(t *testing.T, expected, actual float64, tolerance float64, msgAndArgs ...interface{}) {
	diff := math.Abs(expected - actual)
	require.True(t, diff <= tolerance,
		"Float values not within tolerance: expected %f, got %f, tolerance %f, diff %f",
		expected, actual, tolerance, diff)
}

// AssertFinancialFloat asserts float equality using default financial precision
func AssertFinancialFloat(t *testing.T, expected, actual float64, msgAndArgs ...interface{}) {
	precision := DefaultFinancialPrecision()
	AssertFloatWithinTolerance(t, expected, actual, precision.Tolerance, msgAndArgs...)
}

// RequireFinancialFloat requires float equality using default financial precision
func RequireFinancialFloat(t *testing.T, expected, actual float64, msgAndArgs ...interface{}) {
	precision := DefaultFinancialPrecision()
	RequireFloatWithinTolerance(t, expected, actual, precision.Tolerance, msgAndArgs...)
}

// OptionsGreeks represents options Greeks values for testing
type OptionsGreeks struct {
	Delta decimal.Decimal
	Gamma decimal.Decimal
	Theta decimal.Decimal
	Vega  decimal.Decimal
	Rho   decimal.Decimal
}

// NewOptionsGreeks creates OptionsGreeks from float64 values
func NewOptionsGreeks(delta, gamma, theta, vega, rho float64) OptionsGreeks {
	return OptionsGreeks{
		Delta: decimal.NewFromFloat(delta),
		Gamma: decimal.NewFromFloat(gamma),
		Theta: decimal.NewFromFloat(theta),
		Vega:  decimal.NewFromFloat(vega),
		Rho:   decimal.NewFromFloat(rho),
	}
}

// AssertGreeksEqual asserts that two OptionsGreeks are equal within tolerance
func AssertGreeksEqual(t *testing.T, expected, actual OptionsGreeks, precision *FinancialPrecision, msgAndArgs ...interface{}) {
	deltaExpected := expected.Delta.Round(precision.PricePrecision)
	deltaActual := actual.Delta.Round(precision.PricePrecision)
	assert.True(t, deltaExpected.Equal(deltaActual), "Delta values not equal: expected %s, got %s", deltaExpected, deltaActual)

	gammaExpected := expected.Gamma.Round(precision.PricePrecision)
	gammaActual := actual.Gamma.Round(precision.PricePrecision)
	assert.True(t, gammaExpected.Equal(gammaActual), "Gamma values not equal: expected %s, got %s", gammaExpected, gammaActual)

	thetaExpected := expected.Theta.Round(precision.PricePrecision)
	thetaActual := actual.Theta.Round(precision.PricePrecision)
	assert.True(t, thetaExpected.Equal(thetaActual), "Theta values not equal: expected %s, got %s", thetaExpected, thetaActual)

	vegaExpected := expected.Vega.Round(precision.PricePrecision)
	vegaActual := actual.Vega.Round(precision.PricePrecision)
	assert.True(t, vegaExpected.Equal(vegaActual), "Vega values not equal: expected %s, got %s", vegaExpected, vegaActual)

	rhoExpected := expected.Rho.Round(precision.PricePrecision)
	rhoActual := actual.Rho.Round(precision.PricePrecision)
	assert.True(t, rhoExpected.Equal(rhoActual), "Rho values not equal: expected %s, got %s", rhoExpected, rhoActual)
}

// TradeProfitLossCalculation performs comprehensive P&L calculation for testing
func TradeProfitLossCalculation(entryPrice, exitPrice Money, quantity int, commissions Money) (Money, Percentage) {
	if entryPrice.Currency != exitPrice.Currency || entryPrice.Currency != commissions.Currency {
		panic("Currency mismatch in P&L calculation")
	}

	totalEntry := entryPrice.Mul(decimal.NewFromInt(int64(quantity)))
	totalExit := exitPrice.Mul(decimal.NewFromInt(int64(quantity)))

	grossPL := totalExit.Sub(totalEntry)
	netPL := grossPL.Sub(commissions)

	plPercentage := CalculateProfitLossPercentage(totalEntry, totalEntry.Add(netPL))

	return netPL, plPercentage
}