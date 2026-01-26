package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ihavespoons/gametime/pkg/config"
)

// SettingsOption represents an option in the settings menu.
type SettingsOption int

const (
	SettingsSoundVolume SettingsOption = iota
	SettingsMusicVolume
	SettingsShowFPS
	SettingsBack
)

// Settings holds the game settings values.
type Settings struct {
	SoundVolume int  // 0-100
	MusicVolume int  // 0-100
	ShowFPS     bool // Whether to show FPS counter
}

// DefaultSettings returns default settings.
func DefaultSettings() *Settings {
	return &Settings{
		SoundVolume: 80,
		MusicVolume: 60,
		ShowFPS:     false,
	}
}

// SettingsUI handles the settings screen interface.
type SettingsUI struct {
	// Currently selected option
	SelectedOption SettingsOption

	// Current settings values
	Settings *Settings

	// Pre-rendered images
	buttonNormal   *ebiten.Image
	buttonSelected *ebiten.Image
	sliderBg       *ebiten.Image
	sliderFill     *ebiten.Image

	// Layout
	buttonWidth  int
	buttonHeight int
	sliderWidth  int
	sliderHeight int
}

// NewSettingsUI creates a new settings UI.
func NewSettingsUI() *SettingsUI {
	ui := &SettingsUI{
		SelectedOption: SettingsSoundVolume,
		Settings:       DefaultSettings(),
		buttonWidth:    200,
		buttonHeight:   32,
		sliderWidth:    150,
		sliderHeight:   16,
	}
	ui.initImages()
	return ui
}

// initImages creates pre-rendered images for the settings UI.
func (s *SettingsUI) initImages() {
	// Normal button
	s.buttonNormal = ebiten.NewImage(s.buttonWidth, s.buttonHeight)
	s.buttonNormal.Fill(color.RGBA{R: 50, G: 50, B: 70, A: 255})

	// Selected button
	s.buttonSelected = ebiten.NewImage(s.buttonWidth, s.buttonHeight)
	s.buttonSelected.Fill(color.RGBA{R: 80, G: 80, B: 120, A: 255})

	// Slider background
	s.sliderBg = ebiten.NewImage(s.sliderWidth, s.sliderHeight)
	s.sliderBg.Fill(color.RGBA{R: 40, G: 40, B: 60, A: 255})

	// Slider fill
	s.sliderFill = ebiten.NewImage(s.sliderWidth, s.sliderHeight-4)
	s.sliderFill.Fill(color.RGBA{R: 100, G: 150, B: 200, A: 255})
}

// Draw renders the settings screen.
func (s *SettingsUI) Draw(screen *ebiten.Image) {
	// Draw semi-transparent overlay if coming from pause
	overlay := ebiten.NewImage(config.ScreenWidth, config.ScreenHeight)
	overlay.Fill(color.RGBA{R: 20, G: 20, B: 35, A: 240})
	screen.DrawImage(overlay, nil)

	centerX := config.ScreenWidth / 2
	centerY := config.ScreenHeight / 2

	// Draw settings box
	boxWidth := 400
	boxHeight := 320
	box := ebiten.NewImage(boxWidth, boxHeight)
	box.Fill(color.RGBA{R: 40, G: 40, B: 60, A: 255})
	s.drawBorder(box, color.RGBA{R: 100, G: 100, B: 140, A: 255}, 3)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(centerX-boxWidth/2), float64(centerY-boxHeight/2))
	screen.DrawImage(box, op)

	// Draw title
	s.drawTextCentered(screen, "SETTINGS", centerX, centerY-130, color.RGBA{R: 255, G: 220, B: 100, A: 255})

	// Draw settings options
	startY := centerY - 70
	options := []struct {
		option SettingsOption
		label  string
		value  interface{}
	}{
		{SettingsSoundVolume, "Sound Volume", s.Settings.SoundVolume},
		{SettingsMusicVolume, "Music Volume", s.Settings.MusicVolume},
		{SettingsShowFPS, "Show FPS", s.Settings.ShowFPS},
		{SettingsBack, "Back", nil},
	}

	for i, opt := range options {
		y := startY + i*50

		// Determine colors based on selection
		var labelColor, valueColor color.RGBA
		if opt.option == s.SelectedOption {
			labelColor = color.RGBA{R: 255, G: 255, B: 255, A: 255}
			valueColor = color.RGBA{R: 150, G: 200, B: 255, A: 255}
		} else {
			labelColor = color.RGBA{R: 180, G: 180, B: 200, A: 255}
			valueColor = color.RGBA{R: 140, G: 140, B: 160, A: 255}
		}

		// Draw selection indicator
		if opt.option == s.SelectedOption {
			indicator := ebiten.NewImage(8, 8)
			indicator.Fill(color.RGBA{R: 255, G: 220, B: 100, A: 255})
			indOp := &ebiten.DrawImageOptions{}
			indOp.GeoM.Translate(float64(centerX-170), float64(y+2))
			screen.DrawImage(indicator, indOp)
		}

		// Draw label
		s.drawText(screen, opt.label, centerX-150, y, labelColor)

		// Draw value based on type
		switch v := opt.value.(type) {
		case int:
			// Draw slider for volume
			s.drawSlider(screen, centerX+50, y, v, opt.option == s.SelectedOption)
		case bool:
			// Draw toggle for boolean
			toggleText := "OFF"
			toggleColor := color.RGBA{R: 150, G: 80, B: 80, A: 255}
			if v {
				toggleText = "ON"
				toggleColor = color.RGBA{R: 80, G: 150, B: 80, A: 255}
			}
			if opt.option == s.SelectedOption {
				toggleColor.A = 255
			}
			s.drawText(screen, toggleText, centerX+80, y, toggleColor)
		case nil:
			// Back button - no value display
		}

		// Draw adjustment hints for selected option
		if opt.option == s.SelectedOption {
			switch opt.value.(type) {
			case int:
				s.drawText(screen, "<", centerX+35, y, valueColor)
				s.drawText(screen, ">", centerX+210, y, valueColor)
			case bool:
				s.drawText(screen, "</>", centerX+120, y, valueColor)
			}
		}
	}

	// Draw navigation hints
	hintY := centerY + 120
	s.drawTextCentered(screen, "Up/Down - Navigate", centerX, hintY, color.RGBA{R: 120, G: 120, B: 140, A: 255})
	s.drawTextCentered(screen, "Left/Right - Adjust", centerX, hintY+20, color.RGBA{R: 120, G: 120, B: 140, A: 255})
	s.drawTextCentered(screen, "ESC - Back", centerX, hintY+40, color.RGBA{R: 120, G: 120, B: 140, A: 255})
}

