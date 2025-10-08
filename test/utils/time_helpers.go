package testutils

import (
	"sync"
	"time"
)

// TimeProvider interface allows for controllable time in tests
type TimeProvider interface {
	Now() time.Time
	Sleep(duration time.Duration)
	After(duration time.Duration) <-chan time.Time
	Since(t time.Time) time.Duration
	Until(t time.Time) time.Duration
}

// RealTimeProvider implements TimeProvider using real system time
type RealTimeProvider struct{}

// Now returns the current time
func (r *RealTimeProvider) Now() time.Time {
	return time.Now()
}

// Sleep pauses execution for the specified duration
func (r *RealTimeProvider) Sleep(duration time.Duration) {
	time.Sleep(duration)
}

// After returns a channel that will send the current time after the specified duration
func (r *RealTimeProvider) After(duration time.Duration) <-chan time.Time {
	return time.After(duration)
}

// Since returns the time elapsed since the specified time
func (r *RealTimeProvider) Since(t time.Time) time.Duration {
	return time.Since(t)
}

// Until returns the duration until the specified time
func (r *RealTimeProvider) Until(t time.Time) time.Duration {
	return time.Until(t)
}

// MockTimeProvider provides controllable time for testing
type MockTimeProvider struct {
	mu           sync.RWMutex
	currentTime  time.Time
	timers       []*MockTimer
	autoAdvance  bool
	advanceStep  time.Duration
	subscribers  []chan time.Time
}

// NewMockTimeProvider creates a new mock time provider starting at the specified time
func NewMockTimeProvider(startTime time.Time) *MockTimeProvider {
	return &MockTimeProvider{
		currentTime:  startTime,
		timers:       make([]*MockTimer, 0),
		autoAdvance:  false,
		advanceStep:  time.Second,
		subscribers:  make([]chan time.Time, 0),
	}
}

// Now returns the current mock time
func (m *MockTimeProvider) Now() time.Time {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.currentTime
}

// Sleep simulates sleeping by advancing time (in mock mode)
func (m *MockTimeProvider) Sleep(duration time.Duration) {
	if m.autoAdvance {
		m.AdvanceTime(duration)
	}
}

// After creates a mock timer that will fire after the specified duration
func (m *MockTimeProvider) After(duration time.Duration) <-chan time.Time {
	timer := m.NewTimer(duration)
	return timer.C
}

// Since returns the time elapsed since the specified time
func (m *MockTimeProvider) Since(t time.Time) time.Duration {
	return m.Now().Sub(t)
}

// Until returns the duration until the specified time
func (m *MockTimeProvider) Until(t time.Time) time.Duration {
	return t.Sub(m.Now())
}

// AdvanceTime advances the mock time by the specified duration
func (m *MockTimeProvider) AdvanceTime(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.currentTime = m.currentTime.Add(duration)
	m.fireDueTimers()
	m.notifySubscribers()
}

// SetTime sets the mock time to a specific time
func (m *MockTimeProvider) SetTime(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.currentTime = t
	m.fireDueTimers()
	m.notifySubscribers()
}

// EnableAutoAdvance enables automatic time advancement
func (m *MockTimeProvider) EnableAutoAdvance(step time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.autoAdvance = true
	m.advanceStep = step
}

// DisableAutoAdvance disables automatic time advancement
func (m *MockTimeProvider) DisableAutoAdvance() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.autoAdvance = false
}

// MockTimer represents a mock timer for testing
type MockTimer struct {
	C          chan time.Time
	fireTime   time.Time
	fired      bool
	stopped    bool
	mu         sync.RWMutex
	provider   *MockTimeProvider
}

// NewTimer creates a new mock timer
func (m *MockTimeProvider) NewTimer(duration time.Duration) *MockTimer {
	m.mu.Lock()
	defer m.mu.Unlock()

	timer := &MockTimer{
		C:        make(chan time.Time, 1),
		fireTime: m.currentTime.Add(duration),
		fired:    false,
		stopped:  false,
		provider: m,
	}

	m.timers = append(m.timers, timer)
	return timer
}

// Stop stops the timer
func (mt *MockTimer) Stop() bool {
	mt.mu.Lock()
	defer mt.mu.Unlock()

	if mt.fired || mt.stopped {
		return false
	}

	mt.stopped = true
	return true
}

// Reset resets the timer with a new duration
func (mt *MockTimer) Reset(duration time.Duration) bool {
	mt.mu.Lock()
	defer mt.mu.Unlock()

	wasActive := !mt.fired && !mt.stopped
	mt.fireTime = mt.provider.Now().Add(duration)
	mt.fired = false
	mt.stopped = false

	return wasActive
}

// fireDueTimers fires all timers that are due based on current time
func (m *MockTimeProvider) fireDueTimers() {
	for _, timer := range m.timers {
		timer.mu.Lock()
		if !timer.fired && !timer.stopped && !m.currentTime.Before(timer.fireTime) {
			timer.fired = true
			select {
			case timer.C <- m.currentTime:
			default:
				// Channel is full, this is expected behavior for timers
			}
		}
		timer.mu.Unlock()
	}
}

// Subscribe adds a channel to be notified of time changes
func (m *MockTimeProvider) Subscribe() <-chan time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()

	ch := make(chan time.Time, 10)
	m.subscribers = append(m.subscribers, ch)
	return ch
}

// notifySubscribers notifies all subscribers of time changes
func (m *MockTimeProvider) notifySubscribers() {
	for _, ch := range m.subscribers {
		select {
		case ch <- m.currentTime:
		default:
			// Channel is full, skip notification
		}
	}
}

