package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/ihavespoons/gametime/internal/core"
	"github.com/ihavespoons/gametime/pkg/config"
)

// InventoryUI manages the inventory grid display and selection.
type InventoryUI struct {
	// Grid dimensions
	GridCols int
	GridRows int

	// Selection
	SelectedIndex int

	// Mode: 0 = inventory, 1 = equipment
	Mode int

	// Equipment selection (0-5 for the 6 equipment slots)
	EquipmentSelectedIndex int

	// Layout
	GridX      int // X position of the grid
	GridY      int // Y position of the grid
	CellSize   int // Size of each grid cell
	CellMargin int // Margin between cells

	// Pre-rendered images
	cellBackground      *ebiten.Image
	cellSelected        *ebiten.Image
	cellEmpty           *ebiten.Image
	panelBackground     *ebiten.Image
	detailBackground    *ebiten.Image
	equipmentBackground *ebiten.Image
}

// NewInventoryUI creates a new inventory UI with default settings.
func NewInventoryUI() *InventoryUI {
	ui := &InventoryUI{
		GridCols:               5,
		GridRows:               4,
		SelectedIndex:          0,
		Mode:                   0, // Start in inventory mode
		EquipmentSelectedIndex: 0,
		GridX:                  50,
		GridY:                  80,
		CellSize:               48,
		CellMargin:             4,
	}
	ui.initImages()
	return ui
}

// initImages creates the UI images.
func (ui *InventoryUI) initImages() {
	// Cell background (normal)
	ui.cellBackground = ebiten.NewImage(ui.CellSize, ui.CellSize)
	ui.cellBackground.Fill(color.RGBA{R: 50, G: 50, B: 60, A: 255})

	// Cell selected highlight
	ui.cellSelected = ebiten.NewImage(ui.CellSize, ui.CellSize)
	ui.cellSelected.Fill(color.RGBA{R: 80, G: 100, B: 120, A: 255})

	// Empty cell indicator
	ui.cellEmpty = ebiten.NewImage(ui.CellSize-8, ui.CellSize-8)
	ui.cellEmpty.Fill(color.RGBA{R: 35, G: 35, B: 45, A: 255})

	// Panel background
	panelWidth := ui.GridCols*(ui.CellSize+ui.CellMargin) + ui.CellMargin + 40
	panelHeight := ui.GridRows*(ui.CellSize+ui.CellMargin) + ui.CellMargin + 160
	ui.panelBackground = ebiten.NewImage(panelWidth, panelHeight)
	ui.panelBackground.Fill(color.RGBA{R: 30, G: 35, B: 40, A: 240})

	// Detail panel background
	detailWidth := config.ScreenWidth - panelWidth - 80
	detailHeight := panelHeight
	if detailWidth > 50 {
		ui.detailBackground = ebiten.NewImage(detailWidth, detailHeight)
		ui.detailBackground.Fill(color.RGBA{R: 25, G: 30, B: 35, A: 240})
	}

	// Equipment panel background
	equipWidth := panelWidth
	equipHeight := 6*(ui.CellSize+ui.CellMargin) + ui.CellMargin + 60
	ui.equipmentBackground = ebiten.NewImage(equipWidth, equipHeight)
	ui.equipmentBackground.Fill(color.RGBA{R: 35, G: 30, B: 40, A: 240})
}

// GetMaxSlots returns the maximum number of inventory slots displayed.
func (ui *InventoryUI) GetMaxSlots() int {
	return ui.GridCols * ui.GridRows
}

// MoveSelection moves the selection in the given direction.
func (ui *InventoryUI) MoveSelection(dir core.Direction, maxItems int) {
	if maxItems == 0 {
		return
	}

	col := ui.SelectedIndex % ui.GridCols
	row := ui.SelectedIndex / ui.GridCols

	switch dir {
	case core.DirUp:
		if row > 0 {
			row--
		}
	case core.DirDown:
		if row < ui.GridRows-1 {
			row++
		}
	case core.DirLeft:
		if col > 0 {
			col--
		}
	case core.DirRight:
		if col < ui.GridCols-1 {
			col++
		}
	}

	newIndex := row*ui.GridCols + col
	// Clamp to valid item range or available slots
	maxIndex := maxItems - 1
	if maxIndex < 0 {
		maxIndex = 0
	}
	if newIndex > maxIndex {
		// Allow selecting empty slots up to capacity but not beyond
		capacity := ui.GetMaxSlots()
		if newIndex >= capacity {
			newIndex = capacity - 1
		}
	}
	ui.SelectedIndex = newIndex
}

