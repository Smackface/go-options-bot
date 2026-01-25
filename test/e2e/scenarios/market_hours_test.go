// Package scenarios contains end-to-end test scenarios for complete trading workflows.
package scenarios

import (
	"sync"
	"testing"
	"time"

	"github.com/options-bot/pkg/types"
)

// =============================================================================
// Market Hours Compliance Tests
// =============================================================================
//
// These tests validate:
// 1. Trading calendar validation
// 2. After-hours behavior
// 3. Market hours boundary conditions

// MarketHoursConfig defines market hours settings.
type MarketHoursConfig struct {
	OpenHour    int           // 9 for 9:30 AM
	OpenMinute  int           // 30 for 9:30 AM
	CloseHour   int           // 16 for 4:00 PM
	CloseMinute int           // 0 for 4:00 PM
	Timezone    string        // America/New_York
	location    *time.Location
}

// DefaultMarketHoursConfig returns the default NYSE trading hours.
func DefaultMarketHoursConfig() *MarketHoursConfig {
	loc, _ := time.LoadLocation("America/New_York")
	return &MarketHoursConfig{
		OpenHour:    9,
		OpenMinute:  30,
		CloseHour:   16,
		CloseMinute: 0,
		Timezone:    "America/New_York",
		location:    loc,
	}
}

// MarketHoursValidator validates trading operations against market hours.
type MarketHoursValidator struct {
	mu           sync.RWMutex
	config       *MarketHoursConfig
	tradingDays  map[time.Weekday]bool
	holidays     map[string]bool // Date string "2024-01-01" -> holiday
	earlyCloses  map[string]int  // Date string -> early close hour
	blockedDates map[string]bool // Dates when trading is blocked
	queuedOrders []*QueuedOrder
}

// QueuedOrder represents an order queued for execution when market opens.
type QueuedOrder struct {
	Signal    *types.TradeSignal
	QueuedAt  time.Time
	ValidFrom time.Time
	ExpiresAt time.Time
}

// NewMarketHoursValidator creates a new market hours validator.
func NewMarketHoursValidator(config *MarketHoursConfig) *MarketHoursValidator {
	if config == nil {
		config = DefaultMarketHoursConfig()
	}

	return &MarketHoursValidator{
		config: config,
		tradingDays: map[time.Weekday]bool{
			time.Monday:    true,
			time.Tuesday:   true,
			time.Wednesday: true,
			time.Thursday:  true,
			time.Friday:    true,
			time.Saturday:  false,
			time.Sunday:    false,
		},
		holidays:     make(map[string]bool),
		earlyCloses:  make(map[string]int),
		blockedDates: make(map[string]bool),
		queuedOrders: make([]*QueuedOrder, 0),
	}
}

// AddHoliday adds a market holiday.
func (v *MarketHoursValidator) AddHoliday(date time.Time) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.holidays[date.Format("2006-01-02")] = true
}

// AddEarlyClose adds an early market close date.
func (v *MarketHoursValidator) AddEarlyClose(date time.Time, closeHour int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.earlyCloses[date.Format("2006-01-02")] = closeHour
}

// IsMarketOpen checks if the market is open at the given time.
func (v *MarketHoursValidator) IsMarketOpen(t time.Time) bool {
	v.mu.RLock()
	defer v.mu.RUnlock()

	return v.isMarketOpenLocked(t)
}

// isMarketOpenLocked is the internal implementation that assumes caller holds the lock.
func (v *MarketHoursValidator) isMarketOpenLocked(t time.Time) bool {
	et := t.In(v.config.location)

	// Check weekend
	if !v.tradingDays[et.Weekday()] {
		return false
	}

	// Check holiday
	if v.holidays[et.Format("2006-01-02")] {
		return false
	}

	// Check blocked date
	if v.blockedDates[et.Format("2006-01-02")] {
		return false
	}

	// Check market hours
	hour, minute, _ := et.Clock()
	currentMinutes := hour*60 + minute
	openMinutes := v.config.OpenHour*60 + v.config.OpenMinute
	closeMinutes := v.config.CloseHour*60 + v.config.CloseMinute

	// Check for early close
	if earlyHour, ok := v.earlyCloses[et.Format("2006-01-02")]; ok {
		closeMinutes = earlyHour * 60
	}

	return currentMinutes >= openMinutes && currentMinutes < closeMinutes
}

