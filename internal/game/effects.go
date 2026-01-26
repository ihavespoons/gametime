package game

import (
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ihavespoons/gametime/pkg/config"
)

// EffectType represents different visual effect types.
type EffectType int

const (
	EffectScreenShake EffectType = iota
	EffectFlash
	EffectFadeIn
	EffectFadeOut
	EffectDamageNumber
)

// Effect represents an active visual effect.
type Effect struct {
	Type      EffectType
	Duration  int     // Frames remaining
	Intensity float64 // Intensity of the effect (0-1)
	X, Y      int     // Position for positioned effects
	Value     int     // Value for damage numbers
	Color     color.RGBA
}

// EffectsManager manages all active visual effects.
type EffectsManager struct {
	effects []*Effect
	mu      sync.Mutex

	// Screen shake state
	shakeOffsetX float64
	shakeOffsetY float64

	// Fade state
	fadeAlpha float64

	// Damage numbers to display
	damageNumbers []DamageNumber

	// Cached images for performance (avoid per-frame allocation)
	overlayImage  *ebiten.Image
	charImages    map[color.RGBA]*ebiten.Image
}

// DamageNumber represents a floating damage number.
type DamageNumber struct {
	Value    int
	X, Y     float64
	VelocityY float64
	Frames   int
	Color    color.RGBA
}

// NewEffectsManager creates a new effects manager.
func NewEffectsManager() *EffectsManager {
	return &EffectsManager{
		effects:       make([]*Effect, 0),
		damageNumbers: make([]DamageNumber, 0),
		overlayImage:  ebiten.NewImage(config.ScreenWidth, config.ScreenHeight),
		charImages:    make(map[color.RGBA]*ebiten.Image),
	}
}

// TriggerScreenShake starts a screen shake effect.
func (em *EffectsManager) TriggerScreenShake(duration int, intensity float64) {
	em.mu.Lock()
	defer em.mu.Unlock()

	em.effects = append(em.effects, &Effect{
		Type:      EffectScreenShake,
		Duration:  duration,
		Intensity: intensity,
	})
}

// TriggerFlash triggers a screen flash effect.
func (em *EffectsManager) TriggerFlash(duration int, clr color.RGBA) {
	em.mu.Lock()
	defer em.mu.Unlock()

	em.effects = append(em.effects, &Effect{
		Type:      EffectFlash,
		Duration:  duration,
		Intensity: 1.0,
		Color:     clr,
	})
}

// TriggerFadeIn starts a fade-in effect.
func (em *EffectsManager) TriggerFadeIn(duration int) {
	em.mu.Lock()
	defer em.mu.Unlock()

	em.fadeAlpha = 1.0
	em.effects = append(em.effects, &Effect{
		Type:      EffectFadeIn,
		Duration:  duration,
		Intensity: 1.0 / float64(duration),
	})
}

// TriggerFadeOut starts a fade-out effect.
func (em *EffectsManager) TriggerFadeOut(duration int) {
	em.mu.Lock()
	defer em.mu.Unlock()

	em.fadeAlpha = 0.0
	em.effects = append(em.effects, &Effect{
		Type:      EffectFadeOut,
		Duration:  duration,
		Intensity: 1.0 / float64(duration),
	})
}

// AddDamageNumber adds a floating damage number at the specified tile position.
func (em *EffectsManager) AddDamageNumber(value int, tileX, tileY int, clr color.RGBA) {
	em.mu.Lock()
	defer em.mu.Unlock()

	// Convert tile to screen coordinates
	screenX := float64(tileX*config.TileSize) + float64(config.TileSize)/2
	screenY := float64(tileY * config.TileSize)

	em.damageNumbers = append(em.damageNumbers, DamageNumber{
		Value:     value,
		X:         screenX,
		Y:         screenY,
		VelocityY: -2.0, // Float upward
		Frames:    60,   // 1 second at 60 FPS
		Color:     clr,
	})
}

