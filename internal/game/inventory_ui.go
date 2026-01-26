package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/ihavespoons/gametime/internal/core"
	"github.com/ihavespoons/gametime/pkg/config"
)

// DragState represents the current drag operation
type DragState struct {
	IsDragging  bool
	SourceIndex int                // Index of item being dragged
	SourceType  int                // 0 = inventory, 1 = equipment
	SourceSlot  core.EquipmentSlot // Equipment slot if dragging from equipment
	DragX       int                // Current drag position X
	DragY       int                // Current drag position Y
	Item        *core.Entity
}

// TooltipState manages tooltip display
type TooltipState struct {
	IsVisible bool
	X         int
	Y         int
	Item      *core.Entity
	HoverTime int // Frames hovering before showing tooltip
}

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

	// Layout - Full screen layout
	GridX      int // X position of the grid
	GridY      int // Y position of the grid
	CellSize   int // Size of each grid cell
	CellMargin int // Margin between cells

	// Full screen panel dimensions
	PanelX      int
	PanelY      int
	PanelWidth  int
	PanelHeight int

	// Mouse state
	MouseX     int
	MouseY     int
	HoverIndex int // -1 if not hovering over any cell
	HoverSlot  int // -1 if not hovering over equipment slot

	// Drag and drop
	Drag DragState

	// Tooltip
	Tooltip TooltipState

	// Pre-rendered images
	cellBackground      *ebiten.Image
	cellSelected        *ebiten.Image
	cellEmpty           *ebiten.Image
	cellHover           *ebiten.Image
	cellDragTarget      *ebiten.Image
	panelBackground     *ebiten.Image
	detailBackground    *ebiten.Image
	equipmentBackground *ebiten.Image
	equipmentSlotBg     *ebiten.Image
	equipmentSlotHover  *ebiten.Image
	tooltipBackground   *ebiten.Image
	overlayBackground   *ebiten.Image
}

// NewInventoryUI creates a new inventory UI with default settings.
func NewInventoryUI() *InventoryUI {
	// Full-screen layout calculations
	panelMargin := 20
	panelWidth := config.ScreenWidth - (panelMargin * 2)
	panelHeight := config.ScreenHeight - (panelMargin * 2)

	// Larger grid for full-screen: 6 columns x 5 rows = 30 slots
	gridCols := 6
	gridRows := 5
	cellSize := 56
	cellMargin := 6

	// Grid position (left side of panel)
	gridX := panelMargin + 30
	gridY := panelMargin + 60

	ui := &InventoryUI{
		GridCols:               gridCols,
		GridRows:               gridRows,
		SelectedIndex:          0,
		Mode:                   0, // Start in inventory mode
		EquipmentSelectedIndex: 0,
		GridX:                  gridX,
		GridY:                  gridY,
		CellSize:               cellSize,
		CellMargin:             cellMargin,
		PanelX:                 panelMargin,
		PanelY:                 panelMargin,
		PanelWidth:             panelWidth,
		PanelHeight:            panelHeight,
		HoverIndex:             -1,
		HoverSlot:              -1,
		Drag: DragState{
			IsDragging:  false,
			SourceIndex: -1,
			SourceType:  0,
		},
		Tooltip: TooltipState{
			IsVisible: false,
			HoverTime: 0,
		},
	}
	ui.initImages()
	return ui
}

