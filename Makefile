.PHONY: help setup fmt lint test test-short test-race ci build clean pre-commit install-tools

# Default target
.DEFAULT_GOAL := help

# Variables
BINARY_NAME=gokorecalc
GO=go
GOFLAGS=-v
LDFLAGS=-w -s
COVERAGE_FILE=coverage.out

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

setup: install-tools ## Setup development environment (run once)
	@echo "Setting up development environment..."
	@$(GO) mod download
	@chmod +x scripts/setup-hooks.sh
	@./scripts/setup-hooks.sh
	@echo "Setup complete! Run 'make help' to see available commands."

install-tools: ## Install development tools
	@echo "Installing development tools..."
	@$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.62.2
	@echo "Tools installed."

fmt: ## Format all Go code with gofmt -s
	@echo "Formatting code..."
	@gofmt -s -w .
	@echo "Code formatted."

lint: ## Run golangci-lint
	@echo "Running linter..."
	@golangci-lint run --timeout=5m
	@echo "Lint passed."

test: ## Run all tests
	@echo "Running tests..."
	@$(GO) test $(GOFLAGS) ./...
	@echo "Tests passed."

test-short: ## Run tests without race detector (faster)
	@echo "Running short tests..."
	@$(GO) test -short $(GOFLAGS) ./...
	@echo "Tests passed."

test-race: ## Run tests with race detector
	@echo "Running tests with race detector..."
	@$(GO) test -race $(GOFLAGS) ./...
	@echo "Tests passed."

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	@$(GO) test -coverprofile=$(COVERAGE_FILE) -covermode=atomic ./...
	@$(GO) tool cover -html=$(COVERAGE_FILE) -o coverage.html
	@echo "Coverage report generated: coverage.html"

ci: fmt lint test-short ## Run full CI checks locally (fmt + lint + test)
	@echo "All CI checks passed! ✅"

pre-commit: fmt lint test-short ## Run pre-commit checks (same as ci)
	@echo "Pre-commit checks passed! Ready to commit. ✅"

build: ## Build the CLI tool
	@echo "Building $(BINARY_NAME)..."
	@$(GO) build -ldflags="$(LDFLAGS)" -o bin/$(BINARY_NAME) ./cmd/gokorecalc
	@echo "Built: bin/$(BINARY_NAME)"

build-all: ## Build for all platforms
	@echo "Building for all platforms..."
	@GOOS=linux GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o bin/$(BINARY_NAME)-linux-amd64 ./cmd/gokorecalc
	@GOOS=linux GOARCH=arm64 $(GO) build -ldflags="$(LDFLAGS)" -o bin/$(BINARY_NAME)-linux-arm64 ./cmd/gokorecalc
	@GOOS=darwin GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o bin/$(BINARY_NAME)-darwin-amd64 ./cmd/gokorecalc
	@GOOS=darwin GOARCH=arm64 $(GO) build -ldflags="$(LDFLAGS)" -o bin/$(BINARY_NAME)-darwin-arm64 ./cmd/gokorecalc
	@GOOS=windows GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o bin/$(BINARY_NAME)-windows-amd64.exe ./cmd/gokorecalc
	@echo "All platform builds complete."

clean: ## Remove build artifacts and test coverage files
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f $(COVERAGE_FILE) coverage.html
	@rm -f *.test
	@rm -f *.out
	@echo "Clean complete."

tidy: ## Run go mod tidy
	@echo "Tidying modules..."
	@$(GO) mod tidy
	@echo "Modules tidied."

update-deps: ## Update all dependencies
	@echo "Updating dependencies..."
	@$(GO) get -u ./...
	@$(GO) mod tidy
	@echo "Dependencies updated. Run 'make ci' to verify."

vet: ## Run go vet
	@echo "Running go vet..."
	@$(GO) vet ./...
	@echo "Vet passed."

check: fmt lint vet test ## Run all checks (fmt + lint + vet + test)
	@echo "All checks passed! ✅"
