# Gametime - 2D Roguelike Game

Classic top-down roguelike game built with ebitengine in Go, featuring procedural dungeons and turn-based combat.

## Key Commands
- go run . (start the game)
- go test ./... (run all tests)
- go build -o gametime (build executable)

## Architecture
- main.go - Entry point and game loop
- internal/ - Core game systems (entities, dungeon, combat, etc.)
- assets/ - Game assets from '10k Game Assets/Pixel Art'
- pkg/ - Reusable components and utilities
- Use entity-component system for game objects
- Turn-based game logic with state management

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