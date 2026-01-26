package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ihavespoons/gametime/internal/core"
	"github.com/ihavespoons/gametime/pkg/config"
)

// CombatUI handles the combat interface display.
type CombatUI struct {
	// Layout constants
	panelWidth  int
	panelHeight int
	barWidth    int
	barHeight   int

	// Cached images for performance
	panelImage   *ebiten.Image
	menuImage    *ebiten.Image
	msgImage     *ebiten.Image
	barBgImage   *ebiten.Image
	barFillImage *ebiten.Image
	borderHImage *ebiten.Image
	borderVImage *ebiten.Image
	charImages   map[color.RGBA]*ebiten.Image
}

// NewCombatUI creates a new combat UI.
func NewCombatUI() *CombatUI {
	c := &CombatUI{
		panelWidth:  300,
		panelHeight: 200,
		barWidth:    120,
		barHeight:   12,
		charImages:  make(map[color.RGBA]*ebiten.Image),
	}
	c.initImages()
	return c
}

// initImages creates cached images for the combat UI.
func (c *CombatUI) initImages() {
	c.panelImage = ebiten.NewImage(c.panelWidth, 400)   // Large enough for combat panel
	c.menuImage = ebiten.NewImage(400, 60)              // Action menu
	c.msgImage = ebiten.NewImage(350, 100)              // Message panel
	c.barBgImage = ebiten.NewImage(c.barWidth, c.barHeight)
	c.barBgImage.Fill(color.RGBA{R: 30, G: 30, B: 30, A: 255})
	c.barFillImage = ebiten.NewImage(c.barWidth-2, c.barHeight-2)
	c.borderHImage = ebiten.NewImage(1, 1)
	c.borderVImage = ebiten.NewImage(1, 1)
}

// Draw renders the combat UI.
func (c *CombatUI) Draw(screen *ebiten.Image, player *core.Entity, combat *core.CombatState) {
	if combat == nil || !combat.IsActive() {
		return
	}

	// Draw combat overlay panel on the right side
	panelX := config.ScreenWidth - c.panelWidth - 10
	panelY := 10

	c.drawCombatPanel(screen, panelX, panelY, player, combat)

	// Draw action menu at the bottom
	c.drawActionMenu(screen, combat)

	// Draw combat messages
	c.drawCombatMessages(screen, combat)
}

// drawCombatPanel draws the main combat status panel.
func (c *CombatUI) drawCombatPanel(screen *ebiten.Image, x, y int, player *core.Entity, combat *core.CombatState) {
	// Calculate panel height based on combatants
	enemies := combat.GetLivingEnemies()
	panelHeight := 80 + len(enemies)*50 + 60 // Header + enemies + player section

	// Draw panel background using cached image
	c.panelImage.Fill(color.RGBA{R: 25, G: 25, B: 40, A: 230})
	c.drawBorder(c.panelImage, color.RGBA{R: 150, G: 60, B: 60, A: 255}, 2)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(1, float64(panelHeight)/400.0)
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(c.panelImage, op)

	// Draw combat header
	c.drawText(screen, "COMBAT", x+10, y+10, color.RGBA{R: 255, G: 100, B: 100, A: 255})

	// Draw phase indicator
	phaseText := "Phase: " + combat.Phase.String()
	c.drawText(screen, phaseText, x+10, y+30, color.RGBA{R: 180, G: 180, B: 200, A: 255})

	// Draw enemy statuses
	enemyY := y + 55
	c.drawText(screen, "ENEMIES", x+10, enemyY, color.RGBA{R: 255, G: 150, B: 150, A: 255})
	enemyY += 20

	for _, enemy := range enemies {
		if enemy == nil || enemy.Stats == nil {
			continue
		}

		// Enemy name
		nameColor := color.RGBA{R: 255, G: 100, B: 100, A: 255}
		if combat.GetCurrentActor() != nil && combat.GetCurrentActor().ID == enemy.ID {
			nameColor = color.RGBA{R: 255, G: 255, B: 100, A: 255} // Highlight current actor
		}
		c.drawText(screen, enemy.Name, x+15, enemyY, nameColor)
		enemyY += 16

		// Enemy HP bar
		healthPercent := float64(enemy.Stats.Health) / float64(enemy.Stats.MaxHealth)
		c.drawHealthBar(screen, x+15, enemyY, healthPercent)

		// HP text
		hpText := core.Itoa(enemy.Stats.Health) + "/" + core.Itoa(enemy.Stats.MaxHealth)
		c.drawText(screen, hpText, x+15+c.barWidth+10, enemyY+1, color.RGBA{R: 180, G: 180, B: 180, A: 255})

		enemyY += 25
	}

	// Draw player status section
	playerY := enemyY + 10
	c.drawText(screen, "YOUR STATUS", x+10, playerY, color.RGBA{R: 100, G: 200, B: 100, A: 255})
	playerY += 20

	if player != nil && player.Stats != nil {
		// Player HP
		healthPercent := player.GetHealthPercentage() / 100.0
		c.drawHealthBar(screen, x+15, playerY, healthPercent)
		hpText := core.Itoa(player.Stats.Health) + "/" + core.Itoa(player.GetEffectiveMaxHealth())
		c.drawText(screen, hpText, x+15+c.barWidth+10, playerY+1, color.RGBA{R: 180, G: 180, B: 180, A: 255})
	}
}

