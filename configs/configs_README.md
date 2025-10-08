# configs/ Directory - Configuration Files & Templates

## Purpose & Responsibility

The `configs/` directory contains **configuration files, templates, and environment-specific settings** for the Options Trading Bot. This directory serves as the central repository for all configuration artifacts that control application behavior across different environments (development, staging, production) and deployment scenarios.

## Architecture Role

In Clean Architecture, this represents part of the **Frameworks & Drivers** layer, specifically:

- **Environment Configuration**: Settings for different deployment environments
- **Infrastructure Configuration**: External service configurations and connection details
- **Deployment Artifacts**: Configuration files for containerization and orchestration
- **Template Library**: Reusable configuration templates for different scenarios

## Directory Structure

```
configs/
├── config.yaml              # Main application configuration template
├── development.yaml          # Development environment overrides
├── staging.yaml             # Staging environment overrides
├── production.yaml          # Production environment overrides
├── docker/                  # Docker-specific configurations
│   ├── docker-compose.yml      # Development Docker Compose
│   ├── docker-compose.prod.yml # Production Docker Compose
│   └── Dockerfile.multi-stage  # Multi-stage production Dockerfile
├── kubernetes/              # Kubernetes deployment configurations
│   ├── namespace.yaml          # Kubernetes namespace definition
│   ├── configmap.yaml         # ConfigMap for application settings
│   ├── secret.yaml            # Secret template (without actual secrets)
│   ├── deployment.yaml        # Application deployment
│   ├── service.yaml           # Service definition
│   └── ingress.yaml           # Ingress configuration
├── monitoring/              # Monitoring and observability configs
│   ├── prometheus.yml         # Prometheus configuration
│   ├── grafana/              # Grafana dashboards and configs
│   └── alertmanager.yml      # Alert manager configuration
├── logging/                 # Logging configurations
│   ├── logstash.conf         # Logstash pipeline configuration
│   └── filebeat.yml          # Filebeat log shipping
└── examples/                # Example configurations and templates
    ├── api-keys.env.example    # API key configuration example
    ├── trading-params.yaml     # Trading parameter examples
    └── risk-limits.yaml       # Risk management configuration examples
```

## Core Configuration Files

### 1. Main Application Configuration (config.yaml)

