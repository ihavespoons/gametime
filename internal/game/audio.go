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

// MusicTrack represents different background music tracks for game states.
type MusicTrack int

const (
	// MusicNone represents no music playing.
	MusicNone MusicTrack = iota
	// MusicTitle is the title screen music.
	MusicTitle
	// MusicMainMenu is the main menu music.
	MusicMainMenu
	// MusicExploration is played during dungeon exploration.
	MusicExploration
	// MusicCombat is played during combat encounters.
	MusicCombat
	// MusicVictory is played after winning combat.
	MusicVictory
	// MusicDefeat is played on game over.
	MusicDefeat
	// MusicLevelComplete is played when completing a level.
	MusicLevelComplete
)

// String returns a human-readable name for the music track.
func (m MusicTrack) String() string {
	switch m {
	case MusicNone:
		return "None"
	case MusicTitle:
		return "Title"
	case MusicMainMenu:
		return "MainMenu"
	case MusicExploration:
		return "Exploration"
	case MusicCombat:
		return "Combat"
	case MusicVictory:
		return "Victory"
	case MusicDefeat:
		return "Defeat"
	case MusicLevelComplete:
		return "LevelComplete"
	default:
		return "Unknown"
	}
}

// AmbientSound represents different ambient sound types.
type AmbientSound int

const (
	// AmbientNone represents no ambient sound playing.
	AmbientNone AmbientSound = iota
	// AmbientDungeon is the ambient dungeon atmosphere.
	AmbientDungeon
	// AmbientWind is wind sounds for outdoor/open areas.
	AmbientWind
	// AmbientWaterDrip is water dripping for cave-like environments.
	AmbientWaterDrip
)

// String returns a human-readable name for the ambient sound.
func (a AmbientSound) String() string {
	switch a {
	case AmbientNone:
		return "None"
	case AmbientDungeon:
		return "Dungeon"
	case AmbientWind:
		return "Wind"
	case AmbientWaterDrip:
		return "WaterDrip"
	default:
		return "Unknown"
	}
}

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

	// Music tracks cached data
	musicTracks map[MusicTrack][]byte

	// Music player and current track
	musicPlayer  *audio.Player
	currentMusic MusicTrack

	// Ambient sounds cached data
	ambientSounds map[AmbientSound][]byte

	// Ambient player and current ambient
	ambientPlayer  *audio.Player
	currentAmbient AmbientSound

	// Base path for audio files
	basePath string

	// Errors for debugging
	errors []error
}

// sharedAudioContext is a shared audio context for testing.
// ebiten's audio.NewContext panics if called more than once per process.
var sharedAudioContext *audio.Context

// getOrCreateAudioContext returns the shared audio context, creating it if necessary.
func getOrCreateAudioContext() *audio.Context {
	if sharedAudioContext == nil {
		sharedAudioContext = audio.NewContext(44100)
	}
	return sharedAudioContext
}

