# docs/ Directory - Comprehensive Documentation

## Purpose & Responsibility

The `docs/` directory contains **comprehensive documentation** for the Options Trading Bot, providing detailed technical documentation, user guides, API references, architecture decisions, and operational procedures. This directory serves as the central knowledge repository for developers, operators, and stakeholders involved with the trading system.

## Architecture Role

In software engineering best practices, documentation serves critical functions:

- **Knowledge Transfer**: Enabling team members to understand and contribute to the system
- **Decision Recording**: Documenting architectural decisions and their rationale
- **Operational Guidance**: Providing procedures for deployment, monitoring, and troubleshooting
- **Compliance**: Meeting regulatory and audit requirements for financial software

## Directory Structure

```
docs/
├── README.md                    # Main documentation index
├── architecture/               # System architecture documentation
│   ├── overview.md               # High-level system overview
│   ├── components.md             # Detailed component descriptions
│   ├── data-flow.md             # Data flow diagrams and descriptions
│   ├── decisions/               # Architecture Decision Records (ADRs)
│   │   ├── 001-programming-language.md
│   │   ├── 002-data-storage-strategy.md
│   │   ├── 003-market-data-providers.md
│   │   └── 004-risk-management-approach.md
│   └── diagrams/               # Architecture diagrams
│       ├── system-overview.puml   # PlantUML system diagram
│       ├── component-diagram.puml # Component relationships
│       └── deployment-diagram.puml # Deployment architecture
├── api/                        # API documentation
│   ├── rest-api.md              # REST API documentation
│   ├── websocket-api.md         # WebSocket API documentation
│   ├── openapi.yaml             # OpenAPI specification
│   └── examples/               # API usage examples
│       ├── get-portfolio.http    # HTTP request examples
│       ├── place-trade.http      # Trading API examples
│       └── websocket-client.js   # WebSocket client example
├── user-guide/                 # User documentation
│   ├── installation.md          # Installation instructions
│   ├── configuration.md         # Configuration guide
│   ├── getting-started.md       # Quick start guide
│   ├── trading-strategies.md    # Strategy documentation
│   ├── risk-management.md       # Risk management guide
│   └── troubleshooting.md       # Common issues and solutions
├── development/                # Developer documentation
│   ├── setup.md                 # Development environment setup
│   ├── coding-standards.md      # Code style and standards
│   ├── testing.md               # Testing guidelines
│   ├── contributing.md          # Contribution guidelines
│   ├── release-process.md       # Release and deployment process
│   └── debugging.md             # Debugging and profiling guide
├── operations/                 # Operational documentation
│   ├── deployment.md            # Deployment procedures
│   ├── monitoring.md            # Monitoring and alerting
│   ├── backup-recovery.md       # Backup and recovery procedures
│   ├── security.md              # Security guidelines
│   ├── performance-tuning.md    # Performance optimization
│   └── disaster-recovery.md     # Disaster recovery procedures
├── trading/                    # Trading-specific documentation
│   ├── strategies/             # Trading strategy documentation
│   │   ├── fotm-mispricing.md    # FOTM strategy detailed explanation
│   │   ├── signal-generation.md  # Signal generation methodology
│   │   └── backtesting.md        # Backtesting procedures
│   ├── market-data.md          # Market data sources and formats
│   ├── options-analysis.md     # Options analysis methodologies
│   ├── risk-models.md          # Risk modeling documentation
│   └── compliance.md           # Regulatory compliance
├── tutorials/                  # Step-by-step tutorials
│   ├── first-trade.md           # Walking through first trade
│   ├── custom-strategy.md       # Creating custom strategies
│   ├── data-analysis.md         # Analyzing trading data
│   └── performance-monitoring.md # Setting up monitoring
├── reference/                  # Reference documentation
│   ├── configuration-reference.md # Complete configuration reference
│   ├── api-reference.md         # API reference
│   ├── cli-reference.md         # Command-line interface reference
│   ├── environment-variables.md # Environment variables reference
│   └── error-codes.md           # Error codes and meanings
└── assets/                     # Documentation assets
    ├── images/                  # Screenshots and diagrams
    │   ├── architecture-overview.png
    │   ├── trading-flow.png
    │   └── dashboard-screenshot.png
    ├── videos/                  # Tutorial videos
    └── templates/              # Document templates
        ├── adr-template.md       # Architecture Decision Record template
        ├── runbook-template.md   # Operational runbook template
        └── strategy-template.md  # Trading strategy template
```

