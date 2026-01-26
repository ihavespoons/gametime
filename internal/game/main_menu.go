package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ihavespoons/gametime/pkg/config"
)

// MainMenuOption represents an option in the main menu.
type MainMenuOption int

const (
	MainMenuNewGame MainMenuOption = iota
	MainMenuContinue
	MainMenuSettings
	MainMenuQuit
)

// MainMenuUI handles the main menu interface.
type MainMenuUI struct {
	// Currently selected option
	SelectedOption MainMenuOption

	// Pre-rendered images
	buttonNormal   *ebiten.Image
	buttonSelected *ebiten.Image

	// Cached images for per-frame drawing
	titleBoxImage *ebiten.Image
	borderHImage  *ebiten.Image
	borderVImage  *ebiten.Image
	charImages    map[color.RGBA]*ebiten.Image

	// Layout
	buttonWidth  int
	buttonHeight int

	// Whether a game is in progress (for Continue option)
	HasSaveGame bool
}

// NewMainMenuUI creates a new main menu UI.
func NewMainMenuUI() *MainMenuUI {
	menu := &MainMenuUI{
		SelectedOption: MainMenuNewGame,
		buttonWidth:    200,
		buttonHeight:   36,
		HasSaveGame:    false,
	}
	menu.initImages()
	return menu
}

// initImages creates pre-rendered images for the menu.
func (m *MainMenuUI) initImages() {
	// Cached border images (must be created first for drawButtonBorder)
	m.borderHImage = ebiten.NewImage(1, 1)
	m.borderVImage = ebiten.NewImage(1, 1)
	m.charImages = make(map[color.RGBA]*ebiten.Image)

	// Normal button
	m.buttonNormal = ebiten.NewImage(m.buttonWidth, m.buttonHeight)
	m.buttonNormal.Fill(color.RGBA{R: 50, G: 50, B: 70, A: 255})
	m.drawButtonBorder(m.buttonNormal, color.RGBA{R: 80, G: 80, B: 100, A: 255})

	// Selected button
	m.buttonSelected = ebiten.NewImage(m.buttonWidth, m.buttonHeight)
	m.buttonSelected.Fill(color.RGBA{R: 80, G: 80, B: 120, A: 255})
	m.drawButtonBorder(m.buttonSelected, color.RGBA{R: 150, G: 150, B: 200, A: 255})

	// Title box image
	m.titleBoxImage = ebiten.NewImage(400, 80)
}

// drawButtonBorder draws a border on a button image.
func (m *MainMenuUI) drawButtonBorder(img *ebiten.Image, clr color.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	thickness := 2

	m.borderHImage.Fill(clr)
	m.borderVImage.Fill(clr)

	// Top border
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(thickness))
	img.DrawImage(m.borderHImage, op)

	// Bottom border
	opBottom := &ebiten.DrawImageOptions{}
	opBottom.GeoM.Scale(float64(w), float64(thickness))
	opBottom.GeoM.Translate(0, float64(h-thickness))
	img.DrawImage(m.borderHImage, opBottom)

	// Left border
	opLeft := &ebiten.DrawImageOptions{}
	opLeft.GeoM.Scale(float64(thickness), float64(h))
	img.DrawImage(m.borderVImage, opLeft)

	// Right border
	opRight := &ebiten.DrawImageOptions{}
	opRight.GeoM.Scale(float64(thickness), float64(h))
	opRight.GeoM.Translate(float64(w-thickness), 0)
	img.DrawImage(m.borderVImage, opRight)
}

// Draw renders the main menu.
func (m *MainMenuUI) Draw(screen *ebiten.Image) {
	// Draw background
	screen.Fill(color.RGBA{R: 20, G: 20, B: 35, A: 255})

	centerX := config.ScreenWidth / 2
	centerY := config.ScreenHeight / 2

	// Draw title box using cached image
	titleWidth := 400
	titleHeight := 80
	m.titleBoxImage.Fill(color.RGBA{R: 30, G: 30, B: 50, A: 255})
	m.drawBorder(m.titleBoxImage, color.RGBA{R: 100, G: 100, B: 140, A: 255}, 3)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(centerX-titleWidth/2), float64(centerY-200))
	screen.DrawImage(m.titleBoxImage, op)

	// Draw title text
	title := "DUNGEON CRAWLER"
	m.drawTextCentered(screen, title, centerX, centerY-180, color.RGBA{R: 255, G: 220, B: 100, A: 255})

	subtitle := "A Roguelike Adventure"
	m.drawTextCentered(screen, subtitle, centerX, centerY-150, color.RGBA{R: 180, G: 180, B: 200, A: 255})

	// Draw menu options
	options := []struct {
		option MainMenuOption
		label  string
		active bool
	}{
		{MainMenuNewGame, "New Game", true},
		{MainMenuContinue, "Continue", m.HasSaveGame},
		{MainMenuSettings, "Settings", true},
		{MainMenuQuit, "Quit", true},
	}

	startY := centerY - 50
	for i, opt := range options {
		y := startY + i*50

		// Choose button style based on selection state
		var buttonImg *ebiten.Image
		var textColor color.RGBA
		if opt.option == m.SelectedOption {
			buttonImg = m.buttonSelected
			textColor = color.RGBA{R: 255, G: 255, B: 255, A: 255}
		} else {
			buttonImg = m.buttonNormal
			if opt.active {
				textColor = color.RGBA{R: 180, G: 180, B: 200, A: 255}
			} else {
				textColor = color.RGBA{R: 80, G: 80, B: 100, A: 255}
			}
		}

		// Draw button
		buttonOp := &ebiten.DrawImageOptions{}
		buttonOp.GeoM.Translate(float64(centerX-m.buttonWidth/2), float64(y))
		screen.DrawImage(buttonImg, buttonOp)

		// Draw button text
		m.drawTextCentered(screen, opt.label, centerX, y+m.buttonHeight/2-5, textColor)
	}

	// Draw navigation hints
	hintY := centerY + 180
	m.drawTextCentered(screen, "Up/Down - Navigate", centerX, hintY, color.RGBA{R: 120, G: 120, B: 140, A: 255})
	m.drawTextCentered(screen, "Enter/Space - Select", centerX, hintY+20, color.RGBA{R: 120, G: 120, B: 140, A: 255})
	m.drawTextCentered(screen, "ESC - Back", centerX, hintY+40, color.RGBA{R: 120, G: 120, B: 140, A: 255})
}

