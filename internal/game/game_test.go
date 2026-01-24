package game

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/ihavespoons/gametime/pkg/config"
	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	g := New()

	if g == nil {
		t.Fatal("New() returned nil")
	}

	expectedWidth := config.TilesX()
	expectedHeight := config.TilesY()

	if g.Width != expectedWidth {
		t.Errorf("expected Width=%d, got %d", expectedWidth, g.Width)
	}

	if g.Height != expectedHeight {
		t.Errorf("expected Height=%d, got %d", expectedHeight, g.Height)
	}

	// Verify core systems are initialized
	assert.NotNil(t, g.Entities)
	assert.NotNil(t, g.State)
	assert.NotNil(t, g.Input)
	assert.Nil(t, g.Player) // Player not created until InitGame
}

func TestGame_InitGame(t *testing.T) {
	g := New()
	g.InitGame()

	// Player should be created
	assert.NotNil(t, g.Player)
	assert.Equal(t, core.EntityTypePlayer, g.Player.Type)
	assert.Equal(t, "Player", g.Player.Name)

	// Player should be centered
	assert.NotNil(t, g.Player.Position)
	assert.Equal(t, g.Width/2, g.Player.Position.X)
	assert.Equal(t, g.Height/2, g.Player.Position.Y)

	// Player should have stats
	assert.NotNil(t, g.Player.Stats)
	assert.Equal(t, 100, g.Player.Stats.MaxHealth)

	// Player should be renderable
	assert.NotNil(t, g.Player.Renderable)
	assert.Equal(t, '@', g.Player.Renderable.Glyph)

	// Player should block movement
	assert.True(t, g.Player.BlocksMovement)

	// Game state should be playing
	assert.Equal(t, core.StatePlaying, g.State.CurrentState)
	assert.Equal(t, 1, g.State.TurnNumber)
}

func TestGame_Update(t *testing.T) {
	g := New()

	err := g.Update()
	if err != nil {
		t.Errorf("Update() returned error: %v", err)
	}
}

func TestGame_Layout(t *testing.T) {
	g := New()

	w, h := g.Layout(1920, 1080)

	if w != config.ScreenWidth {
		t.Errorf("Layout() width = %d, want %d", w, config.ScreenWidth)
	}

	if h != config.ScreenHeight {
		t.Errorf("Layout() height = %d, want %d", h, config.ScreenHeight)
	}
}

func TestGame_IsInBounds(t *testing.T) {
	g := New()

	tests := []struct {
		name     string
		x, y     int
		expected bool
	}{
		{"origin", 0, 0, true},
		{"center", g.Width / 2, g.Height / 2, true},
		{"max bounds", g.Width - 1, g.Height - 1, true},
		{"negative x", -1, 5, false},
		{"negative y", 5, -1, false},
		{"beyond width", g.Width, 5, false},
		{"beyond height", 5, g.Height, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, g.IsInBounds(tt.x, tt.y))
		})
	}
}

func TestGame_GetDistance(t *testing.T) {
	g := New()

	tests := []struct {
		name             string
		x1, y1, x2, y2   int
		expectedDistance int
	}{
		{"same point", 5, 5, 5, 5, 0},
		{"horizontal", 0, 0, 5, 0, 5},
		{"vertical", 0, 0, 0, 5, 5},
		{"diagonal", 0, 0, 3, 4, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedDistance, g.GetDistance(tt.x1, tt.y1, tt.x2, tt.y2))
		})
	}
}

func TestGame_ProcessTurn(t *testing.T) {
	g := New()
	g.InitGame()

	initialTurn := g.State.TurnNumber

	g.ProcessTurn()

	// Turn should advance
	assert.Equal(t, initialTurn+1, g.State.TurnNumber)
	// Should be back to player input
	assert.Equal(t, core.TurnPlayerInput, g.State.TurnState)
}
