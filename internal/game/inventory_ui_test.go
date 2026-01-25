package game

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
)

func TestNewInventoryUI(t *testing.T) {
	ui := NewInventoryUI()

	assert.Equal(t, 6, ui.GridCols)
	assert.Equal(t, 5, ui.GridRows)
	assert.Equal(t, 0, ui.SelectedIndex)
	assert.Equal(t, 30, ui.GetMaxSlots())
	assert.Equal(t, -1, ui.HoverIndex)
	assert.Equal(t, -1, ui.HoverSlot)
	assert.False(t, ui.Drag.IsDragging)
	assert.False(t, ui.Tooltip.IsVisible)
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
			maxItems:      15,
			expectedIndex: 1,
		},
		{
			name:          "move down",
			direction:     core.DirDown,
			startIndex:    0,
			maxItems:      15,
			expectedIndex: 6, // 6 columns per row
		},
		{
			name:          "move left at edge stays",
			direction:     core.DirLeft,
			startIndex:    0,
			maxItems:      15,
			expectedIndex: 0,
		},
		{
			name:          "move up at edge stays",
			direction:     core.DirUp,
			startIndex:    0,
			maxItems:      15,
			expectedIndex: 0,
		},
		{
			name:          "move right at edge stays",
			direction:     core.DirRight,
			startIndex:    5, // Last column, first row (6 cols, 0-indexed)
			maxItems:      15,
			expectedIndex: 5,
		},
		{
			name:          "move left from middle",
			direction:     core.DirLeft,
			startIndex:    3,
			maxItems:      15,
			expectedIndex: 2,
		},
		{
			name:          "move up from second row",
			direction:     core.DirUp,
			startIndex:    8, // Second row, third column (6*1 + 2)
			maxItems:      15,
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
	assert.Equal(t, 30, ui.GetMaxSlots()) // 6 cols * 5 rows

	// Test with custom dimensions
	ui.GridCols = 7
	ui.GridRows = 3
	assert.Equal(t, 21, ui.GetMaxSlots())
}

func TestInventoryUI_ToggleMode(t *testing.T) {
	ui := NewInventoryUI()

	// Start in inventory mode (mode 0)
	assert.Equal(t, 0, ui.Mode)
	assert.False(t, ui.IsEquipmentMode())

	// Toggle to equipment mode
	ui.ToggleMode()
	assert.Equal(t, 1, ui.Mode)
	assert.True(t, ui.IsEquipmentMode())

	// Toggle back to inventory mode
	ui.ToggleMode()
	assert.Equal(t, 0, ui.Mode)
	assert.False(t, ui.IsEquipmentMode())
}

func TestInventoryUI_MoveEquipmentSelection(t *testing.T) {
	tests := []struct {
		name          string
		direction     core.Direction
		startIndex    int
		expectedIndex int
	}{
		{
			name:          "move down from first slot",
			direction:     core.DirDown,
			startIndex:    0,
			expectedIndex: 1,
		},
		{
			name:          "move up from second slot",
			direction:     core.DirUp,
			startIndex:    1,
			expectedIndex: 0,
		},
		{
			name:          "move up at first slot stays",
			direction:     core.DirUp,
			startIndex:    0,
			expectedIndex: 0,
		},
		{
			name:          "move down at last slot stays",
			direction:     core.DirDown,
			startIndex:    5, // Last slot (Accessory)
			expectedIndex: 5,
		},
		{
			name:          "move left does nothing",
			direction:     core.DirLeft,
			startIndex:    3,
			expectedIndex: 3,
		},
		{
			name:          "move right does nothing",
			direction:     core.DirRight,
			startIndex:    3,
			expectedIndex: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ui := NewInventoryUI()
			ui.EquipmentSelectedIndex = tt.startIndex
			ui.MoveEquipmentSelection(tt.direction)
			assert.Equal(t, tt.expectedIndex, ui.EquipmentSelectedIndex)
		})
	}
}

func TestInventoryUI_GetSelectedEquipmentSlot(t *testing.T) {
	ui := NewInventoryUI()

	// Test each slot index maps to correct slot
	tests := []struct {
		index        int
		expectedSlot core.EquipmentSlot
	}{
		{0, core.EquipSlotWeapon},
		{1, core.EquipSlotHead},
		{2, core.EquipSlotBody},
		{3, core.EquipSlotHands},
		{4, core.EquipSlotFeet},
		{5, core.EquipSlotAccessory},
	}

	for _, tt := range tests {
		ui.EquipmentSelectedIndex = tt.index
		slot := ui.GetSelectedEquipmentSlot()
		assert.Equal(t, tt.expectedSlot, slot, "index %d should map to slot %v", tt.index, tt.expectedSlot)
	}
}