// NewAudioManager creates a new audio manager.
func NewAudioManager(basePath string) *AudioManager {
	// Use shared context to avoid panics when called multiple times
	ctx := getOrCreateAudioContext()

	am := &AudioManager{
		context:        ctx,
		sounds:         make(map[SoundType][]byte),
		soundVolume:    80,
		musicVolume:    60,
		musicTracks:    make(map[MusicTrack][]byte),
		currentMusic:   MusicNone,
		ambientSounds:  make(map[AmbientSound][]byte),
		currentAmbient: AmbientNone,
		basePath:       basePath,
		errors:         make([]error, 0),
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

	// Update current music player volume if playing
	if am.musicPlayer != nil {
		am.musicPlayer.SetVolume(float64(volume) / 100.0)
	}

	// Update ambient player volume (at 60% of music volume)
	if am.ambientPlayer != nil {
		am.ambientPlayer.SetVolume(float64(volume) * 0.6 / 100.0)
	}
	am.mu.Unlock()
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

// MusicDefinition maps a music track to its file path.
type MusicDefinition struct {
	Track MusicTrack
	Path  string
}

// DefaultMusic returns the default music track definitions for the game.
func DefaultMusic() []MusicDefinition {
	musicalEffects := "New Sounds (400)/Musical Effects (111)"
	longSFX := "Retro SFX Pack 2 Long (32)"

	return []MusicDefinition{
		// Title and menu music - calm, inviting
		{MusicTitle, filepath.Join(musicalEffects, "music_box_inn.wav")},
		{MusicMainMenu, filepath.Join(musicalEffects, "harpsichord_inn.wav")},

		// Exploration music - mysterious, atmospheric
		{MusicExploration, filepath.Join(longSFX, "SneakyScene.wav")},

		// Combat music - intense, urgent
		{MusicCombat, filepath.Join(longSFX, "WorryingTimes.wav")},

		// Victory music - triumphant
		{MusicVictory, filepath.Join(musicalEffects, "8_bit_level_complete.wav")},

		// Defeat music - somber
		{MusicDefeat, filepath.Join(musicalEffects, "grand_piano_defeated.wav")},

		// Level complete music - celebratory
		{MusicLevelComplete, filepath.Join(musicalEffects, "xylophone_level_complete.wav")},
	}
}

// AmbientDefinition maps an ambient sound to its file path.
type AmbientDefinition struct {
	Ambient AmbientSound
	Path    string
}

// DefaultAmbient returns the default ambient sound definitions for the game.
func DefaultAmbient() []AmbientDefinition {
	environment := "New Sounds (400)/Environment (24)"

	return []AmbientDefinition{
		// Dungeon ambience - water dripping for cave atmosphere
		{AmbientDungeon, filepath.Join(environment, "water_dripping.wav")},

		// Wind ambience - for open areas or drafty corridors
		{AmbientWind, filepath.Join(environment, "ambient_wind.wav")},

		// Water drip - for specific wet areas
		{AmbientWaterDrip, filepath.Join(environment, "water_babbling_loop.wav")},
	}
}

// LoadDefaultMusic loads all default game music tracks.
// Returns the number of successfully loaded tracks.
func (am *AudioManager) LoadDefaultMusic() int {
	definitions := DefaultMusic()
	loaded := 0

	for _, def := range definitions {
		if err := am.LoadMusic(def.Track, def.Path); err == nil {
			loaded++
		}
	}

	return loaded
}

// LoadDefaultAmbient loads all default game ambient sounds.
// Returns the number of successfully loaded ambient sounds.
func (am *AudioManager) LoadDefaultAmbient() int {
	definitions := DefaultAmbient()
	loaded := 0

	for _, def := range definitions {
		if err := am.LoadAmbient(def.Ambient, def.Path); err == nil {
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

// LoadMusic loads a WAV music file and caches it.
func (am *AudioManager) LoadMusic(track MusicTrack, relativePath string) error {
	fullPath := filepath.Join(am.basePath, relativePath)

	file, err := os.Open(fullPath)
	if err != nil {
		am.addError(fmt.Errorf("failed to open music file %s: %w", fullPath, err))
		return err
	}
	defer file.Close()

	// Read the entire file into memory
	data, err := io.ReadAll(file)
	if err != nil {
		am.addError(fmt.Errorf("failed to read music file %s: %w", fullPath, err))
		return err
	}

	am.mu.Lock()
	am.musicTracks[track] = data
	am.mu.Unlock()

	return nil
}

// PlayMusic starts playing a music track, stopping any currently playing music.
// Music loops continuously until stopped or changed.
func (am *AudioManager) PlayMusic(track MusicTrack) {
	am.mu.Lock()
	defer am.mu.Unlock()

	// If already playing this track, don't restart
	if am.currentMusic == track && am.musicPlayer != nil && am.musicPlayer.IsPlaying() {
		return
	}

	// Stop current music
	if am.musicPlayer != nil {
		am.musicPlayer.Pause()
		am.musicPlayer = nil
	}

	// If track is MusicNone, just stop
	if track == MusicNone {
		am.currentMusic = MusicNone
		return
	}

	// Get track data
	data, ok := am.musicTracks[track]
	if !ok || len(data) == 0 {
		return
	}

	// Create infinite loop stream
	reader := bytes.NewReader(data)
	stream, err := wav.DecodeWithSampleRate(44100, reader)
	if err != nil {
		return
	}

	// Create an infinite loop using audio.InfiniteLoop
	loopStream := audio.NewInfiniteLoop(stream, stream.Length())

	// Create player
	player, err := am.context.NewPlayer(loopStream)
	if err != nil {
		return
	}

	player.SetVolume(float64(am.musicVolume) / 100.0)
	player.Play()

	am.musicPlayer = player
	am.currentMusic = track
}

// StopMusic stops any currently playing music.
func (am *AudioManager) StopMusic() {
	am.mu.Lock()
	defer am.mu.Unlock()

	if am.musicPlayer != nil {
		am.musicPlayer.Pause()
		am.musicPlayer = nil
	}
	am.currentMusic = MusicNone
}

// GetCurrentMusic returns the currently playing music track.
func (am *AudioManager) GetCurrentMusic() MusicTrack {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return am.currentMusic
}

// IsMusicLoaded checks if a music track is loaded.
func (am *AudioManager) IsMusicLoaded(track MusicTrack) bool {
	am.mu.RLock()
	defer am.mu.RUnlock()
	_, ok := am.musicTracks[track]
	return ok
}

// GetLoadedMusicCount returns the number of loaded music tracks.
func (am *AudioManager) GetLoadedMusicCount() int {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return len(am.musicTracks)
}

// LoadAmbient loads a WAV ambient sound file and caches it.
func (am *AudioManager) LoadAmbient(ambient AmbientSound, relativePath string) error {
	fullPath := filepath.Join(am.basePath, relativePath)

	file, err := os.Open(fullPath)
	if err != nil {
		am.addError(fmt.Errorf("failed to open ambient file %s: %w", fullPath, err))
		return err
	}
	defer file.Close()

	// Read the entire file into memory
	data, err := io.ReadAll(file)
	if err != nil {
		am.addError(fmt.Errorf("failed to read ambient file %s: %w", fullPath, err))
		return err
	}

	am.mu.Lock()
	am.ambientSounds[ambient] = data
	am.mu.Unlock()

	return nil
}

// PlayAmbient starts playing an ambient sound, stopping any currently playing ambient.
// Ambient sounds loop continuously until stopped or changed.
func (am *AudioManager) PlayAmbient(ambient AmbientSound) {
	am.mu.Lock()
	defer am.mu.Unlock()

	// If already playing this ambient, don't restart
	if am.currentAmbient == ambient && am.ambientPlayer != nil && am.ambientPlayer.IsPlaying() {
		return
	}

	// Stop current ambient
	if am.ambientPlayer != nil {
		am.ambientPlayer.Pause()
		am.ambientPlayer = nil
	}

	// If ambient is AmbientNone, just stop
	if ambient == AmbientNone {
		am.currentAmbient = AmbientNone
		return
	}

	// Get ambient data
	data, ok := am.ambientSounds[ambient]
	if !ok || len(data) == 0 {
		return
	}

	// Create infinite loop stream
	reader := bytes.NewReader(data)
	stream, err := wav.DecodeWithSampleRate(44100, reader)
	if err != nil {
		return
	}

	// Create an infinite loop using audio.InfiniteLoop
	loopStream := audio.NewInfiniteLoop(stream, stream.Length())

	// Create player - ambient sounds play at a lower volume relative to music
	player, err := am.context.NewPlayer(loopStream)
	if err != nil {
		return
	}

	// Ambient sounds play at 60% of music volume for a subtle background effect
	ambientVolume := float64(am.musicVolume) * 0.6 / 100.0
	player.SetVolume(ambientVolume)
	player.Play()

	am.ambientPlayer = player
	am.currentAmbient = ambient
}

// StopAmbient stops any currently playing ambient sound.
func (am *AudioManager) StopAmbient() {
	am.mu.Lock()
	defer am.mu.Unlock()

	if am.ambientPlayer != nil {
		am.ambientPlayer.Pause()
		am.ambientPlayer = nil
	}
	am.currentAmbient = AmbientNone
}

// GetCurrentAmbient returns the currently playing ambient sound.
func (am *AudioManager) GetCurrentAmbient() AmbientSound {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return am.currentAmbient
}

// IsAmbientLoaded checks if an ambient sound is loaded.
func (am *AudioManager) IsAmbientLoaded(ambient AmbientSound) bool {
	am.mu.RLock()
	defer am.mu.RUnlock()
	_, ok := am.ambientSounds[ambient]
	return ok
}

// GetLoadedAmbientCount returns the number of loaded ambient sounds.
func (am *AudioManager) GetLoadedAmbientCount() int {
	am.mu.RLock()
	defer am.mu.RUnlock()
	return len(am.ambientSounds)
}

// UpdateMusicVolume updates the volume of currently playing music.
// This is called when music volume setting changes.
func (am *AudioManager) UpdateMusicVolume() {
	am.mu.RLock()
	defer am.mu.RUnlock()

	if am.musicPlayer != nil {
		am.musicPlayer.SetVolume(float64(am.musicVolume) / 100.0)
	}
	if am.ambientPlayer != nil {
		// Ambient at 60% of music volume
		am.ambientPlayer.SetVolume(float64(am.musicVolume) * 0.6 / 100.0)
	}
}
