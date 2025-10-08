# api/ Directory - API Specifications & Contracts

## Purpose & Responsibility

The `api/` directory contains **API specifications, schemas, and contracts** that define the external interfaces of the Options Trading Bot. This directory serves as the authoritative source for API definitions, data schemas, and integration contracts that external systems and clients use to interact with the trading bot.

## Architecture Role

In Clean Architecture, this represents the **Interface Definition Layer** for external communication:

- **API Contracts**: Formal specifications for REST and WebSocket APIs
- **Data Schemas**: Standardized data structures for external communication
- **Integration Contracts**: Specifications for third-party integrations
- **Client SDKs**: Generated or hand-crafted client libraries

## Directory Structure

```
api/
├── openapi/                    # OpenAPI specifications
│   ├── trading-api.yaml          # Main trading API specification
│   ├── market-data-api.yaml      # Market data API specification
│   ├── admin-api.yaml            # Administrative API specification
│   └── webhooks-api.yaml         # Webhook specifications
├── grpc/                       # gRPC service definitions
│   ├── trading.proto             # Trading service gRPC definition
│   ├── market_data.proto         # Market data service gRPC definition
│   └── portfolio.proto           # Portfolio service gRPC definition
├── websocket/                  # WebSocket API specifications
│   ├── real-time-feeds.md        # Real-time data feed specifications
│   ├── trading-events.md         # Trading event specifications
│   └── message-schemas.json      # WebSocket message schemas
├── schemas/                    # JSON schemas and data models
│   ├── trade.schema.json         # Trade data schema
│   ├── position.schema.json      # Position data schema
│   ├── portfolio.schema.json     # Portfolio data schema
│   ├── market-data.schema.json   # Market data schema
│   └── error.schema.json         # Error response schema
├── client-libs/               # Client library specifications
│   ├── python/                   # Python client library
│   │   ├── setup.py                # Python package setup
│   │   ├── options_bot_client/     # Client library code
│   │   └── examples/               # Usage examples
│   ├── javascript/               # JavaScript client library
│   │   ├── package.json            # NPM package configuration
│   │   ├── src/                    # TypeScript source
│   │   └── examples/               # Usage examples
│   └── go/                       # Go client library
│       ├── go.mod                  # Go module definition
│       ├── client.go               # Client implementation
│       └── examples/               # Usage examples
├── examples/                   # API usage examples
│   ├── rest/                     # REST API examples
│   │   ├── get-portfolio.http      # Portfolio retrieval example
│   │   ├── place-trade.http        # Trade placement example
│   │   └── risk-monitoring.http    # Risk monitoring example
│   ├── websocket/                # WebSocket examples
│   │   ├── price-feed-client.js    # Price feed subscription
│   │   ├── trade-events-client.py  # Trading event monitoring
│   │   └── portfolio-updates.go    # Portfolio update streaming
│   └── integrations/             # Third-party integration examples
│       ├── discord-bot.py          # Discord notification bot
│       ├── slack-webhook.js        # Slack integration
│       └── grafana-dashboard.json  # Grafana dashboard config
├── postman/                    # Postman collections
│   ├── trading-api.collection.json # Trading API collection
│   ├── market-data.collection.json # Market data collection
│   └── environments/             # Environment configurations
│       ├── development.json        # Development environment
│       ├── staging.json            # Staging environment
│       └── production.json         # Production environment
├── contracts/                  # Integration contracts
│   ├── broker-integration.yaml    # Broker API contract
│   ├── market-data-providers.yaml # Data provider contracts
│   └── notification-services.yaml # Notification service contracts
└── validation/                 # API validation and testing
    ├── test-suites/              # Automated test suites
    │   ├── trading-api-tests.yaml  # Trading API test cases
    │   └── market-data-tests.yaml  # Market data test cases
    └── validators/               # Schema validators
        ├── request-validator.js    # Request validation
        └── response-validator.py   # Response validation
```

## OpenAPI Specifications

### 1. Main Trading API (openapi/trading-api.yaml)

