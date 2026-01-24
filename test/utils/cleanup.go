// Package utils provides testing utilities for the options trading bot.
package utils

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// TestContext provides isolated test context with automatic cleanup.
type TestContext struct {
	t        *testing.T
	tempDir  string
	cleanups []func()
	mu       sync.Mutex
}

// NewTestContext creates a new test context with automatic cleanup.
func NewTestContext(t *testing.T) *TestContext {
	t.Helper()

	tempDir, err := os.MkdirTemp("", "options-bot-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}

	ctx := &TestContext{
		t:        t,
		tempDir:  tempDir,
		cleanups: make([]func(), 0),
	}

	// Register automatic cleanup
	t.Cleanup(func() {
		ctx.Cleanup()
	})

	return ctx
}

// TempDir returns the temporary directory for this test context.
func (tc *TestContext) TempDir() string {
	return tc.tempDir
}

// TempFile creates a temporary file with the given content and returns its path.
func (tc *TestContext) TempFile(name, content string) string {
	tc.t.Helper()

	path := filepath.Join(tc.tempDir, name)

	// Ensure parent directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		tc.t.Fatalf("Failed to create directory %s: %v", dir, err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		tc.t.Fatalf("Failed to write temp file %s: %v", path, err)
	}

	return path
}

// TempJSONFile creates a temporary JSON file and returns its path.
func (tc *TestContext) TempJSONFile(name, jsonContent string) string {
	tc.t.Helper()

	if filepath.Ext(name) != ".json" {
		name = name + ".json"
	}

	return tc.TempFile(name, jsonContent)
}

// AddCleanup registers a cleanup function to be called when the test completes.
func (tc *TestContext) AddCleanup(fn func()) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.cleanups = append(tc.cleanups, fn)
}

// Cleanup runs all registered cleanup functions and removes the temp directory.
func (tc *TestContext) Cleanup() {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	// Run registered cleanups in reverse order (LIFO)
	for i := len(tc.cleanups) - 1; i >= 0; i-- {
		tc.cleanups[i]()
	}

	// Remove temp directory
	if tc.tempDir != "" {
		os.RemoveAll(tc.tempDir)
	}
}

// TestTime provides utilities for time manipulation in tests.
type TestTime struct {
	mu      sync.Mutex
	current time.Time
}

// NewTestTime creates a new TestTime instance set to the given time.
func NewTestTime(t time.Time) *TestTime {
	return &TestTime{current: t}
}

// NewTestTimeNow creates a new TestTime instance set to the current time.
func NewTestTimeNow() *TestTime {
	return NewTestTime(time.Now())
}

// Now returns the current test time.
func (tt *TestTime) Now() time.Time {
	tt.mu.Lock()
	defer tt.mu.Unlock()
	return tt.current
}

// Set sets the current test time.
func (tt *TestTime) Set(t time.Time) {
	tt.mu.Lock()
	defer tt.mu.Unlock()
	tt.current = t
}

// Advance advances the current test time by the given duration.
func (tt *TestTime) Advance(d time.Duration) {
	tt.mu.Lock()
	defer tt.mu.Unlock()
	tt.current = tt.current.Add(d)
}

// MarketOpenTime returns a time that represents market open (9:30 AM ET).
func MarketOpenTime(date time.Time) time.Time {
	loc, _ := time.LoadLocation("America/New_York")
	return time.Date(date.Year(), date.Month(), date.Day(), 9, 30, 0, 0, loc)
}

// MarketCloseTime returns a time that represents market close (4:00 PM ET).
func MarketCloseTime(date time.Time) time.Time {
	loc, _ := time.LoadLocation("America/New_York")
	return time.Date(date.Year(), date.Month(), date.Day(), 16, 0, 0, 0, loc)
}

// TradingDayTime returns a time during regular trading hours on the given date.
func TradingDayTime(date time.Time) time.Time {
	loc, _ := time.LoadLocation("America/New_York")
	return time.Date(date.Year(), date.Month(), date.Day(), 12, 0, 0, 0, loc)
}

// NextTradingDay returns the next trading day (skipping weekends).
// Note: This is simplified and doesn't account for market holidays.
func NextTradingDay(date time.Time) time.Time {
	next := date.AddDate(0, 0, 1)
	for next.Weekday() == time.Saturday || next.Weekday() == time.Sunday {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// IsMarketHours checks if the given time is during regular market hours.
// Note: Simplified version that doesn't account for holidays.
func IsMarketHours(t time.Time) bool {
	loc, _ := time.LoadLocation("America/New_York")
	et := t.In(loc)

	// Check if it's a weekend
	if et.Weekday() == time.Saturday || et.Weekday() == time.Sunday {
		return false
	}

	// Check if it's during trading hours (9:30 AM - 4:00 PM ET)
	hour, min, _ := et.Clock()
	minutes := hour*60 + min
	marketOpen := 9*60 + 30  // 9:30 AM
	marketClose := 16 * 60   // 4:00 PM

	return minutes >= marketOpen && minutes < marketClose
}

// TestRunner provides utilities for running tests with timeouts.
type TestRunner struct {
	t       *testing.T
	timeout time.Duration
}

// NewTestRunner creates a new TestRunner with the given timeout.
func NewTestRunner(t *testing.T, timeout time.Duration) *TestRunner {
	return &TestRunner{t: t, timeout: timeout}
}

// Run executes a test function with timeout protection.
func (tr *TestRunner) Run(name string, fn func()) {
	tr.t.Helper()

	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()

	select {
	case <-done:
		// Test completed normally
	case <-time.After(tr.timeout):
		tr.t.Fatalf("Test %s timed out after %v", name, tr.timeout)
	}
}

// SkipIfShort skips the test if the -short flag is set.
func SkipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("Skipping test in short mode")
	}
}

// SkipIfCI skips the test if running in CI environment.
func SkipIfCI(t *testing.T) {
	t.Helper()
	if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
		t.Skip("Skipping test in CI environment")
	}
}