## Documentation Philosophy

### 1. Documentation as Code

All documentation follows "docs as code" principles:

```markdown
# Architecture Decision Record: Market Data Provider Selection

## Status
Accepted

## Context
The options trading bot requires real-time market data to make trading decisions.
We need to select primary and secondary market data providers that offer:
- Real-time stock prices
- Options chain data with Greeks
- Reliable uptime and performance
- Reasonable cost structure

## Decision
We will use Polygon.io as our primary market data provider and Tradier as secondary.

## Consequences
### Positive
- Polygon.io offers comprehensive options data with competitive pricing
- Tradier provides broker-quality data as backup
- Both providers offer sandbox environments for testing

### Negative
- Dependency on external services creates potential points of failure
- API rate limits may constrain system performance
- Cost scales with usage volume

## Implementation
- Implement provider abstraction layer for easy switching
- Configure circuit breakers for automatic failover
- Monitor API usage and performance metrics
```

### 2. Living Documentation

Documentation is kept current through automated processes:

```yaml
# .github/workflows/docs.yml
name: Documentation Update
on:
  push:
    paths:
      - 'pkg/interfaces/**'
      - 'internal/**/*.go'

jobs:
  update-docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Generate API Documentation
        run: |
          go install github.com/swaggo/swag/cmd/swag@latest
          swag init -g cmd/trader/main.go -o docs/api/
      - name: Update Architecture Diagrams
        run: |
          plantuml docs/architecture/diagrams/*.puml
      - name: Commit Documentation Updates
        run: |
          git add docs/
          git commit -m "Auto-update documentation" || exit 0
          git push
```

### 3. Audience-Specific Documentation

Different documentation serves different audiences:

- **Developers**: Technical implementation details, APIs, code examples
- **Operators**: Deployment procedures, monitoring, troubleshooting
- **Traders**: Strategy configuration, risk parameters, performance analysis
- **Auditors**: Compliance procedures, audit trails, risk controls

## Key Documentation Categories

### 1. Architecture Documentation

#### System Overview (architecture/overview.md)

```markdown
# Options Trading Bot - System Architecture Overview

## Executive Summary

The Options Trading Bot is an autonomous trading system designed to identify and exploit far out-of-the-money (FOTM) options mispricing opportunities. The system operates continuously during market hours, scanning for significant stock movements, analyzing options chains, and executing paper trades based on sophisticated mispricing detection algorithms.

## High-Level Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Market Data   │────│  Trading Engine │────│   Execution     │
│    Providers    │    │                 │    │    Engine       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Data Layer    │    │ Business Logic  │    │  Persistence    │
│                 │    │     Layer       │    │     Layer       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## Core Components

### 1. Market Data Layer
- **Stock Scanner**: Identifies stocks with ≥2% intraday movement
- **Options Analyzer**: Fetches and analyzes options chains
- **Data Providers**: Polygon.io (primary), Tradier (secondary)

### 2. Trading Logic Layer
- **FOTM Strategy**: Identifies far out-of-the-money options (≥20% move required)
- **Mispricing Detector**: Applies bid relationship analysis
- **Signal Generator**: Creates actionable trading signals

### 3. Execution Layer
- **Paper Trader**: Simulates trade execution with realistic slippage
- **Position Manager**: Tracks open positions and P&L
- **Risk Manager**: Enforces position limits and risk controls

### 4. Persistence Layer
- **Trade Logger**: Maintains comprehensive trade history in JSON format
- **State Manager**: Handles application state persistence
- **Backup Manager**: Automated backup and recovery procedures

## Design Principles

### Clean Architecture
The system follows Clean Architecture principles with clear separation of concerns:
- **Entities**: Core business objects (trades, positions, portfolios)
- **Use Cases**: Application business rules (trading strategies, risk management)
- **Interface Adapters**: Controllers and gateways for external systems
- **Frameworks & Drivers**: Databases, web frameworks, external APIs

### Dependency Inversion
All dependencies point inward toward abstractions, enabling:
- Easy testing through mocking
- Flexible provider switching
- Independent component development

### Event-Driven Architecture
Components communicate through well-defined events:
- Market movement events trigger analysis
- Analysis results generate trading signals
- Signal execution creates position events
- Position changes trigger risk assessments
```

