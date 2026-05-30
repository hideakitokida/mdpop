# Makefile for mdpop
# Usage: make help

BINARY_NAME   := mdpop
MODULE_PATH   := github.com/hideakitokida/mdpop
BUILD_DIR     := ./dist
CMD_DIR       := ./cmd/mdpop
VERSION       := dev
COMMIT        := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE    := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS       := -s -w \
                 -X $(MODULE_PATH)/internal/cli.version=$(VERSION) \
                 -X $(MODULE_PATH)/internal/cli.commit=$(COMMIT) \
                 -X $(MODULE_PATH)/internal/cli.date=$(BUILD_DATE)

.PHONY: help build test test-cover lint fmt clean snapshot install setup-dashboard

## help: Show this help message (default target)
help:
	@echo "mdpop - available make targets:"
	@echo ""
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@echo ""

## build: Build binary for the current OS/architecture
build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY_NAME) $(CMD_DIR)

## test: Run all unit tests
test:
	go test ./...

## test-cover: Run tests with coverage report
test-cover:
	go test -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report written to coverage.html"

## lint: Run go vet (static analysis)
lint:
	go vet ./...

## fmt: Format all Go source files with gofmt
fmt:
	gofmt -w .

## clean: Remove build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	rm -rf $(BUILD_DIR)

## snapshot: Build a local snapshot using GoReleaser (does not publish)
snapshot:
	goreleaser release --snapshot --clean

## install: Install binary to $GOPATH/bin
install:
	go install -ldflags "$(LDFLAGS)" $(CMD_DIR)

## setup-dashboard: Install Python dashboard dependencies (textual, watchdog)
setup-dashboard:
	pip install textual watchdog
