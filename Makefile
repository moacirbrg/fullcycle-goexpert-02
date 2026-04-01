# Makefile for CEP Race Condition Service

# Variables
BINARY_NAME=cep-race
GO=go
MAIN_FILE=main.go

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build:
	$(GO) build -o $(BINARY_NAME) $(MAIN_FILE)

# Run with custom CEP (usage: make run CEP=20040002)
.PHONY: run
run: build
	./$(BINARY_NAME) $(CEP)

# Test with user's address CEP (91787862 - Rua Irany de Oliveira Sant'Anna)
.PHONY: test
test: build
	./$(BINARY_NAME) 91787862

# Clean build artifacts
.PHONY: clean
clean:
	rm -f $(BINARY_NAME)

# Format code
.PHONY: fmt
fmt:
	$(GO) fmt .

# Run go vet
.PHONY: vet
vet:
	$(GO) vet .

# Download dependencies
.PHONY: deps
deps:
	$(GO) mod download

# Initialize Go modules (if needed)
.PHONY: mod-init
mod-init:
	$(GO) mod init cep-race 2>/dev/null || true

# Help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  make build       - Build the binary"
	@echo "  make run CEP=<cep> - Run with custom CEP"
	@echo "  make test        - Test with user's CEP (91787862)"
	@echo "  make clean       - Remove built binary"
	@echo "  make fmt         - Format Go code"
	@echo "  make vet         - Run go vet"
	@echo "  make deps        - Download dependencies"
	@echo "  make help        - Show this help message"