// GetNextMarketOpen returns the next market open time.
func (v *MarketHoursValidator) GetNextMarketOpen(from time.Time) time.Time {
	v.mu.RLock()
	defer v.mu.RUnlock()

	return v.getNextMarketOpenLocked(from)
}

// getNextMarketOpenLocked is the internal implementation that assumes caller holds the lock.
func (v *MarketHoursValidator) getNextMarketOpenLocked(from time.Time) time.Time {
	et := from.In(v.config.location)

	// Start with today at market open
	candidate := time.Date(et.Year(), et.Month(), et.Day(),
		v.config.OpenHour, v.config.OpenMinute, 0, 0, v.config.location)

	// If we're past market open today, start from tomorrow
	if et.After(candidate) || et.Equal(candidate) {
		candidate = candidate.AddDate(0, 0, 1)
	}

	// Skip weekends and holidays
	for !v.tradingDays[candidate.Weekday()] || v.holidays[candidate.Format("2006-01-02")] {
		candidate = candidate.AddDate(0, 0, 1)
	}

	return candidate
}

// GetNextMarketClose returns the next market close time.
func (v *MarketHoursValidator) GetNextMarketClose(from time.Time) time.Time {
	v.mu.RLock()
	defer v.mu.RUnlock()

	et := from.In(v.config.location)
	closeHour := v.config.CloseHour
	closeMinute := v.config.CloseMinute

	// Check for early close
	if earlyHour, ok := v.earlyCloses[et.Format("2006-01-02")]; ok {
		closeHour = earlyHour
		closeMinute = 0
	}

	// Start with today at market close
	candidate := time.Date(et.Year(), et.Month(), et.Day(),
		closeHour, closeMinute, 0, 0, v.config.location)

	// If we're past market close today, start from tomorrow
	if et.After(candidate) || et.Equal(candidate) {
		candidate = candidate.AddDate(0, 0, 1)
		// Reset to normal close for next day
		candidate = time.Date(candidate.Year(), candidate.Month(), candidate.Day(),
			v.config.CloseHour, v.config.CloseMinute, 0, 0, v.config.location)
	}

	// Skip weekends and holidays
	for !v.tradingDays[candidate.Weekday()] || v.holidays[candidate.Format("2006-01-02")] {
		candidate = candidate.AddDate(0, 0, 1)
	}

	// Check for early close on the target date
	if earlyHour, ok := v.earlyCloses[candidate.Format("2006-01-02")]; ok {
		candidate = time.Date(candidate.Year(), candidate.Month(), candidate.Day(),
			earlyHour, 0, 0, 0, v.config.location)
	}

	return candidate
}

// CanExecuteTrade checks if a trade can be executed at the given time.
func (v *MarketHoursValidator) CanExecuteTrade(t time.Time, signal *types.TradeSignal) (bool, string) {
	if !v.IsMarketOpen(t) {
		return false, "market closed"
	}

	// Check if we're too close to market close (last 5 minutes)
	et := t.In(v.config.location)
	closeTime := v.GetNextMarketClose(t)
	if closeTime.Sub(et) < 5*time.Minute {
		return false, "too close to market close"
	}

	return true, ""
}

// QueueOrder queues an order for execution when market opens.
// Uses the signal's GeneratedAt time to calculate ValidFrom and ExpiresAt.
func (v *MarketHoursValidator) QueueOrder(signal *types.TradeSignal, validFor time.Duration) *QueuedOrder {
	v.mu.Lock()
	defer v.mu.Unlock()

	// Use signal's GeneratedAt time if available, otherwise use current time
	queuedAt := signal.GeneratedAt
	if queuedAt.IsZero() {
		queuedAt = time.Now()
	}
	order := &QueuedOrder{
		Signal:    signal,
		QueuedAt:  queuedAt,
		ValidFrom: v.getNextMarketOpenLocked(queuedAt),
		ExpiresAt: queuedAt.Add(validFor),
	}
	v.queuedOrders = append(v.queuedOrders, order)
	return order
}

