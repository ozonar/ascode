.PHONY: clean install-deps build test lint fmt help

# Environment
GO ?= /usr/lib/go-1.23/bin/go
GOOS ?= $(shell $(GO) env GOOS)
GOARCH ?= $(shell $(GO) env GOARCH)

# Build variables
BINARY_NAME=code-rag
BUILD_DIR=bin
OUTPUT_FILE=$(BUILD_DIR)/$(BINARY_NAME)

# LanceDB native libraries
LANCEDB_LIB_DIR=lib/linux_amd64
LANCEDB_INCLUDE_DIR=include
CGO_CFLAGS=-I$(abspath $(LANCEDB_INCLUDE_DIR))
CGO_LDFLAGS=$(abspath $(LANCEDB_LIB_DIR)/liblancedb_go.so)

# Default target
.DEFAULT_GOAL := help

##@ General

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

##@ Development

install-deps: ## Download and install Go dependencies
	@echo "📦 Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy

build: ## Build the binary
	@echo "🔨 Building $(BINARY_NAME)..."
	mkdir -p $(BUILD_DIR)
	CGO_ENABLED=1 CGO_CFLAGS="$(CGO_CFLAGS)" CGO_LDFLAGS="$(CGO_LDFLAGS)" $(GO) build -o $(OUTPUT_FILE) ./cmd/code-rag
	@echo "✅ Build complete: $(OUTPUT_FILE)"

fmt: ## Format code
	@echo "🎨 Formatting code..."
	$(GO) fmt ./...

lint: ## Run linter
	@echo "🔍 Running linter..."
	golangci-lint run ./...

test: ## Run tests
	@echo "🧪 Running tests..."
	$(GO) test -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

test-verbose: ## Run tests with verbose output
	@echo "🧪 Running tests (verbose)..."
	$(GO) test -v -race ./...

coverage: ## Generate coverage report
	@echo "📊 Generating coverage report..."
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out

##@ CLI

start: build ## Run configuration wizard
	@./$(OUTPUT_FILE) start

add-repo: build ## Add new repository
	@./$(OUTPUT_FILE) add-repo

index: build ## Index missing/changed files
	@./$(OUTPUT_FILE) index

reindex: build ## Full reindexing
	@./$(OUTPUT_FILE) reindex

serve: build ## Start HTTP server
	@./$(OUTPUT_FILE) serve

serve-mcp: build ## Start MCP server
	@./$(OUTPUT_FILE) serve-mcp

search: build ## Search code (run with QUERY=your_query)
	@./$(OUTPUT_FILE) search --query "$(QUERY)" --limit 5

chat: build ## Chat with RAG (run with QUERY=your_query)
	@./$(OUTPUT_FILE) chat --query "$(QUERY)"

##@ Docker

docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	docker build -t code-rag:latest .

docker-run: ## Run Docker container
	@docker-compose up -d

docker-stop: ## Stop Docker containers
	@docker-compose down

docker-logs: ## Show Docker logs
	@docker-compose logs -f

##@ Utilities

clean: ## Clean build artifacts and database
	@echo "🧹 Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -rf data/
	rm -f .env

distclean: clean ## Deep clean (includes vendor)
	@echo "🔄 Deep cleaning..."
	$(GO) clean -cache
	$(GO) clean -testcache
	rm -rf vendor/
	rm -f coverage.out coverage.html

version: ## Show Go version
	@$(GO) version

check: ## Run all checks
	@make fmt
	@make lint
	@make test

##@ Installation

install-lancedb: ## Download LanceDB native libraries
	@echo "📥 Downloading LanceDB native libraries..."
	curl -sSL https://raw.githubusercontent.com/lancedb/lancedb-go/main/scripts/download-artifacts.sh | bash -s v0.1.2
	@echo "✅ LanceDB libraries downloaded to lib/ and include/"

install: build ## Install binary to GOPATH/bin
	@echo "📦 Installing $(BINARY_NAME)..."
	@cp $(OUTPUT_FILE) $(GOPATH)/bin/
	@echo "✅ Installed to $(GOPATH)/bin/$(BINARY_NAME)"

uninstall: ## Uninstall binary
	@echo "🗑️ Uninstalling $(BINARY_NAME)..."
	@rm -f $(GOPATH)/bin/$(BINARY_NAME)
	@echo "✅ Uninstalled"

.PHONY: help install-deps install-lancedb build fmt lint test test-verbose coverage start add-repo index reindex serve serve-mcp search chat docker-build docker-run docker-stop docker-logs clean distclean version check install uninstall