```yaml
# Options Trading Bot - Main Configuration Template
# This file contains the complete configuration structure with default values
# Environment-specific files override these defaults

app:
  name: "options-bot"
  version: "1.0.0"
  environment: "development"  # overridden by env-specific configs
  debug: true
  port: 8080
  timeout: "30s"
  graceful_shutdown_timeout: "30s"

# Market configuration - defines trading hours and calendar
market:
  timezone: "America/New_York"
  market_open: "09:30"
  market_close: "16:00"
  pre_market_open: "04:00"
  post_market_close: "20:00"
  trading_days:
    - "Monday"
    - "Tuesday"
    - "Wednesday"
    - "Thursday"
    - "Friday"
  holidays: []  # Populated with actual market holidays

# Trading strategy and execution settings
trading:
  paper_trading: true  # Safety default - overridden in production
  initial_balance: 10000.0
  max_positions: 10

  position_sizing:
    default_quantity: 1
    max_risk_per_trade: 0.02      # 2% maximum risk per trade
    max_portfolio_risk: 0.10      # 10% maximum portfolio risk
    position_size_method: "fixed"

  risk_management:
    profit_target_multiplier: 2.0  # 100% profit target
    stop_loss_percentage: 0.6      # 60% of entry price
    max_drawdown: 0.20            # 20% maximum drawdown
    daily_loss_limit: 500.0       # $500 daily loss limit
    max_holding_period: "24h"      # Maximum position holding time

  strategy:
    name: "fotm_mispricing"
    stock_movement_threshold: 0.02  # 2% minimum stock movement
    fotm_threshold: 0.20           # 20% move required for FOTM
    mispricing_confidence: 0.70    # 70% minimum confidence
    scan_interval: "30s"           # Market scanning frequency
    analysis_interval: "60s"       # Analysis execution frequency
    position_monitor_interval: "15s" # Position monitoring frequency

  options_filter:
    min_days_to_expiry: 20        # Minimum 20 days to expiration
    max_days_to_expiry: 45        # Maximum 45 days to expiration
    min_volume: 10                # Minimum daily volume
    min_open_interest: 10         # Minimum open interest
    min_bid_price: 0.05           # Minimum $0.05 bid price
    max_bid_ask_spread: 0.50      # Maximum $0.50 bid-ask spread
    min_implied_vol: 0.10         # Minimum 10% implied volatility
    max_implied_vol: 2.00         # Maximum 200% implied volatility

# Market data provider configuration
data:
  primary:
    name: "polygon"
    api_key: "${PRIMARY_API_KEY}"  # Loaded from environment
    api_secret: "${PRIMARY_API_SECRET}"
    base_url: "https://api.polygon.io"
    rate_limit: 5                  # Requests per second
    timeout: "10s"
    retry_count: 3
    retry_delay: "1s"
    circuit_breaker:
      failure_threshold: 5
      recovery_timeout: "30s"
    endpoints:
      stock_price: "/v2/aggs/ticker/{symbol}/prev"
      options_chain: "/v3/reference/options/contracts"
      market_status: "/v1/marketstatus/now"

  secondary:
    name: "tradier"
    api_key: "${SECONDARY_API_KEY}"
    api_secret: "${SECONDARY_API_SECRET}"
    base_url: "https://api.tradier.com"
    rate_limit: 10
    timeout: "10s"
    retry_count: 3
    retry_delay: "1s"
    endpoints:
      stock_price: "/v1/markets/quotes"
      options_chain: "/v1/markets/options/chains"
      market_status: "/v1/markets/clock"

  cache:
    enabled: true
    ttl: "5m"              # 5 minute cache TTL
    max_size: 1000         # Maximum cached items
    cleanup_interval: "10m" # Cache cleanup frequency

# Data storage and persistence configuration
storage:
  data_dir: "./data"
  logs_dir: "./logs"
  trade_log_file: "trades.json"
  state_file: "state.json"
  backup_enabled: true
  backup_interval: "1h"    # Hourly backups
  max_backups: 24          # Keep 24 hourly backups
  compression: true        # Compress backup files
  encryption: false        # Encryption disabled by default

# Logging configuration
logging:
  level: "info"           # debug/info/warn/error
  format: "json"          # json/text
  output: "both"          # stdout/file/both
  file: "options-bot.log"
  max_size: 100           # MB
  max_backups: 10         # Number of backup files
  max_age: 30             # Days to retain logs
  compress: true          # Compress old logs

# Health check and monitoring
health:
  enabled: true
  port: 8081
  path: "/health"
  timeout: "5s"
  detailed: false         # Include detailed component health

# Metrics and monitoring
metrics:
  enabled: false          # Disabled by default
  port: 8082
  path: "/metrics"
  prometheus_gateway: ""  # Prometheus pushgateway URL

# Security configuration
security:
  api_key_rotation: false # Automatic API key rotation
  audit_logging: true     # Enable audit trail
  rate_limiting: true     # Enable rate limiting
  encryption_at_rest: false # Data encryption
```

### 2. Environment-Specific Configurations

#### Development Configuration (development.yaml)

```yaml
# Development Environment Configuration
# Overrides main config.yaml for development-specific settings

app:
  environment: "development"
  debug: true
  port: 8080

trading:
  paper_trading: true        # Always paper trading in development
  initial_balance: 10000.0   # Smaller initial balance for testing
  max_positions: 5           # Limited positions for development

  strategy:
    scan_interval: "10s"     # Faster scanning for development
    analysis_interval: "30s" # Faster analysis for development

data:
  primary:
    rate_limit: 2            # Lower rate limit to avoid API quota issues
    timeout: "30s"           # Longer timeout for debugging

  cache:
    ttl: "1m"               # Shorter cache TTL for fresh data during testing
    max_size: 100           # Smaller cache size

storage:
  backup_interval: "10m"    # More frequent backups for development
  max_backups: 6            # Fewer backups to save space

logging:
  level: "debug"            # Verbose logging for development
  format: "text"            # Human-readable format
  output: "stdout"          # Console output only

health:
  detailed: true            # Detailed health checks for debugging

metrics:
  enabled: true             # Enable metrics for development monitoring
```

#### Production Configuration (production.yaml)

```yaml
# Production Environment Configuration
# Optimized for performance, security, and reliability

app:
  environment: "production"
  debug: false
  port: 8080
  timeout: "10s"            # Stricter timeouts

trading:
  paper_trading: false      # LIVE TRADING - Only change when ready!
  initial_balance: 50000.0  # Production capital
  max_positions: 20         # Higher position limit

  risk_management:
    max_drawdown: 0.15      # Stricter drawdown limit (15%)
    daily_loss_limit: 1000.0 # Higher daily limit

  strategy:
    mispricing_confidence: 0.75 # Higher confidence threshold
    scan_interval: "30s"    # Standard scanning interval
    analysis_interval: "60s" # Standard analysis interval

data:
  primary:
    rate_limit: 5           # Full rate limit utilization
    timeout: "10s"          # Production timeout

  cache:
    ttl: "5m"              # Balanced cache TTL
    max_size: 2000         # Larger cache for performance

storage:
  backup_interval: "1h"    # Standard backup frequency
  max_backups: 48          # 48 hours of backups
  compression: true        # Always compress in production
  encryption: true         # Enable encryption for production

logging:
  level: "info"            # Production logging level
  format: "json"           # Structured logging for monitoring
  output: "both"           # Both file and stdout

security:
  api_key_rotation: true   # Enable API key rotation
  audit_logging: true      # Full audit trail
  rate_limiting: true      # Enable all security features
  encryption_at_rest: true # Encrypt sensitive data

health:
  detailed: false          # Basic health checks only

metrics:
  enabled: true            # Enable metrics collection
  prometheus_gateway: "http://prometheus-gateway:9091"
```

