package game

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

// SoundType represents different categories of sound effects.
type SoundType int

const (
	// UI sounds
	SoundMenuSelect SoundType = iota
	SoundMenuConfirm
	SoundMenuCancel

	// Combat sounds
	SoundCombatStart
	SoundPlayerAttack
	SoundEnemyAttack
	SoundPlayerHit
	SoundEnemyHit
	SoundCriticalHit
	SoundBlock
	SoundMiss
	SoundVictory
	SoundDefeat
	SoundFlee

	// Item sounds
	SoundItemPickup
	SoundItemDrop
	SoundItemUse
	SoundItemEquip
	SoundItemUnequip
	SoundPotionUse
	SoundInventoryFull

	// Level/exploration sounds
	SoundStairsDown
	SoundStairsUp
	SoundLevelUp
	SoundXPGain
	SoundDoorOpen
	SoundFootstep

	// Misc
	SoundGameStart
	SoundGameOver
	SoundPause
	SoundUnpause
)

// AudioManager handles loading and playing audio files.
type AudioManager struct {
	// Audio context
	context *audio.Context

	// Cached sound effects
	sounds map[SoundType][]byte
	mu     sync.RWMutex

	// Volume settings (0-100)
	soundVolume int
	musicVolume int

	// Music player
	musicPlayer *audio.Player

	// Base path for audio files
	basePath string

	// Errors for debugging
	errors []error
}

// NewAudioManager creates a new audio manager.
func NewAudioManager(basePath string) *AudioManager {
	// Create audio context at 44100 Hz sample rate
	context := audio.NewContext(44100)

	am := &AudioManager{
		context:     context,
		sounds:      make(map[SoundType][]byte),
		soundVolume: 80,
		musicVolume: 60,
		basePath:    basePath,
		errors:      make([]error, 0),
	}

	return am
}

// SetSoundVolume sets the sound effect volume (0-100).
func (am *AudioManager) SetSoundVolume(volume int) {
	if volume < 0 {
		volume = 0
	} else if volume > 100 {
		volume = 100
	}
	am.mu.Lock()
	am.soundVolume = volume
	am.mu.Unlock()
}

// SetMusicVolume sets the music volume (0-100).
func (am *AudioManager) SetMusicVolume(volume int) {
	if volume < 0 {
		volume = 0
	} else if volume > 100 {
		volume = 100
	}
	am.mu.Lock()
	am.musicVolume = volume
	am.mu.Unlock()

	// Update current music player volume if playing
	if am.musicPlayer != nil {
		am.musicPlayer.SetVolume(float64(volume) / 100.0)
	}
}

// GetSoundVolume returns the current sound volume.
func (am *AudioManager) GetSoundVolume() int {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return am.soundVolume
}

// GetMusicVolume returns the current music volume.
func (am *AudioManager) GetMusicVolume() int {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return am.musicVolume
}

// LoadSound loads a WAV sound file and caches it.
func (am *AudioManager) LoadSound(soundType SoundType, relativePath string) error {
	fullPath := filepath.Join(am.basePath, relativePath)

	file, err := os.Open(fullPath)
	if err != nil {
		am.addError(fmt.Errorf("failed to open sound file %s: %w", fullPath, err))
		return err
	}
	defer file.Close()

	// Read the entire file into memory
	data, err := io.ReadAll(file)
	if err != nil {
		am.addError(fmt.Errorf("failed to read sound file %s: %w", fullPath, err))
		return err
	}

	am.mu.Lock()
	am.sounds[soundType] = data
	am.mu.Unlock()

	return nil
}

// PlaySound plays a cached sound effect.
func (am *AudioManager) PlaySound(soundType SoundType) {
	am.mu.RLock()
	data, ok := am.sounds[soundType]
	volume := am.soundVolume
	am.mu.RUnlock()

	if !ok || len(data) == 0 {
		return
	}

	if volume == 0 {
		return
	}

	// Decode WAV data
	reader := bytes.NewReader(data)
	stream, err := wav.DecodeWithSampleRate(44100, reader)
	if err != nil {
		return
	}

	// Create player and play
	player, err := am.context.NewPlayer(stream)
	if err != nil {
		return
	}

	player.SetVolume(float64(volume) / 100.0)
	player.Play()

	// Note: Player will be garbage collected when it finishes playing
}

// PlaySoundVariant plays one of several sound variants (for variety).
func (am *AudioManager) PlaySoundVariant(soundTypes ...SoundType) {
	if len(soundTypes) == 0 {
		return
	}
	// Use a simple counter for variety
	index := int(am.context.SampleRate()) % len(soundTypes)
	am.PlaySound(soundTypes[index])
}

// IsSoundLoaded checks if a sound is loaded.
func (am *AudioManager) IsSoundLoaded(soundType SoundType) bool {
	am.mu.RLock()
	defer am.mu.RUnlock()
	_, ok := am.sounds[soundType]
	return ok
}

