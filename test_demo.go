// test_demo.go - Quick demo to show mock infrastructure working
package main

import (
	"fmt"
	"time"

	"github.com/options-bot/test/fixtures"
	"github.com/options-bot/test/mocks/server"
)

func testDemoV1() {
	fmt.Println("🚀 Options Trading Bot - Mock Infrastructure Demo")
	fmt.Println("====================================================")

	// Initialize market data
	marketData := fixtures.NewMarketDataFixtures()
	fmt.Println("✅ Market data fixtures initialized")

	// Start Polygon mock server
	polygonConfig := server.DefaultPolygonConfig()
	polygonServer := server.NewPolygonMockServer(polygonConfig, marketData)
	fmt.Printf("✅ Polygon mock server started at: %s\n", polygonServer.URL())

	// Start Tradier mock server
	tradierConfig := server.DefaultTradierConfig()
	tradierServer := server.NewTradierMockServer(tradierConfig, marketData)
	fmt.Printf("✅ Tradier mock server started at: %s\n", tradierServer.URL())

	// Start notification server
	notificationConfig := server.DefaultNotificationConfig()
	notificationServer := server.NewNotificationMockServer(notificationConfig)
	fmt.Printf("✅ Notification mock server started at: %s\n", notificationServer.URL())

	// Start monitoring server
	monitoringConfig := server.DefaultMonitoringConfig()
	monitoringServer := server.NewMonitoringMockServer(monitoringConfig)
	fmt.Printf("✅ Monitoring mock server started at: %s\n", monitoringServer.URL())

	fmt.Println("\n🎯 All mock servers are running successfully!")
	fmt.Println("⏰ Servers will run for 5 seconds to demonstrate functionality...")

	// Let servers run briefly to show they're working
	time.Sleep(5 * time.Second)

	// Get some stats
	fmt.Println("\n📊 Server Statistics:")

	polygonStats := polygonServer.GetStats()
	fmt.Printf("  Polygon Server: %v\n", polygonStats != nil)

	tradierAccount, exists := tradierServer.GetAccount("123456789")
	fmt.Printf("  Tradier Demo Account: $%.2f (exists: %v)\n", tradierAccount.AccountValue, exists)

	webhooks := notificationServer.GetWebhooks()
	fmt.Printf("  Notification Webhooks: %d configured\n", len(webhooks))

	// Clean shutdown
	fmt.Println("\n🔌 Shutting down servers...")
	polygonServer.Close()
	tradierServer.Close()
	notificationServer.Close()
	monitoringServer.Close()

	fmt.Println("✅ Demo completed successfully!")
	fmt.Println("\n🎉 Your test infrastructure is ready for TDD development!")
}
