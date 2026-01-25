// Package config provides game configuration constants.
package config

const (
	// ScreenWidth is the default game window width in pixels.
	ScreenWidth = 800
	// ScreenHeight is the default game window height in pixels.
	ScreenHeight = 640
	// TileSize is the size of each tile in pixels.
	TileSize = 32
	// VisionRadius is the maximum distance the player can see.
	VisionRadius = 8
)

// TilesX returns the number of tiles that fit horizontally.
func TilesX() int {
	return ScreenWidth / TileSize
}

// TilesY returns the number of tiles that fit vertically.
func TilesY() int {
	return ScreenHeight / TileSize
}
