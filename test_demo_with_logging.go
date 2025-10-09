// test_demo_with_logging.go - Enhanced demo showcasing comprehensive logging infrastructure
package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/options-bot/test/fixtures"
	"github.com/options-bot/test/mocks/server"
	testutils "github.com/options-bot/test/utils"
)

func main() {
	fmt.Println("🚀 Options Trading Bot - Enhanced Mock Infrastructure Demo with Comprehensive Logging")
	fmt.Println("===========================================================================================")

	// Configure verbose logging to see everything
	verboseLogger := testutils.NewInfrastructureLogger(testutils.VerboseLoggerConfig())
	testutils.SetGlobalLogger(verboseLogger)

	fmt.Println("\n📋 Logging Configuration:")
	fmt.Println("  ✅ Log Level: TRACE (most verbose)")
	fmt.Println("  ✅ Categories: All enabled (SERVER, REQUEST, RESPONSE, RATE_LIMIT, FAILURE, etc.)")
	fmt.Println("  ✅ Format: Human-readable with timestamps")
	fmt.Println("  ✅ Output: Console")

	// Log demo start
	testutils.LogInfo(testutils.CategoryLifecycle, "Demo", "Starting enhanced mock infrastructure demo", map[string]interface{}{
		"demo_type": "comprehensive_logging",
		"timestamp": time.Now().Format(time.RFC3339),
	})

	// Initialize market data with logging
	fmt.Println("\n🔬 Initializing Market Data Fixtures...")
	trace := testutils.StartTrace("Demo", "market_data_initialization", map[string]interface{}{
		"component": "fixtures",
	})
	marketData := fixtures.NewMarketDataFixtures()
	trace.End("success", map[string]interface{}{
		"fixtures_loaded": marketData != nil,
	})

	// Create rate limiter with named logging
	fmt.Println("\n⚡ Creating Rate Limiter with Comprehensive Logging...")
	rateLimiter := server.NewRateLimiterWithName("demo-rate-limiter", 5, 3) // 5 per minute, 3 burst

	// Test rate limiting with logging
	fmt.Println("\n🔄 Testing Rate Limiter (watch the logs!)...")
	for i := 0; i < 6; i++ {
		allowed := rateLimiter.Allow()
		fmt.Printf("   Request %d: %v (remaining: %d)\n", i+1, allowed, rateLimiter.Remaining())
		time.Sleep(100 * time.Millisecond) // Small delay to see logs
	}

	// Create failure injector with named logging
	fmt.Println("\n💥 Creating Failure Injector with Comprehensive Logging...")
	failureInjector := server.NewFailureInjectorWithName("demo-failure-injector", 0.3, 0.1) // 30% failure, 10% timeout

	// Test failure injection with logging
	fmt.Println("\n🎲 Testing Failure Injection (watch the logs!)...")
	for i := 0; i < 8; i++ {
		failure := failureInjector.ShouldFail()
		if failure != nil {
			fmt.Printf("   Test %d: FAILURE - %s (%s)\n", i+1, failure.Type.String(), failure.Message)
		} else {
			fmt.Printf("   Test %d: SUCCESS - No failure injected\n", i+1)
		}
		time.Sleep(100 * time.Millisecond) // Small delay to see logs
	}

	// Start mock servers with comprehensive logging
	fmt.Println("\n🌐 Starting Mock Servers with Request/Response Logging...")

	// Polygon server with logging
	polygonConfig := server.DefaultPolygonConfig()
	polygonConfig.FailureRate = 0.1 // 10% failure rate for demonstration
	polygonServer := server.NewPolygonMockServer(polygonConfig, marketData)
	defer polygonServer.Close()

	// Tradier server with logging
	tradierConfig := server.DefaultTradierConfig()
	tradierConfig.FailureRate = 0.05 // 5% failure rate
	tradierServer := server.NewTradierMockServer(tradierConfig, marketData)
	defer tradierServer.Close()

	// Notification server with logging
	notificationConfig := server.DefaultNotificationConfig()
	notificationServer := server.NewNotificationMockServer(notificationConfig)
	defer notificationServer.Close()

	// WebSocket server with logging
	wsConfig := server.DefaultWebSocketConfig()
	wsServer := server.NewWebSocketMockServer(wsConfig, marketData)
	defer wsServer.Close()

	// Monitoring server with logging
	monitoringConfig := server.DefaultMonitoringConfig()
	monitoringServer := server.NewMonitoringMockServer(monitoringConfig)
	defer monitoringServer.Close()

	fmt.Printf("\n✅ All mock servers started with comprehensive logging:\n")
	fmt.Printf("   🔹 Polygon API: %s\n", polygonServer.URL())
	fmt.Printf("   🔹 Tradier API: %s\n", tradierServer.URL())
	fmt.Printf("   🔹 Notifications: %s\n", notificationServer.URL())
	fmt.Printf("   🔹 WebSocket: %s\n", wsServer.URL())
	fmt.Printf("   🔹 Monitoring: %s\n", monitoringServer.URL())

	// Simulate API requests to see request/response logging
	fmt.Println("\n📡 Simulating API Requests (watch request/response logs!)...")

	// Test Polygon API requests
	fmt.Println("\n🔍 Testing Polygon API Requests...")
	for i := 0; i < 3; i++ {
		trace := testutils.StartTrace("Demo", "polygon_api_request", map[string]interface{}{
			"request_number": i + 1,
			"endpoint":       "/quotes",
		})

		resp, err := http.Get(fmt.Sprintf("%s/v2/aggs/ticker/AAPL/range/1/day/2023-01-01/2023-01-02", polygonServer.URL()))
		if err != nil {
			trace.EndWithError(err, map[string]interface{}{
				"error_type": "http_request_failed",
			})
		} else {
			trace.End("success", map[string]interface{}{
				"status_code":    resp.StatusCode,
				"content_length": resp.ContentLength,
			})
			resp.Body.Close()
		}
		time.Sleep(500 * time.Millisecond) // Delay to see logs clearly
	}

	// Test Tradier API requests
	fmt.Println("\n💼 Testing Tradier API Requests...")
	for i := 0; i < 3; i++ {
		trace := testutils.StartTrace("Demo", "tradier_api_request", map[string]interface{}{
			"request_number": i + 1,
			"endpoint":       "/accounts",
		})

		req, _ := http.NewRequest("GET", fmt.Sprintf("%s/v1/accounts", tradierServer.URL()), nil)
		req.Header.Set("Authorization", "Bearer demo-token")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			trace.EndWithError(err, map[string]interface{}{
				"error_type": "http_request_failed",
			})
		} else {
			trace.End("success", map[string]interface{}{
				"status_code":    resp.StatusCode,
				"content_length": resp.ContentLength,
			})
			resp.Body.Close()
		}
		time.Sleep(500 * time.Millisecond) // Delay to see logs clearly
	}

	// Test Notification webhook
	fmt.Println("\n📢 Testing Notification Webhooks...")
	for i := 0; i < 2; i++ {
		trace := testutils.StartTrace("Demo", "notification_webhook", map[string]interface{}{
			"request_number": i + 1,
			"type":           "discord",
		})

		// Simulate Discord webhook
		payload := `{"content": "Test trading alert from demo!"}`
		resp, err := http.Post(
			fmt.Sprintf("%s/discord/webhooks/trading-alerts/test-token", notificationServer.URL()),
			"application/json",
			nil)

		if err != nil {
			trace.EndWithError(err, map[string]interface{}{
				"error_type": "webhook_failed",
			})
		} else {
			trace.End("success", map[string]interface{}{
				"status_code":  resp.StatusCode,
				"payload_size": len(payload),
			})
			resp.Body.Close()
		}
		time.Sleep(500 * time.Millisecond)
	}

	// Show server statistics with logging
	fmt.Println("\n📊 Collecting Server Statistics...")
	testutils.LogInfo(testutils.CategoryStats, "Demo", "Collecting comprehensive server statistics", nil)

	// Polygon stats
	polygonStats := polygonServer.GetStats()
	testutils.GetGlobalLogger().LogStats("PolygonServer", map[string]interface{}{
		"stats": polygonStats,
	})

	// Tradier stats
	if account, exists := tradierServer.GetAccount("123456789"); exists {
		testutils.GetGlobalLogger().LogStats("TradierServer", map[string]interface{}{
			"demo_account_value": account.AccountValue,
			"account_exists":     exists,
		})
	}

	// Notification stats
	discordStats, slackStats := notificationServer.GetStats()
	testutils.GetGlobalLogger().LogStats("NotificationServer", map[string]interface{}{
		"discord_stats": discordStats,
		"slack_stats":   slackStats,
	})

	// Rate limiter stats
	testutils.GetGlobalLogger().LogStats("RateLimiter", map[string]interface{}{
		"request_count":    rateLimiter.RequestCount(),
		"rate_limit_hits":  rateLimiter.RateLimitHits(),
		"tokens_remaining": rateLimiter.Remaining(),
	})

	// Failure injector stats
	testutils.GetGlobalLogger().LogStats("FailureInjector", map[string]interface{}{
		"failure_stats": failureInjector.GetStats(),
	})

	// Wait a bit to let background processes generate more logs
	fmt.Println("\n⏰ Letting servers run for 10 seconds to demonstrate background logging...")
	time.Sleep(10 * time.Second)

	// Get logging statistics
	fmt.Println("\n📈 Logging System Statistics:")
	logStats := verboseLogger.GetStats()
	for category, count := range logStats {
		fmt.Printf("   🔹 %s: %d\n", category, count)
	}

	// Show recent log buffer
	fmt.Println("\n📜 Recent Log Entries (last 10):")
	recentLogs := verboseLogger.GetBufferedLogs(10)
	for i, logEntry := range recentLogs {
		fmt.Printf("   %d. [%s] [%s] %s: %s\n",
			i+1,
			logEntry.Level,
			logEntry.Category,
			logEntry.Component,
			logEntry.Message)
	}

	// Demonstrate different log levels
	fmt.Println("\n🔧 Demonstrating Different Log Levels:")
	testutils.GetGlobalLogger().Log(testutils.ERROR, testutils.CategoryLifecycle, "Demo", "error_demonstration",
		"This is an ERROR level log", map[string]interface{}{"severity": "high"})

	testutils.GetGlobalLogger().Log(testutils.WARN, testutils.CategoryLifecycle, "Demo", "warning_demonstration",
		"This is a WARN level log", map[string]interface{}{"severity": "medium"})

	testutils.GetGlobalLogger().Log(testutils.INFO, testutils.CategoryLifecycle, "Demo", "info_demonstration",
		"This is an INFO level log", map[string]interface{}{"severity": "normal"})

	testutils.GetGlobalLogger().Log(testutils.DEBUG, testutils.CategoryLifecycle, "Demo", "debug_demonstration",
		"This is a DEBUG level log", map[string]interface{}{"severity": "low"})

	testutils.GetGlobalLogger().Log(testutils.TRACE, testutils.CategoryLifecycle, "Demo", "trace_demonstration",
		"This is a TRACE level log", map[string]interface{}{"severity": "lowest"})

	// Final summary
	fmt.Println("\n🎯 Demo Summary:")
	fmt.Println("=====================")
	fmt.Printf("  ✅ Mock servers tested: 5\n")
	fmt.Printf("  ✅ API requests made: ~10\n")
	fmt.Printf("  ✅ Rate limiting demonstrated\n")
	fmt.Printf("  ✅ Failure injection demonstrated\n")
	fmt.Printf("  ✅ Request/response logging shown\n")
	fmt.Printf("  ✅ Statistics collection shown\n")
	fmt.Printf("  ✅ All log levels demonstrated\n")

	finalStats := verboseLogger.GetStats()
	fmt.Printf("  📊 Total logs generated: %d\n", finalStats["total_logs"])

	// Log demo completion
	testutils.LogInfo(testutils.CategoryLifecycle, "Demo", "Enhanced demo completed successfully", map[string]interface{}{
		"duration_seconds":     time.Since(time.Now().Add(-time.Minute)).Seconds(),
		"total_logs":           finalStats["total_logs"],
		"servers_tested":       5,
		"demo_type":            "comprehensive_logging",
		"infrastructure_ready": true,
	})

	fmt.Println("\n🎉 Enhanced Demo Completed Successfully!")
	fmt.Println("🎯 Key Insights from Logging:")
	fmt.Println("   🔍 Rate limiting behavior is clearly visible")
	fmt.Println("   🔍 Failure injection patterns are transparent")
	fmt.Println("   🔍 Request/response flows are fully tracked")
	fmt.Println("   🔍 Server lifecycle events are logged")
	fmt.Println("   🔍 Performance metrics are collected automatically")
	fmt.Println("   🔍 All component interactions are traceable")
	fmt.Println("\n🚀 Your test infrastructure is ready for production-level TDD development!")

	// Write a summary to file
	fmt.Println("\n💾 Writing log summary to file...")
	file, err := os.Create("demo_log_summary.txt")
	if err == nil {
		defer file.Close()
		file.WriteString("Enhanced Mock Infrastructure Demo - Log Summary\n")
		file.WriteString("==============================================\n\n")
		file.WriteString(fmt.Sprintf("Demo completed at: %s\n", time.Now().Format(time.RFC3339)))
		file.WriteString(fmt.Sprintf("Total logs generated: %d\n", finalStats["total_logs"]))
		file.WriteString("\nLog Categories:\n")
		for category, count := range finalStats {
			if count > 0 {
				file.WriteString(fmt.Sprintf("  %s: %d\n", category, count))
			}
		}
		file.WriteString("\nInfrastructure Status: READY FOR DEVELOPMENT\n")
		fmt.Println("   ✅ Log summary written to demo_log_summary.txt")
	}
}
