package testutils

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestTimeout defines the default timeout for test operations
const TestTimeout = 30 * time.Second

// TestConfig holds common test configuration
type TestConfig struct {
	DataDir     string
	TempDir     string
	LogLevel    string
	ParallelRun bool
}

// DefaultTestConfig returns the default test configuration
func DefaultTestConfig() *TestConfig {
	return &TestConfig{
		DataDir:     "test/fixtures",
		TempDir:     os.TempDir(),
		LogLevel:    "error",
		ParallelRun: true,
	}
}

// TestContext creates a context with timeout for testing
func TestContext(t *testing.T) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), TestTimeout)
}

// TestContextWithTimeout creates a context with custom timeout
func TestContextWithTimeout(t *testing.T, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

// TempDir creates a temporary directory for test use
func TempDir(t *testing.T) string {
	dir, err := os.MkdirTemp("", "options-bot-test-*")
	require.NoError(t, err, "Failed to create temp directory")

	t.Cleanup(func() {
		os.RemoveAll(dir)
	})

	return dir
}

// TempFile creates a temporary file for test use
func TempFile(t *testing.T, pattern string) (*os.File, string) {
	file, err := os.CreateTemp("", pattern)
	require.NoError(t, err, "Failed to create temp file")

	path := file.Name()
	t.Cleanup(func() {
		file.Close()
		os.Remove(path)
	})

	return file, path
}

// CreateTestDataDir creates a test data directory structure
func CreateTestDataDir(t *testing.T) string {
	baseDir := TempDir(t)

	dirs := []string{
		"market_data",
		"trades",
		"logs",
		"config",
	}

	for _, dir := range dirs {
		fullPath := filepath.Join(baseDir, dir)
		err := os.MkdirAll(fullPath, 0755)
		require.NoError(t, err, "Failed to create test data directory: %s", dir)
	}

	return baseDir
}

// ParallelTest marks test for parallel execution if supported
func ParallelTest(t *testing.T) {
	if DefaultTestConfig().ParallelRun {
		t.Parallel()
	}
}

// TestSetup handles common test setup tasks
type TestSetup struct {
	TempDir   string
	DataDir   string
	Config    *TestConfig
	Cleanup   []func()
	cleanupMu sync.Mutex
}

// NewTestSetup creates a new test setup helper
func NewTestSetup(t *testing.T) *TestSetup {
	config := DefaultTestConfig()
	tempDir := TempDir(t)
	dataDir := CreateTestDataDir(t)

	setup := &TestSetup{
		TempDir: tempDir,
		DataDir: dataDir,
		Config:  config,
		Cleanup: make([]func(), 0),
	}

	t.Cleanup(setup.RunCleanup)
	return setup
}

// AddCleanup adds a cleanup function to be run at test end
func (ts *TestSetup) AddCleanup(cleanup func()) {
	ts.cleanupMu.Lock()
	defer ts.cleanupMu.Unlock()
	ts.Cleanup = append(ts.Cleanup, cleanup)
}

// RunCleanup runs all registered cleanup functions
func (ts *TestSetup) RunCleanup() {
	ts.cleanupMu.Lock()
	defer ts.cleanupMu.Unlock()

	// Run cleanup functions in reverse order (LIFO)
	for i := len(ts.Cleanup) - 1; i >= 0; i-- {
		if ts.Cleanup[i] != nil {
			ts.Cleanup[i]()
		}
	}
}

// SkipIfShort skips test if running in short mode
func SkipIfShort(t *testing.T, reason string) {
	if testing.Short() {
		t.Skipf("Skipping %s in short mode: %s", t.Name(), reason)
	}
}

// Eventually retries a condition until it succeeds or times out
func Eventually(t *testing.T, condition func() bool, timeout time.Duration, message string) {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	timeoutTimer := time.NewTimer(timeout)
	defer timeoutTimer.Stop()

	for {
		select {
		case <-ticker.C:
			if condition() {
				return
			}
		case <-timeoutTimer.C:
			require.Fail(t, "Condition not met within timeout", message)
			return
		}
	}
}

// RequireEventually is like Eventually but fails the test if condition is not met
func RequireEventually(t *testing.T, condition func() bool, timeout time.Duration, interval time.Duration, msgAndArgs ...interface{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	timeoutTimer := time.NewTimer(timeout)
	defer timeoutTimer.Stop()

	for {
		select {
		case <-ticker.C:
			if condition() {
				return
			}
		case <-timeoutTimer.C:
			require.Fail(t, "Condition not satisfied within timeout", msgAndArgs...)
			return
		}
	}
}

// WaitForCondition waits for a condition to be true with context support
func WaitForCondition(ctx context.Context, condition func() bool, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if condition() {
				return nil
			}
		}
	}
}

// TestLogger provides test-specific logging utilities
type TestLogger struct {
	t testing.TB
}

// NewTestLogger creates a new test logger
func NewTestLogger(t testing.TB) *TestLogger {
	return &TestLogger{t: t}
}

// Log logs a message to the test output
func (tl *TestLogger) Log(args ...interface{}) {
	tl.t.Log(args...)
}

// Logf logs a formatted message to the test output
func (tl *TestLogger) Logf(format string, args ...interface{}) {
	tl.t.Logf(format, args...)
}

// Error logs an error to the test output
func (tl *TestLogger) Error(args ...interface{}) {
	tl.t.Error(args...)
}

// Errorf logs a formatted error to the test output
func (tl *TestLogger) Errorf(format string, args ...interface{}) {
	tl.t.Errorf(format, args...)
}

// Fatal logs a fatal error and stops the test
func (tl *TestLogger) Fatal(args ...interface{}) {
	tl.t.Fatal(args...)
}

// Fatalf logs a formatted fatal error and stops the test
func (tl *TestLogger) Fatalf(format string, args ...interface{}) {
	tl.t.Fatalf(format, args...)
}