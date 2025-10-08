# internal/trading/ Directory - Core Trading Business Logic

## Purpose & Responsibility

The `trading/` directory contains the **Core Trading Business Logic**, implementing the sophisticated algorithms and strategies that drive the autonomous options trading decisions. This layer embodies the domain expertise of options trading, mispricing detection, and strategic analysis that transforms raw market data into actionable trading signals.

## Architecture Role

In Clean Architecture, this represents the **Enterprise Business Rules** layer (Entities and Use Cases):

- **Domain Entities**: Core trading concepts (FOTM options, mispricing patterns, trading signals)
- **Business Rules**: Trading strategy logic, market analysis algorithms
- **Use Cases**: Signal generation, strategy execution, pattern recognition
- **Domain Services**: Specialized trading calculations and analysis

## Directory Structure

```
internal/trading/
├── analyzer/    # Market analysis and options evaluation
├── strategy/    # Trading strategy implementations
└── signals/     # Signal generation and processing
```

## Component Architecture

### Trading Logic Flow

```
Market Data → analyzer/ → strategy/ → signals/ → Execution Engine
      ↓           ↓          ↓          ↓
  Stock Moves → FOTM     → Trading  → Trade   → Position
  Options     → Analysis → Strategy → Signals → Management
  Chains       Greeks     Logic      Queue     Execution
```

### Domain-Driven Design

The trading module is organized around key domain concepts:

- **Market Analysis**: Understanding price movements and options behavior
- **Strategy Implementation**: Encoding trading expertise into algorithms
- **Signal Generation**: Converting analysis into actionable trade decisions
- **Risk Assessment**: Evaluating potential trades against risk parameters

## analyzer/ Subdirectory - Market Analysis Engine

### Purpose
Implements sophisticated options analysis algorithms, including FOTM detection, mispricing identification, and Greeks calculation.

### Core Components

#### 1. FOTM (Far Out-of-the-Money) Detection

```go
type FOTMAnalyzer struct {
    fotmThreshold float64 // 20% = requires 20% move to reach ATM
}

func (fa *FOTMAnalyzer) IdentifyFOTM(ctx context.Context, chain *OptionsChain, underlyingPrice float64) ([]*Option, error) {
    var fotmOptions []*Option

    // Calculate thresholds based on current underlying price
    callThreshold := underlyingPrice * (1 + fa.fotmThreshold)  // Calls above this strike
    putThreshold := underlyingPrice * (1 - fa.fotmThreshold)   // Puts below this strike

    // Analyze calls - strikes significantly above current price
    for strike, option := range chain.Calls {
        if strike >= callThreshold {
            // Verify option meets liquidity requirements
            if fa.meetsLiquidityRequirements(&option) {
                fotmOptions = append(fotmOptions, &option)
            }
        }
    }

    // Analyze puts - strikes significantly below current price
    for strike, option := range chain.Puts {
        if strike <= putThreshold {
            if fa.meetsLiquidityRequirements(&option) {
                fotmOptions = append(fotmOptions, &option)
            }
        }
    }

    // Log analysis results for debugging
    log.Printf("FOTM Analysis for %s (price: $%.2f): Found %d FOTM options",
        chain.UnderlyingSymbol, underlyingPrice, len(fotmOptions))

    return fotmOptions, nil
}

func (fa *FOTMAnalyzer) meetsLiquidityRequirements(option *Option) bool {
    return option.Volume > 10 &&           // Minimum daily volume
           option.OpenInterest > 10 &&     // Minimum open interest
           option.Bid > 0.05 &&            // Minimum bid price (avoid pennies)
           option.BidAskSpread < 0.50       // Maximum bid-ask spread
}
```

#### 2. Mispricing Detection Algorithm

The core innovation of the trading system - detecting bid relationship anomalies:

