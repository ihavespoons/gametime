package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ihavespoons/gametime/internal/core"
	"github.com/ihavespoons/gametime/pkg/config"
)

// PauseMenuOption represents an option in the pause menu.
type PauseMenuOption int

const (
	PauseMenuResume PauseMenuOption = iota
	PauseMenuSettings
	PauseMenuMainMenu
)

// MenuUI handles drawing menu screens.
type MenuUI struct {
	// Pre-rendered images
	buttonNormal   *ebiten.Image
	buttonSelected *ebiten.Image

	// Cached images for per-frame drawing
	overlayImage   *ebiten.Image
	boxImage       *ebiten.Image
	titleBoxImage  *ebiten.Image
	panelImage     *ebiten.Image
	indicatorImage *ebiten.Image
	borderHImage   *ebiten.Image
	borderVImage   *ebiten.Image
	charImages     map[color.RGBA]*ebiten.Image

	// Layout
	buttonWidth  int
	buttonHeight int

	// Pause menu state
	PauseSelectedOption PauseMenuOption
}

// NewMenuUI creates a new menu UI.
func NewMenuUI() *MenuUI {
	menu := &MenuUI{
		buttonWidth:  180,
		buttonHeight: 32,
	}
	menu.initImages()
	return menu
}

// initImages creates pre-rendered images.
func (m *MenuUI) initImages() {
	// Normal button
	m.buttonNormal = ebiten.NewImage(m.buttonWidth, m.buttonHeight)
	m.buttonNormal.Fill(color.RGBA{R: 50, G: 50, B: 70, A: 255})

	// Selected button
	m.buttonSelected = ebiten.NewImage(m.buttonWidth, m.buttonHeight)
	m.buttonSelected.Fill(color.RGBA{R: 80, G: 80, B: 120, A: 255})

	// Cached overlay for pause screen
	m.overlayImage = ebiten.NewImage(config.ScreenWidth, config.ScreenHeight)

	// Cached box images (reusable with fill)
	m.boxImage = ebiten.NewImage(400, 250)     // Large enough for most boxes
	m.titleBoxImage = ebiten.NewImage(400, 80) // Title box
	m.panelImage = ebiten.NewImage(200, 150)   // Controls help panel

	// Selection indicator
	m.indicatorImage = ebiten.NewImage(8, 8)
	m.indicatorImage.Fill(color.RGBA{R: 255, G: 220, B: 100, A: 255})

	// Character image cache
	m.charImages = make(map[color.RGBA]*ebiten.Image)

	// Border images (1-pixel base, will be scaled)
	m.borderHImage = ebiten.NewImage(1, 1)
	m.borderVImage = ebiten.NewImage(1, 1)
}

// DrawTitleScreen renders the title screen.
func (m *MenuUI) DrawTitleScreen(screen *ebiten.Image) {
	// Draw background
	screen.Fill(color.RGBA{R: 20, G: 20, B: 35, A: 255})

	centerX := config.ScreenWidth / 2
	centerY := config.ScreenHeight / 2

	// Draw title box using cached image
	titleWidth := 400
	titleHeight := 80
	m.titleBoxImage.Fill(color.RGBA{R: 30, G: 30, B: 50, A: 255})
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(centerX-titleWidth/2), float64(centerY-150))
	screen.DrawImage(m.titleBoxImage, op)

	// Draw title text
	title := "DUNGEON CRAWLER"
	m.drawTextCentered(screen, title, centerX, centerY-130, color.RGBA{R: 255, G: 220, B: 100, A: 255})

	subtitle := "A Roguelike Adventure"
	m.drawTextCentered(screen, subtitle, centerX, centerY-100, color.RGBA{R: 180, G: 180, B: 200, A: 255})

	// Draw prompt
	prompt := "Press SPACE or ENTER to Start"
	m.drawTextCentered(screen, prompt, centerX, centerY, color.RGBA{R: 150, G: 200, B: 150, A: 255})

	// Draw controls info
	controlsY := centerY + 80
	m.drawTextCentered(screen, "CONTROLS", centerX, controlsY, color.RGBA{R: 200, G: 200, B: 255, A: 255})

	controlsY += 30
	controls := []string{
		"Arrow Keys/WASD - Move",
		"I - Inventory",
		"G - Pick up Item",
		"P - Pause",
		"ESC - Cancel/Back",
	}

	for _, ctrl := range controls {
		m.drawTextCentered(screen, ctrl, centerX, controlsY, color.RGBA{R: 140, G: 140, B: 160, A: 255})
		controlsY += 20
	}
}