// drawActionMenu draws the combat action selection menu.
func (c *CombatUI) drawActionMenu(screen *ebiten.Image, combat *core.CombatState) {
	if !combat.IsPlayerTurn() {
		return
	}

	// Draw action menu at the bottom center
	menuWidth := 400
	menuHeight := 60
	menuX := (config.ScreenWidth - menuWidth) / 2
	menuY := config.ScreenHeight - menuHeight - 20

	// Draw menu background using cached image
	c.menuImage.Fill(color.RGBA{R: 30, G: 30, B: 50, A: 240})
	c.drawBorder(c.menuImage, color.RGBA{R: 100, G: 100, B: 150, A: 255}, 2)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(menuX), float64(menuY))
	screen.DrawImage(c.menuImage, op)

	// Draw action options
	y := menuY + 10
	c.drawText(screen, "Choose Action:", menuX+10, y, color.RGBA{R: 200, G: 200, B: 255, A: 255})

	y += 20
	actions := []struct {
		key  string
		name string
		clr  color.RGBA
	}{
		{"F", "Attack", color.RGBA{R: 255, G: 100, B: 100, A: 255}},
		{"R", "Defend", color.RGBA{R: 100, G: 100, B: 255, A: 255}},
		{"U", "Use Item", color.RGBA{R: 100, G: 255, B: 100, A: 255}},
		{"X", "Flee", color.RGBA{R: 255, G: 200, B: 100, A: 255}},
	}

	x := menuX + 10
	for _, action := range actions {
		// Key
		c.drawText(screen, "["+action.key+"]", x, y, color.RGBA{R: 255, G: 220, B: 100, A: 255})
		// Action name
		c.drawText(screen, action.name, x+30, y, action.clr)
		x += 95
	}
}

// drawCombatMessages draws combat log messages.
func (c *CombatUI) drawCombatMessages(screen *ebiten.Image, combat *core.CombatState) {
	messages := combat.GetRecentMessages(4)
	if len(messages) == 0 {
		return
	}

	// Draw message panel on the left side
	msgWidth := 350
	msgHeight := len(messages)*16 + 20
	msgX := 10
	msgY := config.ScreenHeight - msgHeight - 100

	// Draw background using cached image
	c.msgImage.Fill(color.RGBA{R: 20, G: 20, B: 30, A: 200})

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(1, float64(msgHeight)/100.0)
	op.GeoM.Translate(float64(msgX), float64(msgY))
	screen.DrawImage(c.msgImage, op)

	// Draw messages
	y := msgY + 10
	for i, msg := range messages {
		alpha := uint8(120 + (135 * i / len(messages)))
		c.drawText(screen, msg, msgX+10, y, color.RGBA{R: alpha, G: alpha, B: alpha, A: 255})
		y += 16
	}
}

// drawHealthBar draws a health bar at the given position.
func (c *CombatUI) drawHealthBar(screen *ebiten.Image, x, y int, fillPercent float64) {
	// Background - use cached image
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(c.barBgImage, op)

	// Fill
	if fillPercent > 0 {
		fillWidth := int(float64(c.barWidth-2) * fillPercent)
		if fillWidth < 1 {
			fillWidth = 1
		}

		fillColor := c.getHealthColor(fillPercent)
		c.barFillImage.Fill(fillColor)

		fillOp := &ebiten.DrawImageOptions{}
		fillOp.GeoM.Scale(float64(fillWidth)/float64(c.barWidth-2), 1)
		fillOp.GeoM.Translate(float64(x+1), float64(y+1))
		screen.DrawImage(c.barFillImage, fillOp)
	}
}

// getHealthColor returns a color based on health percentage.
func (c *CombatUI) getHealthColor(percent float64) color.RGBA {
	if percent > 0.6 {
		return color.RGBA{R: 50, G: 180, B: 50, A: 255}
	} else if percent > 0.3 {
		return color.RGBA{R: 200, G: 180, B: 50, A: 255}
	}
	return color.RGBA{R: 200, G: 50, B: 50, A: 255}
}

// drawText draws text at the specified position.
func (c *CombatUI) drawText(screen *ebiten.Image, str string, x, y int, clr color.Color) {
	rgba, ok := clr.(color.RGBA)
	if !ok {
		r1, g1, b1, a1 := clr.RGBA()
		rgba = color.RGBA{R: uint8(r1 >> 8), G: uint8(g1 >> 8), B: uint8(b1 >> 8), A: uint8(a1 >> 8)}
	}

	charImg := c.getCharImage(rgba)

	for i, ch := range str {
		if ch != ' ' {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+i*7), float64(y))
			screen.DrawImage(charImg, op)
		}
	}
}

// getCharImage returns a cached character image for the given color.
func (c *CombatUI) getCharImage(clr color.RGBA) *ebiten.Image {
	if img, ok := c.charImages[clr]; ok {
		return img
	}

	img := ebiten.NewImage(6, 10)
	img.Fill(clr)
	c.charImages[clr] = img
	return img
}

// drawBorder draws a border around an image.
func (c *CombatUI) drawBorder(img *ebiten.Image, clr color.RGBA, thickness int) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()

	c.borderHImage.Fill(clr)
	c.borderVImage.Fill(clr)

	// Top border
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(thickness))
	img.DrawImage(c.borderHImage, op)

	// Bottom border
	op2 := &ebiten.DrawImageOptions{}
	op2.GeoM.Scale(float64(w), float64(thickness))
	op2.GeoM.Translate(0, float64(h-thickness))
	img.DrawImage(c.borderHImage, op2)

	// Left border
	op3 := &ebiten.DrawImageOptions{}
	op3.GeoM.Scale(float64(thickness), float64(h))
	img.DrawImage(c.borderVImage, op3)

	// Right border
	op4 := &ebiten.DrawImageOptions{}
	op4.GeoM.Scale(float64(thickness), float64(h))
	op4.GeoM.Translate(float64(w-thickness), 0)
	img.DrawImage(c.borderVImage, op4)
}
