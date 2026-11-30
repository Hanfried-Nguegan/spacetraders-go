
# ============================================================
# Galactic Mission Control
# Development Tooling
# ============================================================

# Application configuration
APP_NAME := spacetraders
BUILD_DIR := bin
MAIN_PACKAGE := ./cmd/spacetraders

# Go toolchain
GO ?= go
GOFMT ?= gofmt

# Security tooling
GITLEAKS ?= gitleaks

# Coverage artifacts
COVERAGE_PROFILE := coverage.out
COVERAGE_REPORT := coverage.html

# Default target
.DEFAULT_GOAL := help

.PHONY: help build run test race fmt fmt-check vet coverage check clean secrets-check secrets-history

# ============================================================
# Help
# ============================================================

help:
	@echo "Galactic Mission Control - Development Commands"
	@echo ""
	@echo "Application:"
	@echo "  make build            Build the application"
	@echo "  make run              Run the application"
	@echo ""
	@echo "Testing:"
	@echo "  make test             Run automated tests"
	@echo "  make race             Run race detection"
	@echo "  make coverage         Generate coverage reports"
	@echo ""
	@echo "Code quality:"
	@echo "  make fmt              Format Go source files"
	@echo "  make fmt-check        Check source formatting"
	@echo "  make vet              Run static analysis"
	@echo "  make check            Run all Go quality gates"
	@echo ""
	@echo "Security:"
	@echo "  make secrets-check    Scan staged changes for credentials"
	@echo "  make secrets-history  Scan Git history for credentials"
	@echo ""
	@echo "Utilities:"
	@echo "  make help             Show available commands"
	@echo "  make clean            Remove generated artifacts"

# ============================================================
# Application lifecycle
# ============================================================

build:
	mkdir -p "$(BUILD_DIR)"
	$(GO) build -o "$(BUILD_DIR)/$(APP_NAME)" $(MAIN_PACKAGE)

run:
	$(GO) run $(MAIN_PACKAGE)

# ============================================================
# Testing
# ============================================================

test:
	$(GO) test -v -count=1 ./...

race:
	$(GO) test -race -count=1 ./...

coverage:
	$(GO) test -count=1 -covermode=atomic -coverpkg=./... -coverprofile="$(COVERAGE_PROFILE)" ./...
	$(GO) tool cover -func="$(COVERAGE_PROFILE)"
	$(GO) tool cover -html="$(COVERAGE_PROFILE)" -o "$(COVERAGE_REPORT)"

# ============================================================
# Code quality
# ============================================================

fmt:
	$(GO) fmt ./...

fmt-check:
	@unformatted=$$($(GOFMT) -l .) || exit 1; \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet:
	$(GO) vet ./...

# ============================================================
# Quality gates
# ============================================================

check:
	$(MAKE) fmt-check
	$(MAKE) vet
	$(MAKE) test
	$(MAKE) race
	$(MAKE) build
	@echo ""
	@echo "All quality gates passed successfully."

# ============================================================
# Security
# ============================================================

secrets-check:
	@command -v "$(GITLEAKS)" >/dev/null 2>&1 || { \
		echo "Gitleaks is required. Install it before scanning."; \
		exit 1; \
	}
	$(GITLEAKS) git --pre-commit --staged --redact=100 .

secrets-history:
	@command -v "$(GITLEAKS)" >/dev/null 2>&1 || { \
		echo "Gitleaks is required. Install it before scanning."; \
		exit 1; \
	}
	$(GITLEAKS) git --log-opts="--all" --redact=100 .

# ============================================================
# Cleanup
# ============================================================

clean:
	rm -f "$(BUILD_DIR)/$(APP_NAME)"
	rm -f "$(COVERAGE_PROFILE)" "$(COVERAGE_REPORT)"
