package game

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
)

func TestNewInventoryUI(t *testing.T) {
	ui := NewInventoryUI()

	assert.Equal(t, 5, ui.GridCols)
	assert.Equal(t, 4, ui.GridRows)
	assert.Equal(t, 0, ui.SelectedIndex)
	assert.Equal(t, 20, ui.GetMaxSlots())
}

func TestInventoryUI_MoveSelection(t *testing.T) {
	tests := []struct {
		name          string
		direction     core.Direction
		startIndex    int
		maxItems      int
		expectedIndex int
	}{
		{
			name:          "move right",
			direction:     core.DirRight,
			startIndex:    0,
			maxItems:      10,
			expectedIndex: 1,
		},
		{
			name:          "move down",
			direction:     core.DirDown,
			startIndex:    0,
			maxItems:      10,
			expectedIndex: 5, // 5 columns per row
		},
		{
			name:          "move left at edge stays",
			direction:     core.DirLeft,
			startIndex:    0,
			maxItems:      10,
			expectedIndex: 0,
		},
		{
			name:          "move up at edge stays",
			direction:     core.DirUp,
			startIndex:    0,
			maxItems:      10,
			expectedIndex: 0,
		},
		{
			name:          "move right at edge stays",
			direction:     core.DirRight,
			startIndex:    4, // Last column, first row
			maxItems:      10,
			expectedIndex: 4,
		},
		{
			name:          "move left from middle",
			direction:     core.DirLeft,
			startIndex:    3,
			maxItems:      10,
			expectedIndex: 2,
		},
		{
			name:          "move up from second row",
			direction:     core.DirUp,
			startIndex:    7, // Second row, third column
			maxItems:      10,
			expectedIndex: 2, // First row, third column
		},
		{
			name:          "empty inventory no movement",
			direction:     core.DirRight,
			startIndex:    0,
			maxItems:      0,
			expectedIndex: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ui := NewInventoryUI()
			ui.SelectedIndex = tt.startIndex
			ui.MoveSelection(tt.direction, tt.maxItems)
			assert.Equal(t, tt.expectedIndex, ui.SelectedIndex)
		})
	}
}

func TestInventoryUI_ResetSelection(t *testing.T) {
	ui := NewInventoryUI()
	ui.SelectedIndex = 15

	ui.ResetSelection()

	assert.Equal(t, 0, ui.SelectedIndex)
}

func TestInventoryUI_GetSelectedItem(t *testing.T) {
	t.Run("returns nil for nil player", func(t *testing.T) {
		ui := NewInventoryUI()
		assert.Nil(t, ui.GetSelectedItem(nil))
	})

	t.Run("returns nil when index exceeds items", func(t *testing.T) {
		ui := NewInventoryUI()
		ui.SelectedIndex = 5

		player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10)
		player.Inventory.AddItem(core.NewEntity(2, core.EntityTypeItem, "Sword"))

		assert.Nil(t, ui.GetSelectedItem(player))
	})

	t.Run("returns selected item", func(t *testing.T) {
		ui := NewInventoryUI()
		ui.SelectedIndex = 1

		player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10)
		player.Inventory.AddItem(core.NewEntity(2, core.EntityTypeItem, "Sword"))
		item2 := core.NewEntity(3, core.EntityTypeItem, "Shield")
		player.Inventory.AddItem(item2)

		selected := ui.GetSelectedItem(player)
		assert.NotNil(t, selected)
		assert.Equal(t, "Shield", selected.Name)
	})
}

func TestInventoryUI_GetMaxSlots(t *testing.T) {
	ui := NewInventoryUI()
	assert.Equal(t, 20, ui.GetMaxSlots()) // 5 cols * 4 rows

	// Test with custom dimensions
	ui.GridCols = 6
	ui.GridRows = 3
	assert.Equal(t, 18, ui.GetMaxSlots())
}
