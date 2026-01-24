package utils

import (
	"math"
	"testing"
)

func TestRoundToDecimal(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		decimals int
		expected float64
	}{
		{
			name:     "round to 2 decimals - down",
			value:    100.124,
			decimals: 2,
			expected: 100.12,
		},
		{
			name:     "round to 2 decimals - up",
			value:    100.126,
			decimals: 2,
			expected: 100.13,
		},
		{
			name:     "round to 2 decimals - half up",
			value:    100.125,
			decimals: 2,
			expected: 100.13, // Go uses round-half-away-from-zero
		},
		{
			name:     "round to 4 decimals",
			value:    0.12345,
			decimals: 4,
			expected: 0.1235,
		},
		{
			name:     "round to 0 decimals",
			value:    100.5,
			decimals: 0,
			expected: 101.0, // Round half away from zero
		},
		{
			name:     "negative value",
			value:    -100.126,
			decimals: 2,
			expected: -100.13,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RoundToDecimal(tt.value, tt.decimals)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("RoundToDecimal(%v, %d) = %v, want %v",
					tt.value, tt.decimals, result, tt.expected)
			}
		})
	}
}

func TestRoundToCents(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		expected float64
	}{
		{"exact cents", 100.25, 100.25},
		{"round down", 100.254, 100.25},
		{"round up", 100.256, 100.26},
		{"zero", 0.0, 0.0},
		{"small value", 0.01, 0.01},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RoundToCents(tt.price)
			if math.Abs(result-tt.expected) > 0.001 {
				t.Errorf("RoundToCents(%v) = %v, want %v",
					tt.price, result, tt.expected)
			}
		})
	}
}

func TestRoundToNickel(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		expected float64
	}{
		{"exact nickel", 2.05, 2.05},
		{"round down to nickel", 2.07, 2.05},
		{"round up to nickel", 2.08, 2.10},
		{"at boundary", 2.025, 2.05}, // Rounds up
		{"zero", 0.0, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RoundToNickel(tt.price)
			if math.Abs(result-tt.expected) > 0.001 {
				t.Errorf("RoundToNickel(%v) = %v, want %v",
					tt.price, result, tt.expected)
			}
		})
	}
}

func TestRoundToDime(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		expected float64
	}{
		{"exact dime", 2.10, 2.10},
		{"round down to dime", 2.14, 2.10},
		{"round up to dime", 2.16, 2.20},
		{"at boundary", 2.15, 2.20}, // Rounds up
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RoundToDime(tt.price)
			if math.Abs(result-tt.expected) > 0.001 {
				t.Errorf("RoundToDime(%v) = %v, want %v",
					tt.price, result, tt.expected)
			}
		})
	}
}

func TestTruncateToDecimal(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		decimals int
		expected float64
	}{
		{"truncate positive", 100.129, 2, 100.12},
		{"truncate negative", -100.129, 2, -100.12},
		{"already truncated", 100.12, 2, 100.12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TruncateToDecimal(tt.value, tt.decimals)
			if math.Abs(result-tt.expected) > 0.001 {
				t.Errorf("TruncateToDecimal(%v, %d) = %v, want %v",
					tt.value, tt.decimals, result, tt.expected)
			}
		})
	}
}

func TestCalculateMidpoint(t *testing.T) {
	tests := []struct {
		name     string
		a        float64
		b        float64
		expected float64
	}{
		{"typical bid/ask", 2.00, 2.20, 2.10},
		{"equal values", 2.10, 2.10, 2.10},
		{"wide spread", 1.00, 3.00, 2.00},
		{"zero and positive", 0.0, 2.00, 1.00},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateMidpoint(tt.a, tt.b)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("CalculateMidpoint(%v, %v) = %v, want %v",
					tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestCalculateMarkPrice(t *testing.T) {
	tests := []struct {
		name     string
		bid      float64
		ask      float64
		expected float64
	}{
		{"typical spread", 2.00, 2.20, 2.10},
		{"odd cent midpoint", 2.00, 2.15, 2.08}, // (2.00+2.15)/2 = 2.075, rounds to 2.08
		{"tight spread", 2.10, 2.12, 2.11},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateMarkPrice(tt.bid, tt.ask)
			if math.Abs(result-tt.expected) > 0.001 {
				t.Errorf("CalculateMarkPrice(%v, %v) = %v, want %v",
					tt.bid, tt.ask, result, tt.expected)
			}
		})
	}
}

func TestCalculateSpread(t *testing.T) {
	tests := []struct {
		name     string
		bid      float64
		ask      float64
		expected float64
	}{
		{"typical spread", 2.00, 2.20, 0.20},
		{"tight spread", 2.10, 2.12, 0.02},
		{"no spread", 2.10, 2.10, 0.00},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateSpread(tt.bid, tt.ask)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("CalculateSpread(%v, %v) = %v, want %v",
					tt.bid, tt.ask, result, tt.expected)
			}
		})
	}
}

