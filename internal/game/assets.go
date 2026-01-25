// Package game provides the main game loop and rendering.
package game

import (
	"fmt"
	"image"
	_ "image/png" // Register PNG decoder
	"os"
	"path/filepath"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// AssetManager handles loading and caching of game assets (sprites, images).
type AssetManager struct {
	// basePath is the root directory for assets
	basePath string

	// spriteSheets maps sprite sheet names to loaded images
	spriteSheets map[string]*ebiten.Image
	mu           sync.RWMutex

	// errors tracks any loading errors for debugging
	errors []error
}

// AssetDefinition describes an asset to be loaded.
type AssetDefinition struct {
	Name string // Logical name used to reference the asset
	Path string // Relative path from the base asset directory
}

// NewAssetManager creates a new asset manager with the given base path.
func NewAssetManager(basePath string) *AssetManager {
	return &AssetManager{
		basePath:     basePath,
		spriteSheets: make(map[string]*ebiten.Image),
		errors:       make([]error, 0),
	}
}

// LoadImage loads a single image from disk and returns it as an ebiten.Image.
func (am *AssetManager) LoadImage(path string) (*ebiten.Image, error) {
	fullPath := filepath.Join(am.basePath, path)

	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open image %s: %w", fullPath, err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image %s: %w", fullPath, err)
	}

	return ebiten.NewImageFromImage(img), nil
}

// LoadSpriteSheet loads an image and registers it as a named sprite sheet.
func (am *AssetManager) LoadSpriteSheet(name, path string) error {
	img, err := am.LoadImage(path)
	if err != nil {
		am.mu.Lock()
		am.errors = append(am.errors, fmt.Errorf("sprite sheet %s: %w", name, err))
		am.mu.Unlock()
		return err
	}

	am.mu.Lock()
	am.spriteSheets[name] = img
	am.mu.Unlock()

	return nil
}

// GetSpriteSheet returns a cached sprite sheet by name, or nil if not loaded.
func (am *AssetManager) GetSpriteSheet(name string) *ebiten.Image {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return am.spriteSheets[name]
}

// LoadAssets loads multiple assets from the provided definitions.
// Returns the number of successfully loaded assets and any errors encountered.
func (am *AssetManager) LoadAssets(definitions []AssetDefinition) (int, []error) {
	loaded := 0
	errors := make([]error, 0)

	for _, def := range definitions {
		if err := am.LoadSpriteSheet(def.Name, def.Path); err != nil {
			errors = append(errors, err)
		} else {
			loaded++
		}
	}

	return loaded, errors
}

// GetErrors returns any errors that occurred during asset loading.
func (am *AssetManager) GetErrors() []error {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return append([]error(nil), am.errors...)
}

// ClearErrors clears the error log.
func (am *AssetManager) ClearErrors() {
	am.mu.Lock()
	am.errors = make([]error, 0)
	am.mu.Unlock()
}

// IsLoaded checks if a sprite sheet is loaded.
func (am *AssetManager) IsLoaded(name string) bool {
	am.mu.RLock()
	defer am.mu.RUnlock()
	_, ok := am.spriteSheets[name]
	return ok
}

// Count returns the number of loaded sprite sheets.
func (am *AssetManager) Count() int {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return len(am.spriteSheets)
}

// Unload removes a sprite sheet from the cache.
func (am *AssetManager) Unload(name string) {
	am.mu.Lock()
	delete(am.spriteSheets, name)
	am.mu.Unlock()
}

// UnloadAll removes all cached sprite sheets.
func (am *AssetManager) UnloadAll() {
	am.mu.Lock()
	am.spriteSheets = make(map[string]*ebiten.Image)
	am.mu.Unlock()
}

// RegisterSpriteSheet registers a pre-loaded ebiten.Image as a sprite sheet.
// This is useful for testing or procedurally generated images.
func (am *AssetManager) RegisterSpriteSheet(name string, img *ebiten.Image) {
	am.mu.Lock()
	am.spriteSheets[name] = img
	am.mu.Unlock()
}

// GetBasePath returns the base path for assets.
func (am *AssetManager) GetBasePath() string {
	return am.basePath
}

// DefaultAssetPath returns the default asset path relative to the project root.
func DefaultAssetPath() string {
	return "10k Game Assets/Pixel Art (4574)"
}

// DefaultAssets returns the default asset definitions for the game.
// These map logical sprite sheet names to actual file paths.
func DefaultAssets() []AssetDefinition {
	charactersPath := "RPG (1437)/Characters (1094)/Pre-Made Characters (507)"

	return []AssetDefinition{
		// Player sprite
		{Name: "player", Path: filepath.Join(charactersPath, "knight_spritesheet.png")},

		// Enemy sprites (matching names from enemy.go definitions)
		{Name: "thief", Path: filepath.Join(charactersPath, "thief_spritesheet.png")},
		{Name: "darkknight", Path: filepath.Join(charactersPath, "darkknight_spritesheet.png")},
		{Name: "berserker", Path: filepath.Join(charactersPath, "berserker_spritesheet.png")},
		{Name: "gladiator", Path: filepath.Join(charactersPath, "gladiator_spritesheet.png")},
		{Name: "demon", Path: filepath.Join(charactersPath, "demon_spritesheet.png")},

		// Additional character sprites that might be useful
		{Name: "wizard", Path: filepath.Join(charactersPath, "wizard_spritesheet.png")},
		{Name: "archer", Path: filepath.Join(charactersPath, "archer_spritesheet.png")},
		{Name: "healer", Path: filepath.Join(charactersPath, "healer_spritesheet.png")},
		{Name: "ninja", Path: filepath.Join(charactersPath, "ninja_spritesheet.png")},
	}
}

// LoadDefaultAssets loads all default game assets.
// Returns the number of successfully loaded assets.
func (am *AssetManager) LoadDefaultAssets() int {
	definitions := DefaultAssets()
	loaded, _ := am.LoadAssets(definitions)
	return loaded
}

// TransferToRenderer transfers all loaded sprite sheets to the renderer's cache.
// This allows the renderer to use the loaded sprites for drawing.
func (am *AssetManager) TransferToRenderer(r *Renderer) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	for name, img := range am.spriteSheets {
		r.LoadSpriteSheet(name, img)
	}
}
