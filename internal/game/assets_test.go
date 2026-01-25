package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAssetManager(t *testing.T) {
	am := NewAssetManager("/test/path")

	assert.NotNil(t, am)
	assert.Equal(t, "/test/path", am.GetBasePath())
	assert.Equal(t, 0, am.Count())
}

func TestAssetManager_RegisterSpriteSheet(t *testing.T) {
	am := NewAssetManager("/test/path")

	// Create a test image
	testImg := ebiten.NewImage(32, 32)
	require.NotNil(t, testImg)

	// Register the sprite sheet
	am.RegisterSpriteSheet("test_sprite", testImg)

	assert.True(t, am.IsLoaded("test_sprite"))
	assert.Equal(t, 1, am.Count())
	assert.Equal(t, testImg, am.GetSpriteSheet("test_sprite"))
}

func TestAssetManager_GetSpriteSheet_NotLoaded(t *testing.T) {
	am := NewAssetManager("/test/path")

	// Should return nil for non-existent sprite sheet
	assert.Nil(t, am.GetSpriteSheet("nonexistent"))
	assert.False(t, am.IsLoaded("nonexistent"))
}

func TestAssetManager_Unload(t *testing.T) {
	am := NewAssetManager("/test/path")

	// Register and then unload
	testImg := ebiten.NewImage(32, 32)
	am.RegisterSpriteSheet("test_sprite", testImg)
	assert.True(t, am.IsLoaded("test_sprite"))

	am.Unload("test_sprite")
	assert.False(t, am.IsLoaded("test_sprite"))
	assert.Equal(t, 0, am.Count())
}

func TestAssetManager_UnloadAll(t *testing.T) {
	am := NewAssetManager("/test/path")

	// Register multiple sprite sheets
	img1 := ebiten.NewImage(32, 32)
	img2 := ebiten.NewImage(64, 64)
	am.RegisterSpriteSheet("sprite1", img1)
	am.RegisterSpriteSheet("sprite2", img2)
	assert.Equal(t, 2, am.Count())

	// Unload all
	am.UnloadAll()
	assert.Equal(t, 0, am.Count())
	assert.False(t, am.IsLoaded("sprite1"))
	assert.False(t, am.IsLoaded("sprite2"))
}

func TestAssetManager_LoadImage_FileNotFound(t *testing.T) {
	am := NewAssetManager("/nonexistent/path")

	img, err := am.LoadImage("missing.png")
	assert.Error(t, err)
	assert.Nil(t, img)
}

func TestAssetManager_LoadSpriteSheet_FileNotFound(t *testing.T) {
	am := NewAssetManager("/nonexistent/path")

	err := am.LoadSpriteSheet("test", "missing.png")
	assert.Error(t, err)
	assert.False(t, am.IsLoaded("test"))

	// Error should be recorded
	errors := am.GetErrors()
	assert.Len(t, errors, 1)
}

func TestAssetManager_ClearErrors(t *testing.T) {
	am := NewAssetManager("/nonexistent/path")

	// Generate some errors
	_ = am.LoadSpriteSheet("test1", "missing1.png")
	_ = am.LoadSpriteSheet("test2", "missing2.png")
	assert.Len(t, am.GetErrors(), 2)

	// Clear errors
	am.ClearErrors()
	assert.Len(t, am.GetErrors(), 0)
}

func TestAssetManager_LoadAssets(t *testing.T) {
	am := NewAssetManager("/nonexistent/path")

	definitions := []AssetDefinition{
		{Name: "sprite1", Path: "missing1.png"},
		{Name: "sprite2", Path: "missing2.png"},
	}

	loaded, errors := am.LoadAssets(definitions)

	assert.Equal(t, 0, loaded)
	assert.Len(t, errors, 2)
}

