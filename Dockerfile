# Multi-stage build for Options Trading Bot

# Build stage
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o options-bot \
    ./cmd/trader

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN adduser -D -s /bin/sh options-bot

# Set working directory
WORKDIR /home/options-bot

# Copy binary from builder stage
COPY --from=builder /app/options-bot .

# Copy configuration templates
COPY --from=builder /app/configs ./configs
COPY --from=builder /app/.env.example .env.example

# Create necessary directories
RUN mkdir -p data logs && \
    chown -R options-bot:options-bot /home/options-bot

# Switch to non-root user
USER options-bot

# Expose port (if needed for health checks or API)
EXPOSE 8080 8081

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8081/health || exit 1

# Set environment variables
ENV APP_ENVIRONMENT=production
ENV LOG_LEVEL=info
ENV DATA_DIR=/home/options-bot/data
ENV LOGS_DIR=/home/options-bot/logs

# Command to run the application
ENTRYPOINT ["./options-bot"]