```go
type MispricingDetector struct {
    confidenceThreshold float64
    minPricingGap      float64
}

// Core mispricing rule: For strike S, if Bid(S-1) > Bid(S) AND Bid(S+1) > Bid(S), then S is mispriced
func (md *MispricingDetector) DetectMispricing(ctx context.Context, options []*Option) ([]*MispricedOption, error) {
    // Group options by type and expiry for analysis
    optionGroups := md.groupOptionsByTypeAndExpiry(options)

    var allMispriced []*MispricedOption

    for groupKey, group := range optionGroups {
        mispriced := md.analyzeBidRelationships(group)

        // Filter by confidence threshold
        for _, mp := range mispriced {
            if mp.Confidence >= md.confidenceThreshold {
                allMispriced = append(allMispriced, mp)
            }
        }

        if len(mispriced) > 0 {
            log.Printf("Mispricing analysis for %s: %d potential opportunities found",
                groupKey, len(mispriced))
        }
    }

    return allMispriced, nil
}

func (md *MispricingDetector) analyzeBidRelationships(options []*Option) []*MispricedOption {
    if len(options) < 3 {
        return nil // Need at least 3 consecutive strikes
    }

    // Sort by strike price for sequential analysis
    sort.Slice(options, func(i, j int) bool {
        return options[i].Strike < options[j].Strike
    })

    var mispriced []*MispricedOption

    // Check each option (except first and last) for mispricing pattern
    for i := 1; i < len(options)-1; i++ {
        prev := options[i-1]
        current := options[i]
        next := options[i+1]

        // Apply mispricing rule: both neighbors have higher bids
        if md.isMispricingPattern(prev, current, next) {
            confidence := md.calculateConfidence(prev, current, next)
            expectedBid := md.calculateExpectedBid(prev, current, next)
            pricingGap := expectedBid - current.Bid

            if pricingGap >= md.minPricingGap {
                mispriced = append(mispriced, &MispricedOption{
                    Option:      current,
                    Reason:      fmt.Sprintf("Bid anomaly: %.4f > %.4f < %.4f", prev.Bid, current.Bid, next.Bid),
                    Confidence:  confidence,
                    ExpectedBid: expectedBid,
                    ActualBid:   current.Bid,
                    PricingGap:  pricingGap,
                    DetectedAt:  time.Now(),
                })
            }
        }
    }

    return mispriced
}

func (md *MispricingDetector) isMispricingPattern(prev, current, next *Option) bool {
    // Core mispricing condition: current bid is lower than both neighbors
    return prev.Bid > current.Bid && next.Bid > current.Bid
}

func (md *MispricingDetector) calculateConfidence(prev, current, next *Option) float64 {
    // Calculate confidence based on:
    // 1. Magnitude of bid gap
    // 2. Volume and open interest
    // 3. Bid-ask spread consistency
    // 4. Time to expiration

    avgNeighborBid := (prev.Bid + next.Bid) / 2
    bidGapRatio := (avgNeighborBid - current.Bid) / avgNeighborBid

    confidence := bidGapRatio * 3.0 // Base confidence from gap size

    // Volume confidence modifier
    if current.Volume > 50 {
        confidence *= 1.2
    } else if current.Volume < 10 {
        confidence *= 0.8
    }

    // Open interest confidence modifier
    if current.OpenInterest > 100 {
        confidence *= 1.1
    }

    // Bid-ask spread confidence modifier
    if current.BidAskSpread < 0.10 {
        confidence *= 1.1 // Tight spreads = more reliable pricing
    } else if current.BidAskSpread > 0.30 {
        confidence *= 0.9 // Wide spreads = less reliable
    }

    return math.Min(confidence, 1.0) // Cap at 100%
}
```

#### 3. Options Greeks Calculator

