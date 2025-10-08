package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/options-bot/internal/app"
	"github.com/options-bot/internal/config"
)

func main() {
	// Create a context that can be cancelled
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize and start the trading application
	tradingApp, err := app.NewTradingApp(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize trading application: %v", err)
	}

	// Start the application in a goroutine
	appErrChan := make(chan error, 1)
	go func() {
		log.Println("Starting Options Trading Bot...")
		if err := tradingApp.Start(ctx); err != nil {
			appErrChan <- fmt.Errorf("trading application error: %w", err)
		}
	}()

	// Wait for shutdown signal or application error
	select {
	case sig := <-sigChan:
		log.Printf("Received signal: %v. Initiating graceful shutdown...", sig)
		cancel()
	case err := <-appErrChan:
		log.Printf("Application error: %v", err)
		cancel()
	}

	// Give the application time to shut down gracefully
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := tradingApp.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error during shutdown: %v", err)
	} else {
		log.Println("Options Trading Bot shut down successfully")
	}
}

// loadConfig loads the application configuration from various sources
func loadConfig() (*config.Config, error) {
	// Start with default configuration
	cfg := config.DefaultConfig()

	// TODO: Add configuration loading from:
	// 1. Configuration file (YAML/JSON)
	// 2. Environment variables
	// 3. Command line flags

	// For now, return the default configuration
	return cfg, nil
}