## Docker Configuration

### Development Docker Compose (docker/docker-compose.yml)

```yaml
# Development Docker Compose Configuration
version: '3.8'

services:
  options-bot:
    build:
      context: ..
      dockerfile: Dockerfile
    container_name: options-bot-dev
    environment:
      - APP_ENVIRONMENT=development
      - CONFIG_FILE=/app/configs/development.yaml
    env_file:
      - ../.env
    volumes:
      - ../data:/app/data
      - ../logs:/app/logs
      - ../configs:/app/configs:ro
    ports:
      - "8080:8080"  # Main application
      - "8081:8081"  # Health checks
      - "8082:8082"  # Metrics
    networks:
      - options-bot-network
    depends_on:
      - redis
      - prometheus

  redis:
    image: redis:7-alpine
    container_name: options-bot-redis-dev
    ports:
      - "6379:6379"
    volumes:
      - redis-data:/data
    networks:
      - options-bot-network

  prometheus:
    image: prom/prometheus:latest
    container_name: options-bot-prometheus-dev
    ports:
      - "9090:9090"
    volumes:
      - ./monitoring/prometheus.yml:/etc/prometheus/prometheus.yml:ro
      - prometheus-data:/prometheus
    networks:
      - options-bot-network

  grafana:
    image: grafana/grafana:latest
    container_name: options-bot-grafana-dev
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin123
    volumes:
      - grafana-data:/var/lib/grafana
      - ./monitoring/grafana:/etc/grafana/provisioning:ro
    networks:
      - options-bot-network
    depends_on:
      - prometheus

volumes:
  redis-data:
  prometheus-data:
  grafana-data:

networks:
  options-bot-network:
    driver: bridge
```

## Kubernetes Configuration

### Application Deployment (kubernetes/deployment.yaml)

```yaml
# Kubernetes Deployment Configuration
apiVersion: apps/v1
kind: Deployment
metadata:
  name: options-bot
  namespace: options-trading
  labels:
    app: options-bot
    version: v1
spec:
  replicas: 2
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: options-bot
  template:
    metadata:
      labels:
        app: options-bot
        version: v1
    spec:
      serviceAccountName: options-bot
      securityContext:
        runAsUser: 1000
        runAsGroup: 1000
        fsGroup: 1000
      containers:
      - name: options-bot
        image: options-bot:latest
        imagePullPolicy: Always
        ports:
        - containerPort: 8080
          name: http
        - containerPort: 8081
          name: health
        - containerPort: 8082
          name: metrics
        env:
        - name: APP_ENVIRONMENT
          value: "production"
        - name: CONFIG_FILE
          value: "/app/configs/production.yaml"
        envFrom:
        - secretRef:
            name: options-bot-secrets
        - configMapRef:
            name: options-bot-config
        volumeMounts:
        - name: config-volume
          mountPath: /app/configs
          readOnly: true
        - name: data-volume
          mountPath: /app/data
        - name: logs-volume
          mountPath: /app/logs
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 5
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 5
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 2
      volumes:
      - name: config-volume
        configMap:
          name: options-bot-config
      - name: data-volume
        persistentVolumeClaim:
          claimName: options-bot-data
      - name: logs-volume
        emptyDir: {}
      nodeSelector:
        node-type: trading
      tolerations:
      - key: "trading-workload"
        operator: "Equal"
        value: "true"
        effect: "NoSchedule"
```

### ConfigMap (kubernetes/configmap.yaml)

```yaml
# Kubernetes ConfigMap for Application Configuration
apiVersion: v1
kind: ConfigMap
metadata:
  name: options-bot-config
  namespace: options-trading
data:
  production.yaml: |
    app:
      environment: "production"
      debug: false
      port: 8080

    trading:
      paper_trading: false
      initial_balance: 100000.0
      max_positions: 50

      risk_management:
        max_drawdown: 0.10
        daily_loss_limit: 2000.0

    data:
      cache:
        ttl: "10m"
        max_size: 5000

    storage:
      data_dir: "/app/data"
      logs_dir: "/app/logs"
      backup_enabled: true
      backup_interval: "30m"

    logging:
      level: "info"
      format: "json"
      output: "both"

    health:
      enabled: true
      port: 8081
      detailed: false

    metrics:
      enabled: true
      port: 8082

  watchlist.txt: |
    AAPL
    GOOGL
    MSFT
    TSLA
    NVDA
    AMD
    INTC
    META
    AMZN
    NFLX
```