func TestAssetManager_TransferToRenderer(t *testing.T) {
	am := NewAssetManager("/test/path")
	renderer := NewRenderer()

	// Register a sprite sheet
	testImg := ebiten.NewImage(48, 64)
	am.RegisterSpriteSheet("test_sprite", testImg)

	// Transfer to renderer
	am.TransferToRenderer(renderer)

	// Verify the renderer has the sprite sheet
	assert.Equal(t, testImg, renderer.getSpriteSheet("test_sprite"))
}

func TestDefaultAssetPath(t *testing.T) {
	path := DefaultAssetPath()
	assert.NotEmpty(t, path)
	assert.Contains(t, path, "Pixel Art")
}

func TestDefaultAssets(t *testing.T) {
	assets := DefaultAssets()

	// Should have at least the player and enemy sprites
	assert.Greater(t, len(assets), 0)

	// Check that player sprite is defined
	var hasPlayer bool
	for _, def := range assets {
		if def.Name == "player" {
			hasPlayer = true
			break
		}
	}
	assert.True(t, hasPlayer, "Default assets should include player sprite")
}

func TestAssetManager_LoadImage_ValidPNG(t *testing.T) {
	// Create a temporary directory with a test PNG
	tempDir := t.TempDir()
	testImagePath := filepath.Join(tempDir, "test.png")

	// Create a minimal valid PNG file (1x1 red pixel)
	// PNG signature + IHDR + IDAT + IEND chunks for a minimal image
	pngData := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, // PNG signature
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52, // IHDR chunk length + type
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, // Width=1, Height=1
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xDE, // 8-bit RGB, CRC
		0x00, 0x00, 0x00, 0x0C, 0x49, 0x44, 0x41, 0x54, // IDAT chunk
		0x08, 0xD7, 0x63, 0xF8, 0x0F, 0x00, 0x00, 0x01, 0x01, 0x00, 0x05, 0xFE, 0xCE, 0x71, 0x83, // Compressed data + CRC
		0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, // IEND chunk
		0xAE, 0x42, 0x60, 0x82, // CRC
	}

	err := os.WriteFile(testImagePath, pngData, 0644)
	require.NoError(t, err)

	am := NewAssetManager(tempDir)
	img, err := am.LoadImage("test.png")

	assert.NoError(t, err)
	assert.NotNil(t, img)
}

func TestAssetManager_LoadSpriteSheet_Valid(t *testing.T) {
	// Create a temporary directory with a test PNG
	tempDir := t.TempDir()
	testImagePath := filepath.Join(tempDir, "sprite.png")

	// Create a minimal valid PNG file
	pngData := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xDE,
		0x00, 0x00, 0x00, 0x0C, 0x49, 0x44, 0x41, 0x54,
		0x08, 0xD7, 0x63, 0xF8, 0x0F, 0x00, 0x00, 0x01, 0x01, 0x00, 0x05, 0xFE, 0xCE, 0x71, 0x83,
		0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44,
		0xAE, 0x42, 0x60, 0x82,
	}

	err := os.WriteFile(testImagePath, pngData, 0644)
	require.NoError(t, err)

	am := NewAssetManager(tempDir)
	err = am.LoadSpriteSheet("test_sprite", "sprite.png")

	assert.NoError(t, err)
	assert.True(t, am.IsLoaded("test_sprite"))
	assert.NotNil(t, am.GetSpriteSheet("test_sprite"))
}

func TestAssetManager_ConcurrentAccess(t *testing.T) {
	am := NewAssetManager("/test/path")

	// Test concurrent read/write access
	done := make(chan bool)

	// Writer goroutine
	go func() {
		for i := 0; i < 100; i++ {
			img := ebiten.NewImage(32, 32)
			am.RegisterSpriteSheet("concurrent_test", img)
		}
		done <- true
	}()

	// Reader goroutine
	go func() {
		for i := 0; i < 100; i++ {
			_ = am.GetSpriteSheet("concurrent_test")
			_ = am.IsLoaded("concurrent_test")
			_ = am.Count()
		}
		done <- true
	}()

	// Wait for both goroutines
	<-done
	<-done

	// Should not panic - test passes if we get here
	assert.True(t, true)
}
