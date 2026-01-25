package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewMenuUI(t *testing.T) {
	menu := NewMenuUI()

	assert.NotNil(t, menu, "NewMenuUI should not return nil")
	assert.Equal(t, 180, menu.buttonWidth, "Default button width should be 180")
	assert.Equal(t, 32, menu.buttonHeight, "Default button height should be 32")
}

func TestMenuUI_InitImages(t *testing.T) {
	menu := NewMenuUI()

	// Verify all images are created
	assert.NotNil(t, menu.buttonNormal, "buttonNormal should be created")
	assert.NotNil(t, menu.buttonSelected, "buttonSelected should be created")
}

func TestMenuUI_ButtonDimensions(t *testing.T) {
	menu := NewMenuUI()

	// Verify button dimensions are reasonable
	assert.True(t, menu.buttonWidth > 0, "Button width should be positive")
	assert.True(t, menu.buttonHeight > 0, "Button height should be positive")
	assert.True(t, menu.buttonWidth > menu.buttonHeight, "Buttons should be wider than tall")
}