```go
type GreeksCalculator struct {
    riskFreeRate float64
    dividendYield float64
}

func (gc *GreeksCalculator) CalculateGreeks(ctx context.Context, option *Option, underlyingPrice float64) (*Greeks, error) {
    timeToExpiry := option.Expiry.Sub(time.Now()).Hours() / (24 * 365.25) // Years

    if timeToExpiry <= 0 {
        return nil, errors.New("option has expired")
    }

    // Use Black-Scholes model for Greeks calculation
    d1, d2 := gc.calculateD1D2(underlyingPrice, option.Strike, timeToExpiry, option.ImpliedVol)

    var greeks Greeks

    if option.Type == Call {
        greeks.Delta = gc.calculateCallDelta(d1)
        greeks.Gamma = gc.calculateGamma(underlyingPrice, d1, option.ImpliedVol, timeToExpiry)
        greeks.Theta = gc.calculateCallTheta(underlyingPrice, option.Strike, d1, d2, option.ImpliedVol, timeToExpiry)
        greeks.Vega = gc.calculateVega(underlyingPrice, d1, timeToExpiry)
        greeks.Rho = gc.calculateCallRho(option.Strike, d2, timeToExpiry)
    } else {
        greeks.Delta = gc.calculatePutDelta(d1)
        greeks.Gamma = gc.calculateGamma(underlyingPrice, d1, option.ImpliedVol, timeToExpiry)
        greeks.Theta = gc.calculatePutTheta(underlyingPrice, option.Strike, d1, d2, option.ImpliedVol, timeToExpiry)
        greeks.Vega = gc.calculateVega(underlyingPrice, d1, timeToExpiry)
        greeks.Rho = gc.calculatePutRho(option.Strike, d2, timeToExpiry)
    }

    return &greeks, nil
}

func (gc *GreeksCalculator) calculateD1D2(S, K, T, sigma float64) (float64, float64) {
    // Black-Scholes d1 and d2 calculations
    d1 := (math.Log(S/K) + (gc.riskFreeRate+0.5*sigma*sigma)*T) / (sigma * math.Sqrt(T))
    d2 := d1 - sigma*math.Sqrt(T)
    return d1, d2
}
```

## strategy/ Subdirectory - Trading Strategy Engine

### Purpose
Implements the core FOTM mispricing strategy and provides framework for additional trading strategies.

### Key Components

#### 1. FOTM Mispricing Strategy