// MoveSelection moves the selection up or down.
func (m *MainMenuUI) MoveSelection(delta int) {
	options := []MainMenuOption{MainMenuNewGame, MainMenuContinue, MainMenuSettings, MainMenuQuit}

	// Find current index
	currentIndex := 0
	for i, opt := range options {
		if opt == m.SelectedOption {
			currentIndex = i
			break
		}
	}

	// Move selection
	newIndex := currentIndex + delta
	if newIndex < 0 {
		newIndex = len(options) - 1
	} else if newIndex >= len(options) {
		newIndex = 0
	}

	// Skip inactive options (Continue when no save game)
	newOption := options[newIndex]
	if newOption == MainMenuContinue && !m.HasSaveGame {
		// Move again in the same direction
		if delta > 0 {
			newIndex++
		} else {
			newIndex--
		}
		if newIndex < 0 {
			newIndex = len(options) - 1
		} else if newIndex >= len(options) {
			newIndex = 0
		}
		newOption = options[newIndex]
	}

	m.SelectedOption = newOption
}

// GetSelectedOption returns the currently selected option.
func (m *MainMenuUI) GetSelectedOption() MainMenuOption {
	return m.SelectedOption
}

// IsOptionActive returns whether the selected option can be activated.
func (m *MainMenuUI) IsOptionActive() bool {
	if m.SelectedOption == MainMenuContinue && !m.HasSaveGame {
		return false
	}
	return true
}

// SetHasSaveGame sets whether a save game exists (for Continue option).
func (m *MainMenuUI) SetHasSaveGame(has bool) {
	m.HasSaveGame = has
	// If Continue was selected but is now inactive, move to New Game
	if !has && m.SelectedOption == MainMenuContinue {
		m.SelectedOption = MainMenuNewGame
	}
}

// ResetSelection resets the selection to New Game.
func (m *MainMenuUI) ResetSelection() {
	m.SelectedOption = MainMenuNewGame
}

// drawTextCentered draws text centered at the given x position.
func (m *MainMenuUI) drawTextCentered(screen *ebiten.Image, str string, centerX, y int, clr color.Color) {
	textWidth := len(str) * 7
	x := centerX - textWidth/2
	m.drawText(screen, str, x, y, clr)
}

// drawText draws text at the specified position.
func (m *MainMenuUI) drawText(screen *ebiten.Image, str string, x, y int, clr color.Color) {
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
func (m *MainMenuUI) getCharImage(clr color.RGBA) *ebiten.Image {
	if img, ok := m.charImages[clr]; ok {
		return img
	}

	img := ebiten.NewImage(6, 10)
	img.Fill(clr)
	m.charImages[clr] = img
	return img
}

// drawBorder draws a border around an image.
func (m *MainMenuUI) drawBorder(img *ebiten.Image, clr color.RGBA, thickness int) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()

	m.borderHImage.Fill(clr)
	m.borderVImage.Fill(clr)

	// Top border
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(thickness))
	img.DrawImage(m.borderHImage, op)

	// Bottom border
	opBottom := &ebiten.DrawImageOptions{}
	opBottom.GeoM.Scale(float64(w), float64(thickness))
	opBottom.GeoM.Translate(0, float64(h-thickness))
	img.DrawImage(m.borderHImage, opBottom)

	// Left border
	opLeft := &ebiten.DrawImageOptions{}
	opLeft.GeoM.Scale(float64(thickness), float64(h))
	img.DrawImage(m.borderVImage, opLeft)

	// Right border
	opRight := &ebiten.DrawImageOptions{}
	opRight.GeoM.Scale(float64(thickness), float64(h))
	opRight.GeoM.Translate(float64(w-thickness), 0)
	img.DrawImage(m.borderVImage, opRight)
}
