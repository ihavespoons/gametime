package game

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewEffectsManager(t *testing.T) {
	em := NewEffectsManager()

	assert.NotNil(t, em)
	assert.Empty(t, em.effects)
	assert.Empty(t, em.damageNumbers)
	assert.Equal(t, 0.0, em.shakeOffsetX)
	assert.Equal(t, 0.0, em.shakeOffsetY)
	assert.Equal(t, 0.0, em.fadeAlpha)
}

func TestEffectsManager_TriggerScreenShake(t *testing.T) {
	em := NewEffectsManager()

	em.TriggerScreenShake(30, 1.0)

	assert.Len(t, em.effects, 1)
	assert.Equal(t, EffectScreenShake, em.effects[0].Type)
	assert.Equal(t, 30, em.effects[0].Duration)
	assert.Equal(t, 1.0, em.effects[0].Intensity)
}

func TestEffectsManager_TriggerFlash(t *testing.T) {
	em := NewEffectsManager()

	clr := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	em.TriggerFlash(10, clr)

	assert.Len(t, em.effects, 1)
	assert.Equal(t, EffectFlash, em.effects[0].Type)
	assert.Equal(t, 10, em.effects[0].Duration)
	assert.Equal(t, clr, em.effects[0].Color)
}

func TestEffectsManager_TriggerFadeIn(t *testing.T) {
	em := NewEffectsManager()

	em.TriggerFadeIn(60)

	assert.Equal(t, 1.0, em.fadeAlpha)
	assert.Len(t, em.effects, 1)
	assert.Equal(t, EffectFadeIn, em.effects[0].Type)
}

func TestEffectsManager_TriggerFadeOut(t *testing.T) {
	em := NewEffectsManager()

	em.TriggerFadeOut(60)

	assert.Equal(t, 0.0, em.fadeAlpha)
	assert.Len(t, em.effects, 1)
	assert.Equal(t, EffectFadeOut, em.effects[0].Type)
}

func TestEffectsManager_AddDamageNumber(t *testing.T) {
	em := NewEffectsManager()

	clr := color.RGBA{R: 255, G: 50, B: 50, A: 255}
	em.AddDamageNumber(25, 5, 10, clr)

	assert.Len(t, em.damageNumbers, 1)
	assert.Equal(t, 25, em.damageNumbers[0].Value)
	assert.Equal(t, 60, em.damageNumbers[0].Frames)
	assert.Equal(t, clr, em.damageNumbers[0].Color)
}

func TestEffectsManager_Update(t *testing.T) {
	em := NewEffectsManager()

	// Add an effect
	em.TriggerScreenShake(5, 1.0)

	// Update a few times
	for i := 0; i < 3; i++ {
		em.Update()
	}

	// Effect should still be active
	assert.Len(t, em.effects, 1)
	assert.Equal(t, 2, em.effects[0].Duration)

	// Update until effect expires
	for i := 0; i < 3; i++ {
		em.Update()
	}

	// Effect should be removed
	assert.Empty(t, em.effects)
}

func TestEffectsManager_UpdateDamageNumbers(t *testing.T) {
	em := NewEffectsManager()

	clr := color.RGBA{R: 255, G: 50, B: 50, A: 255}
	em.AddDamageNumber(10, 5, 5, clr)

	initialY := em.damageNumbers[0].Y

	// Update
	em.Update()

	// Y should have changed (floating upward)
	assert.NotEqual(t, initialY, em.damageNumbers[0].Y)
	assert.Less(t, em.damageNumbers[0].Y, initialY) // Floating up means Y decreases

	// Frames should have decreased
	assert.Equal(t, 59, em.damageNumbers[0].Frames)
}

func TestEffectsManager_GetShakeOffset(t *testing.T) {
	em := NewEffectsManager()

	// Initially no shake
	x, y := em.GetShakeOffset()
	assert.Equal(t, 0.0, x)
	assert.Equal(t, 0.0, y)

	// Trigger shake and update
	em.TriggerScreenShake(30, 1.0)
	em.Update()

	// Should have shake offset
	x, y = em.GetShakeOffset()
	// At least one should be non-zero due to sin/cos
	assert.True(t, x != 0 || y != 0)
}

func TestEffectsManager_GetFadeAlpha(t *testing.T) {
	em := NewEffectsManager()

	// Initially no fade
	assert.Equal(t, 0.0, em.GetFadeAlpha())

	// Trigger fade in
	em.TriggerFadeIn(10)
	assert.Equal(t, 1.0, em.GetFadeAlpha())

	// Update should decrease alpha
	em.Update()
	assert.Less(t, em.GetFadeAlpha(), 1.0)
}

func TestEffectsManager_HasActiveEffects(t *testing.T) {
	em := NewEffectsManager()

	assert.False(t, em.HasActiveEffects())

	em.TriggerScreenShake(10, 1.0)
	assert.True(t, em.HasActiveEffects())

	// Let effect expire
	for i := 0; i < 15; i++ {
		em.Update()
	}
	assert.False(t, em.HasActiveEffects())

	// Test with damage numbers
	clr := color.RGBA{R: 255, G: 50, B: 50, A: 255}
	em.AddDamageNumber(10, 5, 5, clr)
	assert.True(t, em.HasActiveEffects())
}

func TestEffectsManager_Clear(t *testing.T) {
	em := NewEffectsManager()

	// Add various effects
	em.TriggerScreenShake(30, 1.0)
	em.TriggerFadeIn(60)
	clr := color.RGBA{R: 255, G: 50, B: 50, A: 255}
	em.AddDamageNumber(10, 5, 5, clr)

	assert.True(t, em.HasActiveEffects())

	// Clear all
	em.Clear()

	assert.False(t, em.HasActiveEffects())
	assert.Equal(t, 0.0, em.fadeAlpha)
}

func TestIntToStr(t *testing.T) {
	assert.Equal(t, "0", intToStr(0))
	assert.Equal(t, "42", intToStr(42))
	assert.Equal(t, "100", intToStr(100))
	assert.Equal(t, "-5", intToStr(-5))
	assert.Equal(t, "12345", intToStr(12345))
}
