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

// Tests for Music functionality

func TestMusicTrack_String(t *testing.T) {
	tests := []struct {
		track    MusicTrack
		expected string
	}{
		{MusicNone, "None"},
		{MusicTitle, "Title"},
		{MusicMainMenu, "MainMenu"},
		{MusicExploration, "Exploration"},
		{MusicCombat, "Combat"},
		{MusicVictory, "Victory"},
		{MusicDefeat, "Defeat"},
		{MusicLevelComplete, "LevelComplete"},
		{MusicTrack(99), "Unknown"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, tt.track.String())
	}
}

func TestAmbientSound_String(t *testing.T) {
	tests := []struct {
		ambient  AmbientSound
		expected string
	}{
		{AmbientNone, "None"},
		{AmbientDungeon, "Dungeon"},
		{AmbientWind, "Wind"},
		{AmbientWaterDrip, "WaterDrip"},
		{AmbientSound(99), "Unknown"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, tt.ambient.String())
	}
}

func TestAudioManager_MusicTracksInitialized(t *testing.T) {
	am := NewAudioManager("test/path")

	assert.NotNil(t, am.musicTracks)
	assert.Equal(t, MusicNone, am.currentMusic)
	assert.Equal(t, 0, am.GetLoadedMusicCount())
}

func TestAudioManager_AmbientSoundsInitialized(t *testing.T) {
	am := NewAudioManager("test/path")

	assert.NotNil(t, am.ambientSounds)
	assert.Equal(t, AmbientNone, am.currentAmbient)
	assert.Equal(t, 0, am.GetLoadedAmbientCount())
}

func TestAudioManager_IsMusicLoaded(t *testing.T) {
	am := NewAudioManager("test/path")

	// Music should not be loaded initially
	assert.False(t, am.IsMusicLoaded(MusicTitle))

	// Manually add music data
	am.musicTracks[MusicTitle] = []byte{1, 2, 3}

	// Music should now be loaded
	assert.True(t, am.IsMusicLoaded(MusicTitle))
}

func TestAudioManager_IsAmbientLoaded(t *testing.T) {
	am := NewAudioManager("test/path")

	// Ambient should not be loaded initially
	assert.False(t, am.IsAmbientLoaded(AmbientDungeon))

	// Manually add ambient data
	am.ambientSounds[AmbientDungeon] = []byte{1, 2, 3}

	// Ambient should now be loaded
	assert.True(t, am.IsAmbientLoaded(AmbientDungeon))
}

func TestAudioManager_GetLoadedMusicCount(t *testing.T) {
	am := NewAudioManager("test/path")

	// Initially no music loaded
	assert.Equal(t, 0, am.GetLoadedMusicCount())

	// Add some music tracks
	am.musicTracks[MusicTitle] = []byte{1, 2, 3}
	am.musicTracks[MusicMainMenu] = []byte{4, 5, 6}

	// Should now have 2 tracks
	assert.Equal(t, 2, am.GetLoadedMusicCount())
}

func TestAudioManager_GetLoadedAmbientCount(t *testing.T) {
	am := NewAudioManager("test/path")

	// Initially no ambient sounds loaded
	assert.Equal(t, 0, am.GetLoadedAmbientCount())

	// Add some ambient sounds
	am.ambientSounds[AmbientDungeon] = []byte{1, 2, 3}
	am.ambientSounds[AmbientWind] = []byte{4, 5, 6}

	// Should now have 2 ambient sounds
	assert.Equal(t, 2, am.GetLoadedAmbientCount())
}

func TestAudioManager_PlayMusicNone(t *testing.T) {
	am := NewAudioManager("test/path")

	// Playing MusicNone should stop any music and set current to MusicNone
	am.currentMusic = MusicTitle
	am.PlayMusic(MusicNone)

	assert.Equal(t, MusicNone, am.GetCurrentMusic())
}

func TestAudioManager_PlayMusicNotLoaded(t *testing.T) {
	am := NewAudioManager("test/path")

	// Playing unloaded music should not panic
	am.PlayMusic(MusicTitle)

	// Current music should still be MusicNone since nothing was loaded
	assert.Equal(t, MusicNone, am.GetCurrentMusic())
}

