// Package integration contains integration tests for the game.
// These tests verify that multiple components work together correctly.
//
// Run integration tests with: go test ./test/integration/...
//
// Note: Tests that require ebiten (game package) are in internal/game/game_test.go
// This package tests cross-package integration without graphics dependencies.
package integration

import (
	"testing"

	"github.com/ihavespoons/gametime/pkg/config"
	"github.com/ihavespoons/gametime/pkg/testutil"
	"github.com/ihavespoons/gametime/pkg/util"
)

// TestConfigConsistency verifies that config values are internally consistent.
func TestConfigConsistency(t *testing.T) {
	// Verify screen is divisible by tile size
	if config.ScreenWidth%config.TileSize != 0 {
		t.Errorf("ScreenWidth (%d) not divisible by TileSize (%d)",
			config.ScreenWidth, config.TileSize)
	}

	if config.ScreenHeight%config.TileSize != 0 {
		t.Errorf("ScreenHeight (%d) not divisible by TileSize (%d)",
			config.ScreenHeight, config.TileSize)
	}

	// Verify TilesX/TilesY match calculated values
	expectedTilesX := config.ScreenWidth / config.TileSize
	expectedTilesY := config.ScreenHeight / config.TileSize

	if config.TilesX() != expectedTilesX {
		t.Errorf("TilesX() = %d, want %d", config.TilesX(), expectedTilesX)
	}

	if config.TilesY() != expectedTilesY {
		t.Errorf("TilesY() = %d, want %d", config.TilesY(), expectedTilesY)
	}
}

// TestUtilAndTestutilIntegration verifies that util and testutil packages
// work together correctly.
func TestUtilAndTestutilIntegration(t *testing.T) {
	// Create a game board rect
	board := testutil.NewRect(0, 0, config.TilesX(), config.TilesY())

	// Test that points within the board are correctly identified
	center := testutil.NewPoint(config.TilesX()/2, config.TilesY()/2)
	if !board.Contains(center) {
		t.Errorf("board should contain center point (%d, %d)", center.X, center.Y)
	}

	// Test Manhattan distance from corner to center
	cornerX, cornerY := 0, 0
	centerX, centerY := config.TilesX()/2, config.TilesY()/2
	dist := util.ManhattanDistance(cornerX, cornerY, centerX, centerY)

	expectedDist := util.Abs(centerX-cornerX) + util.Abs(centerY-cornerY)
	if dist != expectedDist {
		t.Errorf("ManhattanDistance = %d, want %d", dist, expectedDist)
	}
}

// TestClampWithinGameBounds verifies that clamping works correctly
// for game boundary constraints.
func TestClampWithinGameBounds(t *testing.T) {
	maxX := config.TilesX() - 1
	maxY := config.TilesY() - 1

	tests := []struct {
		name   string
		x, y   int
		wantX  int
		wantY  int
	}{
		{"within bounds", 5, 5, 5, 5},
		{"negative x", -5, 5, 0, 5},
		{"negative y", 5, -5, 5, 0},
		{"x too large", 100, 5, maxX, 5},
		{"y too large", 5, 100, 5, maxY},
		{"both negative", -10, -10, 0, 0},
		{"both too large", 100, 100, maxX, maxY},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotX := util.Clamp(tt.x, 0, maxX)
			gotY := util.Clamp(tt.y, 0, maxY)

			if gotX != tt.wantX || gotY != tt.wantY {
				t.Errorf("Clamp(%d, %d) = (%d, %d), want (%d, %d)",
					tt.x, tt.y, gotX, gotY, tt.wantX, tt.wantY)
			}
		})
	}
}

// TestRectIntersectionForCollision verifies rectangle intersection
// for collision detection scenarios.
func TestRectIntersectionForCollision(t *testing.T) {
	// Player at position (5, 5) with size 1x1 tile
	player := testutil.NewRect(5, 5, 1, 1)

	// Various obstacles
	tests := []struct {
		name     string
		obstacle testutil.Rect
		collides bool
	}{
		{"same position", testutil.NewRect(5, 5, 1, 1), true},
		{"adjacent right", testutil.NewRect(6, 5, 1, 1), false},
		{"adjacent below", testutil.NewRect(5, 6, 1, 1), false},
		{"overlapping", testutil.NewRect(5, 5, 2, 2), true},
		{"far away", testutil.NewRect(10, 10, 1, 1), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := player.Intersects(tt.obstacle)
			if got != tt.collides {
				t.Errorf("player.Intersects(obstacle) = %v, want %v", got, tt.collides)
			}
		})
	}
}