// initImages creates the UI images.
func (ui *InventoryUI) initImages() {
	// Full-screen dark overlay
	ui.overlayBackground = ebiten.NewImage(config.ScreenWidth, config.ScreenHeight)
	ui.overlayBackground.Fill(color.RGBA{R: 0, G: 0, B: 0, A: 200})

	// Main panel background
	ui.panelBackground = ebiten.NewImage(ui.PanelWidth, ui.PanelHeight)
	ui.panelBackground.Fill(color.RGBA{R: 25, G: 28, B: 35, A: 250})

	// Draw panel border
	borderColor := color.RGBA{R: 80, G: 90, B: 110, A: 255}
	drawRectBorder(ui.panelBackground, 0, 0, ui.PanelWidth, ui.PanelHeight, 2, borderColor)

	// Cell background (normal)
	ui.cellBackground = ebiten.NewImage(ui.CellSize, ui.CellSize)
	ui.cellBackground.Fill(color.RGBA{R: 45, G: 48, B: 58, A: 255})
	drawRectBorder(ui.cellBackground, 0, 0, ui.CellSize, ui.CellSize, 1, color.RGBA{R: 60, G: 65, B: 75, A: 255})

	// Cell selected highlight
	ui.cellSelected = ebiten.NewImage(ui.CellSize, ui.CellSize)
	ui.cellSelected.Fill(color.RGBA{R: 70, G: 90, B: 120, A: 255})
	drawRectBorder(ui.cellSelected, 0, 0, ui.CellSize, ui.CellSize, 2, color.RGBA{R: 255, G: 220, B: 100, A: 255})

	// Cell hover highlight
	ui.cellHover = ebiten.NewImage(ui.CellSize, ui.CellSize)
	ui.cellHover.Fill(color.RGBA{R: 60, G: 70, B: 90, A: 255})
	drawRectBorder(ui.cellHover, 0, 0, ui.CellSize, ui.CellSize, 1, color.RGBA{R: 120, G: 140, B: 180, A: 255})

	// Cell drag target highlight
	ui.cellDragTarget = ebiten.NewImage(ui.CellSize, ui.CellSize)
	ui.cellDragTarget.Fill(color.RGBA{R: 50, G: 80, B: 50, A: 255})
	drawRectBorder(ui.cellDragTarget, 0, 0, ui.CellSize, ui.CellSize, 2, color.RGBA{R: 100, G: 200, B: 100, A: 255})

	// Empty cell indicator
	ui.cellEmpty = ebiten.NewImage(ui.CellSize-10, ui.CellSize-10)
	ui.cellEmpty.Fill(color.RGBA{R: 30, G: 32, B: 40, A: 255})

	// Detail panel background (right side)
	gridWidth := ui.GridCols*(ui.CellSize+ui.CellMargin) + ui.CellMargin
	detailWidth := ui.PanelWidth - gridWidth - 80
	detailHeight := ui.GridRows*(ui.CellSize+ui.CellMargin) + 40
	if detailWidth > 100 {
		ui.detailBackground = ebiten.NewImage(detailWidth, detailHeight)
		ui.detailBackground.Fill(color.RGBA{R: 35, G: 38, B: 48, A: 255})
		drawRectBorder(ui.detailBackground, 0, 0, detailWidth, detailHeight, 1, color.RGBA{R: 60, G: 65, B: 75, A: 255})
	}

	// Equipment panel background
	equipWidth := ui.PanelWidth - 60
	equipHeight := 180
	ui.equipmentBackground = ebiten.NewImage(equipWidth, equipHeight)
	ui.equipmentBackground.Fill(color.RGBA{R: 35, G: 38, B: 48, A: 255})
	drawRectBorder(ui.equipmentBackground, 0, 0, equipWidth, equipHeight, 1, color.RGBA{R: 60, G: 65, B: 75, A: 255})

	// Equipment slot backgrounds
	slotSize := 50
	ui.equipmentSlotBg = ebiten.NewImage(slotSize, slotSize)
	ui.equipmentSlotBg.Fill(color.RGBA{R: 45, G: 48, B: 58, A: 255})
	drawRectBorder(ui.equipmentSlotBg, 0, 0, slotSize, slotSize, 1, color.RGBA{R: 60, G: 65, B: 75, A: 255})

	ui.equipmentSlotHover = ebiten.NewImage(slotSize, slotSize)
	ui.equipmentSlotHover.Fill(color.RGBA{R: 55, G: 65, B: 85, A: 255})
	drawRectBorder(ui.equipmentSlotHover, 0, 0, slotSize, slotSize, 1, color.RGBA{R: 120, G: 140, B: 180, A: 255})

	// Tooltip background (will be resized dynamically)
	ui.tooltipBackground = ebiten.NewImage(200, 150)
	ui.tooltipBackground.Fill(color.RGBA{R: 20, G: 22, B: 28, A: 245})
	drawRectBorder(ui.tooltipBackground, 0, 0, 200, 150, 1, color.RGBA{R: 100, G: 110, B: 130, A: 255})
}

// drawRectBorder draws a border around a rectangle on an image
func drawRectBorder(img *ebiten.Image, x, y, w, h, thickness int, clr color.RGBA) {
	// Top border
	for i := 0; i < thickness; i++ {
		for px := x; px < x+w; px++ {
			img.Set(px, y+i, clr)
		}
	}
	// Bottom border
	for i := 0; i < thickness; i++ {
		for px := x; px < x+w; px++ {
			img.Set(px, y+h-1-i, clr)
		}
	}
	// Left border
	for i := 0; i < thickness; i++ {
		for py := y; py < y+h; py++ {
			img.Set(x+i, py, clr)
		}
	}
	// Right border
	for i := 0; i < thickness; i++ {
		for py := y; py < y+h; py++ {
			img.Set(x+w-1-i, py, clr)
		}
	}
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

	// Draw dark overlay for full-screen effect
	screen.DrawImage(ui.overlayBackground, nil)

	// Draw main panel background
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(ui.PanelX), float64(ui.PanelY))
	screen.DrawImage(ui.panelBackground, op)

	// Draw title
	titleY := ui.PanelY + 25
	ui.drawText(screen, "INVENTORY", ui.PanelX+30, titleY, color.RGBA{R: 220, G: 220, B: 240, A: 255})

	// Draw capacity
	capacityText := fmt.Sprintf("Items: %d/%d", player.Inventory.Count(), player.Inventory.Capacity)
	ui.drawText(screen, capacityText, ui.PanelX+200, titleY, color.RGBA{R: 150, G: 150, B: 160, A: 255})

	// Draw mode indicator
	modeText := "[TAB] Inventory"
	if ui.Mode == 1 {
		modeText = "[TAB] Equipment"
	}
	ui.drawText(screen, modeText, ui.PanelX+ui.PanelWidth-180, titleY, color.RGBA{R: 180, G: 180, B: 100, A: 255})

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

	// Draw item details panel (right side)
	ui.drawItemDetails(screen, player)

	// Draw equipment panel (below grid)
	ui.drawEquipmentPanel(screen, player)

	// Draw controls help
	ui.drawControls(screen)

	// Draw dragged item if dragging
	if ui.Drag.IsDragging && ui.Drag.Item != nil {
		ui.drawDraggedItem(screen, ui.Drag.Item)
	}

	// Draw tooltip if visible
	if ui.Tooltip.IsVisible && ui.Tooltip.Item != nil {
		ui.drawTooltip(screen, ui.Tooltip.Item)
	}
}