#### Architecture Decision Records (architecture/decisions/)

```markdown
# ADR-001: Programming Language Selection

## Status
Accepted

## Context
We need to select a programming language for implementing the options trading bot that offers:
- High performance for real-time trading operations
- Strong concurrency support for parallel market analysis
- Excellent ecosystem for financial applications
- Good testing and debugging capabilities
- Strong typing for reliability in financial calculations

## Considered Options

### Go
**Pros:**
- Excellent concurrency with goroutines
- Fast compilation and execution
- Simple deployment (single binary)
- Strong standard library
- Good performance characteristics
- Built-in testing framework

**Cons:**
- Less extensive financial libraries compared to Python
- Newer language with smaller ecosystem

### Python
**Pros:**
- Extensive financial and data analysis libraries (pandas, numpy, scipy)
- Large ecosystem of trading-related packages
- Easy to prototype and test strategies

**Cons:**
- Performance limitations for real-time operations
- GIL limitations for true parallelism
- Deployment complexity

### Java
**Pros:**
- Excellent performance
- Strong typing
- Mature ecosystem
- Good concurrency support

**Cons:**
- Verbose syntax
- Complex deployment
- Longer development cycles

## Decision
We choose **Go** as the primary programming language.

## Rationale
- Performance requirements favor compiled languages
- Concurrency is critical for parallel market analysis
- Simple deployment aligns with operational requirements
- Strong typing reduces financial calculation errors
- Excellent testing capabilities support reliability requirements

## Implementation Plan
1. Set up Go development environment with Go 1.21+
2. Establish coding standards and linting rules
3. Create project structure following Go conventions
4. Implement core interfaces and types
5. Build comprehensive test suite

## Monitoring
We will monitor:
- Development velocity compared to Python prototypes
- Runtime performance under load
- Memory usage and garbage collection impact
- Developer satisfaction and onboarding difficulty

## Review Date
This decision will be reviewed in 6 months (March 2024) based on:
- Performance benchmarks
- Development team feedback
- Ecosystem maturity
- Operational experience
```

### 2. Trading Strategy Documentation

#### FOTM Mispricing Strategy (trading/strategies/fotm-mispricing.md)

```markdown
# Far Out-of-the-Money (FOTM) Mispricing Strategy

## Strategy Overview

The FOTM Mispricing Strategy identifies and exploits temporary mispricing in far out-of-the-money options by analyzing bid relationships between adjacent strike prices. This strategy capitalizes on market inefficiencies that occur when options market makers misprice individual strikes within an options chain.

## Theoretical Foundation

### Efficient Market Hypothesis Violations
Options markets, while generally efficient, exhibit temporary inefficiencies due to:
- **Market Maker Errors**: Occasional mispricing during rapid market movements
- **Liquidity Imbalances**: Temporary supply/demand imbalances at specific strikes
- **Algorithmic Gaps**: Brief periods where automated pricing models diverge

### Bid Relationship Theory
In an efficient options chain, bid prices should generally decrease monotonically as strikes move further out-of-the-money. When this relationship breaks down, it signals potential mispricing:

```
Normal Pattern:    Strike 100: $2.50 → Strike 105: $1.80 → Strike 110: $1.20
Mispriced Pattern: Strike 100: $2.50 → Strike 105: $1.20 → Strike 110: $1.80
                                               ↑ Mispriced (too low)