```yaml
openapi: 3.0.3
info:
  title: Options Trading Bot API
  description: |
    The Options Trading Bot API provides programmatic access to autonomous options trading
    functionality, including portfolio management, trade execution, market data access,
    and risk monitoring.

    ## Authentication
    All API requests require authentication via Bearer token in the Authorization header.

    ## Rate Limiting
    API requests are rate limited per API key:
    - Standard endpoints: 100 requests/minute
    - Market data endpoints: 60 requests/minute
    - Trading endpoints: 30 requests/minute

    ## Error Handling
    All errors follow RFC 7807 Problem Details for HTTP APIs standard.
  version: 1.0.0
  contact:
    name: Options Trading Bot Support
    url: https://github.com/options-bot/support
    email: support@options-bot.com
  license:
    name: MIT
    url: https://opensource.org/licenses/MIT

servers:
  - url: https://api.options-bot.com/v1
    description: Production server
  - url: https://staging-api.options-bot.com/v1
    description: Staging server
  - url: http://localhost:8080/api/v1
    description: Development server

security:
  - BearerAuth: []

paths:
  /portfolio:
    get:
      summary: Get portfolio summary
      description: Retrieve current portfolio status including balance, positions, and performance metrics
      tags:
        - Portfolio
      responses:
        '200':
          description: Portfolio summary retrieved successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Portfolio'
              example:
                balance: 10000.00
                initial_balance: 10000.00
                total_value: 10250.00
                total_pl: 250.00
                total_pl_percent: 0.025
                positions_count: 3
                margin_used: 1500.00
                buying_power: 8500.00
                last_updated: "2023-10-15T14:30:00Z"
        '401':
          $ref: '#/components/responses/UnauthorizedError'
        '500':
          $ref: '#/components/responses/InternalServerError'

  /portfolio/positions:
    get:
      summary: Get open positions
      description: Retrieve all currently open trading positions
      tags:
        - Portfolio
      parameters:
        - name: include_closed
          in: query
          description: Include recently closed positions
          required: false
          schema:
            type: boolean
            default: false
        - name: symbol_filter
          in: query
          description: Filter positions by underlying symbol
          required: false
          schema:
            type: string
            example: "AAPL"
      responses:
        '200':
          description: Positions retrieved successfully
          content:
            application/json:
              schema:
                type: object
                properties:
                  positions:
                    type: array
                    items:
                      $ref: '#/components/schemas/Position'
                  total_count:
                    type: integer
                    description: Total number of positions
                  open_count:
                    type: integer
                    description: Number of open positions
                  closed_count:
                    type: integer
                    description: Number of closed positions (if included)

  /trades:
    post:
      summary: Execute new trade
      description: Place a new trade order for an options contract
      tags:
        - Trading
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/TradeRequest'
            example:
              symbol: "AAPL231117C155"
              underlying_symbol: "AAPL"
              strike: 155.0
              expiry: "2023-11-17"
              option_type: "call"
              action: "buy"
              quantity: 1
              price_limit: 2.60
              time_in_force: "GTC"
      responses:
        '201':
          description: Trade executed successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/TradeResponse'
        '400':
          $ref: '#/components/responses/BadRequestError'
        '401':
          $ref: '#/components/responses/UnauthorizedError'
        '429':
          $ref: '#/components/responses/RateLimitError'

    get:
      summary: Get trade history
      description: Retrieve historical trade data with optional filtering
      tags:
        - Trading
      parameters:
        - name: limit
          in: query
          description: Maximum number of trades to return
          schema:
            type: integer
            minimum: 1
            maximum: 1000
            default: 50
        - name: offset
          in: query
          description: Number of trades to skip for pagination
          schema:
            type: integer
            minimum: 0
            default: 0
        - name: status
          in: query
          description: Filter trades by status
          schema:
            type: string
            enum: [open, closed, failed, cancelled]
        - name: from_date
          in: query
          description: Start date for trade history (ISO 8601)
          schema:
            type: string
            format: date-time
        - name: to_date
          in: query
          description: End date for trade history (ISO 8601)
          schema:
            type: string
            format: date-time
        - name: symbol
          in: query
          description: Filter by underlying symbol
          schema:
            type: string
      responses:
        '200':
          description: Trade history retrieved successfully
          content:
            application/json:
              schema:
                type: object
                properties:
                  trades:
                    type: array
                    items:
                      $ref: '#/components/schemas/Trade'
                  pagination:
                    $ref: '#/components/schemas/Pagination'

  /market/stocks/{symbol}:
    get:
      summary: Get stock quote
      description: Retrieve current stock price and movement data
      tags:
        - Market Data
      parameters:
        - name: symbol
          in: path
          required: true
          description: Stock symbol (e.g., AAPL, GOOGL)
          schema:
            type: string
            pattern: '^[A-Z]{1,5}$'
      responses:
        '200':
          description: Stock quote retrieved successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/StockQuote'
        '404':
          description: Symbol not found
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'

components:
  securitySchemes:
    BearerAuth:
      type: http
      scheme: bearer
      description: |
        Provide your API key as a Bearer token in the Authorization header.
        Example: `Authorization: Bearer your_api_key_here`

  schemas:
    Portfolio:
      type: object
      description: Portfolio summary information
      required:
        - balance
        - initial_balance
        - total_value
        - total_pl
        - positions_count
        - last_updated
      properties:
        balance:
          type: number
          format: double
          description: Current cash balance
          example: 10000.00
        initial_balance:
          type: number
          format: double
          description: Starting portfolio balance
          example: 10000.00
        total_value:
          type: number
          format: double
          description: Total portfolio value (cash + positions)
          example: 10250.00
        total_pl:
          type: number
          format: double
          description: Total profit/loss
          example: 250.00
        total_pl_percent:
          type: number
          format: double
          description: Total profit/loss percentage
          example: 0.025
        positions_count:
          type: integer
          description: Number of open positions
          example: 3
        margin_used:
          type: number
          format: double
          description: Amount of margin currently used
          example: 1500.00
        buying_power:
          type: number
          format: double
          description: Available buying power
          example: 8500.00
        last_updated:
          type: string
          format: date-time
          description: Last update timestamp
          example: "2023-10-15T14:30:00Z"

    Position:
      type: object
      description: Trading position information
      required:
        - id
        - symbol
        - underlying_symbol
        - strike
        - expiry
        - option_type
        - quantity
        - entry_price
        - current_price
        - status
        - opened_at
      properties:
        id:
          type: string
          description: Unique position identifier
          example: "pos_001"
        symbol:
          type: string
          description: Options contract symbol
          example: "AAPL231117C155"
        underlying_symbol:
          type: string
          description: Underlying stock symbol
          example: "AAPL"
        strike:
          type: number
          format: double
          description: Strike price
          example: 155.0
        expiry:
          type: string
          format: date-time
          description: Expiration date and time
          example: "2023-11-17T21:00:00Z"
        option_type:
          type: string
          enum: [call, put]
          description: Type of option
          example: "call"
        quantity:
          type: integer
          description: Number of contracts
          example: 1
        entry_price:
          type: number
          format: double
          description: Price at which position was opened
          example: 2.50
        current_price:
          type: number
          format: double
          description: Current market price
          example: 3.20
        profit_loss:
          type: number
          format: double
          description: Current profit/loss amount
          example: 70.00
        profit_loss_percent:
          type: number
          format: double
          description: Current profit/loss percentage
          example: 0.28
        status:
          type: string
          enum: [open, closed]
          description: Position status
          example: "open"
        opened_at:
          type: string
          format: date-time
          description: When position was opened
          example: "2023-10-15T09:45:00Z"
        closed_at:
          type: string
          format: date-time
          description: When position was closed (if applicable)
          nullable: true
        profit_target:
          type: number
          format: double
          description: Target price for profit taking
          example: 5.00
        stop_loss:
          type: number
          format: double
          description: Stop loss price
          example: 1.00

    TradeRequest:
      type: object
      description: Request to execute a new trade
      required:
        - symbol
        - underlying_symbol
        - strike
        - expiry
        - option_type
        - action
        - quantity
      properties:
        symbol:
          type: string
          description: Options contract symbol
          example: "AAPL231117C155"
        underlying_symbol:
          type: string
          description: Underlying stock symbol
          example: "AAPL"
        strike:
          type: number
          format: double
          minimum: 0.01
          description: Strike price
          example: 155.0
        expiry:
          type: string
          format: date
          description: Expiration date (YYYY-MM-DD)
          example: "2023-11-17"
        option_type:
          type: string
          enum: [call, put]
          description: Type of option
          example: "call"
        action:
          type: string
          enum: [buy, sell]
          description: Trade action
          example: "buy"
        quantity:
          type: integer
          minimum: 1
          maximum: 100
          description: Number of contracts
          example: 1
        price_limit:
          type: number
          format: double
          minimum: 0.01
          description: Maximum price willing to pay (for buy orders)
          example: 2.60
        time_in_force:
          type: string
          enum: [GTC, DAY, IOC, FOK]
          description: Time in force instruction
          default: "GTC"
          example: "GTC"

    TradeResponse:
      type: object
      description: Response after trade execution
      required:
        - trade_id
        - status
        - executed_at
      properties:
        trade_id:
          type: string
          description: Unique trade identifier
          example: "trade_001"
        status:
          type: string
          enum: [executed, partial, rejected, pending]
          description: Execution status
          example: "executed"
        executed_price:
          type: number
          format: double
          description: Price at which trade was executed
          example: 2.55
        executed_quantity:
          type: integer
          description: Number of contracts executed
          example: 1
        executed_at:
          type: string
          format: date-time
          description: Execution timestamp
          example: "2023-10-15T10:15:00Z"
        position_id:
          type: string
          description: Created position ID (for buy orders)
          example: "pos_001"
        commission:
          type: number
          format: double
          description: Commission charged
          example: 0.65
        rejection_reason:
          type: string
          description: Reason for rejection (if applicable)
          nullable: true

    StockQuote:
      type: object
      description: Stock price and movement information
      required:
        - symbol
        - price
        - change
        - change_percent
        - volume
        - timestamp
      properties:
        symbol:
          type: string
          description: Stock symbol
          example: "AAPL"
        price:
          type: number
          format: double
          description: Current stock price
          example: 150.25
        change:
          type: number
          format: double
          description: Price change from previous close
          example: 3.75
        change_percent:
          type: number
          format: double
          description: Percentage change from previous close
          example: 0.0256
        volume:
          type: integer
          description: Trading volume
          example: 45678900
        high:
          type: number
          format: double
          description: Day's high price
          example: 151.50
        low:
          type: number
          format: double
          description: Day's low price
          example: 147.80
        open:
          type: number
          format: double
          description: Opening price
          example: 148.50
        previous_close:
          type: number
          format: double
          description: Previous day's closing price
          example: 146.50
        timestamp:
          type: string
          format: date-time
          description: Quote timestamp
          example: "2023-10-15T14:30:00Z"

    Error:
      type: object
      description: Error response following RFC 7807
      required:
        - type
        - title
        - status
        - detail
        - timestamp
      properties:
        type:
          type: string
          format: uri
          description: Error type URI
          example: "https://api.options-bot.com/errors/invalid-parameter"
        title:
          type: string
          description: Human-readable error summary
          example: "Invalid Parameter"
        status:
          type: integer
          description: HTTP status code
          example: 400
        detail:
          type: string
          description: Detailed error description
          example: "The strike price must be a positive number"
        instance:
          type: string
          format: uri
          description: URI reference for this specific error occurrence
          example: "/trades/12345"
        timestamp:
          type: string
          format: date-time
          description: Error occurrence timestamp
          example: "2023-10-15T14:30:00Z"
        request_id:
          type: string
          description: Request tracking identifier
          example: "req_12345"
        errors:
          type: array
          description: Additional validation errors
          items:
            type: object
            properties:
              field:
                type: string
                description: Field that failed validation
              code:
                type: string
                description: Error code
              message:
                type: string
                description: Error message

    Pagination:
      type: object
      description: Pagination information
      required:
        - total
        - limit
        - offset
        - has_more
      properties:
        total:
          type: integer
          description: Total number of items
          example: 156
        limit:
          type: integer
          description: Number of items per page
          example: 50
        offset:
          type: integer
          description: Current page offset
          example: 0
        has_more:
          type: boolean
          description: Whether more items are available
          example: true
        next_offset:
          type: integer
          description: Offset for next page
          nullable: true
          example: 50

  responses:
    UnauthorizedError:
      description: Authentication failed
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            type: "https://api.options-bot.com/errors/unauthorized"
            title: "Unauthorized"
            status: 401
            detail: "Invalid or missing API key"
            timestamp: "2023-10-15T14:30:00Z"

    BadRequestError:
      description: Invalid request parameters
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'

    RateLimitError:
      description: Rate limit exceeded
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            type: "https://api.options-bot.com/errors/rate-limit"
            title: "Rate Limit Exceeded"
            status: 429
            detail: "API rate limit of 100 requests per minute exceeded"
            timestamp: "2023-10-15T14:30:00Z"

    InternalServerError:
      description: Internal server error
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'

tags:
  - name: Portfolio
    description: Portfolio management operations
  - name: Trading
    description: Trade execution and management
  - name: Market Data
    description: Market data and quotes
  - name: Risk Management
    description: Risk monitoring and controls
  - name: Strategy
    description: Trading strategy configuration
```