// GetLoadedSoundCount returns the number of loaded sounds.
func (am *AudioManager) GetLoadedSoundCount() int {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return len(am.sounds)
}

// addError adds an error to the error log.
func (am *AudioManager) addError(err error) {
	am.mu.Lock()
	am.errors = append(am.errors, err)
	am.mu.Unlock()
}

// GetErrors returns any errors encountered during audio loading.
func (am *AudioManager) GetErrors() []error {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return append([]error(nil), am.errors...)
}

// ClearErrors clears the error log.
func (am *AudioManager) ClearErrors() {
	am.mu.Lock()
	am.errors = make([]error, 0)
	am.mu.Unlock()
}

// DefaultAudioPath returns the default audio path relative to the project root.
func DefaultAudioPath() string {
	return "10k Game Assets/Audio (792)"
}

// SoundDefinition maps a sound type to its file path.
type SoundDefinition struct {
	Type SoundType
	Path string
}

// DefaultSounds returns the default sound definitions for the game.
func DefaultSounds() []SoundDefinition {
	rpgSounds := "Retro RPG Sounds (96)"
	arcadeSounds := "Arcade Sound FX (100)"

	return []SoundDefinition{
		// UI sounds
		{SoundMenuSelect, filepath.Join(rpgSounds, "sndSelect.wav")},
		{SoundMenuConfirm, filepath.Join(rpgSounds, "sndConfirm.wav")},
		{SoundMenuCancel, filepath.Join(rpgSounds, "sndDecline.wav")},

		// Combat sounds
		{SoundCombatStart, filepath.Join(rpgSounds, "sndBattleStart.wav")},
		{SoundPlayerAttack, filepath.Join(rpgSounds, "sndHit1.wav")},
		{SoundEnemyAttack, filepath.Join(rpgSounds, "sndHit3.wav")},
		{SoundPlayerHit, filepath.Join(rpgSounds, "sndHit5.wav")},
		{SoundEnemyHit, filepath.Join(rpgSounds, "sndHit2.wav")},
		{SoundCriticalHit, filepath.Join(rpgSounds, "sndHit7.wav")},
		{SoundBlock, filepath.Join(arcadeSounds, "blocked.wav")},
		{SoundMiss, filepath.Join(rpgSounds, "sndMisc1.wav")},
		{SoundVictory, filepath.Join(rpgSounds, "sndPowerUp.wav")},
		{SoundDefeat, filepath.Join(rpgSounds, "sndDown.wav")},
		{SoundFlee, filepath.Join(rpgSounds, "sndJump1.wav")},

		// Item sounds
		{SoundItemPickup, filepath.Join(rpgSounds, "sndObtainItem1.wav")},
		{SoundItemDrop, filepath.Join(rpgSounds, "sndDrop.wav")},
		{SoundItemUse, filepath.Join(rpgSounds, "sndMagic1.wav")},
		{SoundItemEquip, filepath.Join(rpgSounds, "sndEquip.wav")},
		{SoundItemUnequip, filepath.Join(rpgSounds, "sndDrop.wav")},
		{SoundPotionUse, filepath.Join(rpgSounds, "sndMagic5.wav")},
		{SoundInventoryFull, filepath.Join(arcadeSounds, "blocked.wav")},

		// Level/exploration sounds
		{SoundStairsDown, filepath.Join(rpgSounds, "sndDown2.wav")},
		{SoundStairsUp, filepath.Join(rpgSounds, "sndUp.wav")},
		{SoundLevelUp, filepath.Join(rpgSounds, "sndLevelUp.wav")},
		{SoundXPGain, filepath.Join(rpgSounds, "sndCoin.wav")},
		{SoundDoorOpen, filepath.Join(arcadeSounds, "door_open.wav")},
		{SoundFootstep, filepath.Join(rpgSounds, "sndTap.wav")},

		// Misc
		{SoundGameStart, filepath.Join(rpgSounds, "sndIntense.wav")},
		{SoundGameOver, filepath.Join(rpgSounds, "sndDown.wav")},
		{SoundPause, filepath.Join(rpgSounds, "sndMenuClick1.wav")},
		{SoundUnpause, filepath.Join(rpgSounds, "sndMenuClick2.wav")},
	}
}

// LoadDefaultSounds loads all default game sounds.
// Returns the number of successfully loaded sounds.
func (am *AudioManager) LoadDefaultSounds() int {
	definitions := DefaultSounds()
	loaded := 0

	for _, def := range definitions {
		if err := am.LoadSound(def.Type, def.Path); err == nil {
			loaded++
		}
	}

	return loaded
}

// UnloadAll removes all cached sounds.
func (am *AudioManager) UnloadAll() {
	am.mu.Lock()
	am.sounds = make(map[SoundType][]byte)
	am.mu.Unlock()
}