// GetQueuedOrders returns orders ready for execution.
func (v *MarketHoursValidator) GetQueuedOrders(t time.Time) []*QueuedOrder {
	v.mu.Lock()
	defer v.mu.Unlock()

	if !v.isMarketOpenLocked(t) {
		return nil
	}

	var ready []*QueuedOrder
	var remaining []*QueuedOrder

	for _, order := range v.queuedOrders {
		if t.After(order.ExpiresAt) {
			// Order expired, discard
			continue
		}
		if t.After(order.ValidFrom) || t.Equal(order.ValidFrom) {
			ready = append(ready, order)
		} else {
			remaining = append(remaining, order)
		}
	}

	v.queuedOrders = remaining
	return ready
}

// TradingDaysBetween returns the number of trading days between two dates.
func (v *MarketHoursValidator) TradingDaysBetween(start, end time.Time) int {
	v.mu.RLock()
	defer v.mu.RUnlock()

	if end.Before(start) {
		start, end = end, start
	}

	count := 0
	current := start.In(v.config.location)
	endET := end.In(v.config.location)

	for !current.After(endET) {
		if v.tradingDays[current.Weekday()] && !v.holidays[current.Format("2006-01-02")] {
			count++
		}
		current = current.AddDate(0, 0, 1)
	}

	return count
}

// =============================================================================
// Test Cases
// =============================================================================

func TestMarketHoursIsOpen(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	tests := []struct {
		name     string
		time     time.Time
		expected bool
	}{
		{
			name:     "during trading hours",
			time:     createNYTime(2024, 6, 12, 10, 30, 0), // Wednesday 10:30 AM ET
			expected: true,
		},
		{
			name:     "before market open",
			time:     createNYTime(2024, 6, 12, 9, 0, 0), // Wednesday 9:00 AM ET
			expected: false,
		},
		{
			name:     "at market open",
			time:     createNYTime(2024, 6, 12, 9, 30, 0), // Wednesday 9:30 AM ET
			expected: true,
		},
		{
			name:     "at market close",
			time:     createNYTime(2024, 6, 12, 16, 0, 0), // Wednesday 4:00 PM ET
			expected: false,
		},
		{
			name:     "just before close",
			time:     createNYTime(2024, 6, 12, 15, 59, 0), // Wednesday 3:59 PM ET
			expected: true,
		},
		{
			name:     "after market close",
			time:     createNYTime(2024, 6, 12, 17, 0, 0), // Wednesday 5:00 PM ET
			expected: false,
		},
		{
			name:     "saturday",
			time:     createNYTime(2024, 6, 15, 10, 30, 0), // Saturday 10:30 AM ET
			expected: false,
		},
		{
			name:     "sunday",
			time:     createNYTime(2024, 6, 16, 10, 30, 0), // Sunday 10:30 AM ET
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.IsMarketOpen(tt.time)
			if result != tt.expected {
				t.Errorf("IsMarketOpen(%v) = %v, expected %v", tt.time, result, tt.expected)
			}
		})
	}
}

func TestMarketHoursHolidays(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	// Add July 4th as a holiday
	july4th := createNYTime(2024, 7, 4, 10, 30, 0)
	validator.AddHoliday(july4th)

	t.Run("holiday is closed", func(t *testing.T) {
		if validator.IsMarketOpen(july4th) {
			t.Error("expected market to be closed on July 4th")
		}
	})

	t.Run("day after holiday is open", func(t *testing.T) {
		july5th := createNYTime(2024, 7, 5, 10, 30, 0)
		if !validator.IsMarketOpen(july5th) {
			t.Error("expected market to be open on July 5th (Friday)")
		}
	})
}