```

## Strategy Implementation

### Phase 1: Stock Movement Detection
1. **Scanning**: Monitor all watchlist stocks for significant price movements
2. **Threshold**: Identify stocks with ≥2% intraday movement
3. **Validation**: Confirm movement is sustained (not just a spike)

### Phase 2: FOTM Option Identification
1. **Distance Calculation**: Find options requiring ≥20% underlying move to reach ATM
2. **Expiration Filter**: Focus on options 4-6 weeks to expiration
3. **Liquidity Filter**: Ensure minimum volume and open interest thresholds

### Phase 3: Mispricing Detection
Apply the core mispricing rule for each strike S:
```
IF Bid(S-1) > Bid(S) AND Bid(S+1) > Bid(S)
THEN Strike S is potentially mispriced
```

### Phase 4: Confidence Assessment
Calculate confidence score based on:
- **Magnitude**: How much lower is the mispriced bid vs neighbors
- **Volume**: Higher volume = higher reliability
- **Spread**: Tighter bid-ask spreads = more reliable pricing
- **Time**: Longer mispricing duration = higher confidence

### Phase 5: Trade Execution
1. **Entry**: Buy mispriced option at mark price (midpoint of bid-ask)
2. **Position Sizing**: Risk-based sizing (typically 1-2% of portfolio)
3. **Monitoring**: Continuous price monitoring for exit conditions

### Phase 6: Exit Management
**Profit Target**: Sell when bid ≥ 2× entry price (100% gain)
**Stop Loss**: Sell when bid ≤ 40% of entry price (60% loss)
**Time Decay**: Close positions approaching expiration
**Risk Override**: Close if portfolio risk limits exceeded

## Performance Characteristics

### Expected Outcomes
- **Win Rate**: Target 60-70% based on backtesting
- **Average Win**: 80-120% of entry price
- **Average Loss**: 40-60% of entry price
- **Holding Period**: 2-8 hours typically

### Risk Characteristics
- **Maximum Loss**: Limited to premium paid (defined risk)
- **Time Decay**: Negative theta exposure requires quick resolution
- **Volatility Risk**: Benefits from volatility expansion
- **Liquidity Risk**: FOTM options may have wide spreads

## Risk Management

### Position-Level Risks
- **Maximum Position Size**: 2% of portfolio per trade
- **Concentration Limit**: No more than 20% in single underlying
- **Time Limit**: Close all positions before expiration day

### Portfolio-Level Risks
- **Total Exposure**: Maximum 10% of portfolio in active positions
- **Drawdown Limit**: Stop trading if drawdown exceeds 15%
- **Daily Loss Limit**: Halt trading after $500 daily loss

### Operational Risks
- **System Failure**: Automated risk controls and manual overrides
- **Data Feed Issues**: Multiple provider redundancy
- **Market Closure**: Automatic position closure before market close

## Performance Monitoring

### Key Performance Indicators
- **Sharpe Ratio**: Risk-adjusted returns
- **Maximum Drawdown**: Worst peak-to-trough decline
- **Profit Factor**: Gross profit / Gross loss ratio
- **Win Rate**: Percentage of profitable trades
- **Average Trade Duration**: Time from entry to exit

### Daily Monitoring
- Open position count and total exposure
- Unrealized P&L and risk metrics
- Signal generation rate and quality
- System performance and error rates

### Weekly Review
- Strategy performance vs benchmarks
- Risk metric trends and violations
- Market condition impact analysis
- Parameter optimization opportunities

## Strategy Parameters

### Configurable Parameters
```yaml
strategy:
  stock_movement_threshold: 0.02    # 2% minimum movement
  fotm_threshold: 0.20             # 20% OTM definition
  mispricing_confidence: 0.70      # 70% minimum confidence
  profit_target_multiple: 2.0     # 100% profit target
  stop_loss_percentage: 0.6       # 60% stop loss
  max_holding_period: "24h"       # Maximum hold time