// drawSlider draws a slider control.
func (s *SettingsUI) drawSlider(screen *ebiten.Image, x, y, value int, selected bool) {
	// Draw background
	bgOp := &ebiten.DrawImageOptions{}
	bgOp.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(s.sliderBg, bgOp)

	// Draw fill based on value
	if value > 0 {
		fillWidth := (s.sliderWidth * value) / 100
		fill := ebiten.NewImage(fillWidth, s.sliderHeight-4)
		if selected {
			fill.Fill(color.RGBA{R: 120, G: 180, B: 255, A: 255})
		} else {
			fill.Fill(color.RGBA{R: 80, G: 120, B: 180, A: 255})
		}
		fillOp := &ebiten.DrawImageOptions{}
		fillOp.GeoM.Translate(float64(x+2), float64(y+2))
		screen.DrawImage(fill, fillOp)
	}

	// Draw value text
	valueText := itoa(value) + "%"
	textColor := color.RGBA{R: 200, G: 200, B: 220, A: 255}
	if selected {
		textColor = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	s.drawText(screen, valueText, x+s.sliderWidth+10, y, textColor)
}

// MoveSelection moves the selection up or down.
func (s *SettingsUI) MoveSelection(delta int) {
	options := []SettingsOption{SettingsSoundVolume, SettingsMusicVolume, SettingsShowFPS, SettingsBack}
	currentIndex := 0
	for i, opt := range options {
		if opt == s.SelectedOption {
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

	s.SelectedOption = options[newIndex]
}

// AdjustValue adjusts the currently selected setting.
func (s *SettingsUI) AdjustValue(delta int) {
	switch s.SelectedOption {
	case SettingsSoundVolume:
		s.Settings.SoundVolume += delta * 10
		if s.Settings.SoundVolume < 0 {
			s.Settings.SoundVolume = 0
		} else if s.Settings.SoundVolume > 100 {
			s.Settings.SoundVolume = 100
		}
	case SettingsMusicVolume:
		s.Settings.MusicVolume += delta * 10
		if s.Settings.MusicVolume < 0 {
			s.Settings.MusicVolume = 0
		} else if s.Settings.MusicVolume > 100 {
			s.Settings.MusicVolume = 100
		}
	case SettingsShowFPS:
		s.Settings.ShowFPS = !s.Settings.ShowFPS
	}
}

// GetSelectedOption returns the currently selected option.
func (s *SettingsUI) GetSelectedOption() SettingsOption {
	return s.SelectedOption
}

// IsBackSelected returns true if the Back option is selected.
func (s *SettingsUI) IsBackSelected() bool {
	return s.SelectedOption == SettingsBack
}

// GetSettings returns the current settings.
func (s *SettingsUI) GetSettings() *Settings {
	return s.Settings
}

// ResetSelection resets the selection to the first option.
func (s *SettingsUI) ResetSelection() {
	s.SelectedOption = SettingsSoundVolume
}

// drawTextCentered draws text centered at the given x position.
func (s *SettingsUI) drawTextCentered(screen *ebiten.Image, str string, centerX, y int, clr color.Color) {
	textWidth := len(str) * 7
	x := centerX - textWidth/2
	s.drawText(screen, str, x, y, clr)
}

// drawText draws text at the specified position.
func (s *SettingsUI) drawText(screen *ebiten.Image, str string, x, y int, clr color.Color) {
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

// drawBorder draws a border around an image.
func (s *SettingsUI) drawBorder(img *ebiten.Image, clr color.RGBA, thickness int) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()

	// Top border
	top := ebiten.NewImage(w, thickness)
	top.Fill(clr)
	img.DrawImage(top, nil)

	// Bottom border
	opBottom := &ebiten.DrawImageOptions{}
	opBottom.GeoM.Translate(0, float64(h-thickness))
	img.DrawImage(top, opBottom)

	// Left border
	left := ebiten.NewImage(thickness, h)
	left.Fill(clr)
	img.DrawImage(left, nil)

	// Right border
	opRight := &ebiten.DrawImageOptions{}
	opRight.GeoM.Translate(float64(w-thickness), 0)
	img.DrawImage(left, opRight)
}

// itoa converts an int to string without importing strconv.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	digits := make([]byte, 0, 10)
	for n > 0 {
		digits = append(digits, byte('0'+n%10))
		n /= 10
	}

	// Reverse digits
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}

	if negative {
		return "-" + string(digits)
	}
	return string(digits)
}
