# test/fixtures/ Directory - Test Data Fixtures & Scenarios

## Purpose & Responsibility

The `test/fixtures/` directory contains **static test data files and realistic market scenarios** for comprehensive testing of the Options Trading Bot. This directory provides pre-defined, realistic datasets that can be used across multiple tests to ensure consistent and reproducible testing scenarios.

## Architecture Role

In the Clean Architecture testing strategy, `test/fixtures/` serves as the **Test Data Repository** that:

- **Provides Realistic Data**: Contains actual market data patterns and realistic financial scenarios
- **Ensures Consistency**: Standardized datasets across different test suites
- **Supports Regression Testing**: Fixed datasets that allow detection of behavioral changes
- **Enables Scenario Testing**: Pre-built complex scenarios for end-to-end testing
- **Facilitates Performance Testing**: Large datasets for load and performance testing

## Directory Structure (Planned)

```
test/fixtures/
├── fixtures_README.md        # This documentation file
├── market_data/              # Market data fixtures
│   ├── stock_prices.json        # Historical stock price data
│   ├── options_chains.json      # Real options chain snapshots
│   ├── significant_movements.json # Stock movements ≥2%
│   ├── intraday_data.json       # Intraday price movements
│   └── market_calendar.json     # Trading hours and holidays
├── trades/                   # Trading scenario fixtures
│   ├── successful_trades.json   # Profitable trade examples
│   ├── failed_trades.json       # Loss-making trade examples
│   ├── fotm_scenarios.json      # FOTM mispricing scenarios
│   ├── risk_scenarios.json      # Risk management test cases
│   └── portfolio_states.json    # Various portfolio states
├── configurations/           # Configuration fixtures
│   ├── test_config.yaml         # Standard test configuration
│   ├── risk_profiles.yaml       # Different risk configurations
│   ├── strategy_params.yaml     # Strategy parameter sets
│   └── market_conditions.yaml   # Various market condition setups
└── scenarios/               # Complete test scenarios
    ├── bull_market.json         # Bull market conditions
    ├── bear_market.json         # Bear market conditions
    ├── volatile_market.json     # High volatility scenarios
    ├── low_liquidity.json       # Low liquidity conditions
    └── market_crash.json        # Market crash simulation
```

## Fixture Categories

### 1. Market Data Fixtures (`market_data/`)

**Purpose**: Realistic market data for testing data ingestion, analysis, and strategy components.

#### Stock Price Data (`stock_prices.json`)
```json
{
  "description": "Historical stock price data for testing",
  "data_range": "2023-01-01 to 2023-12-31",
  "symbols": ["AAPL", "GOOGL", "MSFT", "TSLA", "NVDA"],
  "stocks": [
    {
      "symbol": "AAPL",
      "date": "2023-10-15",
      "open": 149.50,
      "high": 151.25,
      "low": 148.75,
      "close": 150.80,
      "volume": 45234567,
      "change_percent": 0.0247,
      "significant_movement": true,
      "movement_reason": "earnings_beat"
    }
  ]
}
```

#### Options Chain Data (`options_chains.json`)
```json
{
  "description": "Real options chain snapshots for FOTM testing",
  "capture_date": "2023-10-15T15:30:00Z",
  "market_conditions": "normal_volatility",
  "chains": [
    {
      "underlying_symbol": "AAPL",
      "underlying_price": 150.80,
      "expiry": "2023-11-17",
      "days_to_expiry": 33,
      "implied_volatility": 0.285,
      "options": {
        "calls": [
          {
            "strike": 180.0,
            "bid": 0.45,
            "ask": 0.50,
            "mark": 0.475,
            "volume": 125,
            "open_interest": 2340,
            "delta": 0.12,
            "gamma": 0.008,
            "theta": -0.045,
            "vega": 0.15,
            "fotm_category": "far_otm",
            "distance_to_atm": "19.5%",
            "mispricing_detected": true,
            "mispricing_reason": "bid_relationship_anomaly"
          }
        ],
        "puts": [
          {
            "strike": 120.0,
            "bid": 0.35,
            "ask": 0.42,
            "mark": 0.385,
            "volume": 89,
            "open_interest": 1850,
            "delta": -0.08,
            "gamma": 0.006,
            "theta": -0.038,
            "vega": 0.12,
            "fotm_category": "far_otm",
            "distance_to_atm": "20.4%"
          }
        ]
      }
    }
  ]
}
```

