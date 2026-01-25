package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ihavespoons/gametime/internal/core"
	"github.com/ihavespoons/gametime/pkg/config"
)

// HUD handles the in-game heads-up display.
type HUD struct {
	// Pre-rendered images for performance
	barBackground *ebiten.Image
	healthFill    *ebiten.Image
	xpFill        *ebiten.Image
	barBorder     *ebiten.Image

	// Layout constants
	barWidth  int
	barHeight int
	padding   int
}

// NewHUD creates a new HUD instance.
func NewHUD() *HUD {
	hud := &HUD{
		barWidth:  150,
		barHeight: 16,
		padding:   8,
	}
	hud.initImages()
	return hud
}

// initImages creates the pre-rendered images for the HUD.
func (h *HUD) initImages() {
	// Bar background (dark gray)
	h.barBackground = ebiten.NewImage(h.barWidth, h.barHeight)
	h.barBackground.Fill(color.RGBA{R: 30, G: 30, B: 30, A: 255})

	// Health fill (red to green gradient represented by red)
	h.healthFill = ebiten.NewImage(1, h.barHeight-4)
	h.healthFill.Fill(color.RGBA{R: 200, G: 50, B: 50, A: 255})

	// XP fill (blue/purple)
	h.xpFill = ebiten.NewImage(1, h.barHeight-4)
	h.xpFill.Fill(color.RGBA{R: 100, G: 100, B: 220, A: 255})

	// Border color
	h.barBorder = ebiten.NewImage(h.barWidth, h.barHeight)
	h.barBorder.Fill(color.RGBA{R: 80, G: 80, B: 80, A: 255})
}

// Draw renders the HUD to the screen.
func (h *HUD) Draw(screen *ebiten.Image, player *core.Entity, state *core.StateManager, depth int) {
	if player == nil {
		return
	}

	// Draw HUD panel background
	panelWidth := h.barWidth + h.padding*2 + 60
	panelHeight := 90
	panelX := h.padding
	panelY := h.padding

	panel := ebiten.NewImage(panelWidth, panelHeight)
	panel.Fill(color.RGBA{R: 20, G: 20, B: 30, A: 200})
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(panelX), float64(panelY))
	screen.DrawImage(panel, op)

	// Draw stats
	stats := player.GetPlayerStats()
	if stats == nil {
		return
	}

	y := panelY + h.padding

	// Level display
	h.drawText(screen, "Lv.", panelX+h.padding, y, color.RGBA{R: 180, G: 180, B: 180, A: 255})
	h.drawText(screen, core.Itoa(stats.Level), panelX+h.padding+32, y, color.RGBA{R: 255, G: 220, B: 100, A: 255})

	// Dungeon depth
	h.drawText(screen, "B"+core.Itoa(depth+1), panelX+h.padding+70, y, color.RGBA{R: 150, G: 150, B: 180, A: 255})

	// Turn number
	if state != nil {
		h.drawText(screen, "T"+core.Itoa(state.TurnNumber), panelX+h.padding+110, y, color.RGBA{R: 150, G: 150, B: 150, A: 255})
	}

	y += 22

	// Health bar
	h.drawText(screen, "HP", panelX+h.padding, y+2, color.RGBA{R: 255, G: 100, B: 100, A: 255})
	healthPercent := player.GetHealthPercentage() / 100.0
	h.drawBar(screen, panelX+h.padding+30, y, healthPercent, h.getHealthColor(healthPercent))

	// Health text
	healthText := core.Itoa(stats.EffectiveHealth) + "/" + core.Itoa(stats.EffectiveMaxHealth)
	h.drawText(screen, healthText, panelX+h.padding+h.barWidth+40, y+2, color.RGBA{R: 200, G: 200, B: 200, A: 255})

	y += 22

	// XP bar
	h.drawText(screen, "XP", panelX+h.padding, y+2, color.RGBA{R: 100, G: 100, B: 255, A: 255})
	xpPercent := player.GetExperiencePercentage() / 100.0
	h.drawBar(screen, panelX+h.padding+30, y, xpPercent, color.RGBA{R: 100, G: 100, B: 220, A: 255})

	// XP text
	xpText := core.Itoa(stats.Experience) + "/" + core.Itoa(stats.ExpToNextLvl)
	h.drawText(screen, xpText, panelX+h.padding+h.barWidth+40, y+2, color.RGBA{R: 200, G: 200, B: 200, A: 255})

	y += 22

	// Stats display
	atkText := "ATK:" + core.Itoa(stats.EffectiveAttack)
	defText := "DEF:" + core.Itoa(stats.EffectiveDefense)
	h.drawText(screen, atkText, panelX+h.padding, y, color.RGBA{R: 255, G: 150, B: 150, A: 255})
	h.drawText(screen, defText, panelX+h.padding+70, y, color.RGBA{R: 150, G: 150, B: 255, A: 255})
}

