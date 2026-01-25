package game

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/ihavespoons/gametime/internal/dungeon"
	"github.com/ihavespoons/gametime/pkg/config"
)

func TestNewRenderer(t *testing.T) {
	r := NewRenderer()

	assert.NotNil(t, r)
	assert.Equal(t, config.TileSize, r.tileSize)
	assert.NotNil(t, r.spriteSheets)
	assert.NotNil(t, r.wallTile)
	assert.NotNil(t, r.floorTile)
	assert.NotNil(t, r.corridorTile)
	assert.NotNil(t, r.doorTile)
	assert.NotNil(t, r.stairsUpTile)
	assert.NotNil(t, r.stairsDownTile)
}

func TestRenderer_GetTileSize(t *testing.T) {
	r := NewRenderer()
	assert.Equal(t, config.TileSize, r.GetTileSize())
}

func TestRenderer_ScreenToTile(t *testing.T) {
	r := NewRenderer()

	tests := []struct {
		name                 string
		screenX, screenY     int
		expectedX, expectedY int
	}{
		{"origin", 0, 0, 0, 0},
		{"middle of first tile", 16, 16, 0, 0},
		{"second tile", 32, 0, 1, 0},
		{"diagonal", 64, 96, 2, 3},
		{"just before boundary", 31, 31, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tileX, tileY := r.ScreenToTile(tt.screenX, tt.screenY)
			assert.Equal(t, tt.expectedX, tileX)
			assert.Equal(t, tt.expectedY, tileY)
		})
	}
}

func TestRenderer_TileToScreen(t *testing.T) {
	r := NewRenderer()

	tests := []struct {
		name                 string
		tileX, tileY         int
		expectedX, expectedY int
	}{
		{"origin", 0, 0, 0, 0},
		{"first row second col", 1, 0, 32, 0},
		{"diagonal", 2, 3, 64, 96},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			screenX, screenY := r.TileToScreen(tt.tileX, tt.tileY)
			assert.Equal(t, tt.expectedX, screenX)
			assert.Equal(t, tt.expectedY, screenY)
		})
	}
}

func TestRenderer_GetBackgroundColor(t *testing.T) {
	r := NewRenderer()

	tests := []struct {
		state    core.GameState
		expected uint8 // Just check the R component to verify different colors
	}{
		{core.StateTitle, 30},
		{core.StatePlaying, 20},
		{core.StatePaused, 40},
		{core.StateGameOver, 50},
		{core.StateInventory, 30},
	}

	for _, tt := range tests {
		t.Run(tt.state.String(), func(t *testing.T) {
			color := r.getBackgroundColor(tt.state)
			assert.Equal(t, tt.expected, color.R)
		})
	}
}

func TestRenderer_GetTileImage(t *testing.T) {
	r := NewRenderer()

	tests := []struct {
		name     string
		tile     dungeon.TileType
		expected bool // Whether we expect a non-nil tile
	}{
		{"wall", dungeon.TileWall, true},
		{"floor", dungeon.TileFloor, true},
		{"corridor", dungeon.TileCorridor, true},
		{"door", dungeon.TileDoor, true},
		{"stairs_up", dungeon.TileStairsUp, true},
		{"stairs_down", dungeon.TileStairsDown, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := r.getTileImage(tt.tile)
			if tt.expected {
				assert.NotNil(t, img)
			} else {
				assert.Nil(t, img)
			}
		})
	}
}

func TestRenderer_LoadSpriteSheet(t *testing.T) {
	r := NewRenderer()

	// Initially no sprite sheet
	assert.Nil(t, r.getSpriteSheet("test"))

	// Load a sprite sheet (using nil since we can't create real images in tests easily)
	// In real usage, you'd load an actual image
	r.LoadSpriteSheet("test", nil)

	// Now we have it cached (even if nil)
	// The behavior is that nil is stored and returned
}

func TestRenderer_GetSpriteSheet_Empty(t *testing.T) {
	r := NewRenderer()

	// Empty name should return nil
	assert.Nil(t, r.getSpriteSheet(""))
}

func TestRenderer_CoordinateConversion_Roundtrip(t *testing.T) {
	r := NewRenderer()

	// Test that converting tile -> screen -> tile gives the same result
	for tileX := 0; tileX < 10; tileX++ {
		for tileY := 0; tileY < 10; tileY++ {
			screenX, screenY := r.TileToScreen(tileX, tileY)
			backX, backY := r.ScreenToTile(screenX, screenY)
			assert.Equal(t, tileX, backX, "X coordinate mismatch")
			assert.Equal(t, tileY, backY, "Y coordinate mismatch")
		}
	}
}

func TestFogOpacity_ValidRange(t *testing.T) {
	// FogOpacity should be between 0 and 1 for proper rendering
	assert.GreaterOrEqual(t, FogOpacity, 0.0, "FogOpacity should be >= 0")
	assert.LessOrEqual(t, FogOpacity, 1.0, "FogOpacity should be <= 1")
	// The value should be less than 1 to actually create a fog effect
	assert.Less(t, FogOpacity, 1.0, "FogOpacity should be < 1 for visible fog effect")
}

func TestNewRenderer_UnexploredTile(t *testing.T) {
	r := NewRenderer()

	// Unexplored tile should be initialized
	assert.NotNil(t, r.unexploredTile)
}

func TestRenderer_GetTileImage_InvalidTile(t *testing.T) {
	r := NewRenderer()

	// Invalid tile type should return nil
	invalidTile := dungeon.TileType(255)
	assert.Nil(t, r.getTileImage(invalidTile))
}
