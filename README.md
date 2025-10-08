# Product Requirements Document (PRD)

## 1. Product Overview

The application is a **real-time autonomous trading assistant** designed to scan equity markets, identify significant stock movements, analyze corresponding options chains, and execute paper trades based on a predefined mispricing strategy. The system focuses on far out-of-the-money (FOTM) options that exhibit anomalous bid/ask relationships and manages trades through profit targets and stop-loss triggers.

The MVP will run autonomously, handle all data ingestion, trading logic, and paper trade logging.

---

## 2. Objectives

* Identify stocks that have moved significantly intraday (≥ 2%).
* Fetch and analyze option chains 4 and 6 weeks out.
* Detect mispriced FOTM options based on specific rules.
* Execute **paper trades** automatically and manage positions.
* Maintain a living **JSON trade log** of all trades, profits, and portfolio statistics.

---

## 3. Key Features & Requirements

### 3.1 Data Ingestion

* **Equity Price Feeds**: Real-time stock price data.
* **Options Chains**: Bid/ask data for options expiring ~4 weeks and ~6 weeks out.
* **Market Calendars**: Handle market hours and ensure trades only run during open sessions.

### 3.2 Trade Identification Rules

1. **FOTM Definition**:
   Strike price requires ≥20% move in underlying equity to reach at-the-money.
2. **Mispricing Condition**:

   * For a given strike *S*, if:

     * Bid(S-1) > Bid(S) **AND**
     * Bid(S+1) > Bid(S)
       then option *S* is considered mispriced.
3. **Equity Movement Trigger**:
   Stock has moved ≥2% intraday.

### 3.3 Trade Execution (Paper Trades)

* Buy mispriced option(s) at **mark price** (midpoint between bid and ask).
* Quantity purchased is logged (default: 1 contract per opportunity unless configurable).
* Positions tracked until closed.

### 3.4 Trade Exit Conditions

* **Profit Target**: Sell when bid price ≥ 2× purchase mark.
* **Stop Loss**: Sell when bid price ≤ 40% of purchase mark (i.e., -60% from entry).
* **Trade Management**: System continuously monitors open trades.

### 3.5 Logging & Reporting

* All trades logged in **JSON file**.
* Structure example:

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
    },
    "trade2": { ... }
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

* **Metrics to Track**:

  * Total trades executed.
  * Profits & losses.
  * Current open trades.
  * Investment balance (initial → final).

---

## 4. MVP Scope

The MVP must:

* Autonomously run during trading hours.
* Detect mispriced options meeting all criteria.
* Place simulated trades (paper trades).
* Manage trades through sell conditions.
* Continuously update trade logs in JSON format.

Out of Scope for MVP:

* Multi-strategy support.
* Integration with broker APIs for live trading.
* Advanced analytics, dashboards, or GUIs.
* Multi-day position tracking across system restarts (v1 may assume continuous runtime).

---

## 5. Technical Requirements

### 5.1 Architecture

* **Data Layer**: Market data API (e.g., Polygon, Tradier, AlphaVantage, or other real-time providers).
* **Logic Layer**: Core trading engine with rules engine for option mispricing.
* **Storage**: Local JSON file for logs. Future version may use database.
* **Execution Layer**: Paper trading simulation with profit/loss management.

### 5.2 Constraints

* Must run autonomously without manual input.
* JSON logs must be human-readable and updated in real-time.
* System should handle multiple tickers concurrently.

### 5.3 Performance

* Latency: Trades should be detected and simulated within 1 second of data update.
* Reliability: Must not crash if data feed lags; should skip and resume gracefully.

### 5.4 Tech Stack

* Languages: Go, JSON
* Infrastructure: Go modules and goroutines following strict DRY and Separation of Concerns principles
* Backend (future): AWS EC2 Deployment with S3 Log writing
* Frontend (future): Separate Next.js application for displaying trading data

---

## 6. User Stories

* **As a trader**, I want the system to automatically detect large stock moves so I don’t need to manually scan charts.
* **As a system**, I want to identify far OTM options with mispriced bids so I can exploit inefficiencies.
* **As a portfolio manager**, I want to track profits and losses in JSON format so I can audit trades.
* **As a risk manager**, I want stop-loss protection so trades don’t accumulate unlimited paper losses.

---

## 7. Success Metrics

* Correctly identifies ≥90% of mispricing scenarios according to defined rules.
* Executes paper trades with correct entry and exit logging.
* JSON trade log remains consistent and accurate after multiple trading sessions.
* MVP demonstrates at least one profitable and one loss trade in simulation environment.

---

## 8. Future Enhancements

* Broker API integration for live trading.
* Web dashboard with charts and metrics.
* Multi-strategy portfolio management.
* Configurable trade sizing and capital allocation.
* Cloud-based JSON persistence with database backend.

---