// ResetSelection resets the selection to the first item.
func (ui *InventoryUI) ResetSelection() {
	ui.SelectedIndex = 0
	ui.EquipmentSelectedIndex = 0
	ui.Mode = 0
}

// ToggleMode switches between inventory and equipment modes.
func (ui *InventoryUI) ToggleMode() {
	if ui.Mode == 0 {
		ui.Mode = 1
	} else {
		ui.Mode = 0
	}
}

// IsEquipmentMode returns true if in equipment selection mode.
func (ui *InventoryUI) IsEquipmentMode() bool {
	return ui.Mode == 1
}

// MoveEquipmentSelection moves the equipment selection up or down.
func (ui *InventoryUI) MoveEquipmentSelection(dir core.Direction) {
	switch dir {
	case core.DirUp:
		if ui.EquipmentSelectedIndex > 0 {
			ui.EquipmentSelectedIndex--
		}
	case core.DirDown:
		if ui.EquipmentSelectedIndex < 5 { // 6 equipment slots (0-5)
			ui.EquipmentSelectedIndex++
		}
	}
}

// GetSelectedEquipmentSlot returns the currently selected equipment slot.
func (ui *InventoryUI) GetSelectedEquipmentSlot() core.EquipmentSlot {
	slots := []core.EquipmentSlot{
		core.EquipSlotWeapon,
		core.EquipSlotHead,
		core.EquipSlotBody,
		core.EquipSlotHands,
		core.EquipSlotFeet,
		core.EquipSlotAccessory,
	}
	if ui.EquipmentSelectedIndex >= 0 && ui.EquipmentSelectedIndex < len(slots) {
		return slots[ui.EquipmentSelectedIndex]
	}
	return core.EquipSlotNone
}

// Draw renders the inventory UI.
func (ui *InventoryUI) Draw(screen *ebiten.Image, player *core.Entity) {
	if player == nil || player.Inventory == nil {
		return
	}

	// Draw panel background
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(ui.GridX-20), float64(ui.GridY-60))
	screen.DrawImage(ui.panelBackground, op)

	// Draw title based on mode
	var title string
	if ui.Mode == 0 {
		title = "INVENTORY"
	} else {
		title = "EQUIPMENT"
	}
	ui.drawText(screen, title, ui.GridX, ui.GridY-40, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	// Draw capacity
	capacityText := fmt.Sprintf("%d/%d", player.Inventory.Count(), player.Inventory.Capacity)
	ui.drawText(screen, capacityText, ui.GridX+150, ui.GridY-40, color.RGBA{R: 180, G: 180, B: 180, A: 255})

	// Draw grid
	items := player.Inventory.Items
	for row := 0; row < ui.GridRows; row++ {
		for col := 0; col < ui.GridCols; col++ {
			index := row*ui.GridCols + col
			x := ui.GridX + col*(ui.CellSize+ui.CellMargin)
			y := ui.GridY + row*(ui.CellSize+ui.CellMargin)

			ui.drawCell(screen, x, y, index, items)
		}
	}

	// Draw item details panel
	ui.drawItemDetails(screen, player)

	// Draw equipment panel
	ui.drawEquipmentPanel(screen, player)

	// Draw controls help
	ui.drawControls(screen)
}

// drawCell draws a single inventory cell.
func (ui *InventoryUI) drawCell(screen *ebiten.Image, x, y, index int, items []*core.Entity) {
	// Draw cell background
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))

	if index == ui.SelectedIndex {
		screen.DrawImage(ui.cellSelected, op)
	} else {
		screen.DrawImage(ui.cellBackground, op)
	}

	// Draw item if present
	if index < len(items) && items[index] != nil {
		item := items[index]
		ui.drawItemInCell(screen, x, y, item)
	} else {
		// Draw empty indicator
		opEmpty := &ebiten.DrawImageOptions{}
		opEmpty.GeoM.Translate(float64(x+4), float64(y+4))
		screen.DrawImage(ui.cellEmpty, opEmpty)
	}

	// Draw selection border
	if index == ui.SelectedIndex {
		ui.drawSelectionBorder(screen, x, y)
	}
}

