# Makefile para TechnicalTestAPI Go

.PHONY: help build test test-unit test-integration test-coverage test-watch clean deps docs

# Variables
APP_NAME := technical-test-api
COVERAGE_DIR := tests/coverage
COVERAGE_PROFILE := $(COVERAGE_DIR)/profiles/coverage.out
COVERAGE_HTML := $(COVERAGE_DIR)/reports/coverage.html
TEST_TIMEOUT := 30s

# Help command
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Build commands
build: ## Build the application
	@echo "📦 Building application..."
	go build -o bin/$(APP_NAME) cmd/api/main.go

deps: ## Install dependencies
	@echo "📥 Installing dependencies..."
	go mod download
	go mod tidy

# Documentation
docs: ## Generate Swagger documentation
	@echo "📚 Generating Swagger documentation..."
	swag init -g cmd/api/main.go -o ./docs --parseDependency --parseInternal

# Testing commands
test: test-unit ## Run all tests

test-unit: ## Run unit tests only
	@echo "🧪 Running unit tests..."
	go test ./tests/unit/... -v -timeout $(TEST_TIMEOUT)

test-integration: ## Run integration tests only
	@echo "🔗 Running integration tests..."
	go test ./tests/integration/... -v -timeout $(TEST_TIMEOUT)

test-coverage: ## Run unit tests with coverage report
	@echo "📊 Running unit tests with coverage..."
	@mkdir -p $(COVERAGE_DIR)/profiles $(COVERAGE_DIR)/reports
	go test -coverprofile=$(COVERAGE_PROFILE) -coverpkg=./internal/... ./tests/unit/...
	go tool cover -html=$(COVERAGE_PROFILE) -o $(COVERAGE_HTML)
	go tool cover -func=$(COVERAGE_PROFILE) | grep "total:" | awk '{print "Total Coverage: " $$3}'
	@echo "📈 Coverage report generated:"
	@echo "  HTML: $(COVERAGE_HTML)"
	@echo "  Profile: $(COVERAGE_PROFILE)"

test-coverage-ci: ## Run coverage for CI (with XML output)
	@echo "📊 Running coverage for CI..."
	@mkdir -p $(COVERAGE_DIR)/profiles $(COVERAGE_DIR)/reports
	go test -coverprofile=$(COVERAGE_PROFILE) -coverpkg=./internal/... ./tests/unit/...
	go tool cover -func=$(COVERAGE_PROFILE)
	go install github.com/axw/gocov/gocov@latest
	go install github.com/AlekSi/gocov-xml@latest
	gocov convert $(COVERAGE_PROFILE) | gocov-xml > $(COVERAGE_DIR)/reports/coverage.xml

test-watch: ## Run tests in watch mode (requires gotestsum)
	@echo "👀 Running tests in watch mode..."
	@which gotestsum > /dev/null || (echo "Installing gotestsum..." && go install gotest.tools/gotestsum@latest)
	gotestsum --watch -- ./tests/unit/...

test-verbose: ## Run tests with verbose output
	@echo "🔍 Running unit tests (verbose)..."
	go test ./tests/unit/... -v -count=1 -timeout $(TEST_TIMEOUT)

test-race: ## Run tests with race detection
	@echo "🏃 Running unit tests with race detection..."
	go test ./tests/unit/... -race -timeout $(TEST_TIMEOUT)

test-bench: ## Run benchmark tests
	@echo "⚡ Running benchmark tests..."
	go test ./tests/unit/... -bench=. -benchmem

# Coverage analysis commands
coverage-report: test-coverage ## Generate and open coverage report
	@echo "🌐 Opening coverage report in browser..."
	@if command -v xdg-open > /dev/null; then \
		xdg-open $(COVERAGE_HTML); \
	elif command -v open > /dev/null; then \
		open $(COVERAGE_HTML); \
	elif command -v start > /dev/null; then \
		start $(COVERAGE_HTML); \
	else \
		echo "Coverage report generated at: $(COVERAGE_HTML)"; \
	fi

coverage-func: test-coverage ## Show coverage by function
	@echo "📊 Coverage by function:"
	go tool cover -func=$(COVERAGE_PROFILE)

coverage-check: test-coverage ## Check if coverage meets minimum threshold
	@echo "✅ Checking coverage threshold..."
	@COVERAGE=$$(go tool cover -func=$(COVERAGE_PROFILE) | grep "total:" | awk '{print $$3}' | sed 's/%//'); \
	THRESHOLD=95; \
	if [ $$(echo "$$COVERAGE >= $$THRESHOLD" | bc -l) -eq 1 ]; then \
		echo "✅ Coverage $$COVERAGE% meets threshold ($$THRESHOLD%)"; \
	else \
		echo "❌ Coverage $$COVERAGE% below threshold ($$THRESHOLD%)"; \
		exit 1; \
	fi

# Quality commands
lint: ## Run linter
	@echo "🔍 Running linter..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run

fmt: ## Format code
	@echo "✨ Formatting code..."
	go fmt ./...

vet: ## Run go vet
	@echo "🔍 Running go vet..."
	go vet ./...

# Mock generation
generate-mocks: ## Generate mocks for interfaces
	@echo "🎭 Generating mocks..."
	@which mockgen > /dev/null || (echo "Installing mockgen..." && go install github.com/golang/mock/mockgen@latest)
	mockgen -source=internal/application/contracts/cqrs.go -destination=tests/testutils/mocks/mock_contracts.go -package=mocks
	mockgen -source=internal/application/contracts/persistence/repositories.go -destination=tests/testutils/mocks/mock_repositories.go -package=mocks
	mockgen -source=internal/application/contracts/persistence/unit_of_work.go -destination=tests/testutils/mocks/mock_unit_of_work.go -package=mocks

# Development commands
run: ## Run the application
	@echo "🚀 Starting application..."
	go run cmd/api/main.go

run-dev: ## Run with air for hot reload (requires air)
	@echo "🔥 Starting application with hot reload..."
	@which air > /dev/null || (echo "Installing air..." && go install github.com/cosmtrek/air@latest)
	air

# Cleanup commands
clean: ## Clean build artifacts and test cache
	@echo "🧹 Cleaning up..."
	go clean -testcache
	rm -rf bin/
	rm -rf $(COVERAGE_DIR)/

clean-deps: ## Clean and reinstall dependencies
	@echo "🧹 Cleaning dependencies..."
	go mod tidy
	go clean -modcache
	go mod download

# CI/CD commands
ci-test: deps test-coverage-ci lint vet ## Run CI test pipeline
	@echo "🎯 CI test pipeline completed"

ci-build: deps build docs ## Run CI build pipeline
	@echo "🎯 CI build pipeline completed"

# Development setup
setup-dev: deps generate-mocks docs ## Setup development environment
	@echo "🛠️  Development environment ready!"
	@echo "📚 Available commands:"
	@echo "  make test          - Run unit tests"
	@echo "  make test-coverage - Run tests with coverage"
	@echo "  make test-watch    - Run tests in watch mode"
	@echo "  make run           - Start application"
	@echo "  make docs          - Generate documentation"

# Install development tools
install-tools: ## Install development tools
	@echo "🛠️  Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install gotest.tools/gotestsum@latest
	go install github.com/golang/mock/mockgen@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/axw/gocov/gocov@latest
	go install github.com/AlekSi/gocov-xml@latest