// drawCell draws a single inventory cell.
func (ui *InventoryUI) drawCell(screen *ebiten.Image, x, y, index int, items []*core.Entity) {
	// Draw cell background based on state
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))

	// Determine which background to use
	isSelected := index == ui.SelectedIndex && ui.Mode == 0
	isHovered := index == ui.HoverIndex && !ui.Drag.IsDragging
	isDragTarget := ui.Drag.IsDragging && index == ui.HoverIndex

	if isDragTarget {
		screen.DrawImage(ui.cellDragTarget, op)
	} else if isSelected {
		screen.DrawImage(ui.cellSelected, op)
	} else if isHovered {
		screen.DrawImage(ui.cellHover, op)
	} else {
		screen.DrawImage(ui.cellBackground, op)
	}

	// Draw item if present (and not being dragged from this cell)
	isDragSource := ui.Drag.IsDragging && ui.Drag.SourceType == 0 && ui.Drag.SourceIndex == index
	if index < len(items) && items[index] != nil && !isDragSource {
		item := items[index]
		ui.drawItemInCell(screen, x, y, item)
	} else if !isDragSource {
		// Draw empty indicator
		opEmpty := &ebiten.DrawImageOptions{}
		opEmpty.GeoM.Translate(float64(x+5), float64(y+5))
		screen.DrawImage(ui.cellEmpty, opEmpty)
	}

	// Draw selection border for keyboard selection
	if isSelected {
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
	gridWidth := ui.GridCols*(ui.CellSize+ui.CellMargin) + ui.CellMargin
	detailX := ui.GridX + gridWidth + 30
	detailY := ui.GridY

	// Draw detail background
	if ui.detailBackground != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(detailX-10), float64(detailY-10))
		screen.DrawImage(ui.detailBackground, op)
	}

	// Draw section title
	ui.drawText(screen, "ITEM DETAILS", detailX, detailY, color.RGBA{R: 180, G: 180, B: 200, A: 255})

	items := player.Inventory.Items
	if ui.SelectedIndex >= len(items) || items[ui.SelectedIndex] == nil {
		ui.drawText(screen, "Select an item", detailX, detailY+30, color.RGBA{R: 100, G: 100, B: 110, A: 255})
		ui.drawText(screen, "to view details", detailX, detailY+50, color.RGBA{R: 100, G: 100, B: 110, A: 255})
		return
	}

	item := items[ui.SelectedIndex]
	lineHeight := 22
	y := detailY + 30

	// Item name with colored background
	nameColor := ui.getRarityColor(item)
	ui.drawText(screen, item.Name, detailX, y, nameColor)
	y += lineHeight + 5

	// Item type/category
	categoryText := ui.getItemCategoryText(item)
	ui.drawText(screen, categoryText, detailX, y, color.RGBA{R: 130, G: 130, B: 140, A: 255})
	y += lineHeight

	// Stack info
	if item.Item != nil && item.Item.Stackable {
		stackText := fmt.Sprintf("Stack: %d/%d", item.Item.StackCount, item.Item.MaxStack)
		ui.drawText(screen, stackText, detailX, y, color.RGBA{R: 160, G: 160, B: 170, A: 255})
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
		ui.drawText(screen, "-- Stats --", detailX, y, color.RGBA{R: 150, G: 150, B: 160, A: 255})
		y += lineHeight
		if item.Equippable.AttackBonus != 0 {
			statText := fmt.Sprintf("Attack: +%d", item.Equippable.AttackBonus)
			ui.drawText(screen, statText, detailX, y, color.RGBA{R: 255, G: 120, B: 120, A: 255})
			y += lineHeight
		}
		if item.Equippable.DefenseBonus != 0 {
			statText := fmt.Sprintf("Defense: +%d", item.Equippable.DefenseBonus)
			ui.drawText(screen, statText, detailX, y, color.RGBA{R: 120, G: 120, B: 255, A: 255})
			y += lineHeight
		}
		if item.Equippable.HealthBonus != 0 {
			statText := fmt.Sprintf("Health: +%d", item.Equippable.HealthBonus)
			ui.drawText(screen, statText, detailX, y, color.RGBA{R: 120, G: 255, B: 120, A: 255})
			y += lineHeight
		}
		slotText := fmt.Sprintf("Slot: %s", item.Equippable.Slot.String())
		ui.drawText(screen, slotText, detailX, y, color.RGBA{R: 150, G: 150, B: 160, A: 255})
		y += lineHeight
	}

	// Effects for consumables
	if item.Consumable != nil {
		ui.drawText(screen, "-- Effects --", detailX, y, color.RGBA{R: 150, G: 150, B: 160, A: 255})
		y += lineHeight
		if item.Consumable.Effect.HealAmount > 0 {
			effectText := fmt.Sprintf("Heals: %d HP", item.Consumable.Effect.HealAmount)
			ui.drawText(screen, effectText, detailX, y, color.RGBA{R: 120, G: 255, B: 120, A: 255})
			y += lineHeight
		}
		if item.Consumable.Effect.AttackBonus > 0 {
			effectText := fmt.Sprintf("Temp Attack: +%d", item.Consumable.Effect.AttackBonus)
			ui.drawText(screen, effectText, detailX, y, color.RGBA{R: 255, G: 180, B: 120, A: 255})
			y += lineHeight
		}
		if item.Consumable.Effect.DefenseBonus > 0 {
			effectText := fmt.Sprintf("Temp Defense: +%d", item.Consumable.Effect.DefenseBonus)
			ui.drawText(screen, effectText, detailX, y, color.RGBA{R: 120, G: 180, B: 255, A: 255})
			y += lineHeight
		}
	}

	// Action hints based on item type
	y += 15
	ui.drawText(screen, "-- Actions --", detailX, y, color.RGBA{R: 150, G: 150, B: 160, A: 255})
	y += lineHeight
	if item.Consumable != nil {
		ui.drawText(screen, "[U] Use item", detailX, y, color.RGBA{R: 120, G: 200, B: 120, A: 255})
		y += lineHeight
	}
	if item.Equippable != nil {
		ui.drawText(screen, "[E] Equip item", detailX, y, color.RGBA{R: 120, G: 200, B: 120, A: 255})
		y += lineHeight
	}
	ui.drawText(screen, "[Q] Drop item", detailX, y, color.RGBA{R: 200, G: 120, B: 120, A: 255})
}

