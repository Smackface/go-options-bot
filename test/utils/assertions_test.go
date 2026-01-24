package utils

import (
	"testing"
)

func TestAssertPriceEqual(t *testing.T) {
	tests := []struct {
		name     string
		expected float64
		actual   float64
		wantPass bool
	}{
		{
			name:     "exact match",
			expected: 100.00,
			actual:   100.00,
			wantPass: true,
		},
		{
			name:     "within penny tolerance",
			expected: 100.00,
			actual:   100.005,
			wantPass: true,
		},
		{
			name:     "at tolerance boundary",
			expected: 100.00,
			actual:   100.009, // Just under the tolerance
			wantPass: true,
		},
		{
			name:     "exceeds tolerance",
			expected: 100.00,
			actual:   100.02,
			wantPass: false,
		},
		{
			name:     "negative difference within tolerance",
			expected: 100.00,
			actual:   99.995,
			wantPass: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use a mock testing.T to check if the assertion fails
			mockT := &testing.T{}
			result := AssertPriceEqual(mockT, tt.expected, tt.actual)

			if result != tt.wantPass {
				t.Errorf("AssertPriceEqual(%v, %v) = %v, want %v",
					tt.expected, tt.actual, result, tt.wantPass)
			}
		})
	}
}

func TestAssertPercentEqual(t *testing.T) {
	tests := []struct {
		name     string
		expected float64
		actual   float64
		wantPass bool
	}{
		{
			name:     "exact match",
			expected: 50.0,
			actual:   50.0,
			wantPass: true,
		},
		{
			name:     "within 0.01% tolerance",
			expected: 50.0,
			actual:   50.00005,
			wantPass: true,
		},
		{
			name:     "at tolerance boundary",
			expected: 50.0,
			actual:   50.00009, // Just under the tolerance
			wantPass: true,
		},
		{
			name:     "exceeds tolerance",
			expected: 50.0,
			actual:   50.001,
			wantPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockT := &testing.T{}
			result := AssertPercentEqual(mockT, tt.expected, tt.actual)

			if result != tt.wantPass {
				t.Errorf("AssertPercentEqual(%v, %v) = %v, want %v",
					tt.expected, tt.actual, result, tt.wantPass)
			}
		})
	}
}

func TestAssertPriceInRange(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		min      float64
		max      float64
		wantPass bool
	}{
		{
			name:     "within range",
			value:    50.00,
			min:      40.00,
			max:      60.00,
			wantPass: true,
		},
		{
			name:     "at minimum",
			value:    40.00,
			min:      40.00,
			max:      60.00,
			wantPass: true,
		},
		{
			name:     "at maximum",
			value:    60.00,
			min:      40.00,
			max:      60.00,
			wantPass: true,
		},
		{
			name:     "below minimum",
			value:    39.00,
			min:      40.00,
			max:      60.00,
			wantPass: false,
		},
		{
			name:     "above maximum",
			value:    61.00,
			min:      40.00,
			max:      60.00,
			wantPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockT := &testing.T{}
			result := AssertPriceInRange(mockT, tt.value, tt.min, tt.max)

			if result != tt.wantPass {
				t.Errorf("AssertPriceInRange(%v, %v, %v) = %v, want %v",
					tt.value, tt.min, tt.max, result, tt.wantPass)
			}
		})
	}
}