```go
type FOTMMispricingStrategy struct {
    name                   string
    stockMovementThreshold float64  // 2% minimum stock movement
    fotmThreshold         float64  // 20% required for FOTM classification
    mispricingConfidence  float64  // 70% minimum confidence
    optionsAnalyzer       interfaces.OptionsAnalyzer
    riskManager          interfaces.RiskManager
}

func (s *FOTMMispricingStrategy) Analyze(ctx context.Context, data *MarketData) ([]*TradeSignal, error) {
    var signals []*TradeSignal

    // Step 1: Filter stocks with significant movements
    significantMovements := s.filterSignificantMovements(data.StockMovements)

    log.Printf("Found %d stocks with movements ≥%.1f%%",
        len(significantMovements), s.stockMovementThreshold*100)

    // Step 2: Analyze options chains for each significant movement
    for _, movement := range significantMovements {
        movementSignals, err := s.analyzeStockMovement(ctx, movement, data.OptionsChains)
        if err != nil {
            log.Printf("Error analyzing %s: %v", movement.Symbol, err)
            continue
        }
        signals = append(signals, movementSignals...)
    }

    // Step 3: Apply risk filters to all signals
    filteredSignals := s.applyRiskFilters(ctx, signals)

    log.Printf("Generated %d trade signals (%d filtered out)",
        len(filteredSignals), len(signals)-len(filteredSignals))

    return filteredSignals, nil
}

func (s *FOTMMispricingStrategy) analyzeStockMovement(ctx context.Context, movement *StockMovement, chains []*OptionsChain) ([]*TradeSignal, error) {
    var signals []*TradeSignal

    // Find relevant options chains (4-6 weeks out)
    relevantChains := s.findRelevantOptionsChains(movement.Symbol, chains)

    for _, chain := range relevantChains {
        // Identify FOTM options
        fotmOptions, err := s.optionsAnalyzer.IdentifyFOTM(ctx, chain, movement.CurrentPrice)
        if err != nil {
            return nil, fmt.Errorf("FOTM identification failed: %w", err)
        }

        // Detect mispricing in FOTM options
        mispricedOptions, err := s.optionsAnalyzer.DetectMispricing(ctx, fotmOptions)
        if err != nil {
            return nil, fmt.Errorf("mispricing detection failed: %w", err)
        }

        // Generate signals for high-confidence mispricing
        for _, mispriced := range mispricedOptions {
            if mispriced.Confidence >= s.mispricingConfidence {
                signal := s.createTradeSignal(movement, mispriced)
                signals = append(signals, signal)
            }
        }
    }

    return signals, nil
}

func (s *FOTMMispricingStrategy) createTradeSignal(movement *StockMovement, mispriced *MispricedOption) *TradeSignal {
    return &TradeSignal{
        ID:               s.generateSignalID(movement, mispriced),
        Symbol:           mispriced.Option.Symbol,
        UnderlyingSymbol: movement.Symbol,
        Strike:           mispriced.Option.Strike,
        Expiry:           mispriced.Option.Expiry,
        OptionType:       mispriced.Option.Type,
        Action:           Buy,
        Confidence:       mispriced.Confidence,
        ExpectedPrice:    mispriced.Option.Mark,
        Quantity:         1, // Base quantity, risk manager will adjust
        Reason:           fmt.Sprintf("FOTM mispricing: %s", mispriced.Reason),
        Metadata: map[string]string{
            "strategy":           s.name,
            "underlying_move":    fmt.Sprintf("%.2f%%", movement.ChangePercent*100),
            "pricing_gap":        fmt.Sprintf("%.4f", mispriced.PricingGap),
            "expected_bid":       fmt.Sprintf("%.4f", mispriced.ExpectedBid),
            "expiry_days":        fmt.Sprintf("%d", int(mispriced.Option.Expiry.Sub(time.Now()).Hours()/24)),
            "moneyness":         fmt.Sprintf("%.3f", movement.CurrentPrice/mispriced.Option.Strike),
        },
        GeneratedAt: time.Now(),
    }
}
```

#### 2. Strategy Performance Tracking

```go
type StrategyPerformance struct {
    StrategyName     string                 `json:"strategy_name"`
    TotalSignals     int                    `json:"total_signals"`
    ExecutedTrades   int                    `json:"executed_trades"`
    WinningTrades    int                    `json:"winning_trades"`
    LosingTrades     int                    `json:"losing_trades"`
    WinRate          float64                `json:"win_rate"`
    AvgProfit        float64                `json:"avg_profit"`
    AvgLoss          float64                `json:"avg_loss"`
    ProfitFactor     float64                `json:"profit_factor"`
    SharpeRatio      float64                `json:"sharpe_ratio"`
    MaxDrawdown      float64                `json:"max_drawdown"`
    RecentTrades     []*TradePerformance    `json:"recent_trades"`
    LastUpdated      time.Time              `json:"last_updated"`
}

func (s *FOTMMispricingStrategy) UpdatePerformance(trade *ClosedPosition) {
    perf := s.performance

    perf.ExecutedTrades++

    if trade.FinalPL > 0 {
        perf.WinningTrades++
        perf.AvgProfit = (perf.AvgProfit*float64(perf.WinningTrades-1) + trade.FinalPL) / float64(perf.WinningTrades)
    } else {
        perf.LosingTrades++
        perf.AvgLoss = (perf.AvgLoss*float64(perf.LosingTrades-1) + abs(trade.FinalPL)) / float64(perf.LosingTrades)
    }

    perf.WinRate = float64(perf.WinningTrades) / float64(perf.ExecutedTrades)

    if perf.AvgLoss > 0 {
        perf.ProfitFactor = (perf.AvgProfit * float64(perf.WinningTrades)) / (perf.AvgLoss * float64(perf.LosingTrades))
    }

    perf.LastUpdated = time.Now()
}
```