### 2. WebSocket API Specifications

#### Real-time Feeds (websocket/real-time-feeds.md)

```markdown
# WebSocket API - Real-time Data Feeds

## Connection

### Endpoint
```
wss://api.options-bot.com/v1/ws
```

### Authentication
Include API key in connection query parameter:
```
wss://api.options-bot.com/v1/ws?api_key=your_api_key_here
```

### Connection Lifecycle

1. **Connect**: Establish WebSocket connection with authentication
2. **Subscribe**: Send subscription messages for desired data feeds
3. **Receive**: Process real-time data messages
4. **Heartbeat**: Respond to ping messages to maintain connection
5. **Disconnect**: Close connection gracefully

## Message Format

All WebSocket messages use JSON format:

```json
{
  "type": "message_type",
  "timestamp": "2023-10-15T14:30:00Z",
  "data": {
    // Message-specific data
  }
}
```

## Subscription Management

### Subscribe to Feed
```json
{
  "type": "subscribe",
  "feed": "portfolio_updates",
  "parameters": {
    "include_positions": true,
    "include_trades": true
  }
}
```

### Unsubscribe from Feed
```json
{
  "type": "unsubscribe",
  "feed": "portfolio_updates"
}
```

### Subscription Confirmation
```json
{
  "type": "subscription_confirmed",
  "feed": "portfolio_updates",
  "status": "active",
  "timestamp": "2023-10-15T14:30:00Z"
}
```

## Available Feeds

### 1. Portfolio Updates (`portfolio_updates`)

Real-time portfolio balance and position changes:

```json
{
  "type": "portfolio_update",
  "timestamp": "2023-10-15T14:30:15Z",
  "data": {
    "balance": 10125.50,
    "total_value": 10375.50,
    "total_pl": 375.50,
    "total_pl_percent": 0.0375,
    "change_type": "position_update",
    "affected_position": "pos_001"
  }
}
```

### 2. Trade Events (`trade_events`)

Real-time trade execution and status updates:

```json
{
  "type": "trade_event",
  "timestamp": "2023-10-15T14:30:15Z",
  "data": {
    "event_type": "trade_executed",
    "trade_id": "trade_001",
    "symbol": "AAPL231117C155",
    "action": "buy",
    "quantity": 1,
    "executed_price": 2.55,
    "position_id": "pos_001"
  }
}
```

### 3. Position Updates (`position_updates`)

Real-time position value and status changes:

```json
{
  "type": "position_update",
  "timestamp": "2023-10-15T14:30:15Z",
  "data": {
    "position_id": "pos_001",
    "symbol": "AAPL231117C155",
    "current_price": 3.20,
    "profit_loss": 65.00,
    "profit_loss_percent": 0.255,
    "update_reason": "market_price_change"
  }
}
```

### 4. Risk Alerts (`risk_alerts`)

Real-time risk monitoring alerts:

```json
{
  "type": "risk_alert",
  "timestamp": "2023-10-15T14:30:15Z",
  "data": {
    "alert_type": "position_limit_warning",
    "severity": "medium",
    "message": "Approaching maximum position limit (8/10)",
    "current_value": 8,
    "limit_value": 10,
    "action_required": false
  }
}
```

### 5. Market Data (`market_data`)

Real-time price updates for subscribed symbols:

```json
{
  "type": "market_data",
  "timestamp": "2023-10-15T14:30:15Z",
  "data": {
    "symbol": "AAPL",
    "price": 150.75,
    "change": 4.25,
    "change_percent": 0.029,
    "volume": 46789100,
    "bid": 150.74,
    "ask": 150.76
  }
}
```

## Error Handling

### Connection Errors
```json
{
  "type": "error",
  "timestamp": "2023-10-15T14:30:15Z",
  "error": {
    "code": "AUTHENTICATION_FAILED",
    "message": "Invalid API key provided",
    "details": {
      "api_key": "masked_key_...xyz"
    }
  }
}
```

### Subscription Errors
```json
{
  "type": "subscription_error",
  "timestamp": "2023-10-15T14:30:15Z",
  "error": {
    "code": "INVALID_FEED",
    "message": "Feed 'invalid_feed' does not exist",
    "available_feeds": [
      "portfolio_updates",
      "trade_events",
      "position_updates",
      "risk_alerts",
      "market_data"
    ]
  }
}
```

## Heartbeat and Connection Management

### Ping/Pong
Server sends ping messages every 30 seconds:
```json
{
  "type": "ping",
  "timestamp": "2023-10-15T14:30:00Z"
}
```

Client must respond with pong:
```json
{
  "type": "pong",
  "timestamp": "2023-10-15T14:30:00Z"
}
```

### Connection Status
```json
{
  "type": "connection_status",
  "timestamp": "2023-10-15T14:30:00Z",
  "status": "connected",
  "active_subscriptions": [
    "portfolio_updates",
    "trade_events"
  ],
  "rate_limit": {
    "current": 15,
    "limit": 100,
    "window": "1m"
  }
}
```
```

