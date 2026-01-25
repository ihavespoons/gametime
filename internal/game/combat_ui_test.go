package game

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewCombatUI(t *testing.T) {
	combatUI := NewCombatUI()

	assert.NotNil(t, combatUI, "NewCombatUI should not return nil")
	assert.Equal(t, 300, combatUI.panelWidth, "Default panel width should be 300")
	assert.Equal(t, 200, combatUI.panelHeight, "Default panel height should be 200")
	assert.Equal(t, 120, combatUI.barWidth, "Default bar width should be 120")
	assert.Equal(t, 12, combatUI.barHeight, "Default bar height should be 12")
}

func TestCombatUI_GetHealthColor(t *testing.T) {
	combatUI := NewCombatUI()

	tests := []struct {
		name     string
		percent  float64
		expected color.RGBA
	}{
		{"full health (green)", 1.0, color.RGBA{R: 50, G: 180, B: 50, A: 255}},
		{"high health (green)", 0.8, color.RGBA{R: 50, G: 180, B: 50, A: 255}},
		{"above 60% (green)", 0.61, color.RGBA{R: 50, G: 180, B: 50, A: 255}},
		{"at 60% (yellow)", 0.6, color.RGBA{R: 200, G: 180, B: 50, A: 255}},
		{"medium health (yellow)", 0.5, color.RGBA{R: 200, G: 180, B: 50, A: 255}},
		{"above 30% (yellow)", 0.31, color.RGBA{R: 200, G: 180, B: 50, A: 255}},
		{"at 30% (red)", 0.3, color.RGBA{R: 200, G: 50, B: 50, A: 255}},
		{"low health (red)", 0.2, color.RGBA{R: 200, G: 50, B: 50, A: 255}},
		{"critical health (red)", 0.1, color.RGBA{R: 200, G: 50, B: 50, A: 255}},
		{"zero health (red)", 0.0, color.RGBA{R: 200, G: 50, B: 50, A: 255}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := combatUI.getHealthColor(tt.percent)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCombatUI_PanelDimensions(t *testing.T) {
	combatUI := NewCombatUI()

	// Verify panel dimensions are reasonable
	assert.True(t, combatUI.panelWidth > 0, "Panel width should be positive")
	assert.True(t, combatUI.panelHeight > 0, "Panel height should be positive")
	assert.True(t, combatUI.barWidth > 0, "Bar width should be positive")
	assert.True(t, combatUI.barHeight > 0, "Bar height should be positive")
	assert.True(t, combatUI.barWidth < combatUI.panelWidth, "Bar should fit within panel")
}