// drawItemInCell draws an item inside a cell.
func (ui *InventoryUI) drawItemInCell(screen *ebiten.Image, x, y int, item *core.Entity) {
	if item.Renderable == nil {
		return
	}

	// Draw item color indicator
	itemSize := ui.CellSize - 12
	itemImg := ebiten.NewImage(itemSize, itemSize)
	itemImg.Fill(color.RGBA{
		R: item.Renderable.R,
		G: item.Renderable.G,
		B: item.Renderable.B,
		A: item.Renderable.A,
	})

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x+6), float64(y+6))
	screen.DrawImage(itemImg, op)

	// Draw stack count if stackable
	if item.Item != nil && item.Item.Stackable && item.Item.StackCount > 1 {
		countText := fmt.Sprintf("%d", item.Item.StackCount)
		ui.drawText(screen, countText, x+ui.CellSize-16, y+ui.CellSize-12, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	}

	// Draw equippable indicator
	if item.Equippable != nil {
		ui.drawText(screen, "E", x+2, y+2, color.RGBA{R: 100, G: 200, B: 100, A: 255})
	}

	// Draw consumable indicator
	if item.Consumable != nil {
		ui.drawText(screen, "C", x+2, y+2, color.RGBA{R: 200, G: 100, B: 100, A: 255})
	}
}

// drawSelectionBorder draws a highlight border around the selected cell.
func (ui *InventoryUI) drawSelectionBorder(screen *ebiten.Image, x, y int) {
	borderColor := color.RGBA{R: 255, G: 220, B: 100, A: 255}
	thickness := 2

	// Top border
	top := ebiten.NewImage(ui.CellSize, thickness)
	top.Fill(borderColor)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(top, op)

	// Bottom border
	op2 := &ebiten.DrawImageOptions{}
	op2.GeoM.Translate(float64(x), float64(y+ui.CellSize-thickness))
	screen.DrawImage(top, op2)

	// Left border
	left := ebiten.NewImage(thickness, ui.CellSize)
	left.Fill(borderColor)
	op3 := &ebiten.DrawImageOptions{}
	op3.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(left, op3)

	// Right border
	op4 := &ebiten.DrawImageOptions{}
	op4.GeoM.Translate(float64(x+ui.CellSize-thickness), float64(y))
	screen.DrawImage(left, op4)
}

// drawItemDetails draws the selected item's details.
func (ui *InventoryUI) drawItemDetails(screen *ebiten.Image, player *core.Entity) {
	detailX := ui.GridX + ui.GridCols*(ui.CellSize+ui.CellMargin) + 40
	detailY := ui.GridY

	// Draw detail background
	if ui.detailBackground != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(detailX-10), float64(ui.GridY-60))
		screen.DrawImage(ui.detailBackground, op)
	}

	items := player.Inventory.Items
	if ui.SelectedIndex >= len(items) || items[ui.SelectedIndex] == nil {
		ui.drawText(screen, "Empty Slot", detailX, detailY, color.RGBA{R: 150, G: 150, B: 150, A: 255})
		return
	}

	item := items[ui.SelectedIndex]
	lineHeight := 20
	y := detailY

	// Item name
	nameColor := ui.getRarityColor(item)
	ui.drawText(screen, item.Name, detailX, y, nameColor)
	y += lineHeight + 5

	// Item type/category
	categoryText := ui.getItemCategoryText(item)
	ui.drawText(screen, categoryText, detailX, y, color.RGBA{R: 150, G: 150, B: 150, A: 255})
	y += lineHeight

	// Stack info
	if item.Item != nil && item.Item.Stackable {
		stackText := fmt.Sprintf("Stack: %d/%d", item.Item.StackCount, item.Item.MaxStack)
		ui.drawText(screen, stackText, detailX, y, color.RGBA{R: 180, G: 180, B: 180, A: 255})
		y += lineHeight
	}

	// Value
	if item.Item != nil && item.Item.Value > 0 {
		valueText := fmt.Sprintf("Value: %d gold", item.Item.Value)
		ui.drawText(screen, valueText, detailX, y, color.RGBA{R: 255, G: 215, B: 0, A: 255})
		y += lineHeight
	}

	y += 10 // Spacing

	// Stats for equipment
	if item.Equippable != nil {
		if item.Equippable.AttackBonus != 0 {
			statText := fmt.Sprintf("Attack: +%d", item.Equippable.AttackBonus)
			ui.drawText(screen, statText, detailX, y, color.RGBA{R: 255, G: 100, B: 100, A: 255})
			y += lineHeight
		}
		if item.Equippable.DefenseBonus != 0 {
			statText := fmt.Sprintf("Defense: +%d", item.Equippable.DefenseBonus)
			ui.drawText(screen, statText, detailX, y, color.RGBA{R: 100, G: 100, B: 255, A: 255})
			y += lineHeight
		}
		if item.Equippable.HealthBonus != 0 {
			statText := fmt.Sprintf("Health: +%d", item.Equippable.HealthBonus)
			ui.drawText(screen, statText, detailX, y, color.RGBA{R: 100, G: 255, B: 100, A: 255})
			y += lineHeight
		}
		slotText := fmt.Sprintf("Slot: %s", item.Equippable.Slot.String())
		ui.drawText(screen, slotText, detailX, y, color.RGBA{R: 180, G: 180, B: 180, A: 255})
		y += lineHeight
	}

	// Effects for consumables
	if item.Consumable != nil {
		if item.Consumable.Effect.HealAmount > 0 {
			effectText := fmt.Sprintf("Heals: %d HP", item.Consumable.Effect.HealAmount)
			ui.drawText(screen, effectText, detailX, y, color.RGBA{R: 100, G: 255, B: 100, A: 255})
			y += lineHeight
		}
		if item.Consumable.Effect.AttackBonus > 0 {
			effectText := fmt.Sprintf("Temp Attack: +%d", item.Consumable.Effect.AttackBonus)
			ui.drawText(screen, effectText, detailX, y, color.RGBA{R: 255, G: 100, B: 100, A: 255})
			y += lineHeight
		}
		if item.Consumable.Effect.DefenseBonus > 0 {
			effectText := fmt.Sprintf("Temp Defense: +%d", item.Consumable.Effect.DefenseBonus)
			ui.drawText(screen, effectText, detailX, y, color.RGBA{R: 100, G: 100, B: 255, A: 255})
			y += lineHeight
		}
	}
}

