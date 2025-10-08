# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is an **autonomous options trading bot** designed to identify mispriced far out-of-the-money (FOTM) options and execute paper trades. The system:

- Scans equity markets for stocks with ≥2% intraday movement
- Analyzes options chains 4-6 weeks out for mispricing opportunities
- Executes paper trades automatically with profit targets and stop-losses
- Maintains a JSON trade log with all trades and portfolio statistics

## Architecture

The project is designed as a **real-time autonomous trading assistant** with the following layers:

- **Data Layer**: Market data ingestion (equity prices, options chains, market calendars)
- **Logic Layer**: Core trading engine with mispricing detection rules
- **Storage**: Local JSON file-based trade logging system
- **Execution Layer**: Paper trading simulation with position management

## Tech Stack

- **Language**: Go (with goroutines for concurrent processing)
- **Data Format**: JSON for trade logs and configuration
- **Architecture Principles**: DRY and Separation of Concerns
- **Future Infrastructure**: AWS EC2 deployment with S3 log storage

## Development Philosophy

This project follows **Test-Driven Development (TDD)** as a core development principle. Every feature must be implemented following the Red-Green-Refactor cycle:

### TDD Methodology
1. **RED**: Write a failing test that defines the desired behavior
2. **GREEN**: Write the minimum code to make the test pass
3. **REFACTOR**: Improve code quality while keeping tests green

### Why TDD for Trading Systems

Financial trading systems demand exceptional reliability and precision because:
- **Financial Accuracy**: Mathematical errors can result in significant financial losses
- **Risk Management**: Risk controls must be bulletproof and thoroughly tested
- **Real-time Performance**: Systems must respond predictably under market pressure
- **Regulatory Compliance**: Financial software requires comprehensive audit trails
- **Edge Case Handling**: Market anomalies and failure scenarios must be anticipated

### Testing Requirements

#### Coverage Standards
- **Unit Tests**: ≥90% coverage for all business logic and financial calculations
- **Integration Tests**: ≥80% coverage for external service integrations
- **End-to-End Tests**: Complete trading workflow validation from signal to execution
- **Performance Tests**: Sub-second response time validation under load

#### Test Categories (in order of implementation priority)
1. **Testing Infrastructure**: Test frameworks, mocks, utilities, and CI/CD integration
2. **Domain Model Tests**: Core business logic, financial calculations, and risk algorithms
3. **Integration Tests**: Market data providers, storage systems, and API endpoints
4. **System Tests**: Complete trading scenarios, error recovery, and performance validation

#### Quality Gates
- All tests must pass before any code can be merged
- No critical security vulnerabilities allowed
- Performance benchmarks must meet sub-second requirements
- All API endpoints must have comprehensive test coverage

### Financial System Testing Standards

Given the financial nature of this system, testing must cover:
- **Precision Testing**: All monetary calculations validated to the penny
- **Risk Scenario Testing**: Edge cases, market crashes, and system failures
- **Timing Testing**: Race conditions, concurrent operations, and real-time constraints
- **Data Integrity Testing**: Trade logging, portfolio consistency, and audit trail completeness
- **Regulatory Testing**: Compliance with trading regulations and reporting requirements

**Note**: No production deployment should occur without complete test suite validation. All trading logic must be proven correct through comprehensive testing before handling real market data.

## Key Trading Logic

### FOTM Definition
Strike price requires ≥20% move in underlying equity to reach at-the-money.

### Mispricing Detection Rules
For a given strike S, option is mispriced if:
- Bid(S-1) > Bid(S) AND Bid(S+1) > Bid(S)

### Trade Management
- **Entry**: Buy at mark price (midpoint of bid/ask)
- **Profit Target**: Sell when bid ≥ 2× purchase mark
- **Stop Loss**: Sell when bid ≤ 40% of purchase mark (-60% loss)

## Trade Log Structure

All trades are logged in JSON format with this structure:
```json
{
  "trades": {
    "trade1": {
      "ticker": "IONQ",
      "purchasePrice": 4,
      "sellPrice": 8,
      "timeBought": "2025-10-08T15:00:00Z",
      "timeSold": "2025-10-08T16:45:00Z",
      "profitPercentage": "100%"
    }
  },
  "totalProfit": {
    "totalProfits": 4,
    "totalLosses": 0,
    "initialInvestment": 100,
    "finalInvestment": 104
  },
  "totalTradesLeftOpen": {
    "trade3": {
      "ticker": "XYZ",
      "purchasePrice": 4,
      "sellPrice": null,
      "profitPercentage": null
    }
  }
}
```

## Development Status

This is a **greenfield project** - no source code exists yet. The codebase currently contains only:
- README.md with complete Product Requirements Document
- claude-swarm.yml for Claude Code swarm configuration

## Performance Requirements

- **Latency**: Trades should be detected and simulated within 1 second of data update
- **Reliability**: Must handle data feed lags gracefully without crashing
- **Autonomy**: Must run during trading hours without manual intervention

## MVP Scope

The MVP focuses on:
- Autonomous operation during trading hours
- Paper trading simulation only (no live broker integration)
- Real-time mispricing detection and trade execution
- Continuous JSON trade log updates

Out of scope for MVP:
- Multi-strategy support
- Live trading with broker APIs
- Advanced analytics or GUI components
- Multi-day position tracking across system restarts