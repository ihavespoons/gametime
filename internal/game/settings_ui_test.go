package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewSettingsUI(t *testing.T) {
	ui := NewSettingsUI()

	assert.NotNil(t, ui)
	assert.Equal(t, SettingsSoundVolume, ui.SelectedOption)
	assert.NotNil(t, ui.Settings)
	assert.NotNil(t, ui.buttonNormal)
	assert.NotNil(t, ui.buttonSelected)
	assert.NotNil(t, ui.sliderBg)
	assert.NotNil(t, ui.sliderFill)
}

func TestDefaultSettings(t *testing.T) {
	settings := DefaultSettings()

	assert.Equal(t, 80, settings.SoundVolume)
	assert.Equal(t, 60, settings.MusicVolume)
	assert.False(t, settings.ShowFPS)
}

func TestSettingsUI_MoveSelection(t *testing.T) {
	ui := NewSettingsUI()

	// Start at Sound Volume
	assert.Equal(t, SettingsSoundVolume, ui.SelectedOption)

	// Move down
	ui.MoveSelection(1)
	assert.Equal(t, SettingsMusicVolume, ui.SelectedOption)

	ui.MoveSelection(1)
	assert.Equal(t, SettingsShowFPS, ui.SelectedOption)

	ui.MoveSelection(1)
	assert.Equal(t, SettingsBack, ui.SelectedOption)

	// Wrap around
	ui.MoveSelection(1)
	assert.Equal(t, SettingsSoundVolume, ui.SelectedOption)

	// Move up should wrap to Back
	ui.MoveSelection(-1)
	assert.Equal(t, SettingsBack, ui.SelectedOption)
}

func TestSettingsUI_AdjustSoundVolume(t *testing.T) {
	ui := NewSettingsUI()
	ui.SelectedOption = SettingsSoundVolume

	// Initial value
	assert.Equal(t, 80, ui.Settings.SoundVolume)

	// Increase
	ui.AdjustValue(1)
	assert.Equal(t, 90, ui.Settings.SoundVolume)

	// Increase again
	ui.AdjustValue(1)
	assert.Equal(t, 100, ui.Settings.SoundVolume)

	// Should cap at 100
	ui.AdjustValue(1)
	assert.Equal(t, 100, ui.Settings.SoundVolume)

	// Decrease
	ui.AdjustValue(-1)
	assert.Equal(t, 90, ui.Settings.SoundVolume)
}

func TestSettingsUI_AdjustMusicVolume(t *testing.T) {
	ui := NewSettingsUI()
	ui.SelectedOption = SettingsMusicVolume

	// Initial value
	assert.Equal(t, 60, ui.Settings.MusicVolume)

	// Decrease to 0
	for i := 0; i < 10; i++ {
		ui.AdjustValue(-1)
	}
	assert.Equal(t, 0, ui.Settings.MusicVolume)

	// Should cap at 0
	ui.AdjustValue(-1)
	assert.Equal(t, 0, ui.Settings.MusicVolume)
}

func TestSettingsUI_AdjustShowFPS(t *testing.T) {
	ui := NewSettingsUI()
	ui.SelectedOption = SettingsShowFPS

	// Initial value
	assert.False(t, ui.Settings.ShowFPS)

	// Toggle on
	ui.AdjustValue(1)
	assert.True(t, ui.Settings.ShowFPS)

	// Toggle off
	ui.AdjustValue(1)
	assert.False(t, ui.Settings.ShowFPS)

	// Toggle works with negative delta too
	ui.AdjustValue(-1)
	assert.True(t, ui.Settings.ShowFPS)
}

func TestSettingsUI_AdjustBackOptionDoesNothing(t *testing.T) {
	ui := NewSettingsUI()
	ui.SelectedOption = SettingsBack

	// Adjusting Back option should not cause any issues
	ui.AdjustValue(1)
	ui.AdjustValue(-1)

	// Values should be unchanged
	assert.Equal(t, 80, ui.Settings.SoundVolume)
	assert.Equal(t, 60, ui.Settings.MusicVolume)
	assert.False(t, ui.Settings.ShowFPS)
}

func TestSettingsUI_IsBackSelected(t *testing.T) {
	ui := NewSettingsUI()

	assert.False(t, ui.IsBackSelected())

	ui.SelectedOption = SettingsBack
	assert.True(t, ui.IsBackSelected())
}

func TestSettingsUI_GetSelectedOption(t *testing.T) {
	ui := NewSettingsUI()

	assert.Equal(t, SettingsSoundVolume, ui.GetSelectedOption())

	ui.SelectedOption = SettingsShowFPS
	assert.Equal(t, SettingsShowFPS, ui.GetSelectedOption())
}

func TestSettingsUI_GetSettings(t *testing.T) {
	ui := NewSettingsUI()

	settings := ui.GetSettings()
	assert.NotNil(t, settings)
	assert.Equal(t, ui.Settings, settings)
}

func TestSettingsUI_ResetSelection(t *testing.T) {
	ui := NewSettingsUI()

	ui.SelectedOption = SettingsBack
	ui.ResetSelection()
	assert.Equal(t, SettingsSoundVolume, ui.SelectedOption)
}

func TestItoa(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{10, "10"},
		{100, "100"},
		{-1, "-1"},
		{-100, "-100"},
		{12345, "12345"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := itoa(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