// drawEquipmentPanel draws the equipment slots panel.
func (ui *InventoryUI) drawEquipmentPanel(screen *ebiten.Image, player *core.Entity) {
	if player == nil || player.Equipment == nil {
		return
	}

	// Position equipment panel below the inventory grid
	equipX := ui.PanelX + 30
	equipY := ui.GridY + ui.GridRows*(ui.CellSize+ui.CellMargin) + 20

	// Draw equipment background
	if ui.equipmentBackground != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(equipX-10), float64(equipY-10))
		screen.DrawImage(ui.equipmentBackground, op)
	}

	// Draw equipment title
	ui.drawText(screen, "EQUIPMENT", equipX, equipY+5, color.RGBA{R: 200, G: 200, B: 240, A: 255})

	// Equipment slots - horizontal layout with visual slots
	slots := []struct {
		slot core.EquipmentSlot
		name string
	}{
		{core.EquipSlotWeapon, "Weapon"},
		{core.EquipSlotHead, "Head"},
		{core.EquipSlotBody, "Body"},
		{core.EquipSlotHands, "Hands"},
		{core.EquipSlotFeet, "Feet"},
		{core.EquipSlotAccessory, "Ring"},
	}

	slotSize := 50
	slotMargin := 8
	slotStartY := equipY + 30

	for i, s := range slots {
		slotX := equipX + i*(slotSize+slotMargin)
		slotY := slotStartY

		// Draw slot background
		opSlot := &ebiten.DrawImageOptions{}
		opSlot.GeoM.Translate(float64(slotX), float64(slotY))

		isHovered := ui.HoverSlot == i
		isSelected := ui.Mode == 1 && i == ui.EquipmentSelectedIndex
		isDragTarget := ui.Drag.IsDragging && ui.HoverSlot == i

		if isDragTarget || isSelected {
			screen.DrawImage(ui.equipmentSlotHover, opSlot)
			// Draw selection border
			ui.drawSelectionBorderAt(screen, slotX, slotY, slotSize)
		} else if isHovered {
			screen.DrawImage(ui.equipmentSlotHover, opSlot)
		} else {
			screen.DrawImage(ui.equipmentSlotBg, opSlot)
		}

		// Draw equipped item or empty slot indicator
		item := player.Equipment.GetSlot(s.slot)
		isDragSource := ui.Drag.IsDragging && ui.Drag.SourceType == 1 && ui.Drag.SourceSlot == s.slot

		if item != nil && !isDragSource {
			// Draw item color
			itemSize := slotSize - 10
			itemImg := ebiten.NewImage(itemSize, itemSize)
			if item.Renderable != nil {
				itemImg.Fill(color.RGBA{
					R: item.Renderable.R,
					G: item.Renderable.G,
					B: item.Renderable.B,
					A: item.Renderable.A,
				})
			} else {
				itemImg.Fill(color.RGBA{R: 150, G: 150, B: 150, A: 255})
			}
			opItem := &ebiten.DrawImageOptions{}
			opItem.GeoM.Translate(float64(slotX+5), float64(slotY+5))
			screen.DrawImage(itemImg, opItem)
		}

		// Draw slot label below
		labelColor := color.RGBA{R: 120, G: 120, B: 130, A: 255}
		if isSelected {
			labelColor = color.RGBA{R: 255, G: 220, B: 100, A: 255}
		}
		ui.drawTextCentered(screen, s.name, slotX+slotSize/2, slotY+slotSize+12, labelColor)
	}

	// Draw total equipment bonuses
	totalY := slotStartY + slotSize + 35
	totalAtk := player.Equipment.GetTotalAttackBonus()
	totalDef := player.Equipment.GetTotalDefenseBonus()
	totalHP := player.Equipment.GetTotalHealthBonus()

	ui.drawText(screen, "Bonuses:", equipX, totalY, color.RGBA{R: 150, G: 150, B: 160, A: 255})
	bonusX := equipX + 90
	if totalAtk > 0 {
		ui.drawText(screen, fmt.Sprintf("+%d ATK", totalAtk), bonusX, totalY, color.RGBA{R: 255, G: 120, B: 120, A: 255})
		bonusX += 80
	}
	if totalDef > 0 {
		ui.drawText(screen, fmt.Sprintf("+%d DEF", totalDef), bonusX, totalY, color.RGBA{R: 120, G: 120, B: 255, A: 255})
		bonusX += 80
	}
	if totalHP > 0 {
		ui.drawText(screen, fmt.Sprintf("+%d HP", totalHP), bonusX, totalY, color.RGBA{R: 120, G: 255, B: 120, A: 255})
	}
}