func TestCalculateSpreadPercent(t *testing.T) {
	tests := []struct {
		name     string
		bid      float64
		ask      float64
		expected float64
	}{
		{"10% spread", 2.00, 2.20, 9.5238}, // 0.20 / 2.10 * 100
		{"tight spread", 2.10, 2.12, 0.9524},
		{"no spread", 2.10, 2.10, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateSpreadPercent(tt.bid, tt.ask)
			if math.Abs(result-tt.expected) > 0.01 {
				t.Errorf("CalculateSpreadPercent(%v, %v) = %v, want %v",
					tt.bid, tt.ask, result, tt.expected)
			}
		})
	}
}

func TestCalculateProfitLoss(t *testing.T) {
	tests := []struct {
		name       string
		entryPrice float64
		exitPrice  float64
		quantity   int
		expected   float64
	}{
		{"profit", 2.00, 4.00, 10, 20.00},
		{"loss", 4.00, 2.00, 10, -20.00},
		{"break even", 2.50, 2.50, 10, 0.00},
		{"single contract profit", 2.10, 4.20, 1, 2.10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateProfitLoss(tt.entryPrice, tt.exitPrice, tt.quantity)
			if math.Abs(result-tt.expected) > 0.01 {
				t.Errorf("CalculateProfitLoss(%v, %v, %d) = %v, want %v",
					tt.entryPrice, tt.exitPrice, tt.quantity, result, tt.expected)
			}
		})
	}
}

func TestCalculateProfitLossPercent(t *testing.T) {
	tests := []struct {
		name       string
		entryPrice float64
		exitPrice  float64
		expected   float64
	}{
		{"100% gain", 2.00, 4.00, 100.0},
		{"50% loss", 4.00, 2.00, -50.0},
		{"60% loss (stop loss)", 2.50, 1.00, -60.0},
		{"break even", 2.50, 2.50, 0.0},
		{"zero entry price", 0.0, 2.00, 0.0}, // Edge case
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateProfitLossPercent(tt.entryPrice, tt.exitPrice)
			if math.Abs(result-tt.expected) > 0.01 {
				t.Errorf("CalculateProfitLossPercent(%v, %v) = %v, want %v",
					tt.entryPrice, tt.exitPrice, result, tt.expected)
			}
		})
	}
}

func TestIsWithinTolerance(t *testing.T) {
	tests := []struct {
		name      string
		a         float64
		b         float64
		tolerance float64
		expected  bool
	}{
		{"within tolerance", 100.00, 100.005, 0.01, true},
		{"at tolerance", 100.00, 100.009, 0.01, true},
		{"exceeds tolerance", 100.00, 100.02, 0.01, false},
		{"negative difference", 100.00, 99.995, 0.01, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsWithinTolerance(tt.a, tt.b, tt.tolerance)
			if result != tt.expected {
				t.Errorf("IsWithinTolerance(%v, %v, %v) = %v, want %v",
					tt.a, tt.b, tt.tolerance, result, tt.expected)
			}
		})
	}
}

func TestNormalizePrice(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		expected float64
	}{
		{"positive price", 100.126, 100.13},
		{"negative price becomes zero", -10.00, 0.0},
		{"zero stays zero", 0.0, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NormalizePrice(tt.price)
			if math.Abs(result-tt.expected) > 0.001 {
				t.Errorf("NormalizePrice(%v) = %v, want %v",
					tt.price, result, tt.expected)
			}
		})
	}
}

func TestClampPrice(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		min      float64
		max      float64
		expected float64
	}{
		{"within range", 50.00, 0.00, 100.00, 50.00},
		{"below min", -10.00, 0.00, 100.00, 0.00},
		{"above max", 150.00, 0.00, 100.00, 100.00},
		{"at min", 0.00, 0.00, 100.00, 0.00},
		{"at max", 100.00, 0.00, 100.00, 100.00},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ClampPrice(tt.price, tt.min, tt.max)
			if result != tt.expected {
				t.Errorf("ClampPrice(%v, %v, %v) = %v, want %v",
					tt.price, tt.min, tt.max, result, tt.expected)
			}
		})
	}
}
