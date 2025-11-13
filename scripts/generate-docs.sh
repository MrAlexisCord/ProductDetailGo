#!/bin/bash
# generate-docs.sh - Script to generate Swagger documentation

echo "Generating Swagger documentation..."

# Check if swag is installed
if ! command -v swag &> /dev/null; then
    echo "Installing swag CLI..."
    go install github.com/swaggo/swag/cmd/swag@latest
fi

# Generate swagger documentation
echo "Running swag init..."
swag init -g cmd/api/main.go -o ./docs --parseDependency --parseInternal

echo "Swagger documentation generated successfully!"
echo "Available endpoints:"
echo "  - Swagger UI: http://localhost:8080/swagger/index.html"
echo "  - Swagger JSON: http://localhost:8080/swagger/doc.json"
echo "  - API Documentation: ./docs/"