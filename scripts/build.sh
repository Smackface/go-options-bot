#!/bin/bash

# Options Trading Bot Build Script

set -e

echo "🚀 Building Options Trading Bot..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.21"

if ! printf '%s\n%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V -C; then
    echo "❌ Go version $GO_VERSION is too old. Required: $REQUIRED_VERSION or later."
    exit 1
fi

echo "✅ Go version $GO_VERSION detected"

# Clean previous builds
echo "🧹 Cleaning previous builds..."
rm -rf build/
mkdir -p build/

# Download dependencies
echo "📦 Downloading dependencies..."
go mod download
go mod tidy

# Run tests
echo "🧪 Running tests..."
go test -v ./...

# Run linter if available
if command -v golangci-lint &> /dev/null; then
    echo "🔍 Running linter..."
    golangci-lint run ./...
else
    echo "⚠️  golangci-lint not found. Skipping linting."
fi

# Build for current platform
echo "🔨 Building for current platform..."
go build -ldflags "-X main.version=$(git describe --tags --always --dirty) -X main.buildTime=$(date -u '+%Y-%m-%d_%H:%M:%S') -X main.commit=$(git rev-parse HEAD)" -o build/options-bot ./cmd/trader

# Build for Linux (production)
echo "🐧 Building for Linux..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-X main.version=$(git describe --tags --always --dirty) -X main.buildTime=$(date -u '+%Y-%m-%d_%H:%M:%S') -X main.commit=$(git rev-parse HEAD)" -o build/options-bot-linux ./cmd/trader

# Build for Windows
echo "🪟 Building for Windows..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "-X main.version=$(git describe --tags --always --dirty) -X main.buildTime=$(date -u '+%Y-%m-%d_%H:%M:%S') -X main.commit=$(git rev-parse HEAD)" -o build/options-bot.exe ./cmd/trader

echo "✅ Build completed successfully!"
echo "📁 Binaries available in build/ directory:"
ls -la build/

echo ""
echo "🎯 Next steps:"
echo "  • Set up your .env file: cp .env.example .env"
echo "  • Configure your API keys in .env"
echo "  • Run the bot: ./build/options-bot"
echo "  • Or run with Docker: make docker && docker-compose up"