// drawBar draws a progress bar at the specified position.
func (h *HUD) drawBar(screen *ebiten.Image, x, y int, fillPercent float64, fillColor color.RGBA) {
	// Draw background
	bgOp := &ebiten.DrawImageOptions{}
	bgOp.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(h.barBackground, bgOp)

	// Draw border
	borderImg := ebiten.NewImage(h.barWidth, 2)
	borderImg.Fill(color.RGBA{R: 60, G: 60, B: 70, A: 255})
	borderOp := &ebiten.DrawImageOptions{}
	borderOp.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(borderImg, borderOp)
	borderOp2 := &ebiten.DrawImageOptions{}
	borderOp2.GeoM.Translate(float64(x), float64(y+h.barHeight-2))
	screen.DrawImage(borderImg, borderOp2)

	// Draw fill
	if fillPercent > 0 {
		fillWidth := int(float64(h.barWidth-4) * fillPercent)
		if fillWidth < 1 {
			fillWidth = 1
		}
		if fillWidth > h.barWidth-4 {
			fillWidth = h.barWidth - 4
		}

		fillImg := ebiten.NewImage(fillWidth, h.barHeight-4)
		fillImg.Fill(fillColor)
		fillOp := &ebiten.DrawImageOptions{}
		fillOp.GeoM.Translate(float64(x+2), float64(y+2))
		screen.DrawImage(fillImg, fillOp)
	}
}

// getHealthColor returns a color based on health percentage.
func (h *HUD) getHealthColor(percent float64) color.RGBA {
	if percent > 0.6 {
		return color.RGBA{R: 50, G: 200, B: 50, A: 255} // Green
	} else if percent > 0.3 {
		return color.RGBA{R: 220, G: 180, B: 50, A: 255} // Yellow
	}
	return color.RGBA{R: 220, G: 50, B: 50, A: 255} // Red
}

// drawText draws text at the specified position (simple colored box approach).
func (h *HUD) drawText(screen *ebiten.Image, str string, x, y int, clr color.Color) {
	for i, ch := range str {
		if ch != ' ' {
			charImg := ebiten.NewImage(6, 10)
			charImg.Fill(clr)
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+i*7), float64(y))
			screen.DrawImage(charImg, op)
		}
	}
}

// DrawMessageLog draws the recent messages at the bottom of the screen.
func (h *HUD) DrawMessageLog(screen *ebiten.Image, state *core.StateManager) {
	if state == nil {
		return
	}

	messages := state.GetRecentMessages(5)
	if len(messages) == 0 {
		return
	}

	// Draw message panel background
	panelHeight := len(messages)*16 + 10
	panelY := config.ScreenHeight - panelHeight - h.padding

	panel := ebiten.NewImage(config.ScreenWidth-h.padding*2, panelHeight)
	panel.Fill(color.RGBA{R: 15, G: 15, B: 25, A: 200})
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(h.padding), float64(panelY))
	screen.DrawImage(panel, op)

	// Draw messages (newest at bottom)
	y := panelY + 5
	for i, msg := range messages {
		// Fade older messages
		alpha := uint8(150 + (105 * i / len(messages)))
		h.drawText(screen, msg, h.padding+5, y, color.RGBA{R: alpha, G: alpha, B: alpha, A: 255})
		y += 16
	}
}