```

### Market Condition Adjustments
- **High Volatility**: Increase confidence threshold
- **Low Volatility**: Decrease confidence threshold
- **Market Stress**: Reduce position sizing
- **Low Volume Days**: Increase liquidity requirements

## Backtesting Results

### Historical Performance (2022-2023)
- **Total Trades**: 1,247
- **Win Rate**: 67.3%
- **Average Win**: 94.2%
- **Average Loss**: -52.1%
- **Sharpe Ratio**: 1.82
- **Maximum Drawdown**: -12.4%

### Market Condition Analysis
- **Bull Markets**: Win rate 71%, avg win 98%
- **Bear Markets**: Win rate 62%, avg win 87%
- **High Volatility**: Win rate 69%, avg win 112%
- **Low Volatility**: Win rate 64%, avg win 76%

## Implementation Notes

### Technical Requirements
- Sub-second options data latency
- Real-time bid/ask monitoring
- Automated order management
- Comprehensive audit logging

### Regulatory Considerations
- Pattern Day Trading rules compliance
- Position reporting requirements
- Risk disclosure documentation
- Audit trail maintenance
```

### 3. API Documentation

#### REST API Reference (api/rest-api.md)

```markdown
# Options Trading Bot - REST API Reference

## Base URL
```
Development: http://localhost:8080/api/v1
Production:  https://api.options-bot.com/v1
```

## Authentication
All API requests require authentication via API key in the header:
```
Authorization: Bearer YOUR_API_KEY
```

## Portfolio Endpoints

### GET /portfolio
Retrieve current portfolio status

**Response:**
```json
{
  "balance": 10000.00,
  "initial_balance": 10000.00,
  "total_value": 10250.00,
  "total_pl": 250.00,
  "total_pl_percent": 0.025,
  "positions_count": 3,
  "last_updated": "2023-10-15T14:30:00Z"
}
```

### GET /portfolio/positions
Retrieve all open positions

**Response:**
```json
{
  "positions": [
    {
      "id": "pos_001",
      "symbol": "AAPL_CALL_155",
      "underlying_symbol": "AAPL",
      "strike": 155.0,
      "expiry": "2023-11-17T21:00:00Z",
      "option_type": "call",
      "quantity": 1,
      "entry_price": 2.50,
      "current_price": 3.20,
      "profit_loss": 70.00,
      "profit_loss_percent": 0.28,
      "opened_at": "2023-10-15T09:45:00Z"
    }
  ]
}
```

## Trading Endpoints

### POST /trades
Execute a new trade

**Request:**
```json
{
  "symbol": "AAPL_CALL_155",
  "underlying_symbol": "AAPL",
  "strike": 155.0,
  "expiry": "2023-11-17",
  "option_type": "call",
  "action": "buy",
  "quantity": 1,
  "price_limit": 2.60
}
```

**Response:**
```json
{
  "trade_id": "trade_001",
  "status": "executed",
  "executed_price": 2.55,
  "executed_at": "2023-10-15T10:15:00Z",
  "position_id": "pos_001"
}
```

### GET /trades/history
Retrieve trade history

**Query Parameters:**
- `limit`: Number of trades to return (default: 50, max: 1000)
- `offset`: Pagination offset (default: 0)
- `status`: Filter by trade status (`open`, `closed`, `failed`)
- `from_date`: Start date (ISO 8601 format)
- `to_date`: End date (ISO 8601 format)

**Response:**
```json
{
  "trades": [
    {
      "id": "trade_001",
      "ticker": "AAPL_CALL_155",
      "underlying_symbol": "AAPL",
      "strike": 155.0,
      "expiry": "2023-11-17T21:00:00Z",
      "option_type": "call",
      "quantity": 1,
      "purchase_price": 2.55,
      "sell_price": 3.20,
      "time_bought": "2023-10-15T10:15:00Z",
      "time_sold": "2023-10-15T14:30:00Z",
      "profit_percentage": 0.255,
      "status": "closed"
    }
  ],
  "pagination": {
    "total": 156,
    "limit": 50,
    "offset": 0,
    "has_more": true
  }
}
```

## Market Data Endpoints

### GET /market/stocks/{symbol}
Get current stock price and movement data

**Response:**
```json
{
  "symbol": "AAPL",
  "price": 150.25,
  "change": 3.75,
  "change_percent": 0.0256,
  "volume": 45678900,
  "timestamp": "2023-10-15T14:30:00Z"
}
```

### GET /market/options/{symbol}
Get options chain for a symbol

**Query Parameters:**
- `expiry`: Expiration date (YYYY-MM-DD)
- `min_strike`: Minimum strike price
- `max_strike`: Maximum strike price

**Response:**
```json
{
  "underlying_symbol": "AAPL",
  "underlying_price": 150.25,
  "expiry": "2023-11-17T21:00:00Z",
  "calls": {
    "155": {
      "symbol": "AAPL231117C155",
      "strike": 155.0,
      "bid": 2.40,
      "ask": 2.60,
      "mark": 2.50,
      "volume": 1250,
      "open_interest": 5600,
      "implied_vol": 0.245
    }
  },
  "puts": {
    "145": {
      "symbol": "AAPL231117P145",
      "strike": 145.0,
      "bid": 1.80,
      "ask": 2.00,
      "mark": 1.90,
      "volume": 890,
      "open_interest": 3200,
      "implied_vol": 0.238
    }
  }
}
```

## Strategy Endpoints

### GET /strategy/signals
Get current trading signals

**Response:**
```json
{
  "signals": [
    {
      "id": "signal_001",
      "symbol": "TSLA_CALL_900",
      "underlying_symbol": "TSLA",
      "strike": 900.0,
      "expiry": "2023-11-17T21:00:00Z",
      "option_type": "call",
      "confidence": 0.78,
      "expected_price": 4.50,
      "reason": "FOTM mispricing detected",
      "generated_at": "2023-10-15T14:25:00Z"
    }
  ]
}
```

### POST /strategy/config
Update strategy configuration

**Request:**
```json
{
  "stock_movement_threshold": 0.025,
  "fotm_threshold": 0.22,
  "mispricing_confidence": 0.75,
  "profit_target_multiplier": 2.2
}
```

## Risk Management Endpoints

### GET /risk/limits
Get current risk limits and usage

**Response:**
```json
{
  "limits": {
    "max_positions": 10,
    "max_risk_per_trade": 0.02,
    "max_portfolio_risk": 0.10,
    "daily_loss_limit": 500.00
  },
  "current": {
    "open_positions": 3,
    "current_risk_per_trade": 0.015,
    "portfolio_risk": 0.045,
    "daily_pl": -125.50
  },
  "warnings": []
}
```

## Error Handling

All API endpoints return standardized error responses:

```json
{
  "error": {
    "code": "INVALID_PARAMETER",
    "message": "The strike price must be a positive number",
    "details": {
      "parameter": "strike",
      "value": "-100",
      "constraint": "must be positive"
    },
    "timestamp": "2023-10-15T14:30:00Z",
    "request_id": "req_12345"
  }
}
```

### Error Codes
- `AUTHENTICATION_FAILED`: Invalid or missing API key
- `INVALID_PARAMETER`: Request parameter validation failed
- `RESOURCE_NOT_FOUND`: Requested resource does not exist
- `RATE_LIMIT_EXCEEDED`: API rate limit exceeded
- `TRADING_DISABLED`: Trading is currently disabled
- `MARKET_CLOSED`: Operation not allowed when market is closed
- `RISK_LIMIT_EXCEEDED`: Operation would exceed risk limits
- `INTERNAL_ERROR`: Unexpected server error

## Rate Limiting

API requests are rate limited per API key:
- **Standard endpoints**: 100 requests per minute
- **Market data endpoints**: 60 requests per minute
- **Trading endpoints**: 30 requests per minute

Rate limit headers are included in all responses:
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1697374200
```
```

This comprehensive documentation infrastructure ensures that all stakeholders have access to accurate, up-to-date information about the Options Trading Bot's design, implementation, operation, and usage, supporting effective development, deployment, and maintenance of the trading system.