#### 3. Strategy Parameter Optimization

```go
type StrategyOptimizer struct {
    baseStrategy     *FOTMMispricingStrategy
    optimizationData *OptimizationData
}

type OptimizationData struct {
    ParameterRanges map[string]ParameterRange `json:"parameter_ranges"`
    TestResults     []OptimizationResult      `json:"test_results"`
    BestParameters  map[string]float64        `json:"best_parameters"`
    OptimizationRuns int                      `json:"optimization_runs"`
}

func (so *StrategyOptimizer) OptimizeParameters(ctx context.Context, historicalData *HistoricalData) (*OptimizationResult, error) {
    bestResult := &OptimizationResult{ProfitFactor: 0}

    // Grid search over parameter space
    thresholdRange := []float64{0.015, 0.02, 0.025, 0.03}
    confidenceRange := []float64{0.6, 0.65, 0.7, 0.75, 0.8}
    fotmRange := []float64{0.15, 0.2, 0.25, 0.3}

    for _, stockThreshold := range thresholdRange {
        for _, confidence := range confidenceRange {
            for _, fotmThreshold := range fotmRange {
                result := so.backtestParameters(ctx, stockThreshold, confidence, fotmThreshold, historicalData)

                if result.ProfitFactor > bestResult.ProfitFactor && result.WinRate > 0.4 {
                    bestResult = result
                    bestResult.Parameters = map[string]float64{
                        "stock_movement_threshold": stockThreshold,
                        "mispricing_confidence":   confidence,
                        "fotm_threshold":          fotmThreshold,
                    }
                }
            }
        }
    }

    return bestResult, nil
}
```

## signals/ Subdirectory - Signal Processing Engine

### Purpose
Manages the generation, validation, prioritization, and queuing of trading signals.

### Key Components

#### 1. Signal Generation Orchestrator

```go
type SignalGenerator struct {
    strategies       []interfaces.TradingStrategy
    signalQueue      chan *TradeSignal
    riskManager      interfaces.RiskManager
    signalFilters    []SignalFilter
    maxQueueSize     int
    prioritizer      *SignalPrioritizer
}

func (sg *SignalGenerator) GenerateSignals(ctx context.Context, marketData *MarketData) error {
    var allSignals []*TradeSignal

    // Generate signals from all active strategies
    for _, strategy := range sg.strategies {
        strategySignals, err := strategy.Analyze(ctx, marketData)
        if err != nil {
            log.Printf("Strategy %s failed: %v", strategy.GetName(), err)
            continue
        }

        allSignals = append(allSignals, strategySignals...)
    }

    // Apply signal filters
    filteredSignals := sg.applySignalFilters(ctx, allSignals)

    // Prioritize signals
    prioritizedSignals := sg.prioritizer.PrioritizeSignals(filteredSignals)

    // Queue signals for execution
    for _, signal := range prioritizedSignals {
        select {
        case sg.signalQueue <- signal:
            log.Printf("Queued signal: %s %s %.2f %s",
                signal.UnderlyingSymbol, signal.OptionType, signal.Strike, signal.Expiry.Format("01/02"))
        case <-ctx.Done():
            return ctx.Err()
        default:
            log.Warn("Signal queue full, dropping signal: %s", signal.ID)
        }
    }

    return nil
}

func (sg *SignalGenerator) applySignalFilters(ctx context.Context, signals []*TradeSignal) []*TradeSignal {
    var filtered []*TradeSignal

    for _, signal := range signals {
        passedAllFilters := true

        for _, filter := range sg.signalFilters {
            if !filter.ShouldProcess(ctx, signal) {
                log.Printf("Signal %s filtered out by %s", signal.ID, filter.Name())
                passedAllFilters = false
                break
            }
        }

        if passedAllFilters {
            filtered = append(filtered, signal)
        }
    }

    return filtered
}
```

