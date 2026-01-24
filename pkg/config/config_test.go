package config

import (
	"testing"
)

func TestConstants(t *testing.T) {
	if ScreenWidth <= 0 {
		t.Errorf("ScreenWidth = %d, want positive value", ScreenWidth)
	}

	if ScreenHeight <= 0 {
		t.Errorf("ScreenHeight = %d, want positive value", ScreenHeight)
	}

	if TileSize <= 0 {
		t.Errorf("TileSize = %d, want positive value", TileSize)
	}
}

func TestScreenDivisibleByTileSize(t *testing.T) {
	if ScreenWidth%TileSize != 0 {
		t.Errorf("ScreenWidth (%d) should be divisible by TileSize (%d)", ScreenWidth, TileSize)
	}

	if ScreenHeight%TileSize != 0 {
		t.Errorf("ScreenHeight (%d) should be divisible by TileSize (%d)", ScreenHeight, TileSize)
	}
}

func TestTileGridDimensions(t *testing.T) {
	tilesX := TilesX()
	tilesY := TilesY()

	if tilesX <= 0 {
		t.Errorf("TilesX() = %d, want positive value", tilesX)
	}

	if tilesY <= 0 {
		t.Errorf("TilesY() = %d, want positive value", tilesY)
	}

	// Verify calculations
	if tilesX != 25 {
		t.Errorf("TilesX() = %d, want 25 (800/32)", tilesX)
	}

	if tilesY != 20 {
		t.Errorf("TilesY() = %d, want 20 (640/32)", tilesY)
	}
}
