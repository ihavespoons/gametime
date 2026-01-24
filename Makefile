.PHONY: all build run test test-verbose test-coverage clean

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