// drawEquipmentPanel draws the equipment slots panel.
func (ui *InventoryUI) drawEquipmentPanel(screen *ebiten.Image, player *core.Entity) {
	if player == nil || player.Equipment == nil {
		return
	}

	// Position equipment panel below the inventory grid
	equipX := ui.GridX
	equipY := ui.GridY + ui.GridRows*(ui.CellSize+ui.CellMargin) + 60

	// Draw equipment background
	if ui.equipmentBackground != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(equipX-20), float64(equipY-30))
		screen.DrawImage(ui.equipmentBackground, op)
	}

	// Draw equipment title
	ui.drawText(screen, "EQUIPPED", equipX, equipY-15, color.RGBA{R: 200, G: 200, B: 255, A: 255})

	// Equipment slots
	slots := []struct {
		slot core.EquipmentSlot
		name string
	}{
		{core.EquipSlotWeapon, "Weapon"},
		{core.EquipSlotHead, "Head"},
		{core.EquipSlotBody, "Body"},
		{core.EquipSlotHands, "Hands"},
		{core.EquipSlotFeet, "Feet"},
		{core.EquipSlotAccessory, "Accessory"},
	}

	lineHeight := 24
	for i, s := range slots {
		y := equipY + i*lineHeight
		item := player.Equipment.GetSlot(s.slot)

		// Draw slot name
		slotColor := color.RGBA{R: 150, G: 150, B: 150, A: 255}
		ui.drawText(screen, s.name+":", equipX, y, slotColor)

		// Draw equipped item or "Empty"
		if item != nil {
			itemColor := color.RGBA{R: 100, G: 255, B: 100, A: 255}
			ui.drawText(screen, item.Name, equipX+100, y, itemColor)

			// Show stat bonuses
			if item.Equippable != nil {
				bonusX := equipX + 220
				if item.Equippable.AttackBonus > 0 {
					bonusText := fmt.Sprintf("+%dATK", item.Equippable.AttackBonus)
					ui.drawText(screen, bonusText, bonusX, y, color.RGBA{R: 255, G: 100, B: 100, A: 255})
					bonusX += 60
				}
				if item.Equippable.DefenseBonus > 0 {
					bonusText := fmt.Sprintf("+%dDEF", item.Equippable.DefenseBonus)
					ui.drawText(screen, bonusText, bonusX, y, color.RGBA{R: 100, G: 100, B: 255, A: 255})
					bonusX += 60
				}
				if item.Equippable.HealthBonus > 0 {
					bonusText := fmt.Sprintf("+%dHP", item.Equippable.HealthBonus)
					ui.drawText(screen, bonusText, bonusX, y, color.RGBA{R: 100, G: 255, B: 100, A: 255})
				}
			}
		} else {
			emptyColor := color.RGBA{R: 100, G: 100, B: 100, A: 255}
			ui.drawText(screen, "Empty", equipX+100, y, emptyColor)
		}

		// Draw selection indicator if in equipment mode
		if ui.Mode == 1 && i == ui.EquipmentSelectedIndex {
			selectColor := color.RGBA{R: 255, G: 220, B: 100, A: 255}
			ui.drawText(screen, ">", equipX-15, y, selectColor)
		}
	}

	// Draw total equipment bonuses
	totalY := equipY + len(slots)*lineHeight + 10
	totalAtk := player.Equipment.GetTotalAttackBonus()
	totalDef := player.Equipment.GetTotalDefenseBonus()
	totalHP := player.Equipment.GetTotalHealthBonus()

	ui.drawText(screen, "Totals:", equipX, totalY, color.RGBA{R: 180, G: 180, B: 180, A: 255})
	if totalAtk > 0 {
		ui.drawText(screen, fmt.Sprintf("+%d ATK", totalAtk), equipX+80, totalY, color.RGBA{R: 255, G: 100, B: 100, A: 255})
	}
	if totalDef > 0 {
		ui.drawText(screen, fmt.Sprintf("+%d DEF", totalDef), equipX+150, totalY, color.RGBA{R: 100, G: 100, B: 255, A: 255})
	}
	if totalHP > 0 {
		ui.drawText(screen, fmt.Sprintf("+%d HP", totalHP), equipX+220, totalY, color.RGBA{R: 100, G: 255, B: 100, A: 255})
	}
}

