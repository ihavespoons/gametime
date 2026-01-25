.PHONY: all build run test test-verbose test-coverage test-coverage-headless test-unit test-headless test-integration test-short test-race clean fmt vet lint check

# Default target
all: test build

# Build the executable
build:
	go build -o gametime .

# Run the game
run:
	go run .

# Run all tests
test:
	go test ./...

# Run tests with verbose output
test-verbose:
	go test ./... -v

# Run tests with coverage report
test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run headless tests with coverage report (excludes graphical components)
test-coverage-headless:
	go test ./internal/core/... ./internal/dungeon/... ./pkg/... ./test/... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run unit tests only (excludes integration tests)
test-unit:
	go test ./pkg/... ./internal/...

# Run unit tests excluding graphical components (for headless environments)
test-headless:
	go test ./internal/core/... ./internal/dungeon/... ./pkg/... ./test/...

# Run integration tests only
test-integration:
	go test ./test/integration/...

# Run tests with short flag (skip long-running tests)
test-short:
	go test ./... -short

# Run tests with race detector
test-race:
	go test ./... -race

# Run benchmarks
bench:
	go test ./... -bench=. -benchmem

# Clean build artifacts
clean:
	rm -f gametime coverage.out coverage.html

# Format code
fmt:
	go fmt ./...

# Vet code for potential issues
vet:
	go vet ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Check all (format, vet, test)
check: fmt vet test