func TestInventoryUI_ResetSelection_ResetsEquipmentIndex(t *testing.T) {
	ui := NewInventoryUI()
	ui.SelectedIndex = 15
	ui.EquipmentSelectedIndex = 3
	ui.Mode = 1

	ui.ResetSelection()

	assert.Equal(t, 0, ui.SelectedIndex)
	assert.Equal(t, 0, ui.EquipmentSelectedIndex)
	assert.Equal(t, 0, ui.Mode)
}

func TestInventoryUI_GetCellAtPosition(t *testing.T) {
	ui := NewInventoryUI()

	tests := []struct {
		name          string
		x, y          int
		expectedIndex int
	}{
		{
			name:          "first cell",
			x:             ui.GridX + 5,
			y:             ui.GridY + 5,
			expectedIndex: 0,
		},
		{
			name:          "second cell in first row",
			x:             ui.GridX + ui.CellSize + ui.CellMargin + 5,
			y:             ui.GridY + 5,
			expectedIndex: 1,
		},
		{
			name:          "first cell in second row",
			x:             ui.GridX + 5,
			y:             ui.GridY + ui.CellSize + ui.CellMargin + 5,
			expectedIndex: 6, // 6 columns per row
		},
		{
			name:          "outside grid left",
			x:             ui.GridX - 10,
			y:             ui.GridY + 5,
			expectedIndex: -1,
		},
		{
			name:          "outside grid top",
			x:             ui.GridX + 5,
			y:             ui.GridY - 10,
			expectedIndex: -1,
		},
		{
			name:          "outside grid right",
			x:             ui.GridX + ui.GridCols*(ui.CellSize+ui.CellMargin) + 10,
			y:             ui.GridY + 5,
			expectedIndex: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			index := ui.getCellAtPosition(tt.x, tt.y)
			assert.Equal(t, tt.expectedIndex, index)
		})
	}
}

func TestInventoryUI_HandleMouseClick(t *testing.T) {
	ui := NewInventoryUI()
	player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10).WithEquipment()

	// Add some items
	player.Inventory.AddItem(core.NewEntity(2, core.EntityTypeItem, "Sword"))
	player.Inventory.AddItem(core.NewEntity(3, core.EntityTypeItem, "Shield"))

	t.Run("click on inventory cell selects it", func(t *testing.T) {
		// Click on second cell
		x := ui.GridX + ui.CellSize + ui.CellMargin + 5
		y := ui.GridY + 5

		clicked := ui.HandleMouseClick(x, y, player)

		assert.True(t, clicked)
		assert.Equal(t, 1, ui.SelectedIndex)
		assert.Equal(t, 0, ui.Mode) // Should be in inventory mode
	})

	t.Run("click outside grid returns false", func(t *testing.T) {
		clicked := ui.HandleMouseClick(0, 0, player)
		assert.False(t, clicked)
	})
}