// drawSelectionBorderAt draws a selection border at specific coordinates with given size
func (ui *InventoryUI) drawSelectionBorderAt(screen *ebiten.Image, x, y, size int) {
	borderColor := color.RGBA{R: 255, G: 220, B: 100, A: 255}
	thickness := 2

	// Top border
	top := ebiten.NewImage(size, thickness)
	top.Fill(borderColor)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(top, op)

	// Bottom border
	op2 := &ebiten.DrawImageOptions{}
	op2.GeoM.Translate(float64(x), float64(y+size-thickness))
	screen.DrawImage(top, op2)

	// Left border
	left := ebiten.NewImage(thickness, size)
	left.Fill(borderColor)
	op3 := &ebiten.DrawImageOptions{}
	op3.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(left, op3)

	// Right border
	op4 := &ebiten.DrawImageOptions{}
	op4.GeoM.Translate(float64(x+size-thickness), float64(y))
	screen.DrawImage(left, op4)
}

// drawTextCentered draws text centered at the given position
func (ui *InventoryUI) drawTextCentered(screen *ebiten.Image, str string, centerX, y int, clr color.Color) {
	textWidth := len(str) * 7 // Approximate width based on character count
	x := centerX - textWidth/2
	ui.drawText(screen, str, x, y, clr)
}

// drawControls draws the control hints.
func (ui *InventoryUI) drawControls(screen *ebiten.Image) {
	controlY := ui.PanelY + ui.PanelHeight - 45
	controlColor := color.RGBA{R: 140, G: 140, B: 150, A: 255}

	ui.drawText(screen, "Mouse: Click to select, Drag to move items", ui.PanelX+30, controlY, controlColor)
	ui.drawText(screen, "Keys: Arrows/WASD Navigate   Tab: Switch Mode   U: Use   E: Equip   Q: Drop   I/Esc: Close", ui.PanelX+30, controlY+18, controlColor)
}

// UpdateMouse updates mouse position and hover states
func (ui *InventoryUI) UpdateMouse(mouseX, mouseY int, player *core.Entity) {
	ui.MouseX = mouseX
	ui.MouseY = mouseY

	// Update drag position if dragging
	if ui.Drag.IsDragging {
		ui.Drag.DragX = mouseX
		ui.Drag.DragY = mouseY
	}

	// Check hover over inventory grid
	prevHoverIndex := ui.HoverIndex
	ui.HoverIndex = ui.getCellAtPosition(mouseX, mouseY)

	// Check hover over equipment slots
	ui.HoverSlot = ui.getEquipmentSlotAtPosition(mouseX, mouseY, player)

	// Update tooltip
	ui.updateTooltip(prevHoverIndex, player)
}