func TestMarketHoursEarlyClose(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	// Add day before July 4th as early close at 1 PM
	july3rd := createNYTime(2024, 7, 3, 0, 0, 0)
	validator.AddEarlyClose(july3rd, 13)

	t.Run("before early close", func(t *testing.T) {
		beforeClose := createNYTime(2024, 7, 3, 12, 30, 0) // 12:30 PM
		if !validator.IsMarketOpen(beforeClose) {
			t.Error("expected market to be open before early close")
		}
	})

	t.Run("after early close", func(t *testing.T) {
		afterClose := createNYTime(2024, 7, 3, 13, 30, 0) // 1:30 PM
		if validator.IsMarketOpen(afterClose) {
			t.Error("expected market to be closed after early close")
		}
	})

	t.Run("normal day after early close day", func(t *testing.T) {
		// July 5th should have normal hours
		july5th := createNYTime(2024, 7, 5, 15, 30, 0) // 3:30 PM
		if !validator.IsMarketOpen(july5th) {
			t.Error("expected market to be open with normal hours")
		}
	})
}

func TestMarketHoursNextOpen(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	t.Run("from trading day before open", func(t *testing.T) {
		from := createNYTime(2024, 6, 12, 8, 0, 0) // Wednesday 8 AM
		nextOpen := validator.GetNextMarketOpen(from)

		expectedOpen := createNYTime(2024, 6, 12, 9, 30, 0)
		if !nextOpen.Equal(expectedOpen) {
			t.Errorf("expected next open %v, got %v", expectedOpen, nextOpen)
		}
	})

	t.Run("from trading day during hours", func(t *testing.T) {
		from := createNYTime(2024, 6, 12, 10, 0, 0) // Wednesday 10 AM
		nextOpen := validator.GetNextMarketOpen(from)

		expectedOpen := createNYTime(2024, 6, 13, 9, 30, 0) // Thursday
		if !nextOpen.Equal(expectedOpen) {
			t.Errorf("expected next open %v, got %v", expectedOpen, nextOpen)
		}
	})

	t.Run("from friday evening", func(t *testing.T) {
		from := createNYTime(2024, 6, 14, 17, 0, 0) // Friday 5 PM
		nextOpen := validator.GetNextMarketOpen(from)

		expectedOpen := createNYTime(2024, 6, 17, 9, 30, 0) // Monday
		if !nextOpen.Equal(expectedOpen) {
			t.Errorf("expected next open %v, got %v", expectedOpen, nextOpen)
		}
	})

	t.Run("from saturday", func(t *testing.T) {
		from := createNYTime(2024, 6, 15, 10, 0, 0) // Saturday 10 AM
		nextOpen := validator.GetNextMarketOpen(from)

		expectedOpen := createNYTime(2024, 6, 17, 9, 30, 0) // Monday
		if !nextOpen.Equal(expectedOpen) {
			t.Errorf("expected next open %v, got %v", expectedOpen, nextOpen)
		}
	})
}

func TestMarketHoursNextClose(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	t.Run("from trading day during hours", func(t *testing.T) {
		from := createNYTime(2024, 6, 12, 10, 0, 0) // Wednesday 10 AM
		nextClose := validator.GetNextMarketClose(from)

		expectedClose := createNYTime(2024, 6, 12, 16, 0, 0) // Same day 4 PM
		if !nextClose.Equal(expectedClose) {
			t.Errorf("expected next close %v, got %v", expectedClose, nextClose)
		}
	})

	t.Run("from friday evening", func(t *testing.T) {
		from := createNYTime(2024, 6, 14, 17, 0, 0) // Friday 5 PM
		nextClose := validator.GetNextMarketClose(from)

		expectedClose := createNYTime(2024, 6, 17, 16, 0, 0) // Monday 4 PM
		if !nextClose.Equal(expectedClose) {
			t.Errorf("expected next close %v, got %v", expectedClose, nextClose)
		}
	})
}