func TestInventoryUI_DragAndDrop(t *testing.T) {
	t.Run("start drag from inventory", func(t *testing.T) {
		ui := NewInventoryUI()
		player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10)
		item := core.NewEntity(2, core.EntityTypeItem, "Sword").WithRenderable('!', 255, 255, 255, 255)
		player.Inventory.AddItem(item)

		// Start drag on first cell
		x := ui.GridX + 5
		y := ui.GridY + 5

		started := ui.StartDrag(x, y, player)

		assert.True(t, started)
		assert.True(t, ui.IsDragging())
		assert.Equal(t, 0, ui.Drag.SourceIndex)
		assert.Equal(t, 0, ui.Drag.SourceType)
		assert.Equal(t, item, ui.Drag.Item)
	})

	t.Run("start drag on empty cell fails", func(t *testing.T) {
		ui := NewInventoryUI()
		player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10)

		x := ui.GridX + 5
		y := ui.GridY + 5

		started := ui.StartDrag(x, y, player)

		assert.False(t, started)
		assert.False(t, ui.IsDragging())
	})

	t.Run("cancel drag resets state", func(t *testing.T) {
		ui := NewInventoryUI()
		player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10)
		item := core.NewEntity(2, core.EntityTypeItem, "Sword").WithRenderable('!', 255, 255, 255, 255)
		player.Inventory.AddItem(item)

		// Start drag
		ui.StartDrag(ui.GridX+5, ui.GridY+5, player)
		assert.True(t, ui.IsDragging())

		// Cancel
		ui.CancelDrag()

		assert.False(t, ui.IsDragging())
		assert.Equal(t, -1, ui.Drag.SourceIndex)
		assert.Nil(t, ui.Drag.Item)
	})

	t.Run("end drag returns swap action", func(t *testing.T) {
		ui := NewInventoryUI()
		player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10)
		item := core.NewEntity(2, core.EntityTypeItem, "Sword").WithRenderable('!', 255, 255, 255, 255)
		player.Inventory.AddItem(item)

		// Start drag on first cell
		ui.StartDrag(ui.GridX+5, ui.GridY+5, player)

		// End drag on second cell
		targetX := ui.GridX + ui.CellSize + ui.CellMargin + 5
		targetY := ui.GridY + 5

		actionType, srcIdx, tgtIdx, success := ui.EndDrag(targetX, targetY, player)

		assert.True(t, success)
		assert.Equal(t, 1, actionType) // Inventory swap
		assert.Equal(t, 0, srcIdx)
		assert.Equal(t, 1, tgtIdx)
		assert.False(t, ui.IsDragging()) // Drag should be cancelled after end
	})
}

func TestInventoryUI_Tooltip(t *testing.T) {
	t.Run("tooltip not visible initially", func(t *testing.T) {
		ui := NewInventoryUI()
		assert.False(t, ui.Tooltip.IsVisible)
	})

	t.Run("tooltip shows after hover time", func(t *testing.T) {
		ui := NewInventoryUI()
		player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10)
		item := core.NewEntity(2, core.EntityTypeItem, "Sword").WithRenderable('!', 255, 255, 255, 255)
		player.Inventory.AddItem(item)

		// Simulate hovering over first cell
		x := ui.GridX + 5
		y := ui.GridY + 5

		// Update mouse multiple times to trigger tooltip
		for i := 0; i < 35; i++ {
			ui.UpdateMouse(x, y, player)
		}

		assert.True(t, ui.Tooltip.IsVisible)
		assert.Equal(t, item, ui.Tooltip.Item)
	})

	t.Run("tooltip hides when not hovering item", func(t *testing.T) {
		ui := NewInventoryUI()
		player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10)

		// Hover over empty area
		ui.UpdateMouse(0, 0, player)

		assert.False(t, ui.Tooltip.IsVisible)
	})

	t.Run("tooltip hides during drag", func(t *testing.T) {
		ui := NewInventoryUI()
		player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10)
		item := core.NewEntity(2, core.EntityTypeItem, "Sword").WithRenderable('!', 255, 255, 255, 255)
		player.Inventory.AddItem(item)

		// Show tooltip
		x := ui.GridX + 5
		y := ui.GridY + 5
		for i := 0; i < 35; i++ {
			ui.UpdateMouse(x, y, player)
		}
		assert.True(t, ui.Tooltip.IsVisible)

		// Start drag
		ui.StartDrag(x, y, player)
		ui.UpdateMouse(x+10, y+10, player)

		assert.False(t, ui.Tooltip.IsVisible)
	})
}

func TestInventoryUI_HoverState(t *testing.T) {
	ui := NewInventoryUI()
	player := core.NewEntity(1, core.EntityTypePlayer, "Player").WithInventory(10).WithEquipment()

	t.Run("hover index updates on mouse move", func(t *testing.T) {
		// Move to first cell
		ui.UpdateMouse(ui.GridX+5, ui.GridY+5, player)
		assert.Equal(t, 0, ui.HoverIndex)

		// Move to second cell
		ui.UpdateMouse(ui.GridX+ui.CellSize+ui.CellMargin+5, ui.GridY+5, player)
		assert.Equal(t, 1, ui.HoverIndex)
	})

	t.Run("hover index is -1 outside grid", func(t *testing.T) {
		ui.UpdateMouse(0, 0, player)
		assert.Equal(t, -1, ui.HoverIndex)
	})
}