// Update updates all active effects.
func (em *EffectsManager) Update() {
	em.mu.Lock()
	defer em.mu.Unlock()

	// Reset shake offset
	em.shakeOffsetX = 0
	em.shakeOffsetY = 0

	// Update effects
	activeEffects := make([]*Effect, 0)
	for _, effect := range em.effects {
		effect.Duration--

		switch effect.Type {
		case EffectScreenShake:
			// Apply shake based on remaining duration and intensity
			if effect.Duration > 0 {
				progress := float64(effect.Duration) / 30.0 // Decay over time
				magnitude := effect.Intensity * progress * 5.0
				em.shakeOffsetX = magnitude * math.Sin(float64(effect.Duration)*0.5)
				em.shakeOffsetY = magnitude * math.Cos(float64(effect.Duration)*0.7)
			}

		case EffectFadeIn:
			em.fadeAlpha -= effect.Intensity
			if em.fadeAlpha < 0 {
				em.fadeAlpha = 0
			}

		case EffectFadeOut:
			em.fadeAlpha += effect.Intensity
			if em.fadeAlpha > 1 {
				em.fadeAlpha = 1
			}

		case EffectFlash:
			// Flash just decrements; intensity will be used during draw
			effect.Intensity = float64(effect.Duration) / 10.0
		}

		if effect.Duration > 0 {
			activeEffects = append(activeEffects, effect)
		}
	}
	em.effects = activeEffects

	// Update damage numbers
	activeDamageNumbers := make([]DamageNumber, 0)
	for i := range em.damageNumbers {
		em.damageNumbers[i].Y += em.damageNumbers[i].VelocityY
		em.damageNumbers[i].Frames--

		if em.damageNumbers[i].Frames > 0 {
			activeDamageNumbers = append(activeDamageNumbers, em.damageNumbers[i])
		}
	}
	em.damageNumbers = activeDamageNumbers
}

// GetShakeOffset returns the current screen shake offset.
func (em *EffectsManager) GetShakeOffset() (float64, float64) {
	em.mu.Lock()
	defer em.mu.Unlock()
	return em.shakeOffsetX, em.shakeOffsetY
}

// GetFadeAlpha returns the current fade alpha value.
func (em *EffectsManager) GetFadeAlpha() float64 {
	em.mu.Lock()
	defer em.mu.Unlock()
	return em.fadeAlpha
}

// Draw draws all active effects to the screen.
func (em *EffectsManager) Draw(screen *ebiten.Image) {
	em.mu.Lock()
	defer em.mu.Unlock()

	// Draw flash effects
	for _, effect := range em.effects {
		if effect.Type == EffectFlash && effect.Intensity > 0 {
			alpha := uint8(float64(effect.Color.A) * effect.Intensity)
			em.overlayImage.Fill(color.RGBA{R: effect.Color.R, G: effect.Color.G, B: effect.Color.B, A: alpha})
			screen.DrawImage(em.overlayImage, nil)
		}
	}

	// Draw fade overlay
	if em.fadeAlpha > 0 {
		alpha := uint8(255 * em.fadeAlpha)
		em.overlayImage.Fill(color.RGBA{R: 0, G: 0, B: 0, A: alpha})
		screen.DrawImage(em.overlayImage, nil)
	}

	// Draw damage numbers
	for _, dmg := range em.damageNumbers {
		em.drawDamageNumber(screen, dmg)
	}
}

// drawDamageNumber draws a single damage number.
func (em *EffectsManager) drawDamageNumber(screen *ebiten.Image, dmg DamageNumber) {
	// Calculate alpha based on remaining frames
	alpha := float64(dmg.Frames) / 60.0
	if alpha > 1 {
		alpha = 1
	}

	// Convert value to string
	text := intToStr(dmg.Value)

	// Adjust color alpha
	clr := color.RGBA{
		R: dmg.Color.R,
		G: dmg.Color.G,
		B: dmg.Color.B,
		A: uint8(float64(dmg.Color.A) * alpha),
	}

	// Get cached character image for this color
	charImg := em.getCharImage(clr)

	// Draw text (simple block characters)
	x := int(dmg.X) - (len(text) * 4) // Center the text
	y := int(dmg.Y)

	for i, ch := range text {
		if ch >= '0' && ch <= '9' {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+i*8), float64(y))
			screen.DrawImage(charImg, op)
		}
	}
}

// getCharImage returns a cached character image for the given color.
func (em *EffectsManager) getCharImage(clr color.RGBA) *ebiten.Image {
	if img, ok := em.charImages[clr]; ok {
		return img
	}

	// Create new image for this color
	img := ebiten.NewImage(6, 10)
	img.Fill(clr)
	em.charImages[clr] = img
	return img
}

// intToStr converts an int to a string without using strconv.
func intToStr(n int) string {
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

	// Reverse
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}

	if negative {
		return "-" + string(digits)
	}
	return string(digits)
}

// HasActiveEffects returns true if there are any active effects.
func (em *EffectsManager) HasActiveEffects() bool {
	em.mu.Lock()
	defer em.mu.Unlock()
	return len(em.effects) > 0 || len(em.damageNumbers) > 0
}

// Clear removes all active effects.
func (em *EffectsManager) Clear() {
	em.mu.Lock()
	defer em.mu.Unlock()
	em.effects = make([]*Effect, 0)
	em.damageNumbers = make([]DamageNumber, 0)
	em.shakeOffsetX = 0
	em.shakeOffsetY = 0
	em.fadeAlpha = 0
}