// getCellAtPosition returns the inventory cell index at the given screen position, or -1 if none
func (ui *InventoryUI) getCellAtPosition(x, y int) int {
	// Check if within grid bounds
	gridWidth := ui.GridCols * (ui.CellSize + ui.CellMargin)
	gridHeight := ui.GridRows * (ui.CellSize + ui.CellMargin)

	if x < ui.GridX || x >= ui.GridX+gridWidth ||
		y < ui.GridY || y >= ui.GridY+gridHeight {
		return -1
	}

	// Calculate cell position
	relX := x - ui.GridX
	relY := y - ui.GridY

	col := relX / (ui.CellSize + ui.CellMargin)
	row := relY / (ui.CellSize + ui.CellMargin)

	// Check if within the cell (not in margin)
	cellX := col * (ui.CellSize + ui.CellMargin)
	cellY := row * (ui.CellSize + ui.CellMargin)

	if relX-cellX >= ui.CellSize || relY-cellY >= ui.CellSize {
		return -1 // In margin area
	}

	if col >= 0 && col < ui.GridCols && row >= 0 && row < ui.GridRows {
		return row*ui.GridCols + col
	}

	return -1
}

// getEquipmentSlotAtPosition returns the equipment slot index at the given position, or -1 if none
func (ui *InventoryUI) getEquipmentSlotAtPosition(x, y int, player *core.Entity) int {
	if player == nil || player.Equipment == nil {
		return -1
	}

	equipX := ui.PanelX + 30
	equipY := ui.GridY + ui.GridRows*(ui.CellSize+ui.CellMargin) + 20
	slotStartY := equipY + 30

	slotSize := 50
	slotMargin := 8

	for i := 0; i < 6; i++ {
		slotX := equipX + i*(slotSize+slotMargin)
		slotY := slotStartY

		if x >= slotX && x < slotX+slotSize &&
			y >= slotY && y < slotY+slotSize {
			return i
		}
	}

	return -1
}

// updateTooltip manages tooltip visibility and timing
func (ui *InventoryUI) updateTooltip(prevHoverIndex int, player *core.Entity) {
	// Don't show tooltip while dragging
	if ui.Drag.IsDragging {
		ui.Tooltip.IsVisible = false
		ui.Tooltip.HoverTime = 0
		return
	}

	// Check if hovering over an item
	var hoverItem *core.Entity

	if ui.HoverIndex >= 0 && player != nil && player.Inventory != nil {
		if ui.HoverIndex < len(player.Inventory.Items) {
			hoverItem = player.Inventory.Items[ui.HoverIndex]
		}
	} else if ui.HoverSlot >= 0 && player != nil && player.Equipment != nil {
		slots := []core.EquipmentSlot{
			core.EquipSlotWeapon,
			core.EquipSlotHead,
			core.EquipSlotBody,
			core.EquipSlotHands,
			core.EquipSlotFeet,
			core.EquipSlotAccessory,
		}
		if ui.HoverSlot < len(slots) {
			hoverItem = player.Equipment.GetSlot(slots[ui.HoverSlot])
		}
	}

	// If hover target changed, reset timer
	if ui.HoverIndex != prevHoverIndex || ui.Tooltip.Item != hoverItem {
		ui.Tooltip.HoverTime = 0
		ui.Tooltip.IsVisible = false
	}

	ui.Tooltip.Item = hoverItem

	if hoverItem != nil {
		ui.Tooltip.HoverTime++
		// Show tooltip after hovering for 30 frames (~0.5 seconds at 60fps)
		if ui.Tooltip.HoverTime > 30 {
			ui.Tooltip.IsVisible = true
			ui.Tooltip.X = ui.MouseX + 15
			ui.Tooltip.Y = ui.MouseY + 15

			// Keep tooltip on screen
			tooltipWidth := 200
			tooltipHeight := 150
			if ui.Tooltip.X+tooltipWidth > config.ScreenWidth {
				ui.Tooltip.X = ui.MouseX - tooltipWidth - 5
			}
			if ui.Tooltip.Y+tooltipHeight > config.ScreenHeight {
				ui.Tooltip.Y = ui.MouseY - tooltipHeight - 5
			}
		}
	} else {
		ui.Tooltip.IsVisible = false
		ui.Tooltip.HoverTime = 0
	}
}