// DrawPauseScreen renders the pause screen overlay.
func (m *MenuUI) DrawPauseScreen(screen *ebiten.Image) {
	// Draw semi-transparent overlay using cached image
	m.overlayImage.Fill(color.RGBA{R: 0, G: 0, B: 0, A: 180})
	screen.DrawImage(m.overlayImage, nil)

	centerX := config.ScreenWidth / 2
	centerY := config.ScreenHeight / 2

	// Draw pause box using cached image
	boxWidth := 280
	boxHeight := 220
	m.boxImage.Fill(color.RGBA{R: 40, G: 40, B: 60, A: 255})
	m.drawBorder(m.boxImage, color.RGBA{R: 100, G: 100, B: 140, A: 255}, 2)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(boxWidth)/400.0, float64(boxHeight)/250.0)
	op.GeoM.Translate(float64(centerX-boxWidth/2), float64(centerY-boxHeight/2))
	screen.DrawImage(m.boxImage, op)

	// Draw pause title
	m.drawTextCentered(screen, "PAUSED", centerX, centerY-80, color.RGBA{R: 255, G: 220, B: 100, A: 255})

	// Draw menu options
	options := []struct {
		option PauseMenuOption
		label  string
	}{
		{PauseMenuResume, "Resume"},
		{PauseMenuSettings, "Settings"},
		{PauseMenuMainMenu, "Main Menu"},
	}

	startY := centerY - 30
	for i, opt := range options {
		y := startY + i*40

		// Determine colors based on selection
		var textColor color.RGBA
		if opt.option == m.PauseSelectedOption {
			textColor = color.RGBA{R: 255, G: 255, B: 255, A: 255}
			// Draw selection indicator using cached image
			indOp := &ebiten.DrawImageOptions{}
			indOp.GeoM.Translate(float64(centerX-70), float64(y+2))
			screen.DrawImage(m.indicatorImage, indOp)
		} else {
			textColor = color.RGBA{R: 180, G: 180, B: 200, A: 255}
		}

		m.drawTextCentered(screen, opt.label, centerX, y, textColor)
	}

	// Draw hints
	hintY := centerY + 80
	m.drawTextCentered(screen, "Up/Down - Navigate", centerX, hintY, color.RGBA{R: 100, G: 100, B: 120, A: 255})
	m.drawTextCentered(screen, "Enter - Select", centerX, hintY+16, color.RGBA{R: 100, G: 100, B: 120, A: 255})
}

// MovePauseSelection moves the pause menu selection up or down.
func (m *MenuUI) MovePauseSelection(delta int) {
	options := []PauseMenuOption{PauseMenuResume, PauseMenuSettings, PauseMenuMainMenu}
	currentIndex := 0
	for i, opt := range options {
		if opt == m.PauseSelectedOption {
			currentIndex = i
			break
		}
	}

	newIndex := currentIndex + delta
	if newIndex < 0 {
		newIndex = len(options) - 1
	} else if newIndex >= len(options) {
		newIndex = 0
	}

	m.PauseSelectedOption = options[newIndex]
}

// GetPauseSelectedOption returns the currently selected pause menu option.
func (m *MenuUI) GetPauseSelectedOption() PauseMenuOption {
	return m.PauseSelectedOption
}

// ResetPauseSelection resets the pause menu selection to Resume.
func (m *MenuUI) ResetPauseSelection() {
	m.PauseSelectedOption = PauseMenuResume
}

// DrawGameOverScreen renders the game over screen.
func (m *MenuUI) DrawGameOverScreen(screen *ebiten.Image, player *core.Entity, turnNumber int) {
	// Draw dark background
	screen.Fill(color.RGBA{R: 30, G: 15, B: 15, A: 255})

	centerX := config.ScreenWidth / 2
	centerY := config.ScreenHeight / 2

	// Draw game over box using cached image
	boxWidth := 350
	boxHeight := 250
	m.boxImage.Fill(color.RGBA{R: 50, G: 25, B: 25, A: 255})
	m.drawBorder(m.boxImage, color.RGBA{R: 150, G: 50, B: 50, A: 255}, 3)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(boxWidth)/400.0, float64(boxHeight)/250.0)
	op.GeoM.Translate(float64(centerX-boxWidth/2), float64(centerY-boxHeight/2))
	screen.DrawImage(m.boxImage, op)

	y := centerY - 90

	// Draw game over text
	m.drawTextCentered(screen, "GAME OVER", centerX, y, color.RGBA{R: 255, G: 80, B: 80, A: 255})
	y += 40

	m.drawTextCentered(screen, "You have fallen in the dungeon...", centerX, y, color.RGBA{R: 200, G: 150, B: 150, A: 255})
	y += 40

	// Draw final stats
	if player != nil {
		stats := player.GetPlayerStats()
		if stats != nil {
			statsText := "Final Level: " + core.Itoa(stats.Level)
			m.drawTextCentered(screen, statsText, centerX, y, color.RGBA{R: 180, G: 180, B: 180, A: 255})
			y += 25
		}
	}

	turnsText := "Turns Survived: " + core.Itoa(turnNumber)
	m.drawTextCentered(screen, turnsText, centerX, y, color.RGBA{R: 180, G: 180, B: 180, A: 255})
	y += 50

	// Draw restart prompt
	m.drawTextCentered(screen, "Press SPACE or ENTER", centerX, y, color.RGBA{R: 150, G: 200, B: 150, A: 255})
	y += 20
	m.drawTextCentered(screen, "to Return to Title", centerX, y, color.RGBA{R: 150, G: 200, B: 150, A: 255})
}