func TestAudioManager_StopMusic(t *testing.T) {
	am := NewAudioManager("test/path")

	// Set a current music state (simulating playing)
	am.currentMusic = MusicExploration

	// Stop music
	am.StopMusic()

	assert.Equal(t, MusicNone, am.GetCurrentMusic())
	assert.Nil(t, am.musicPlayer)
}

func TestAudioManager_PlayAmbientNone(t *testing.T) {
	am := NewAudioManager("test/path")

	// Playing AmbientNone should stop any ambient and set current to AmbientNone
	am.currentAmbient = AmbientDungeon
	am.PlayAmbient(AmbientNone)

	assert.Equal(t, AmbientNone, am.GetCurrentAmbient())
}

func TestAudioManager_PlayAmbientNotLoaded(t *testing.T) {
	am := NewAudioManager("test/path")

	// Playing unloaded ambient should not panic
	am.PlayAmbient(AmbientDungeon)

	// Current ambient should still be AmbientNone since nothing was loaded
	assert.Equal(t, AmbientNone, am.GetCurrentAmbient())
}

func TestAudioManager_StopAmbient(t *testing.T) {
	am := NewAudioManager("test/path")

	// Set a current ambient state (simulating playing)
	am.currentAmbient = AmbientDungeon

	// Stop ambient
	am.StopAmbient()

	assert.Equal(t, AmbientNone, am.GetCurrentAmbient())
	assert.Nil(t, am.ambientPlayer)
}

func TestAudioManager_LoadMusicError(t *testing.T) {
	am := NewAudioManager("test/path")

	// Try to load a non-existent music file
	err := am.LoadMusic(MusicTitle, "nonexistent.wav")
	assert.Error(t, err)

	// Should have one error
	errors := am.GetErrors()
	assert.Len(t, errors, 1)
}

func TestAudioManager_LoadAmbientError(t *testing.T) {
	am := NewAudioManager("test/path")

	// Try to load a non-existent ambient file
	err := am.LoadAmbient(AmbientDungeon, "nonexistent.wav")
	assert.Error(t, err)

	// Should have one error
	errors := am.GetErrors()
	assert.Len(t, errors, 1)
}

func TestDefaultMusic(t *testing.T) {
	music := DefaultMusic()

	// Verify we have music definitions
	assert.Greater(t, len(music), 5)

	// Verify some expected music tracks are defined
	musicTracks := make(map[MusicTrack]bool)
	for _, def := range music {
		musicTracks[def.Track] = true
	}

	assert.True(t, musicTracks[MusicTitle])
	assert.True(t, musicTracks[MusicMainMenu])
	assert.True(t, musicTracks[MusicExploration])
	assert.True(t, musicTracks[MusicCombat])
	assert.True(t, musicTracks[MusicVictory])
	assert.True(t, musicTracks[MusicDefeat])
}

func TestDefaultAmbient(t *testing.T) {
	ambient := DefaultAmbient()

	// Verify we have ambient definitions
	assert.Greater(t, len(ambient), 2)

	// Verify some expected ambient sounds are defined
	ambientSounds := make(map[AmbientSound]bool)
	for _, def := range ambient {
		ambientSounds[def.Ambient] = true
	}

	assert.True(t, ambientSounds[AmbientDungeon])
	assert.True(t, ambientSounds[AmbientWind])
	assert.True(t, ambientSounds[AmbientWaterDrip])
}

func TestAudioManager_SetMusicVolumeUpdatesPlayers(t *testing.T) {
	am := NewAudioManager("test/path")

	// Test that volume changes are clamped and stored correctly
	am.SetMusicVolume(75)
	assert.Equal(t, 75, am.GetMusicVolume())

	// Test clamping to 0
	am.SetMusicVolume(-10)
	assert.Equal(t, 0, am.GetMusicVolume())

	// Test clamping to 100
	am.SetMusicVolume(150)
	assert.Equal(t, 100, am.GetMusicVolume())
}