#### 2. Signal Prioritization

```go
type SignalPrioritizer struct {
    confidenceWeight   float64
    opportunityWeight  float64
    riskWeight        float64
    timeWeight        float64
}

func (sp *SignalPrioritizer) PrioritizeSignals(signals []*TradeSignal) []*TradeSignal {
    // Calculate priority score for each signal
    for _, signal := range signals {
        signal.Priority = sp.calculatePriority(signal)
    }

    // Sort by priority (highest first)
    sort.Slice(signals, func(i, j int) bool {
        return signals[i].Priority > signals[j].Priority
    })

    return signals
}

func (sp *SignalPrioritizer) calculatePriority(signal *TradeSignal) float64 {
    confidenceScore := signal.Confidence * sp.confidenceWeight

    // Opportunity size (larger pricing gaps = higher priority)
    pricingGap := parseFloat(signal.Metadata["pricing_gap"])
    opportunityScore := math.Min(pricingGap*10, 1.0) * sp.opportunityWeight

    // Risk assessment (lower risk = higher priority)
    riskScore := (1.0 - sp.assessRisk(signal)) * sp.riskWeight

    // Time sensitivity (closer to expiry = higher priority for short-term mispricing)
    daysToExpiry := signal.Expiry.Sub(time.Now()).Hours() / 24
    timeScore := math.Max(0, (45-daysToExpiry)/45) * sp.timeWeight

    return confidenceScore + opportunityScore + riskScore + timeScore
}
```

#### 3. Signal Validation

```go
type SignalValidator struct {
    marketHours    MarketHoursChecker
    liquidityCheck LiquidityChecker
    riskManager    interfaces.RiskManager
}

func (sv *SignalValidator) ValidateSignal(ctx context.Context, signal *TradeSignal) error {
    // Market hours validation
    if !sv.marketHours.IsTradingAllowed() {
        return errors.New("trading not allowed during current market hours")
    }

    // Liquidity validation
    if !sv.liquidityCheck.IsSufficientLiquidity(signal) {
        return errors.New("insufficient liquidity for signal")
    }

    // Risk validation
    if err := sv.riskManager.ValidateSignal(ctx, signal); err != nil {
        return fmt.Errorf("risk validation failed: %w", err)
    }

    // Expiration validation
    if signal.Expiry.Before(time.Now().Add(24 * time.Hour)) {
        return errors.New("option expires too soon")
    }

    // Price validation
    if signal.ExpectedPrice <= 0.01 {
        return errors.New("expected price too low")
    }

    return nil
}
```

## Performance Metrics & Analytics

### Strategy Performance Dashboard

```go
type TradingAnalytics struct {
    StrategyPerformance map[string]*StrategyMetrics `json:"strategy_performance"`
    SignalAnalytics     *SignalAnalytics            `json:"signal_analytics"`
    MarketConditions    *MarketAnalysis             `json:"market_conditions"`
    LastUpdated         time.Time                   `json:"last_updated"`
}

type StrategyMetrics struct {
    TotalSignalsGenerated int                 `json:"total_signals"`
    SignalsExecuted       int                 `json:"signals_executed"`
    ExecutionRate         float64             `json:"execution_rate"`
    AvgSignalConfidence   float64             `json:"avg_confidence"`
    SuccessfulTrades      int                 `json:"successful_trades"`
    SuccessRate           float64             `json:"success_rate"`
    AvgReturnPerTrade     float64             `json:"avg_return"`
    TotalProfitLoss       float64             `json:"total_pl"`
    RiskAdjustedReturn    float64             `json:"risk_adjusted_return"`
}
```

This sophisticated trading logic layer ensures that the Options Trading Bot can identify, analyze, and act upon complex market patterns with the precision and speed required for profitable autonomous trading while maintaining strict risk controls and performance monitoring.