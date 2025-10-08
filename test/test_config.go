package test

import (
	"os"
	"testing"
	"time"

	testutils "github.com/options-bot/test/utils"
)

// TestConfiguration provides global test configuration
var TestConfiguration = &testutils.TestConfig{
	DataDir:     "test/fixtures",
	TempDir:     "/tmp",
	LogLevel:    "debug",
	ParallelRun: true,
}

// TestMain provides setup and teardown for the entire test suite
func TestMain(m *testing.M) {
	// Setup global test configuration
	setupTestEnvironment()

	// Run tests
	exitCode := m.Run()

	// Cleanup
	teardownTestEnvironment()

	// Exit with the test result
	os.Exit(exitCode)
}

func setupTestEnvironment() {
	// Global setup tasks
	// - Initialize test database
	// - Set up logging
	// - Configure test environment
}

func teardownTestEnvironment() {
	// Global cleanup tasks
	// - Clean up test database
	// - Clean up temporary files
	// - Reset environment
}

// BenchmarkConfig provides configuration for benchmark tests
var BenchmarkConfig = struct {
	DataSizes    []int
	Iterations   []int
	TimeoutLimit time.Duration
}{
	DataSizes:    []int{100, 1000, 10000},
	Iterations:   []int{1, 10, 100},
	TimeoutLimit: 30 * time.Second,
}

// Coverage thresholds for different packages
var CoverageThresholds = map[string]float64{
	"trading":   90.0, // Critical trading logic requires high coverage
	"execution": 90.0, // Execution logic requires high coverage
	"data":      80.0, // Data layer requires good coverage
	"storage":   80.0, // Storage layer requires good coverage
	"utils":     70.0, // Utilities can have lower coverage
}

// TestSuiteConfiguration provides configuration for different test types
type TestSuiteConfig struct {
	UnitTests struct {
		Parallel    bool
		Timeout     time.Duration
		Coverage    bool
		CoverageMin float64
	}
	IntegrationTests struct {
		Parallel bool
		Timeout  time.Duration
		SkipLong bool
	}
	E2ETests struct {
		Parallel bool
		Timeout  time.Duration
		SkipSlow bool
	}
	BenchmarkTests struct {
		Count   int
		Time    time.Duration
		Memory  bool
		CPU     bool
	}
}

// DefaultTestSuiteConfig returns the default test suite configuration
func DefaultTestSuiteConfig() *TestSuiteConfig {
	return &TestSuiteConfig{
		UnitTests: struct {
			Parallel    bool
			Timeout     time.Duration
			Coverage    bool
			CoverageMin float64
		}{
			Parallel:    true,
			Timeout:     5 * time.Second,
			Coverage:    true,
			CoverageMin: 80.0,
		},
		IntegrationTests: struct {
			Parallel bool
			Timeout  time.Duration
			SkipLong bool
		}{
			Parallel: false, // Integration tests may conflict
			Timeout:  30 * time.Second,
			SkipLong: false,
		},
		E2ETests: struct {
			Parallel bool
			Timeout  time.Duration
			SkipSlow bool
		}{
			Parallel: false, // E2E tests are sequential
			Timeout:  2 * time.Minute,
			SkipSlow: false,
		},
		BenchmarkTests: struct {
			Count   int
			Time    time.Duration
			Memory  bool
			CPU     bool
		}{
			Count:  5,
			Time:   10 * time.Second,
			Memory: true,
			CPU:    true,
		},
	}
}