// TradingHours represents market trading hours for testing
type TradingHours struct {
	MarketOpen  time.Time
	MarketClose time.Time
	Timezone    *time.Location
}

// NewTradingHours creates trading hours for testing
func NewTradingHours(date time.Time, timezone *time.Location) *TradingHours {
	marketOpen := time.Date(date.Year(), date.Month(), date.Day(), 9, 30, 0, 0, timezone)
	marketClose := time.Date(date.Year(), date.Month(), date.Day(), 16, 0, 0, 0, timezone)

	return &TradingHours{
		MarketOpen:  marketOpen,
		MarketClose: marketClose,
		Timezone:    timezone,
	}
}

// IsMarketOpen checks if the market is open at the given time
func (th *TradingHours) IsMarketOpen(t time.Time) bool {
	// Convert to market timezone
	marketTime := t.In(th.Timezone)

	// Check if it's a weekday (Monday = 1, Sunday = 0)
	if marketTime.Weekday() == time.Saturday || marketTime.Weekday() == time.Sunday {
		return false
	}

	// Check if time is within trading hours
	marketOpenToday := time.Date(marketTime.Year(), marketTime.Month(), marketTime.Day(),
		th.MarketOpen.Hour(), th.MarketOpen.Minute(), th.MarketOpen.Second(), 0, th.Timezone)
	marketCloseToday := time.Date(marketTime.Year(), marketTime.Month(), marketTime.Day(),
		th.MarketClose.Hour(), th.MarketClose.Minute(), th.MarketClose.Second(), 0, th.Timezone)

	return marketTime.After(marketOpenToday) && marketTime.Before(marketCloseToday)
}

// NextMarketOpen returns the next market open time
func (th *TradingHours) NextMarketOpen(from time.Time) time.Time {
	marketTime := from.In(th.Timezone)

	// Start with today's market open
	nextOpen := time.Date(marketTime.Year(), marketTime.Month(), marketTime.Day(),
		th.MarketOpen.Hour(), th.MarketOpen.Minute(), th.MarketOpen.Second(), 0, th.Timezone)

	// If we're past today's open, try tomorrow
	if marketTime.After(nextOpen) {
		nextOpen = nextOpen.Add(24 * time.Hour)
	}

	// Skip weekends
	for nextOpen.Weekday() == time.Saturday || nextOpen.Weekday() == time.Sunday {
		nextOpen = nextOpen.Add(24 * time.Hour)
	}

	return nextOpen
}

// Market time utilities for testing

// NewYorkTime returns a time in New York timezone
func NewYorkTime(year int, month time.Month, day, hour, min, sec int) time.Time {
	nytz, _ := time.LoadLocation("America/New_York")
	return time.Date(year, month, day, hour, min, sec, 0, nytz)
}

// UTCTime returns a time in UTC timezone
func UTCTime(year int, month time.Month, day, hour, min, sec int) time.Time {
	return time.Date(year, month, day, hour, min, sec, 0, time.UTC)
}

// MarketOpenTime returns a standard market open time for testing
func MarketOpenTime(date time.Time) time.Time {
	nytz, _ := time.LoadLocation("America/New_York")
	return time.Date(date.Year(), date.Month(), date.Day(), 9, 30, 0, 0, nytz)
}

// MarketCloseTime returns a standard market close time for testing
func MarketCloseTime(date time.Time) time.Time {
	nytz, _ := time.LoadLocation("America/New_York")
	return time.Date(date.Year(), date.Month(), date.Day(), 16, 0, 0, 0, nytz)
}

// IsWeekday checks if the given time is a weekday
func IsWeekday(t time.Time) bool {
	weekday := t.Weekday()
	return weekday != time.Saturday && weekday != time.Sunday
}

// NextWeekday returns the next weekday from the given time
func NextWeekday(from time.Time) time.Time {
	next := from.Add(24 * time.Hour)
	for !IsWeekday(next) {
		next = next.Add(24 * time.Hour)
	}
	return next
}

// TimeSlice creates a slice of times with regular intervals
func TimeSlice(start time.Time, end time.Time, interval time.Duration) []time.Time {
	var times []time.Time
	current := start

	for current.Before(end) {
		times = append(times, current)
		current = current.Add(interval)
	}

	return times
}

// Freeze creates a frozen time context for testing
func Freeze(t time.Time) *MockTimeProvider {
	return NewMockTimeProvider(t)
}

// FreezeAtMarketOpen creates a frozen time at market open for testing
func FreezeAtMarketOpen(date time.Time) *MockTimeProvider {
	marketOpen := MarketOpenTime(date)
	return NewMockTimeProvider(marketOpen)
}

// WithTimeProvider is a context helper for dependency injection
type WithTimeProvider struct {
	Provider TimeProvider
}

// NewWithTimeProvider creates a new time provider context
func NewWithTimeProvider(provider TimeProvider) *WithTimeProvider {
	return &WithTimeProvider{Provider: provider}
}

// Now returns the current time from the provider
func (wtp *WithTimeProvider) Now() time.Time {
	return wtp.Provider.Now()
}

// Sleep uses the provider's sleep implementation
func (wtp *WithTimeProvider) Sleep(duration time.Duration) {
	wtp.Provider.Sleep(duration)
}

// After uses the provider's after implementation
func (wtp *WithTimeProvider) After(duration time.Duration) <-chan time.Time {
	return wtp.Provider.After(duration)
}