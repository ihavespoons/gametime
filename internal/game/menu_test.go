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

func TestMenuUI_PauseSelectedOption_Default(t *testing.T) {
	menu := NewMenuUI()

	// Default selection should be Resume
	assert.Equal(t, PauseMenuResume, menu.PauseSelectedOption, "Default pause selection should be Resume")
}

func TestMenuUI_MovePauseSelection(t *testing.T) {
	menu := NewMenuUI()

	// Start at Resume
	assert.Equal(t, PauseMenuResume, menu.PauseSelectedOption)

	// Move down to Settings
	menu.MovePauseSelection(1)
	assert.Equal(t, PauseMenuSettings, menu.PauseSelectedOption)

	// Move down to Main Menu
	menu.MovePauseSelection(1)
	assert.Equal(t, PauseMenuMainMenu, menu.PauseSelectedOption)

	// Wrap around to Resume
	menu.MovePauseSelection(1)
	assert.Equal(t, PauseMenuResume, menu.PauseSelectedOption)

	// Move up should wrap to Main Menu
	menu.MovePauseSelection(-1)
	assert.Equal(t, PauseMenuMainMenu, menu.PauseSelectedOption)

	// Move up to Settings
	menu.MovePauseSelection(-1)
	assert.Equal(t, PauseMenuSettings, menu.PauseSelectedOption)
}

func TestMenuUI_GetPauseSelectedOption(t *testing.T) {
	menu := NewMenuUI()

	assert.Equal(t, PauseMenuResume, menu.GetPauseSelectedOption())

	menu.PauseSelectedOption = PauseMenuSettings
	assert.Equal(t, PauseMenuSettings, menu.GetPauseSelectedOption())

	menu.PauseSelectedOption = PauseMenuMainMenu
	assert.Equal(t, PauseMenuMainMenu, menu.GetPauseSelectedOption())
}

func TestMenuUI_ResetPauseSelection(t *testing.T) {
	menu := NewMenuUI()

	// Change selection
	menu.PauseSelectedOption = PauseMenuMainMenu

	// Reset
	menu.ResetPauseSelection()
	assert.Equal(t, PauseMenuResume, menu.PauseSelectedOption)
}

func TestMenuUI_PauseSelectionCycle(t *testing.T) {
	menu := NewMenuUI()

	// Cycle through all options multiple times
	expectedOptions := []PauseMenuOption{
		PauseMenuResume,
		PauseMenuSettings,
		PauseMenuMainMenu,
		PauseMenuResume,
		PauseMenuSettings,
		PauseMenuMainMenu,
	}

	for i, expected := range expectedOptions {
		assert.Equal(t, expected, menu.GetPauseSelectedOption(), "Iteration %d", i)
		menu.MovePauseSelection(1)
	}
}