// DrawControlsHelp draws a small controls help overlay.
func (m *MenuUI) DrawControlsHelp(screen *ebiten.Image) {
	helpX := config.ScreenWidth - 180
	helpY := 10

	// Draw help panel using cached image
	panelWidth := 170
	panelHeight := 100
	m.panelImage.Fill(color.RGBA{R: 20, G: 20, B: 30, A: 180})

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(panelWidth)/200.0, float64(panelHeight)/150.0)
	op.GeoM.Translate(float64(helpX), float64(helpY))
	screen.DrawImage(m.panelImage, op)

	// Draw help text
	y := helpY + 8
	textColor := color.RGBA{R: 150, G: 150, B: 170, A: 255}
	highlightColor := color.RGBA{R: 200, G: 200, B: 220, A: 255}

	m.drawText(screen, "Controls:", helpX+5, y, highlightColor)
	y += 16
	m.drawText(screen, "WASD/Arrows Move", helpX+5, y, textColor)
	y += 14
	m.drawText(screen, "I Inventory", helpX+5, y, textColor)
	y += 14
	m.drawText(screen, "G Pick up", helpX+5, y, textColor)
	y += 14
	m.drawText(screen, "P Pause", helpX+5, y, textColor)
	y += 14
	m.drawText(screen, ". Wait", helpX+5, y, textColor)
}

// drawTextCentered draws text centered at the given x position.
func (m *MenuUI) drawTextCentered(screen *ebiten.Image, str string, centerX, y int, clr color.Color) {
	textWidth := len(str) * 7
	x := centerX - textWidth/2
	m.drawText(screen, str, x, y, clr)
}

// drawText draws text at the specified position.
func (m *MenuUI) drawText(screen *ebiten.Image, str string, x, y int, clr color.Color) {
	rgba, ok := clr.(color.RGBA)
	if !ok {
		r1, g1, b1, a1 := clr.RGBA()
		rgba = color.RGBA{R: uint8(r1 >> 8), G: uint8(g1 >> 8), B: uint8(b1 >> 8), A: uint8(a1 >> 8)}
	}

	charImg := m.getCharImage(rgba)

	for i, ch := range str {
		if ch != ' ' {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+i*7), float64(y))
			screen.DrawImage(charImg, op)
		}
	}
}

// getCharImage returns a cached character image for the given color.
func (m *MenuUI) getCharImage(clr color.RGBA) *ebiten.Image {
	if img, ok := m.charImages[clr]; ok {
		return img
	}

	img := ebiten.NewImage(6, 10)
	img.Fill(clr)
	m.charImages[clr] = img
	return img
}

// drawBorder draws a border around an image.
func (m *MenuUI) drawBorder(img *ebiten.Image, clr color.RGBA, thickness int) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()

	// Fill cached border images with color
	m.borderHImage.Fill(clr)
	m.borderVImage.Fill(clr)

	// Top border
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(thickness))
	img.DrawImage(m.borderHImage, op)

	// Bottom border
	op2 := &ebiten.DrawImageOptions{}
	op2.GeoM.Scale(float64(w), float64(thickness))
	op2.GeoM.Translate(0, float64(h-thickness))
	img.DrawImage(m.borderHImage, op2)

	// Left border
	op3 := &ebiten.DrawImageOptions{}
	op3.GeoM.Scale(float64(thickness), float64(h))
	img.DrawImage(m.borderVImage, op3)

	// Right border
	op4 := &ebiten.DrawImageOptions{}
	op4.GeoM.Scale(float64(thickness), float64(h))
	op4.GeoM.Translate(float64(w-thickness), 0)
	img.DrawImage(m.borderVImage, op4)
}