func TestAssertProfitLoss(t *testing.T) {
	tests := []struct {
		name       string
		buyPrice   float64
		sellPrice  float64
		quantity   int
		expectedPL float64
		wantPass   bool
	}{
		{
			name:       "profitable trade",
			buyPrice:   2.00,
			sellPrice:  4.00,
			quantity:   10,
			expectedPL: 20.00,
			wantPass:   true,
		},
		{
			name:       "losing trade",
			buyPrice:   4.00,
			sellPrice:  2.00,
			quantity:   10,
			expectedPL: -20.00,
			wantPass:   true,
		},
		{
			name:       "break even",
			buyPrice:   2.50,
			sellPrice:  2.50,
			quantity:   5,
			expectedPL: 0.00,
			wantPass:   true,
		},
		{
			name:       "wrong calculation",
			buyPrice:   2.00,
			sellPrice:  4.00,
			quantity:   10,
			expectedPL: 15.00, // Wrong - should be 20
			wantPass:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockT := &testing.T{}
			result := AssertProfitLoss(mockT, tt.buyPrice, tt.sellPrice, tt.quantity, tt.expectedPL)

			if result != tt.wantPass {
				t.Errorf("AssertProfitLoss() = %v, want %v", result, tt.wantPass)
			}
		})
	}
}

func TestAssertProfitLossPercent(t *testing.T) {
	tests := []struct {
		name            string
		buyPrice        float64
		sellPrice       float64
		expectedPercent float64
		wantPass        bool
	}{
		{
			name:            "100% profit (2x)",
			buyPrice:        2.00,
			sellPrice:       4.00,
			expectedPercent: 100.0,
			wantPass:        true,
		},
		{
			name:            "50% loss",
			buyPrice:        4.00,
			sellPrice:       2.00,
			expectedPercent: -50.0,
			wantPass:        true,
		},
		{
			name:            "60% loss (stop loss level)",
			buyPrice:        2.50,
			sellPrice:       1.00,
			expectedPercent: -60.0,
			wantPass:        true,
		},
		{
			name:            "break even",
			buyPrice:        3.00,
			sellPrice:       3.00,
			expectedPercent: 0.0,
			wantPass:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockT := &testing.T{}
			result := AssertProfitLossPercent(mockT, tt.buyPrice, tt.sellPrice, tt.expectedPercent)

			if result != tt.wantPass {
				t.Errorf("AssertProfitLossPercent() = %v, want %v", result, tt.wantPass)
			}
		})
	}
}

func TestAssertBidAskValid(t *testing.T) {
	tests := []struct {
		name     string
		bid      float64
		ask      float64
		wantPass bool
	}{
		{
			name:     "valid spread",
			bid:      2.00,
			ask:      2.20,
			wantPass: true,
		},
		{
			name:     "locked market (bid equals ask)",
			bid:      2.10,
			ask:      2.10,
			wantPass: true,
		},
		{
			name:     "zero bid is valid",
			bid:      0.00,
			ask:      0.05,
			wantPass: true,
		},
		{
			name:     "negative bid is invalid",
			bid:      -0.50,
			ask:      0.50,
			wantPass: false,
		},
		{
			name:     "bid exceeds ask (crossed market)",
			bid:      2.20,
			ask:      2.00,
			wantPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockT := &testing.T{}
			result := AssertBidAskValid(mockT, tt.bid, tt.ask)

			if result != tt.wantPass {
				t.Errorf("AssertBidAskValid(%v, %v) = %v, want %v",
					tt.bid, tt.ask, result, tt.wantPass)
			}
		})
	}
}

func TestAssertMarkPrice(t *testing.T) {
	tests := []struct {
		name     string
		bid      float64
		ask      float64
		mark     float64
		wantPass bool
	}{
		{
			name:     "correct mark price",
			bid:      2.00,
			ask:      2.20,
			mark:     2.10,
			wantPass: true,
		},
		{
			name:     "incorrect mark price",
			bid:      2.00,
			ask:      2.20,
			mark:     2.15, // Wrong - should be 2.10
			wantPass: false,
		},
		{
			name:     "mark equals bid when bid equals ask",
			bid:      2.10,
			ask:      2.10,
			mark:     2.10,
			wantPass: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockT := &testing.T{}
			result := AssertMarkPrice(mockT, tt.bid, tt.ask, tt.mark)

			if result != tt.wantPass {
				t.Errorf("AssertMarkPrice(%v, %v, %v) = %v, want %v",
					tt.bid, tt.ask, tt.mark, result, tt.wantPass)
			}
		})
	}
}