#### Significant Movements (`significant_movements.json`)
```json
{
  "description": "Stock movements ≥2% for strategy testing",
  "detection_criteria": {
    "minimum_movement": 0.02,
    "timeframe": "intraday",
    "volume_filter": "above_average"
  },
  "movements": [
    {
      "symbol": "TSLA",
      "date": "2023-10-15",
      "open_price": 240.50,
      "current_price": 250.25,
      "change_percent": 0.0406,
      "change_dollar": 9.75,
      "volume": 28450000,
      "average_volume": 22000000,
      "movement_type": "earnings_surprise",
      "detected_at": "2023-10-15T10:15:00Z",
      "catalyst": "Q3 delivery numbers beat estimates",
      "follow_through": true,
      "options_activity": "elevated"
    }
  ]
}
```

### 2. Trading Scenario Fixtures (`trades/`)

**Purpose**: Pre-defined trading scenarios for testing strategy execution and risk management.

#### Successful Trades (`successful_trades.json`)
```json
{
  "description": "Examples of profitable FOTM trades",
  "success_criteria": "Profit target reached (2x entry price)",
  "trades": [
    {
      "id": "success_001",
      "strategy": "FOTM_Mispricing",
      "underlying_symbol": "AAPL",
      "option_symbol": "AAPL231117C00180000",
      "strike": 180.0,
      "expiry": "2023-11-17",
      "option_type": "call",
      "entry": {
        "date": "2023-10-15T10:30:00Z",
        "underlying_price": 150.80,
        "entry_price": 0.475,
        "quantity": 10,
        "total_cost": 475.0,
        "commission": 6.50,
        "signal_confidence": 0.78,
        "market_conditions": "normal_volatility"
      },
      "exit": {
        "date": "2023-10-15T14:45:00Z",
        "underlying_price": 155.20,
        "exit_price": 0.95,
        "exit_reason": "profit_target",
        "total_proceeds": 950.0,
        "commission": 6.50,
        "holding_period": "4h 15m"
      },
      "performance": {
        "gross_profit": 475.0,
        "net_profit": 462.0,
        "profit_percentage": 97.26,
        "annualized_return": 8340.5,
        "success_factor": "underlying_momentum"
      },
      "lessons": "Quick profit taking on momentum breakout"
    }
  ]
}
```

#### FOTM Scenarios (`fotm_scenarios.json`)
```json
{
  "description": "Far out-of-the-money mispricing scenarios",
  "fotm_definition": "Strike requiring ≥20% underlying move to reach ATM",
  "scenarios": [
    {
      "scenario_id": "fotm_bull_breakout",
      "description": "FOTM calls during bullish breakout",
      "market_setup": {
        "underlying": "NVDA",
        "price": 420.0,
        "trend": "bullish_breakout",
        "volatility": "expanding",
        "support_level": 400.0,
        "resistance_level": 440.0
      },
      "fotm_opportunities": [
        {
          "strike": 500.0,
          "fotm_distance": "19.0%",
          "required_move": 80.0,
          "mispricing_type": "bid_below_adjacent",
          "bid_anomaly": {
            "strike_495_bid": 2.80,
            "strike_500_bid": 2.45,
            "strike_505_bid": 2.75,
            "anomaly_score": 0.85
          },
          "trading_opportunity": true,
          "expected_outcome": "profitable_on_momentum"
        }
      ]
    }
  ]
}
```

### 3. Configuration Fixtures (`configurations/`)

**Purpose**: Standard configuration sets for different testing scenarios.

