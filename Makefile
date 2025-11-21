# Makefile for pull-request-analyzer MCP server

# Variables
BINARY_NAME := pull-request-analyzer
BIN_DIR := bin
VERSION := $(shell date +%Y%m%d.%H%M%S)
LDFLAGS := -X main.version=$(VERSION)

# Default target
.PHONY: build
build:
	@echo "Building $(BINARY_NAME) version: $(VERSION)"
	@mkdir -p $(BIN_DIR)
	@go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY_NAME)
	@echo "Build complete: $(BIN_DIR)/$(BINARY_NAME) (version: $(VERSION))"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BIN_DIR)
	@echo "Clean complete"

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	@go test ./...

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run linter
.PHONY: lint
lint:
	@echo "Running linter..."
	@golangci-lint run

# Help target
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build  - Build the binary with timestamp version"
	@echo "  clean  - Remove build artifacts"
	@echo "  test   - Run tests"
	@echo "  fmt    - Format code"
	@echo "  lint   - Run linter"
	@echo "  help   - Show this help message"