// drawControls draws the control hints.
func (ui *InventoryUI) drawControls(screen *ebiten.Image) {
	controlY := ui.GridY + ui.GridRows*(ui.CellSize+ui.CellMargin) + 250
	controlColor := color.RGBA{R: 180, G: 180, B: 180, A: 255}

	ui.drawText(screen, "Arrow Keys: Navigate   Tab: Switch Mode", ui.GridX, controlY, controlColor)
	if ui.Mode == 0 {
		ui.drawText(screen, "U: Use   E: Equip   Q: Drop   I/Esc: Close", ui.GridX, controlY+20, controlColor)
	} else {
		ui.drawText(screen, "R: Unequip   I/Esc: Close", ui.GridX, controlY+20, controlColor)
	}
}

// drawText draws text at the specified position.
func (ui *InventoryUI) drawText(screen *ebiten.Image, str string, x, y int, clr color.Color) {
	// Use a simple built-in font approach
	// Create a small image for each character and draw it
	// This is a simplified text rendering approach
	for i, ch := range str {
		charImg := ebiten.NewImage(8, 12)
		charImg.Fill(clr)

		// Create a simple character representation (colored box for each visible char)
		if ch != ' ' {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+i*8), float64(y))
			screen.DrawImage(charImg, op)
		}
	}
}

// getRarityColor returns a color based on item rarity (if determinable).
func (ui *InventoryUI) getRarityColor(item *core.Entity) color.RGBA {
	// Default white for most items
	return color.RGBA{R: 255, G: 255, B: 255, A: 255}
}

// getItemCategoryText returns a text description of the item category.
func (ui *InventoryUI) getItemCategoryText(item *core.Entity) string {
	if item.Consumable != nil {
		return "Consumable"
	}
	if item.Equippable != nil {
		return "Equipment"
	}
	return "Misc"
}

// GetSelectedItem returns the currently selected item, or nil if none.
func (ui *InventoryUI) GetSelectedItem(player *core.Entity) *core.Entity {
	if player == nil || player.Inventory == nil {
		return nil
	}
	items := player.Inventory.Items
	if ui.SelectedIndex >= len(items) {
		return nil
	}
	return items[ui.SelectedIndex]
}

// TextRenderer provides a way to render text using Ebitengine's text package.
// This is a placeholder - in a full implementation, you'd use a proper font.
type TextRenderer struct {
	face text.Face
}