#### Test Configuration (`test_config.yaml`)
```yaml
description: "Standard test configuration for Options Trading Bot"
version: "1.0.0"

testing:
  parallel_execution: true
  timeout_default: "30s"
  timeout_integration: "2m"
  timeout_e2e: "5m"
  coverage_threshold: 80.0
  financial_precision: 0.0001

market_data:
  providers:
    primary: "mock"
    fallback: "mock"
  rate_limits:
    requests_per_minute: 1000
    burst_limit: 100
  retry_policy:
    max_retries: 3
    backoff_multiplier: 2.0

trading:
  strategy: "FOTM_Mispricing"
  parameters:
    stock_movement_threshold: 0.02    # 2%
    fotm_threshold: 0.20              # 20%
    confidence_threshold: 0.70        # 70%
    max_positions: 10
    position_size_percent: 0.02       # 2% of portfolio

risk_management:
  max_portfolio_risk: 0.10           # 10%
  max_position_risk: 0.02            # 2%
  profit_target_multiplier: 2.0     # 100% profit
  stop_loss_percentage: 0.60        # 60% loss threshold

portfolio:
  initial_balance: 100000.0
  currency: "USD"
  commission_per_trade: 1.0

logging:
  level: "info"
  format: "json"
  enable_performance_logging: true
```

#### Risk Profiles (`risk_profiles.yaml`)
```yaml
description: "Different risk management profiles for testing"

profiles:
  conservative:
    max_portfolio_risk: 0.05
    max_position_risk: 0.01
    profit_target_multiplier: 1.5
    stop_loss_percentage: 0.80
    max_positions: 5

  moderate:
    max_portfolio_risk: 0.10
    max_position_risk: 0.02
    profit_target_multiplier: 2.0
    stop_loss_percentage: 0.60
    max_positions: 10

  aggressive:
    max_portfolio_risk: 0.20
    max_position_risk: 0.05
    profit_target_multiplier: 3.0
    stop_loss_percentage: 0.40
    max_positions: 20
```

### 4. Complete Scenarios (`scenarios/`)

**Purpose**: End-to-end scenarios representing different market conditions.

#### Bull Market Scenario (`bull_market.json`)
```json
{
  "scenario_name": "Bull Market Conditions",
  "description": "Strong uptrend with increasing options activity",
  "duration": "2023-10-01 to 2023-10-31",
  "market_characteristics": {
    "trend": "bullish",
    "volatility": "moderate",
    "volume": "above_average",
    "options_activity": "elevated",
    "fotm_opportunities": "frequent"
  },
  "timeline": [
    {
      "date": "2023-10-01",
      "events": ["Market opens strong", "Tech sector leadership"],
      "stock_movements": [
        {"symbol": "AAPL", "move": 0.031},
        {"symbol": "GOOGL", "move": 0.028},
        {"symbol": "MSFT", "move": 0.025}
      ],
      "fotm_opportunities": 12,
      "expected_win_rate": 0.65
    }
  ],
  "expected_results": {
    "total_trades": 45,
    "win_rate": 0.67,
    "average_profit": 0.85,
    "max_drawdown": 0.08,
    "sharpe_ratio": 2.1
  }
}
```

## Fixture Usage Patterns

### Loading Fixtures in Tests

```go
// Helper function for loading fixtures
func LoadFixture(t *testing.T, filename string, target interface{}) {
    data, err := os.ReadFile(filepath.Join("test/fixtures", filename))
    require.NoError(t, err, "Failed to load fixture: %s", filename)

    err = json.Unmarshal(data, target)
    require.NoError(t, err, "Failed to parse fixture: %s", filename)
}

// Usage in tests
func TestStockMovementDetection(t *testing.T) {
    var movements []StockMovement
    LoadFixture(t, "market_data/significant_movements.json", &movements)

    for _, movement := range movements {
        detected := DetectSignificantMovement(movement)
        assert.True(t, detected, "Should detect movement for %s", movement.Symbol)
    }
}
```

### Scenario-Based Testing

```go
func TestBullMarketScenario(t *testing.T) {
    var scenario BullMarketScenario
    LoadFixture(t, "scenarios/bull_market.json", &scenario)

    env := NewTestEnvironment(t)

    // Configure environment for bull market
    for _, day := range scenario.Timeline {
        env.TimeProvider.SetTime(day.Date)

        for _, movement := range day.StockMovements {
            env.MarketData.SetStockPrice(movement.Symbol,
                CreateStockPriceFromMovement(movement))
        }

        // Run trading logic
        results := RunTradingDay(env)

        // Verify against expected results
        assert.GreaterOrEqual(t, len(results.Trades), day.ExpectedTrades)
    }
}
```

### Configuration-Based Testing