## Monitoring Configuration

### Prometheus Configuration (monitoring/prometheus.yml)

```yaml
# Prometheus Configuration for Options Trading Bot
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:
  - "alert_rules.yml"

alerting:
  alertmanagers:
    - static_configs:
        - targets:
          - alertmanager:9093

scrape_configs:
  - job_name: 'options-bot'
    static_configs:
      - targets: ['options-bot:8082']
    scrape_interval: 5s
    metrics_path: /metrics
    scrape_timeout: 3s

  - job_name: 'node-exporter'
    static_configs:
      - targets: ['node-exporter:9100']

  - job_name: 'redis'
    static_configs:
      - targets: ['redis-exporter:9121']
```

## Example Configurations

### API Keys Example (.env.example)

```bash
# Options Trading Bot - Environment Variables Example
# Copy this file to .env and fill in your actual values

# Application Configuration
APP_NAME=options-bot
APP_VERSION=1.0.0
APP_ENVIRONMENT=development
APP_DEBUG=true

# Market Data API Keys (Primary Provider)
PRIMARY_DATA_PROVIDER=polygon
PRIMARY_API_KEY=your_polygon_api_key_here
PRIMARY_API_SECRET=your_polygon_api_secret_here

# Market Data API Keys (Secondary Provider)
SECONDARY_DATA_PROVIDER=tradier
SECONDARY_API_KEY=your_tradier_api_key_here
SECONDARY_API_SECRET=your_tradier_api_secret_here

# Trading Configuration
PAPER_TRADING=true
INITIAL_BALANCE=10000.00
MAX_POSITIONS=10

# Risk Management
MAX_RISK_PER_TRADE=0.02
MAX_PORTFOLIO_RISK=0.10
PROFIT_TARGET_MULTIPLIER=2.0
STOP_LOSS_PERCENTAGE=0.6

# Storage Configuration
DATA_DIR=./data
LOGS_DIR=./logs
BACKUP_ENABLED=true

# Security
ENCRYPTION_KEY=your_32_character_encryption_key_here
JWT_SECRET=your_jwt_secret_key_here

# Database (if using database storage)
# DB_HOST=localhost
# DB_PORT=5432
# DB_NAME=options_bot
# DB_USER=options_bot
# DB_PASSWORD=your_secure_password_here

# Monitoring
PROMETHEUS_ENABLED=true
GRAFANA_PASSWORD=your_grafana_password_here

# Notification Configuration (optional)
SLACK_WEBHOOK_URL=https://hooks.slack.com/your/webhook/url
EMAIL_SMTP_HOST=smtp.gmail.com
EMAIL_SMTP_PORT=587
EMAIL_USERNAME=your_email@gmail.com
EMAIL_PASSWORD=your_app_password
```

## Configuration Best Practices

### 1. Environment Variable Substitution

```yaml
# Use environment variables for sensitive data
database:
  host: "${DB_HOST:-localhost}"
  port: ${DB_PORT:-5432}
  username: "${DB_USER}"
  password: "${DB_PASSWORD}"

# Provide defaults for non-sensitive values
logging:
  level: "${LOG_LEVEL:-info}"
  format: "${LOG_FORMAT:-json}"
```

### 2. Configuration Validation

```yaml
# Include validation rules in configuration comments
trading:
  # Must be between 0.01 and 0.10 (1% to 10%)
  max_risk_per_trade: 0.02

  # Must be positive integer, recommended 5-50
  max_positions: 10

  # Must be greater than 1.0, typical range 1.5-3.0
  profit_target_multiplier: 2.0
```

### 3. Configuration Documentation

Each configuration file includes comprehensive documentation:

```yaml
# Section: Risk Management Configuration
# Description: Controls trading risk through position sizing and exposure limits
# Dependencies: Requires trading.paper_trading to be properly set
# Validation: All percentage values must be between 0.0 and 1.0
risk_management:
  # Maximum percentage of portfolio at risk per trade (0.01 = 1%)
  max_risk_per_trade: 0.02

  # Maximum total portfolio risk exposure (0.10 = 10%)
  max_portfolio_risk: 0.10

  # Profit target as multiple of entry price (2.0 = 100% gain)
  profit_target_multiplier: 2.0
```

This comprehensive configuration management system ensures that the Options Trading Bot can be deployed and operated consistently across different environments while maintaining security, flexibility, and operational control.