// HandleMouseClick processes mouse clicks for selection
func (ui *InventoryUI) HandleMouseClick(mouseX, mouseY int, player *core.Entity) bool {
	// Check inventory grid click
	cellIndex := ui.getCellAtPosition(mouseX, mouseY)
	if cellIndex >= 0 {
		ui.SelectedIndex = cellIndex
		ui.Mode = 0 // Switch to inventory mode
		return true
	}

	// Check equipment slot click
	slotIndex := ui.getEquipmentSlotAtPosition(mouseX, mouseY, player)
	if slotIndex >= 0 {
		ui.EquipmentSelectedIndex = slotIndex
		ui.Mode = 1 // Switch to equipment mode
		return true
	}

	return false
}

// StartDrag begins a drag operation
func (ui *InventoryUI) StartDrag(mouseX, mouseY int, player *core.Entity) bool {
	if player == nil {
		return false
	}

	// Check if starting drag from inventory
	cellIndex := ui.getCellAtPosition(mouseX, mouseY)
	if cellIndex >= 0 && player.Inventory != nil && cellIndex < len(player.Inventory.Items) {
		item := player.Inventory.Items[cellIndex]
		if item != nil {
			ui.Drag.IsDragging = true
			ui.Drag.SourceIndex = cellIndex
			ui.Drag.SourceType = 0 // Inventory
			ui.Drag.DragX = mouseX
			ui.Drag.DragY = mouseY
			ui.Drag.Item = item
			return true
		}
	}

	// Check if starting drag from equipment
	slotIndex := ui.getEquipmentSlotAtPosition(mouseX, mouseY, player)
	if slotIndex >= 0 && player.Equipment != nil {
		slots := []core.EquipmentSlot{
			core.EquipSlotWeapon,
			core.EquipSlotHead,
			core.EquipSlotBody,
			core.EquipSlotHands,
			core.EquipSlotFeet,
			core.EquipSlotAccessory,
		}
		if slotIndex < len(slots) {
			item := player.Equipment.GetSlot(slots[slotIndex])
			if item != nil {
				ui.Drag.IsDragging = true
				ui.Drag.SourceIndex = slotIndex
				ui.Drag.SourceType = 1 // Equipment
				ui.Drag.SourceSlot = slots[slotIndex]
				ui.Drag.DragX = mouseX
				ui.Drag.DragY = mouseY
				ui.Drag.Item = item
				return true
			}
		}
	}

	return false
}

// EndDrag completes a drag operation and returns the action to perform
// Returns: (action type, source index, target index, success)
// Action types: 0=none, 1=swap inventory, 2=equip from inventory, 3=unequip to inventory, 4=swap equipment
func (ui *InventoryUI) EndDrag(mouseX, mouseY int, player *core.Entity) (int, int, int, bool) {
	if !ui.Drag.IsDragging {
		return 0, -1, -1, false
	}

	defer ui.CancelDrag()

	sourceIndex := ui.Drag.SourceIndex
	sourceType := ui.Drag.SourceType

	// Check drop target
	targetCellIndex := ui.getCellAtPosition(mouseX, mouseY)
	targetSlotIndex := ui.getEquipmentSlotAtPosition(mouseX, mouseY, player)

	// Inventory to inventory swap
	if sourceType == 0 && targetCellIndex >= 0 && targetCellIndex != sourceIndex {
		return 1, sourceIndex, targetCellIndex, true
	}

	// Inventory to equipment (equip)
	if sourceType == 0 && targetSlotIndex >= 0 {
		return 2, sourceIndex, targetSlotIndex, true
	}

	// Equipment to inventory (unequip)
	if sourceType == 1 && targetCellIndex >= 0 {
		return 3, sourceIndex, targetCellIndex, true
	}

	// Equipment to equipment swap (not typically supported, but handle gracefully)
	if sourceType == 1 && targetSlotIndex >= 0 && targetSlotIndex != sourceIndex {
		return 4, sourceIndex, targetSlotIndex, true
	}

	return 0, -1, -1, false
}

// CancelDrag cancels the current drag operation
func (ui *InventoryUI) CancelDrag() {
	ui.Drag.IsDragging = false
	ui.Drag.SourceIndex = -1
	ui.Drag.SourceType = 0
	ui.Drag.Item = nil
}

// IsDragging returns true if a drag operation is in progress
func (ui *InventoryUI) IsDragging() bool {
	return ui.Drag.IsDragging
}

// drawDraggedItem draws the item being dragged at the cursor position
func (ui *InventoryUI) drawDraggedItem(screen *ebiten.Image, item *core.Entity) {
	if item == nil || item.Renderable == nil {
		return
	}

	dragSize := ui.CellSize - 8
	dragImg := ebiten.NewImage(dragSize, dragSize)
	dragImg.Fill(color.RGBA{
		R: item.Renderable.R,
		G: item.Renderable.G,
		B: item.Renderable.B,
		A: 200, // Semi-transparent
	})

	// Draw with offset so item is centered on cursor
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(ui.Drag.DragX-dragSize/2), float64(ui.Drag.DragY-dragSize/2))
	op.ColorScale.ScaleAlpha(0.8)
	screen.DrawImage(dragImg, op)

	// Draw border
	borderImg := ebiten.NewImage(dragSize, 2)
	borderImg.Fill(color.RGBA{R: 255, G: 255, B: 255, A: 200})
	opBorder := &ebiten.DrawImageOptions{}
	opBorder.GeoM.Translate(float64(ui.Drag.DragX-dragSize/2), float64(ui.Drag.DragY-dragSize/2))
	screen.DrawImage(borderImg, opBorder)
}