```go
func TestWithDifferentRiskProfiles(t *testing.T) {
    profiles := []string{"conservative", "moderate", "aggressive"}

    for _, profile := range profiles {
        t.Run(profile, func(t *testing.T) {
            config := LoadRiskProfile(t, profile)

            env := NewTestEnvironment(t)
            env.ConfigureRiskProfile(config)

            // Test trading with this risk profile
            results := RunTradingSimulation(env)

            // Verify risk profile compliance
            assert.LessOrEqual(t, results.MaxRisk, config.MaxPortfolioRisk)
        })
    }
}
```

## Fixture Creation Guidelines

### Data Authenticity
- **Real Market Data**: Use actual historical data where possible
- **Realistic Patterns**: Ensure patterns match real market behavior
- **Proper Scaling**: Maintain realistic price/volume relationships
- **Time Consistency**: Ensure timestamps and sequences are logical

### Scenario Completeness
- **Multiple Conditions**: Cover various market conditions and scenarios
- **Edge Cases**: Include boundary conditions and extreme scenarios
- **Error Cases**: Include scenarios that should trigger error handling
- **Performance Cases**: Include large datasets for performance testing

### File Organization
- **Logical Grouping**: Group related fixtures together
- **Clear Naming**: Use descriptive filenames that indicate content
- **Version Control**: Include version information in fixtures
- **Documentation**: Document the purpose and source of each fixture

### Data Quality
- **Validation**: Ensure all fixture data is valid and consistent
- **Completeness**: Include all required fields for each data type
- **Precision**: Use appropriate precision for financial data
- **Normalization**: Standardize formats and conventions

## Planned Implementation

### Phase 1.2 Requirements (Future)
- **Market Data Generators**: Implement realistic pattern generators
- **Options Chain Builders**: Create comprehensive options data
- **Volume Simulators**: Generate realistic trading volumes
- **Calendar Integration**: Include market hours and holidays
- **Historical Replay**: Enable historical data replay capabilities

### Phase 1.2 Trading Scenarios (Future)
- **FOTM Builders**: Specialized FOTM scenario generators
- **Mispricing Patterns**: Various mispricing scenario types
- **Risk Scenarios**: Edge cases and stress test scenarios
- **Portfolio Generators**: Different portfolio states and compositions
- **P&L Scenarios**: Various profit/loss outcome scenarios

## Integration with Testing Infrastructure

### With Test Utilities (`test/utils/`)
```go
// Fixtures complement data builders
func TestWithFixtureAndBuilder(t *testing.T) {
    // Load base scenario from fixture
    var baseScenario MarketScenario
    LoadFixture(t, "scenarios/bull_market.json", &baseScenario)

    // Customize with builders
    customStock := NewStockBuilder().
        WithSymbol("CUSTOM").
        WithPrice(baseScenario.BasePrice).
        WithChangePercent(0.035).
        BuildStockPrice()

    // Test with combined data
    result := TestTradingLogic(baseScenario, customStock)
    assert.NotNil(t, result)
}
```

### With Mock Framework (`test/mocks/`)
```go
// Configure mocks with fixture data
func TestWithFixtureConfiguredMocks(t *testing.T) {
    var priceData []StockPrice
    LoadFixture(t, "market_data/stock_prices.json", &priceData)

    env := NewTestEnvironment(t)

    // Configure mocks with fixture data
    for _, price := range priceData {
        env.MarketData.SetStockPrice(price.Symbol, &price)
    }

    // Test with realistic data
    results := RunTradingLogic(env)
    assert.NotEmpty(t, results)
}
```

## Dependencies

- **None**: Fixtures are pure data files with no code dependencies
- **Format**: JSON for structured data, YAML for configuration
- **Validation**: JSON Schema validation (planned)

## Maintenance

### Data Updates
- **Regular Reviews**: Periodically review and update fixture data
- **Market Evolution**: Update data to reflect current market conditions
- **Strategy Evolution**: Add new scenarios as strategies evolve
- **Performance Updates**: Refresh performance test datasets

### Quality Assurance
- **Data Validation**: Implement automated validation of fixture data
- **Consistency Checks**: Verify data consistency across related fixtures
- **Schema Validation**: Use JSON Schema for data structure validation
- **Usage Analysis**: Monitor which fixtures are used and which are obsolete

This fixtures directory will provide a comprehensive foundation for realistic, reproducible testing of the Options Trading Bot across all market conditions and scenarios.