func TestMarketHoursCanExecuteTrade(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	signal := &types.TradeSignal{
		Symbol:        "TEST240119C00100000",
		Action:        types.Buy,
		ExpectedPrice: 2.10,
		Strike:        100.0,
		Quantity:      1,
		GeneratedAt:   time.Now(),
	}

	t.Run("during market hours", func(t *testing.T) {
		execTime := createNYTime(2024, 6, 12, 10, 30, 0)
		canExecute, reason := validator.CanExecuteTrade(execTime, signal)

		if !canExecute {
			t.Errorf("expected trade to be executable, got reason: %s", reason)
		}
	})

	t.Run("market closed", func(t *testing.T) {
		execTime := createNYTime(2024, 6, 15, 10, 30, 0) // Saturday
		canExecute, reason := validator.CanExecuteTrade(execTime, signal)

		if canExecute {
			t.Error("expected trade to NOT be executable on weekend")
		}
		if reason != "market closed" {
			t.Errorf("expected reason 'market closed', got '%s'", reason)
		}
	})

	t.Run("too close to market close", func(t *testing.T) {
		execTime := createNYTime(2024, 6, 12, 15, 57, 0) // 3:57 PM (3 min before close)
		canExecute, reason := validator.CanExecuteTrade(execTime, signal)

		if canExecute {
			t.Error("expected trade to NOT be executable near close")
		}
		if reason != "too close to market close" {
			t.Errorf("expected reason 'too close to market close', got '%s'", reason)
		}
	})
}

func TestMarketHoursQueuedOrders(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	signal := &types.TradeSignal{
		Symbol:        "TEST240119C00100000",
		Action:        types.Buy,
		ExpectedPrice: 2.10,
		Strike:        100.0,
		Quantity:      1,
		GeneratedAt:   time.Now(),
	}

	t.Run("queue order after hours", func(t *testing.T) {
		// Simulate queueing during after hours
		order := validator.QueueOrder(signal, 24*time.Hour)

		if order == nil {
			t.Fatal("expected order to be created")
		}

		if order.Signal != signal {
			t.Error("expected signal to be preserved")
		}
	})

	t.Run("get queued orders during market hours", func(t *testing.T) {
		// Queue a new order
		order := validator.QueueOrder(signal, 24*time.Hour)
		// Set valid from to a past trading day for testing
		order.ValidFrom = createNYTime(2024, 6, 12, 9, 30, 0)

		// Check during market hours
		marketOpen := createNYTime(2024, 6, 12, 10, 0, 0)
		ready := validator.GetQueuedOrders(marketOpen)

		if len(ready) == 0 {
			t.Error("expected queued order to be ready")
		}
	})

	t.Run("queued orders not returned when market closed", func(t *testing.T) {
		validator2 := NewMarketHoursValidator(nil)
		validator2.QueueOrder(signal, 24*time.Hour)

		// Check during weekend
		weekend := createNYTime(2024, 6, 15, 10, 0, 0)
		ready := validator2.GetQueuedOrders(weekend)

		if len(ready) != 0 {
			t.Error("expected no orders during market closed")
		}
	})
}

func TestMarketHoursTradingDaysBetween(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	t.Run("weekdays only", func(t *testing.T) {
		start := createNYTime(2024, 6, 10, 9, 30, 0) // Monday
		end := createNYTime(2024, 6, 14, 16, 0, 0)   // Friday

		days := validator.TradingDaysBetween(start, end)

		if days != 5 {
			t.Errorf("expected 5 trading days, got %d", days)
		}
	})

	t.Run("includes weekend", func(t *testing.T) {
		start := createNYTime(2024, 6, 14, 9, 30, 0) // Friday
		end := createNYTime(2024, 6, 17, 16, 0, 0)   // Monday

		days := validator.TradingDaysBetween(start, end)

		// Friday + Monday = 2 trading days
		if days != 2 {
			t.Errorf("expected 2 trading days, got %d", days)
		}
	})

	t.Run("excludes holidays", func(t *testing.T) {
		// Add holiday
		july4th := createNYTime(2024, 7, 4, 0, 0, 0)
		validator.AddHoliday(july4th)

		start := createNYTime(2024, 7, 3, 9, 30, 0)  // Wednesday
		end := createNYTime(2024, 7, 5, 16, 0, 0)    // Friday

		days := validator.TradingDaysBetween(start, end)

		// Wednesday + Friday = 2 trading days (July 4th excluded)
		if days != 2 {
			t.Errorf("expected 2 trading days (excluding holiday), got %d", days)
		}
	})
}