## Client Libraries

### 3. Python Client Library (client-libs/python/)

```python
# client-libs/python/options_bot_client/client.py
import asyncio
import json
import websockets
from typing import Callable, Dict, Any, Optional
import requests

class OptionsBotClient:
    """Python client for Options Trading Bot API."""

    def __init__(self, api_key: str, base_url: str = "https://api.options-bot.com/v1"):
        self.api_key = api_key
        self.base_url = base_url
        self.ws_url = base_url.replace("https://", "wss://").replace("http://", "ws://") + "/ws"
        self.session = requests.Session()
        self.session.headers.update({"Authorization": f"Bearer {api_key}"})
        self.websocket = None
        self.subscribers = {}

    # REST API Methods
    def get_portfolio(self) -> Dict[str, Any]:
        """Get current portfolio summary."""
        response = self.session.get(f"{self.base_url}/portfolio")
        response.raise_for_status()
        return response.json()

    def get_positions(self, include_closed: bool = False, symbol_filter: Optional[str] = None) -> Dict[str, Any]:
        """Get current positions."""
        params = {}
        if include_closed:
            params["include_closed"] = "true"
        if symbol_filter:
            params["symbol_filter"] = symbol_filter

        response = self.session.get(f"{self.base_url}/portfolio/positions", params=params)
        response.raise_for_status()
        return response.json()

    def place_trade(self, trade_request: Dict[str, Any]) -> Dict[str, Any]:
        """Place a new trade."""
        response = self.session.post(f"{self.base_url}/trades", json=trade_request)
        response.raise_for_status()
        return response.json()

    def get_trade_history(self, limit: int = 50, offset: int = 0, **filters) -> Dict[str, Any]:
        """Get trade history with optional filters."""
        params = {"limit": limit, "offset": offset}
        params.update(filters)

        response = self.session.get(f"{self.base_url}/trades", params=params)
        response.raise_for_status()
        return response.json()

    def get_stock_quote(self, symbol: str) -> Dict[str, Any]:
        """Get current stock quote."""
        response = self.session.get(f"{self.base_url}/market/stocks/{symbol}")
        response.raise_for_status()
        return response.json()

    # WebSocket Methods
    async def connect_websocket(self):
        """Establish WebSocket connection."""
        uri = f"{self.ws_url}?api_key={self.api_key}"
        self.websocket = await websockets.connect(uri)

        # Start message processing loop
        asyncio.create_task(self._process_messages())

    async def subscribe(self, feed: str, callback: Callable[[Dict[str, Any]], None], **parameters):
        """Subscribe to a WebSocket feed."""
        if not self.websocket:
            await self.connect_websocket()

        self.subscribers[feed] = callback

        subscribe_message = {
            "type": "subscribe",
            "feed": feed,
            "parameters": parameters
        }

        await self.websocket.send(json.dumps(subscribe_message))

    async def unsubscribe(self, feed: str):
        """Unsubscribe from a WebSocket feed."""
        if feed in self.subscribers:
            del self.subscribers[feed]

        if self.websocket:
            unsubscribe_message = {
                "type": "unsubscribe",
                "feed": feed
            }
            await self.websocket.send(json.dumps(unsubscribe_message))

    async def _process_messages(self):
        """Process incoming WebSocket messages."""
        try:
            async for message in self.websocket:
                data = json.loads(message)

                if data["type"] == "ping":
                    # Respond to ping with pong
                    pong_message = {"type": "pong", "timestamp": data["timestamp"]}
                    await self.websocket.send(json.dumps(pong_message))

                elif data["type"] in self.subscribers:
                    # Call subscriber callback
                    callback = self.subscribers[data["type"]]
                    callback(data)

                elif data["type"] in ["portfolio_update", "trade_event", "position_update", "risk_alert", "market_data"]:
                    # Handle specific message types
                    feed_type = data["type"].replace("_update", "").replace("_event", "") + "s"
                    if feed_type in self.subscribers:
                        callback = self.subscribers[feed_type]
                        callback(data)

        except websockets.exceptions.ConnectionClosed:
            print("WebSocket connection closed")
        except Exception as e:
            print(f"Error processing WebSocket messages: {e}")

    async def close(self):
        """Close WebSocket connection."""
        if self.websocket:
            await self.websocket.close()

# Usage Example
async def main():
    client = OptionsBotClient("your_api_key_here")

    # REST API usage
    portfolio = client.get_portfolio()
    print(f"Portfolio balance: ${portfolio['balance']}")

    positions = client.get_positions()
    print(f"Open positions: {positions['open_count']}")

    # WebSocket usage
    def on_portfolio_update(data):
        print(f"Portfolio updated: ${data['data']['total_value']}")

    def on_trade_event(data):
        print(f"Trade event: {data['data']['event_type']} - {data['data']['symbol']}")

    await client.subscribe("portfolio_updates", on_portfolio_update)
    await client.subscribe("trade_events", on_trade_event)

    # Keep connection alive
    await asyncio.sleep(3600)  # Run for 1 hour

    await client.close()

if __name__ == "__main__":
    asyncio.run(main())
```