// drawTooltip draws a tooltip for the hovered item
func (ui *InventoryUI) drawTooltip(screen *ebiten.Image, item *core.Entity) {
	if item == nil {
		return
	}

	tooltipWidth := 200
	tooltipHeight := 120

	// Calculate required height based on content
	lines := 3 // Name, category, value
	if item.Equippable != nil {
		if item.Equippable.AttackBonus != 0 {
			lines++
		}
		if item.Equippable.DefenseBonus != 0 {
			lines++
		}
		if item.Equippable.HealthBonus != 0 {
			lines++
		}
		lines++ // Slot
	}
	if item.Consumable != nil {
		if item.Consumable.Effect.HealAmount > 0 {
			lines++
		}
		if item.Consumable.Effect.AttackBonus > 0 {
			lines++
		}
		if item.Consumable.Effect.DefenseBonus > 0 {
			lines++
		}
	}
	tooltipHeight = 20 + lines*16

	// Draw tooltip background
	tooltipBg := ebiten.NewImage(tooltipWidth, tooltipHeight)
	tooltipBg.Fill(color.RGBA{R: 20, G: 22, B: 30, A: 245})
	drawRectBorder(tooltipBg, 0, 0, tooltipWidth, tooltipHeight, 1, color.RGBA{R: 100, G: 110, B: 140, A: 255})

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(ui.Tooltip.X), float64(ui.Tooltip.Y))
	screen.DrawImage(tooltipBg, op)

	// Draw tooltip content
	x := ui.Tooltip.X + 10
	y := ui.Tooltip.Y + 12
	lineHeight := 16

	// Item name with rarity color
	nameColor := ui.getRarityColor(item)
	ui.drawText(screen, item.Name, x, y, nameColor)
	y += lineHeight

	// Category
	categoryText := ui.getItemCategoryText(item)
	ui.drawText(screen, categoryText, x, y, color.RGBA{R: 130, G: 130, B: 140, A: 255})
	y += lineHeight

	// Value
	if item.Item != nil && item.Item.Value > 0 {
		valueText := fmt.Sprintf("Value: %d gold", item.Item.Value)
		ui.drawText(screen, valueText, x, y, color.RGBA{R: 255, G: 215, B: 0, A: 255})
		y += lineHeight
	}

	// Equipment stats
	if item.Equippable != nil {
		if item.Equippable.AttackBonus != 0 {
			ui.drawText(screen, fmt.Sprintf("+%d Attack", item.Equippable.AttackBonus), x, y, color.RGBA{R: 255, G: 120, B: 120, A: 255})
			y += lineHeight
		}
		if item.Equippable.DefenseBonus != 0 {
			ui.drawText(screen, fmt.Sprintf("+%d Defense", item.Equippable.DefenseBonus), x, y, color.RGBA{R: 120, G: 120, B: 255, A: 255})
			y += lineHeight
		}
		if item.Equippable.HealthBonus != 0 {
			ui.drawText(screen, fmt.Sprintf("+%d Health", item.Equippable.HealthBonus), x, y, color.RGBA{R: 120, G: 255, B: 120, A: 255})
			y += lineHeight
		}
		ui.drawText(screen, fmt.Sprintf("Slot: %s", item.Equippable.Slot.String()), x, y, color.RGBA{R: 130, G: 130, B: 140, A: 255})
		y += lineHeight
	}

	// Consumable effects
	if item.Consumable != nil {
		if item.Consumable.Effect.HealAmount > 0 {
			ui.drawText(screen, fmt.Sprintf("Heals %d HP", item.Consumable.Effect.HealAmount), x, y, color.RGBA{R: 120, G: 255, B: 120, A: 255})
			y += lineHeight
		}
		if item.Consumable.Effect.AttackBonus > 0 {
			ui.drawText(screen, fmt.Sprintf("Temp +%d Attack", item.Consumable.Effect.AttackBonus), x, y, color.RGBA{R: 255, G: 180, B: 120, A: 255})
			y += lineHeight
		}
		if item.Consumable.Effect.DefenseBonus > 0 {
			ui.drawText(screen, fmt.Sprintf("Temp +%d Defense", item.Consumable.Effect.DefenseBonus), x, y, color.RGBA{R: 120, G: 180, B: 255, A: 255})
		}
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