func TestMarketHoursAfterHoursBehavior(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	t.Run("signals generated after hours are queued", func(t *testing.T) {
		afterHours := createNYTime(2024, 6, 12, 18, 0, 0) // 6 PM

		signal := &types.TradeSignal{
			Symbol:        "AAPL240119C00200000",
			Action:        types.Buy,
			ExpectedPrice: 5.00,
			Strike:        200.0,
			Quantity:      1,
			GeneratedAt:   afterHours,
		}

		// Try to execute - should fail
		canExecute, _ := validator.CanExecuteTrade(afterHours, signal)
		if canExecute {
			t.Error("should not be able to execute after hours")
		}

		// Queue the order instead
		order := validator.QueueOrder(signal, 24*time.Hour)

		// Verify order is queued for next market open
		nextOpen := validator.GetNextMarketOpen(afterHours)
		if !order.ValidFrom.Equal(nextOpen) {
			t.Errorf("expected order valid from %v, got %v", nextOpen, order.ValidFrom)
		}
	})

	t.Run("weekend signals queued for monday", func(t *testing.T) {
		saturday := createNYTime(2024, 6, 15, 10, 0, 0)

		signal := &types.TradeSignal{
			Symbol:        "TSLA240119C00250000",
			Action:        types.Buy,
			ExpectedPrice: 8.00,
			Strike:        250.0,
			Quantity:      1,
			GeneratedAt:   saturday,
		}

		// Can't execute on weekend
		canExecute, _ := validator.CanExecuteTrade(saturday, signal)
		if canExecute {
			t.Error("should not be able to execute on weekend")
		}

		// Queue for Monday
		order := validator.QueueOrder(signal, 48*time.Hour)

		expectedValidFrom := createNYTime(2024, 6, 17, 9, 30, 0) // Monday 9:30 AM
		if !order.ValidFrom.Equal(expectedValidFrom) {
			t.Errorf("expected order valid from %v, got %v", expectedValidFrom, order.ValidFrom)
		}
	})
}

func TestMarketHoursBoundaryConditions(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	t.Run("exactly at market open", func(t *testing.T) {
		openTime := createNYTime(2024, 6, 12, 9, 30, 0)
		if !validator.IsMarketOpen(openTime) {
			t.Error("expected market to be open at exactly 9:30 AM")
		}
	})

	t.Run("one second before open", func(t *testing.T) {
		beforeOpen := createNYTime(2024, 6, 12, 9, 29, 59)
		if validator.IsMarketOpen(beforeOpen) {
			t.Error("expected market to be closed at 9:29:59 AM")
		}
	})

	t.Run("exactly at market close", func(t *testing.T) {
		closeTime := createNYTime(2024, 6, 12, 16, 0, 0)
		if validator.IsMarketOpen(closeTime) {
			t.Error("expected market to be closed at exactly 4:00 PM")
		}
	})

	t.Run("one second before close", func(t *testing.T) {
		beforeClose := createNYTime(2024, 6, 12, 15, 59, 59)
		if !validator.IsMarketOpen(beforeClose) {
			t.Error("expected market to be open at 3:59:59 PM")
		}
	})
}

func TestMarketHoursTimezoneConversion(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	t.Run("UTC time during market hours", func(t *testing.T) {
		// 2:30 PM UTC = 10:30 AM ET (during DST)
		utcTime := time.Date(2024, 6, 12, 14, 30, 0, 0, time.UTC)
		if !validator.IsMarketOpen(utcTime) {
			t.Error("expected market to be open when checking UTC time during trading hours")
		}
	})

	t.Run("UTC time outside market hours", func(t *testing.T) {
		// 11:00 AM UTC = 7:00 AM ET (before open)
		utcTime := time.Date(2024, 6, 12, 11, 0, 0, 0, time.UTC)
		if validator.IsMarketOpen(utcTime) {
			t.Error("expected market to be closed when checking early UTC time")
		}
	})
}

