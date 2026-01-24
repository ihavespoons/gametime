# Gametime - 2D Roguelike Game

Classic top-down roguelike game built with ebitengine in Go, featuring procedural dungeons and turn-based combat.

## Key Commands
- go run . (start the game)
- go test ./... (run all tests)
- go build -o gametime (build executable)
- make test-coverage (generate coverage report)

## Architecture
- main.go - Entry point and game loop
- internal/ - Core game systems (entities, dungeon, combat, etc.)
- assets/ - Game assets from '10k Game Assets/Pixel Art'
- pkg/ - Reusable components and utilities
- test/ - Integration and end-to-end tests
- Use entity-component system for game objects
- Turn-based game logic with state management

## Testing

### Test Commands
- `make test` - Run all tests
- `make test-verbose` - Run tests with verbose output
- `make test-coverage` - Generate HTML coverage report
- `make test-unit` - Run unit tests only (pkg/ and internal/)
- `make test-integration` - Run integration tests only (test/)
- `make test-short` - Skip long-running tests
- `make test-race` - Run with race detector
- `make bench` - Run benchmarks with memory stats

### Test Structure
- Unit tests: Located alongside source files (*_test.go)
- Integration tests: Located in test/integration/
- Test utilities: pkg/testutil/ provides common helpers

### Testing Patterns
- Use table-driven tests for multiple test cases
- Use testify/assert for cleaner assertions
- Use t.Run() for subtests to group related tests
- Use t.Parallel() for parallelizable tests
- Use t.Helper() in test helper functions

### Test Utilities (pkg/testutil)
- AssertPanic/AssertNoPanic - Verify panic behavior
- InRange/AssertInRange - Range validation
- Point - 2D coordinate for testing
- Rect - Rectangle with Contains/Intersects methods

## Running the Application
- Type: desktop game
- Start: go run .
- Controls: Arrow keys/WASD for movement, Space for actions

## Constraints
- Use ebitengine for all rendering and input
- Maintain 60 FPS with efficient tile rendering
- Keep save/load functionality in mind for future expansion
- Use pixel art assets consistently
- Implement proper collision detection for grid-based movement