### 4. Integration Examples (examples/integrations/)

#### Discord Bot Integration (examples/integrations/discord-bot.py)

```python
import discord
from discord.ext import commands
import asyncio
from options_bot_client import OptionsBotClient

class TradingBot(commands.Cog):
    def __init__(self, bot, trading_client):
        self.bot = bot
        self.trading_client = trading_client
        self.channel_id = None  # Set your Discord channel ID

    @commands.command(name='portfolio')
    async def portfolio_command(self, ctx):
        """Get portfolio summary."""
        try:
            portfolio = self.trading_client.get_portfolio()

            embed = discord.Embed(
                title="📊 Portfolio Summary",
                color=0x00ff00 if portfolio['total_pl'] >= 0 else 0xff0000
            )

            embed.add_field(
                name="Balance",
                value=f"${portfolio['balance']:,.2f}",
                inline=True
            )
            embed.add_field(
                name="Total Value",
                value=f"${portfolio['total_value']:,.2f}",
                inline=True
            )
            embed.add_field(
                name="P&L",
                value=f"${portfolio['total_pl']:,.2f} ({portfolio['total_pl_percent']*100:.2f}%)",
                inline=True
            )
            embed.add_field(
                name="Positions",
                value=str(portfolio['positions_count']),
                inline=True
            )

            await ctx.send(embed=embed)

        except Exception as e:
            await ctx.send(f"❌ Error retrieving portfolio: {e}")

    @commands.command(name='positions')
    async def positions_command(self, ctx):
        """Get open positions."""
        try:
            positions_data = self.trading_client.get_positions()
            positions = positions_data['positions']

            if not positions:
                await ctx.send("📭 No open positions")
                return

            embed = discord.Embed(title="📈 Open Positions", color=0x0099ff)

            for pos in positions[:5]:  # Show first 5 positions
                pl_emoji = "🟢" if pos['profit_loss'] >= 0 else "🔴"
                embed.add_field(
                    name=f"{pl_emoji} {pos['underlying_symbol']} {pos['option_type'].upper()}",
                    value=f"Strike: ${pos['strike']}\n"
                          f"P&L: ${pos['profit_loss']:.2f} ({pos['profit_loss_percent']*100:.1f}%)\n"
                          f"Entry: ${pos['entry_price']:.2f} → Current: ${pos['current_price']:.2f}",
                    inline=True
                )

            if len(positions) > 5:
                embed.add_field(
                    name="➕ More",
                    value=f"... and {len(positions) - 5} more positions",
                    inline=False
                )

            await ctx.send(embed=embed)

        except Exception as e:
            await ctx.send(f"❌ Error retrieving positions: {e}")

    async def setup_websocket_notifications(self):
        """Setup WebSocket notifications."""
        def on_trade_event(data):
            asyncio.create_task(self.send_trade_notification(data))

        def on_risk_alert(data):
            asyncio.create_task(self.send_risk_alert(data))

        await self.trading_client.subscribe("trade_events", on_trade_event)
        await self.trading_client.subscribe("risk_alerts", on_risk_alert)

    async def send_trade_notification(self, data):
        """Send trade event notification to Discord."""
        if not self.channel_id:
            return

        channel = self.bot.get_channel(self.channel_id)
        if not channel:
            return

        trade_data = data['data']
        event_type = trade_data['event_type']

        if event_type == "trade_executed":
            embed = discord.Embed(
                title="💰 Trade Executed",
                color=0x00ff00,
                timestamp=discord.utils.utcnow()
            )
            embed.add_field(name="Symbol", value=trade_data['symbol'], inline=True)
            embed.add_field(name="Action", value=trade_data['action'].upper(), inline=True)
            embed.add_field(name="Quantity", value=trade_data['quantity'], inline=True)
            embed.add_field(name="Price", value=f"${trade_data['executed_price']:.2f}", inline=True)

            await channel.send(embed=embed)

    async def send_risk_alert(self, data):
        """Send risk alert to Discord."""
        if not self.channel_id:
            return

        channel = self.bot.get_channel(self.channel_id)
        if not channel:
            return

        alert_data = data['data']
        severity_colors = {
            "low": 0xffff00,      # Yellow
            "medium": 0xff9900,   # Orange
            "high": 0xff0000,     # Red
            "critical": 0x990000  # Dark Red
        }

        embed = discord.Embed(
            title="⚠️ Risk Alert",
            description=alert_data['message'],
            color=severity_colors.get(alert_data['severity'], 0xff0000),
            timestamp=discord.utils.utcnow()
        )
        embed.add_field(name="Severity", value=alert_data['severity'].upper(), inline=True)
        embed.add_field(name="Type", value=alert_data['alert_type'], inline=True)

        await channel.send(embed=embed)

# Bot setup
bot = commands.Bot(command_prefix='!', intents=discord.Intents.default())
trading_client = OptionsBotClient("your_api_key_here")

@bot.event
async def on_ready():
    print(f'{bot.user} has connected to Discord!')
    await trading_client.connect_websocket()

    trading_cog = TradingBot(bot, trading_client)
    await bot.add_cog(trading_cog)
    await trading_cog.setup_websocket_notifications()

bot.run('your_discord_bot_token')
```

This comprehensive API directory provides all the necessary specifications, schemas, client libraries, and integration examples needed for external systems to interact with the Options Trading Bot effectively, ensuring consistent and reliable API consumption across different platforms and programming languages.