func TestMarketHoursConcurrentAccess(t *testing.T) {
	validator := NewMarketHoursValidator(nil)

	// Run concurrent operations
	var wg sync.WaitGroup
	const numGoroutines = 50

	checkTime := createNYTime(2024, 6, 12, 10, 30, 0)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Mix of read and write operations
			_ = validator.IsMarketOpen(checkTime)
			_ = validator.GetNextMarketOpen(checkTime)
			_ = validator.GetNextMarketClose(checkTime)
			signal := &types.TradeSignal{Symbol: "TEST"}
			validator.QueueOrder(signal, time.Hour)
		}()
	}

	wg.Wait()
	// Test passes if no race conditions or panics
}

func TestMarketHoursComplexScenarios(t *testing.T) {
	t.Run("full week trading schedule", func(t *testing.T) {
		validator := NewMarketHoursValidator(nil)

		// Add a holiday and early close
		validator.AddHoliday(createNYTime(2024, 7, 4, 0, 0, 0))
		validator.AddEarlyClose(createNYTime(2024, 7, 3, 0, 0, 0), 13)

		// Test entire week of July 1-7, 2024
		testCases := []struct {
			time       time.Time
			shouldOpen bool
			reason     string
		}{
			{createNYTime(2024, 7, 1, 10, 0, 0), true, "Monday normal hours"},
			{createNYTime(2024, 7, 2, 10, 0, 0), true, "Tuesday normal hours"},
			{createNYTime(2024, 7, 3, 12, 0, 0), true, "Wednesday before early close"},
			{createNYTime(2024, 7, 3, 14, 0, 0), false, "Wednesday after early close"},
			{createNYTime(2024, 7, 4, 10, 0, 0), false, "Holiday (July 4th)"},
			{createNYTime(2024, 7, 5, 10, 0, 0), true, "Friday normal hours"},
			{createNYTime(2024, 7, 6, 10, 0, 0), false, "Saturday closed"},
			{createNYTime(2024, 7, 7, 10, 0, 0), false, "Sunday closed"},
		}

		for _, tc := range testCases {
			isOpen := validator.IsMarketOpen(tc.time)
			if isOpen != tc.shouldOpen {
				t.Errorf("%s: expected open=%v, got %v", tc.reason, tc.shouldOpen, isOpen)
			}
		}
	})

	t.Run("order lifecycle across market hours", func(t *testing.T) {
		validator := NewMarketHoursValidator(nil)

		fridayEvening := createNYTime(2024, 6, 14, 18, 0, 0)
		signal := &types.TradeSignal{
			Symbol:        "NVDA240719C00120000",
			Action:        types.Buy,
			ExpectedPrice: 3.50,
			GeneratedAt:   fridayEvening,
		}

		// Queue order on Friday evening - should be valid from Monday
		order := validator.QueueOrder(signal, 72*time.Hour)

		// Verify order is queued for Monday open
		expectedValidFrom := createNYTime(2024, 6, 17, 9, 30, 0) // Monday open
		if !order.ValidFrom.Equal(expectedValidFrom) {
			t.Errorf("expected ValidFrom %v, got %v", expectedValidFrom, order.ValidFrom)
		}

		// Should not get orders on Saturday (market closed)
		saturday := createNYTime(2024, 6, 15, 10, 0, 0)
		orders := validator.GetQueuedOrders(saturday)
		if len(orders) != 0 {
			t.Error("should not get orders on Saturday")
		}

		// Should get order on Monday when market is open
		mondayMorning := createNYTime(2024, 6, 17, 10, 0, 0)
		orders = validator.GetQueuedOrders(mondayMorning)
		if len(orders) != 1 {
			t.Errorf("expected 1 order on Monday, got %d", len(orders))
		}
	})
}

// createNYTime creates a time in Eastern timezone.
func createNYTime(year, month, day, hour, minute, second int) time.Time {
	loc, _ := time.LoadLocation("America/New_York")
	return time.Date(year, time.Month(month), day, hour, minute, second, 0, loc)
}
