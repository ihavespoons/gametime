package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewAudioManager(t *testing.T) {
	am := NewAudioManager("test/path")

	assert.NotNil(t, am)
	assert.NotNil(t, am.context)
	assert.NotNil(t, am.sounds)
	assert.Equal(t, 80, am.soundVolume)
	assert.Equal(t, 60, am.musicVolume)
	assert.Equal(t, "test/path", am.basePath)
}

func TestAudioManager_SetSoundVolume(t *testing.T) {
	am := NewAudioManager("test/path")

	// Test normal volume setting
	am.SetSoundVolume(50)
	assert.Equal(t, 50, am.GetSoundVolume())

	// Test clamping to 0
	am.SetSoundVolume(-10)
	assert.Equal(t, 0, am.GetSoundVolume())

	// Test clamping to 100
	am.SetSoundVolume(150)
	assert.Equal(t, 100, am.GetSoundVolume())
}

func TestAudioManager_SetMusicVolume(t *testing.T) {
	am := NewAudioManager("test/path")

	// Test normal volume setting
	am.SetMusicVolume(70)
	assert.Equal(t, 70, am.GetMusicVolume())

	// Test clamping to 0
	am.SetMusicVolume(-5)
	assert.Equal(t, 0, am.GetMusicVolume())

	// Test clamping to 100
	am.SetMusicVolume(200)
	assert.Equal(t, 100, am.GetMusicVolume())
}

func TestAudioManager_IsSoundLoaded(t *testing.T) {
	am := NewAudioManager("test/path")

	// Sound should not be loaded initially
	assert.False(t, am.IsSoundLoaded(SoundMenuSelect))

	// Manually add a sound
	am.sounds[SoundMenuSelect] = []byte{1, 2, 3}

	// Sound should now be loaded
	assert.True(t, am.IsSoundLoaded(SoundMenuSelect))
}

func TestAudioManager_GetLoadedSoundCount(t *testing.T) {
	am := NewAudioManager("test/path")

	// Initially no sounds loaded
	assert.Equal(t, 0, am.GetLoadedSoundCount())

	// Add some sounds
	am.sounds[SoundMenuSelect] = []byte{1, 2, 3}
	am.sounds[SoundMenuConfirm] = []byte{4, 5, 6}

	// Should now have 2 sounds
	assert.Equal(t, 2, am.GetLoadedSoundCount())
}

func TestAudioManager_GetErrors(t *testing.T) {
	am := NewAudioManager("test/path")

	// Initially no errors
	errors := am.GetErrors()
	assert.Empty(t, errors)

	// Try to load a non-existent sound
	err := am.LoadSound(SoundMenuSelect, "nonexistent.wav")
	assert.Error(t, err)

	// Should have one error
	errors = am.GetErrors()
	assert.Len(t, errors, 1)

	// Clear errors
	am.ClearErrors()
	errors = am.GetErrors()
	assert.Empty(t, errors)
}

func TestAudioManager_UnloadAll(t *testing.T) {
	am := NewAudioManager("test/path")

	// Add some sounds
	am.sounds[SoundMenuSelect] = []byte{1, 2, 3}
	am.sounds[SoundMenuConfirm] = []byte{4, 5, 6}
	assert.Equal(t, 2, am.GetLoadedSoundCount())

	// Unload all
	am.UnloadAll()
	assert.Equal(t, 0, am.GetLoadedSoundCount())
}

func TestDefaultAudioPath(t *testing.T) {
	path := DefaultAudioPath()
	assert.Equal(t, "10k Game Assets/Audio (792)", path)
}

func TestDefaultSounds(t *testing.T) {
	sounds := DefaultSounds()

	// Verify we have a reasonable number of sound definitions
	assert.Greater(t, len(sounds), 20)

	// Verify some expected sounds are defined
	soundTypes := make(map[SoundType]bool)
	for _, def := range sounds {
		soundTypes[def.Type] = true
	}

	assert.True(t, soundTypes[SoundMenuSelect])
	assert.True(t, soundTypes[SoundMenuConfirm])
	assert.True(t, soundTypes[SoundCombatStart])
	assert.True(t, soundTypes[SoundPlayerAttack])
	assert.True(t, soundTypes[SoundItemPickup])
	assert.True(t, soundTypes[SoundLevelUp])
}

func TestAudioManager_PlaySoundWithZeroVolume(t *testing.T) {
	am := NewAudioManager("test/path")

	// Set volume to 0
	am.SetSoundVolume(0)

	// Add a valid sound
	am.sounds[SoundMenuSelect] = []byte{1, 2, 3}

	// PlaySound should not panic with 0 volume
	am.PlaySound(SoundMenuSelect)
}

func TestAudioManager_PlaySoundNotLoaded(t *testing.T) {
	am := NewAudioManager("test/path")

	// PlaySound should not panic for unloaded sound
	am.PlaySound(SoundMenuSelect)
}
