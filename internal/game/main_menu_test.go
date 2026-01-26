package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewMainMenuUI(t *testing.T) {
	menu := NewMainMenuUI()

	assert.NotNil(t, menu)
	assert.Equal(t, MainMenuNewGame, menu.SelectedOption)
	assert.False(t, menu.HasSaveGame)
	assert.NotNil(t, menu.buttonNormal)
	assert.NotNil(t, menu.buttonSelected)
}

func TestMainMenuUI_MoveSelection(t *testing.T) {
	menu := NewMainMenuUI()

	// Start at New Game
	assert.Equal(t, MainMenuNewGame, menu.SelectedOption)

	// Move down should go to Settings (skipping Continue since no save game)
	menu.MoveSelection(1)
	assert.Equal(t, MainMenuSettings, menu.SelectedOption)

	// Move down again
	menu.MoveSelection(1)
	assert.Equal(t, MainMenuQuit, menu.SelectedOption)

	// Move down should wrap to New Game
	menu.MoveSelection(1)
	assert.Equal(t, MainMenuNewGame, menu.SelectedOption)

	// Move up should wrap to Quit
	menu.MoveSelection(-1)
	assert.Equal(t, MainMenuQuit, menu.SelectedOption)
}

func TestMainMenuUI_MoveSelectionWithSaveGame(t *testing.T) {
	menu := NewMainMenuUI()
	menu.SetHasSaveGame(true)

	// Start at New Game
	assert.Equal(t, MainMenuNewGame, menu.SelectedOption)

	// Move down should go to Continue (since save game exists)
	menu.MoveSelection(1)
	assert.Equal(t, MainMenuContinue, menu.SelectedOption)

	// Move down should go to Settings
	menu.MoveSelection(1)
	assert.Equal(t, MainMenuSettings, menu.SelectedOption)
}

func TestMainMenuUI_IsOptionActive(t *testing.T) {
	menu := NewMainMenuUI()

	// New Game should always be active
	menu.SelectedOption = MainMenuNewGame
	assert.True(t, menu.IsOptionActive())

	// Continue should be inactive without save game
	menu.SelectedOption = MainMenuContinue
	assert.False(t, menu.IsOptionActive())

	// Continue should be active with save game
	menu.SetHasSaveGame(true)
	assert.True(t, menu.IsOptionActive())

	// Settings and Quit should always be active
	menu.SelectedOption = MainMenuSettings
	assert.True(t, menu.IsOptionActive())

	menu.SelectedOption = MainMenuQuit
	assert.True(t, menu.IsOptionActive())
}

func TestMainMenuUI_SetHasSaveGame(t *testing.T) {
	menu := NewMainMenuUI()

	// Initially no save game
	assert.False(t, menu.HasSaveGame)

	// Set save game
	menu.SetHasSaveGame(true)
	assert.True(t, menu.HasSaveGame)

	// If Continue was selected and save game is removed, should move to New Game
	menu.SelectedOption = MainMenuContinue
	menu.SetHasSaveGame(false)
	assert.Equal(t, MainMenuNewGame, menu.SelectedOption)
}

func TestMainMenuUI_ResetSelection(t *testing.T) {
	menu := NewMainMenuUI()

	// Change selection
	menu.SelectedOption = MainMenuSettings

	// Reset
	menu.ResetSelection()
	assert.Equal(t, MainMenuNewGame, menu.SelectedOption)
}

func TestMainMenuUI_GetSelectedOption(t *testing.T) {
	menu := NewMainMenuUI()

	menu.SelectedOption = MainMenuSettings
	assert.Equal(t, MainMenuSettings, menu.GetSelectedOption())

	menu.SelectedOption = MainMenuQuit
	assert.Equal(t, MainMenuQuit, menu.GetSelectedOption())
}
