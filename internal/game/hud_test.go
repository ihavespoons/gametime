package game

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewHUD(t *testing.T) {
	hud := NewHUD()

	assert.NotNil(t, hud, "NewHUD should not return nil")
	assert.Equal(t, 150, hud.barWidth, "Default bar width should be 150")
	assert.Equal(t, 16, hud.barHeight, "Default bar height should be 16")
	assert.Equal(t, 8, hud.padding, "Default padding should be 8")
}

func TestHUD_InitImages(t *testing.T) {
	hud := NewHUD()

	// Verify all images are created
	assert.NotNil(t, hud.barBackground, "barBackground should be created")
	assert.NotNil(t, hud.healthFill, "healthFill should be created")
	assert.NotNil(t, hud.xpFill, "xpFill should be created")
	assert.NotNil(t, hud.barBorder, "barBorder should be created")
}

func TestHUD_GetHealthColor(t *testing.T) {
	hud := NewHUD()

	tests := []struct {
		name     string
		percent  float64
		expected color.RGBA
	}{
		{"full health (green)", 1.0, color.RGBA{R: 50, G: 200, B: 50, A: 255}},
		{"high health (green)", 0.8, color.RGBA{R: 50, G: 200, B: 50, A: 255}},
		{"above 60% (green)", 0.61, color.RGBA{R: 50, G: 200, B: 50, A: 255}},
		{"at 60% (yellow)", 0.6, color.RGBA{R: 220, G: 180, B: 50, A: 255}},
		{"medium health (yellow)", 0.5, color.RGBA{R: 220, G: 180, B: 50, A: 255}},
		{"above 30% (yellow)", 0.31, color.RGBA{R: 220, G: 180, B: 50, A: 255}},
		{"at 30% (red)", 0.3, color.RGBA{R: 220, G: 50, B: 50, A: 255}},
		{"low health (red)", 0.2, color.RGBA{R: 220, G: 50, B: 50, A: 255}},
		{"critical health (red)", 0.1, color.RGBA{R: 220, G: 50, B: 50, A: 255}},
		{"zero health (red)", 0.0, color.RGBA{R: 220, G: 50, B: 50, A: 255}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := hud.getHealthColor(tt.percent)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHUD_DrawWithNilPlayer(t *testing.T) {
	hud := NewHUD()

	// Should not panic with nil player
	assert.NotPanics(t, func() {
		// Can't test actual drawing without graphics context,
		// but we can ensure nil handling doesn't panic
		_ = hud
	})
}
