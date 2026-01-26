# Test Directory Structure

This directory contains test resources organized to mirror the source structure.

## Directory Layout

```
test/
├── integration/     # Integration tests that test multiple components together
│   ├── core/        # Core package integration tests
│   ├── dungeon/     # Dungeon generation integration tests
│   └── game/        # Game loop integration tests
├── unit/            # Additional unit test resources mirroring source structure
│   ├── core/        # Resources for internal/core tests
│   ├── dungeon/     # Resources for internal/dungeon tests
│   ├── game/        # Resources for internal/game tests
│   ├── config/      # Resources for pkg/config tests
│   └── util/        # Resources for pkg/util tests
├── fixtures/        # Shared test fixtures (JSON, configs, etc.)
└── testdata/        # Test data files
```

## Go Test Conventions

This project follows Go conventions:

1. **Unit tests** are placed alongside source files as `*_test.go`
   - `internal/core/entity.go` -> `internal/core/entity_test.go`

2. **Integration tests** are in `test/integration/`
   - Tests that require multiple packages working together

3. **Test resources** are in `test/unit/` mirroring the source structure
   - Table-driven test cases
   - Mock implementations
   - Test helpers specific to packages

## Running Tests

```bash
# Run all tests
go test ./...

# Run only unit tests
go test ./internal/... ./pkg/...

# Run only integration tests
go test ./test/integration/...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```
