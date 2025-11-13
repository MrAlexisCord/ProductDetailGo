#!/bin/bash
# run.sh - Script to run the API application

echo "Starting TechnicalTestAPI Go application..."

# Check if go is installed
if ! command -v go &> /dev/null; then
    echo "ERROR: Go is not installed or not in PATH"
    echo "Please install Go from https://golang.org/dl/"
    echo "After installation, add Go to your PATH environment variable"
    exit 1
fi

# Check Go version
echo "Go version: $(go version)"

# Set default environment variables if not set
export API_KEY=${API_KEY:-"default-api-key-change-me"}
export CORS_POLICY_NAME=${CORS_POLICY_NAME:-"DefaultPolicy"}
export CORS_ORIGIN=${CORS_ORIGIN:-"*"}
export DEFAULT_CONNECTION=${DEFAULT_CONNECTION:-":memory:"}
export DB_TIMEOUT_IN_MINUTES=${DB_TIMEOUT_IN_MINUTES:-"30"}

echo "Environment variables configured:"
echo "  API_KEY=$API_KEY"
echo "  CORS_ORIGIN=$CORS_ORIGIN"
echo "  DEFAULT_CONNECTION=$DEFAULT_CONNECTION"

# Generate Swagger documentation
echo "Generating Swagger documentation..."
./scripts/generate-docs.sh

# Build the application first
echo "Building application..."
go build cmd/api/main.go
if [ $? -ne 0 ]; then
    echo "ERROR: Build failed"
    exit 1
fi

# Run the application
echo "Starting API server..."
echo "Server will be available at: http://localhost:8080"
echo "Swagger UI will be available at: http://localhost:8080/swagger/index.html"
echo "Press Ctrl+C to stop the server"
echo

go run ./cmd/api/main.go