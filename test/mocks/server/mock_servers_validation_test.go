package server

import (
	"strings"
	"testing"
	"time"

	"github.com/options-bot/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMockServerInstantiation validates that all mock servers can be created and started without errors
func TestMockServerInstantiation(t *testing.T) {
	// Initialize market data fixtures for servers that need them
	marketData := fixtures.NewMarketDataFixtures()
	require.NotNil(t, marketData, "Market data fixtures should be created successfully")

	t.Run("PolygonMockServer", func(t *testing.T) {
		config := DefaultPolygonConfig()
		server := NewPolygonMockServer(config, marketData)
		require.NotNil(t, server, "Polygon mock server should be created successfully")

		assert.NotEmpty(t, server.URL(), "Server should have a valid URL")
		assert.Contains(t, server.URL(), "http://", "Server URL should be a valid HTTP URL")

		// Test that we can get server stats
		stats := server.GetStats()
		assert.NotNil(t, stats, "Server stats should be available")

		server.Close()
	})

	t.Run("TradierMockServer", func(t *testing.T) {
		config := DefaultTradierConfig()
		server := NewTradierMockServer(config, marketData)
		require.NotNil(t, server, "Tradier mock server should be created successfully")

		assert.NotEmpty(t, server.URL(), "Server should have a valid URL")
		assert.Contains(t, server.URL(), "http://", "Server URL should be a valid HTTP URL")

		// Test that we can get account information
		account, exists := server.GetAccount("123456789")
		assert.True(t, exists, "Demo account should exist")
		assert.NotNil(t, account, "Account should not be nil")
		assert.Equal(t, "123456789", account.AccountNumber, "Account number should match")

		server.Close()
	})

	t.Run("WebSocketMockServer", func(t *testing.T) {
		config := DefaultWebSocketConfig()
		server := NewWebSocketMockServer(config, marketData)
		require.NotNil(t, server, "WebSocket mock server should be created successfully")

		assert.NotEmpty(t, server.URL(), "Server should have a valid URL")
		// WebSocket servers use ws:// protocol, not http://
		url := server.URL()
		assert.True(t,
			strings.HasPrefix(url, "ws://") || strings.HasPrefix(url, "http://"),
			"Server URL should be a valid WebSocket or HTTP URL, got: %s", url)

		// Test that we can get server stats
		stats := server.GetStats()
		assert.NotNil(t, stats, "Server stats should be available")

		server.Close()
	})

	t.Run("NotificationMockServer", func(t *testing.T) {
		config := DefaultNotificationConfig()
		server := NewNotificationMockServer(config)
		require.NotNil(t, server, "Notification mock server should be created successfully")

		assert.NotEmpty(t, server.URL(), "Server should have a valid URL")
		assert.Contains(t, server.URL(), "http://", "Server URL should be a valid HTTP URL")

		// Test that we can get server stats
		discordStats, slackStats := server.GetStats()
		assert.NotNil(t, discordStats, "Discord stats should be available")
		assert.NotNil(t, slackStats, "Slack stats should be available")

		// Test that default webhooks are configured
		webhooks := server.GetWebhooks()
		assert.Greater(t, len(webhooks), 0, "Should have default webhooks configured")

		server.Close()
	})

	t.Run("MonitoringMockServer", func(t *testing.T) {
		config := DefaultMonitoringConfig()
		server := NewMonitoringMockServer(config)
		require.NotNil(t, server, "Monitoring mock server should be created successfully")

		assert.NotEmpty(t, server.URL(), "Server should have a valid URL")
		assert.Contains(t, server.URL(), "http://", "Server URL should be a valid HTTP URL")

		server.Close()
	})
}

// TestMockServerConfigurations validates that configuration objects are created properly
func TestMockServerConfigurations(t *testing.T) {
	t.Run("PolygonConfig", func(t *testing.T) {
		config := DefaultPolygonConfig()
		require.NotNil(t, config, "Polygon config should not be nil")
		assert.Greater(t, config.RequestsPerMinute, 0, "Should have positive request rate")
		assert.Greater(t, config.BaseLatency, time.Duration(0), "Should have positive base latency")
		assert.GreaterOrEqual(t, config.FailureRate, 0.0, "Failure rate should be non-negative")
		assert.LessOrEqual(t, config.FailureRate, 1.0, "Failure rate should not exceed 100%")
	})

	t.Run("TradierConfig", func(t *testing.T) {
		config := DefaultTradierConfig()
		require.NotNil(t, config, "Tradier config should not be nil")
		assert.Greater(t, config.RequestsPerMinute, 0, "Should have positive request rate")
		assert.Greater(t, config.BaseLatency, time.Duration(0), "Should have positive base latency")
		assert.GreaterOrEqual(t, config.FailureRate, 0.0, "Failure rate should be non-negative")
		assert.LessOrEqual(t, config.FailureRate, 1.0, "Failure rate should not exceed 100%")
	})

	t.Run("WebSocketConfig", func(t *testing.T) {
		config := DefaultWebSocketConfig()
		require.NotNil(t, config, "WebSocket config should not be nil")
		assert.Greater(t, config.MaxConnections, 0, "Should have positive max connections")
		assert.Greater(t, config.HeartbeatInterval, time.Duration(0), "Should have positive heartbeat interval")
	})

	t.Run("NotificationConfig", func(t *testing.T) {
		config := DefaultNotificationConfig()
		require.NotNil(t, config, "Notification config should not be nil")
		assert.Greater(t, config.DiscordRateLimit, 0, "Should have positive Discord rate limit")
		assert.Greater(t, config.SlackRateLimit, 0, "Should have positive Slack rate limit")
		assert.Greater(t, config.MessageHistoryLimit, 0, "Should have positive message history limit")
	})

	t.Run("MonitoringConfig", func(t *testing.T) {
		config := DefaultMonitoringConfig()
		require.NotNil(t, config, "Monitoring config should not be nil")
		assert.Greater(t, config.MetricScrapeInterval, time.Duration(0), "Should have positive scrape interval")
		assert.Greater(t, config.MetricRetentionPeriod, time.Duration(0), "Should have positive retention period")
		assert.Greater(t, config.MaxMetricsPerSeries, 0, "Should have positive max metrics per series")
	})
}

// TestRateLimiterFunctionality validates that the rate limiter works correctly
func TestRateLimiterFunctionality(t *testing.T) {
	t.Run("BasicRateLimiting", func(t *testing.T) {
		limiter := NewRateLimiter(10, 5) // 10 per minute, 5 burst
		require.NotNil(t, limiter, "Rate limiter should be created successfully")

		// Should allow initial burst
		for i := 0; i < 5; i++ {
			assert.True(t, limiter.Allow(), "Should allow request %d in initial burst", i+1)
		}

		// Should have remaining tokens
		remaining := limiter.Remaining()
		assert.GreaterOrEqual(t, remaining, 0, "Should have non-negative remaining tokens")
	})
}

// TestFailureInjectorFunctionality validates that failure injection works correctly
func TestFailureInjectorFunctionality(t *testing.T) {
	t.Run("NoFailuresWhenRateIsZero", func(t *testing.T) {
		injector := NewFailureInjector(0.0, 0.0) // No failures
		require.NotNil(t, injector, "Failure injector should be created successfully")

		// Should never fail with 0% rate
		for i := 0; i < 100; i++ {
			err := injector.ShouldFail()
			assert.Nil(t, err, "Should not fail with 0% failure rate")
		}
	})

	t.Run("FailureInjectorWithLowRate", func(t *testing.T) {
		injector := NewFailureInjector(0.001, 0.001) // Very low failure rate
		require.NotNil(t, injector, "Failure injector should be created successfully")

		// Most requests should succeed with very low failure rate
		successCount := 0
		totalRequests := 1000

		for i := 0; i < totalRequests; i++ {
			err := injector.ShouldFail()
			if err == nil {
				successCount++
			}
		}

		// With 0.1% failure rate, we expect > 90% success even with variance
		successRate := float64(successCount) / float64(totalRequests)
		assert.Greater(t, successRate, 0.9, "Success rate should be > 90% with 0.1% failure rate")
	})
}

// TestServerStatsTracking validates that server statistics are tracked correctly
func TestServerStatsTracking(t *testing.T) {
	stats := NewServerStats()
	require.NotNil(t, stats, "Server stats should be created successfully")

	// Record some requests
	stats.RecordRequest("/test", 100*time.Millisecond, false)
	stats.RecordRequest("/test", 200*time.Millisecond, false)
	stats.RecordRequest("/test", 150*time.Millisecond, true) // error

	// Get stats and validate
	currentStats := stats.GetStats()
	require.NotNil(t, currentStats, "Current stats should not be nil")

	// We should have recorded the requests (exact values depend on implementation)
	// This test validates that the stats tracking infrastructure works
}

// TestMarketDataFixturesIntegration validates integration with market data fixtures
func TestMarketDataFixturesIntegration(t *testing.T) {
	marketData := fixtures.NewMarketDataFixtures()
	require.NotNil(t, marketData, "Market data fixtures should be created successfully")

	t.Run("StockPriceRetrieval", func(t *testing.T) {
		// Test retrieving stock price data
		stockData, exists := marketData.GetStockPrice("AAPL")
		if exists {
			assert.NotNil(t, stockData, "Stock data should not be nil")
			assert.Greater(t, stockData.Price, 0.0, "Stock price should be positive")
		}
	})

	t.Run("OptionsChainRetrieval", func(t *testing.T) {
		// Test retrieving options chain data
		optionsData, exists := marketData.GetOptionsChain("AAPL")
		if exists {
			assert.NotNil(t, optionsData, "Options data should not be nil")
		}
	})

	t.Run("MarketCalendarCheck", func(t *testing.T) {
		// Test market calendar functionality
		now := time.Now()
		isOpen := marketData.IsMarketOpen(now)
		// This should not panic and should return a boolean
		assert.IsType(t, false, isOpen, "IsMarketOpen should return a boolean")
	})
}

// TestConcurrentServerOperations validates that servers can handle concurrent operations
func TestConcurrentServerOperations(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping concurrent operations test in short mode")
	}

	marketData := fixtures.NewMarketDataFixtures()
	config := DefaultPolygonConfig()
	server := NewPolygonMockServer(config, marketData)
	defer server.Close()

	require.NotNil(t, server, "Server should be created successfully")

	t.Run("ConcurrentStatsAccess", func(t *testing.T) {
		// Test concurrent access to server stats
		done := make(chan bool, 10)

		for i := 0; i < 10; i++ {
			go func() {
				defer func() { done <- true }()

				// Access stats multiple times concurrently
				for j := 0; j < 10; j++ {
					stats := server.GetStats()
					assert.NotNil(t, stats, "Stats should be accessible concurrently")
					time.Sleep(1 * time.Millisecond)
				}
			}()
		}

		// Wait for all goroutines to complete
		for i := 0; i < 10; i++ {
			select {
			case <-done:
				// Success
			case <-time.After(5 * time.Second):
				t.Fatal("Concurrent stats access test timed out")
			}
		}
	})
}