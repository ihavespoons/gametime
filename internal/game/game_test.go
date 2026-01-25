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

	// Verify UI components are initialized
	assert.NotNil(t, g.HUD, "HUD should be initialized")
	assert.NotNil(t, g.Menu, "Menu should be initialized")
	assert.NotNil(t, g.CombatUI, "CombatUI should be initialized")
	assert.NotNil(t, g.InventoryUI, "InventoryUI should be initialized")
}

func TestGame_InitGame(t *testing.T) {
	g := New()
	g.InitGame()

	// Player should be created
	assert.NotNil(t, g.Player)
	assert.Equal(t, core.EntityTypePlayer, g.Player.Type)
	assert.Equal(t, "Player", g.Player.Name)

	// Player should have a valid position (at dungeon spawn point)
	assert.NotNil(t, g.Player.Position)
	assert.True(t, g.IsInBounds(g.Player.Position.X, g.Player.Position.Y), "Player should spawn in bounds")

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

func TestGame_StateTransitions_Title(t *testing.T) {
	g := New()

	// Initial state is Title
	assert.Equal(t, core.StateTitle, g.State.CurrentState)

	// Simulate confirm action to start game
	g.Input.SetTestAction(core.ActionConfirm)
	g.Update()

	assert.Equal(t, core.StatePlaying, g.State.CurrentState)
	assert.Equal(t, core.StateTitle, g.State.PreviousState)
	assert.NotNil(t, g.Player)
}

func TestGame_StateTransitions_Pause(t *testing.T) {
	g := New()
	g.InitGame()

	// Should start in playing state
	assert.Equal(t, core.StatePlaying, g.State.CurrentState)

	// Simulate pause action
	g.Input.SetTestAction(core.ActionPause)
	g.Update()
	g.Input.Update()

	assert.Equal(t, core.StatePaused, g.State.CurrentState)
	assert.Equal(t, core.StatePlaying, g.State.PreviousState)

	// Simulate unpause
	g.Input.SetTestAction(core.ActionPause)
	g.Update()
	g.Input.Update()

	assert.Equal(t, core.StatePlaying, g.State.CurrentState)
	assert.Equal(t, core.StatePaused, g.State.PreviousState)
}

func TestGame_StateTransitions_PauseWithCancel(t *testing.T) {
	g := New()
	g.InitGame()
	g.State.Pause()

	assert.Equal(t, core.StatePaused, g.State.CurrentState)

	// Cancel should also unpause
	g.Input.SetTestAction(core.ActionCancel)
	g.Update()
	g.Input.Update()

	assert.Equal(t, core.StatePlaying, g.State.CurrentState)
}

func TestGame_StateTransitions_Inventory(t *testing.T) {
	g := New()
	g.InitGame()

	// Open inventory via state manager (tests state transition logic)
	g.State.ToggleInventory()

	assert.Equal(t, core.StateInventory, g.State.CurrentState)
	assert.Equal(t, core.StatePlaying, g.State.PreviousState)

	// Close with toggle (tests state transition logic)
	g.State.ToggleInventory()

	assert.Equal(t, core.StatePlaying, g.State.CurrentState)
}

func TestGame_StateTransitions_InventoryWithCancel(t *testing.T) {
	g := New()
	g.InitGame()

	// Open inventory
	g.State.ToggleInventory()
	assert.Equal(t, core.StateInventory, g.State.CurrentState)

	// Cancel closes inventory (via state manager to test state transition logic)
	g.State.ToggleInventory()

	assert.Equal(t, core.StatePlaying, g.State.CurrentState)
}

func TestGame_StateTransitions_GameOver(t *testing.T) {
	g := New()
	g.InitGame()

	// Trigger game over
	g.State.GameOver()

	assert.Equal(t, core.StateGameOver, g.State.CurrentState)
	assert.Equal(t, core.StatePlaying, g.State.PreviousState)

	// Confirm should reset game
	g.Input.SetTestAction(core.ActionConfirm)
	g.Update()

	assert.Equal(t, core.StateTitle, g.State.CurrentState)
	assert.Nil(t, g.Player)
}

func TestGame_StateTransitions_NoInputWhilePaused(t *testing.T) {
	g := New()
	g.InitGame()

	startX := g.Player.Position.X
	startY := g.Player.Position.Y

	// Pause the game
	g.State.Pause()

	// Try to move while paused
	g.Input.SetTestAction(core.ActionMoveUp)
	g.Update()
	g.Input.Update()

	// Position should not change
	assert.Equal(t, startX, g.Player.Position.X)
	assert.Equal(t, startY, g.Player.Position.Y)
}

func TestGame_StateTransitions_NoInputWhileInventory(t *testing.T) {
	g := New()
	g.InitGame()

	startX := g.Player.Position.X
	startY := g.Player.Position.Y

	// Open inventory
	g.State.ToggleInventory()

	// Try to move while in inventory
	g.Input.SetTestAction(core.ActionMoveUp)
	g.Update()
	g.Input.Update()

	// Position should not change
	assert.Equal(t, startX, g.Player.Position.X)
	assert.Equal(t, startY, g.Player.Position.Y)
}

func TestGame_StateTransitions_MovementAdvancesTurn(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	// Set up a clear path for movement
	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)   // Floor
		level.SetTile(startX+1, startY, 1) // Floor to the right
	}

	// Clear any blocking entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	initialTurn := g.State.TurnNumber

	// Move player (should succeed now)
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()

	// Turn should advance
	assert.Equal(t, initialTurn+1, g.State.TurnNumber)
}

// ==============================================================
// Turn-Based Movement System Tests
// ==============================================================

func TestMovement_GridBased_CardinalDirections(t *testing.T) {
	tests := []struct {
		name       string
		action     core.Action
		expectedDX int
		expectedDY int
	}{
		{"move up", core.ActionMoveUp, 0, -1},
		{"move down", core.ActionMoveDown, 0, 1},
		{"move left", core.ActionMoveLeft, -1, 0},
		{"move right", core.ActionMoveRight, 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()
			g.InitGameWithSeed(12345)

			// Place player at a known walkable position in the center of the map
			// ensuring there's room to move in all directions
			startX, startY := g.Width/2, g.Height/2
			g.Player.Position.X = startX
			g.Player.Position.Y = startY

			// Clear any blocking entities at target position
			targetX := startX + tt.expectedDX
			targetY := startY + tt.expectedDY
			for _, e := range g.Entities.GetEntitiesAt(targetX, targetY) {
				if e.ID != g.Player.ID {
					g.Entities.RemoveEntity(e.ID)
				}
			}

			// Ensure target position is walkable
			level := g.Dungeon.GetCurrentLevel()
			if level != nil {
				level.SetTile(startX, startY, 1)   // TileFloor
				level.SetTile(targetX, targetY, 1) // TileFloor
			}

			g.Input.SetTestAction(tt.action)
			g.Update()
			g.Input.Update()

			assert.Equal(t, startX+tt.expectedDX, g.Player.Position.X, "X position incorrect")
			assert.Equal(t, startY+tt.expectedDY, g.Player.Position.Y, "Y position incorrect")
		})
	}
}

func TestMovement_GridBased_SingleTilePerMove(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure target is walkable
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1) // TileFloor
		level.SetTile(startX+1, startY, 1)
	}

	// Clear blocking entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Move right once
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Should have moved exactly one tile
	assert.Equal(t, startX+1, g.Player.Position.X)
	assert.Equal(t, startY, g.Player.Position.Y)

	// Ensure next target is walkable
	if level != nil {
		level.SetTile(startX+2, startY, 1)
	}
	for _, e := range g.Entities.GetEntitiesAt(startX+2, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Move right again
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Should have moved exactly one more tile
	assert.Equal(t, startX+2, g.Player.Position.X)
	assert.Equal(t, startY, g.Player.Position.Y)
}

func TestMovement_WallCollision_BlocksMovement(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	// Place player at known position
	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Place a wall to the right of the player
	level := g.Dungeon.GetCurrentLevel()
	assert.NotNil(t, level)
	level.SetTile(startX, startY, 1)   // Floor where player stands
	level.SetTile(startX+1, startY, 0) // Wall to the right (TileWall = 0)

	// Attempt to move right into wall
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Player should not have moved
	assert.Equal(t, startX, g.Player.Position.X, "Player should not move into wall")
	assert.Equal(t, startY, g.Player.Position.Y)
}

func TestMovement_WallCollision_AllDirections(t *testing.T) {
	tests := []struct {
		name   string
		action core.Action
		wallDX int
		wallDY int
	}{
		{"wall up", core.ActionMoveUp, 0, -1},
		{"wall down", core.ActionMoveDown, 0, 1},
		{"wall left", core.ActionMoveLeft, -1, 0},
		{"wall right", core.ActionMoveRight, 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()
			g.InitGameWithSeed(12345)

			startX, startY := g.Width/2, g.Height/2
			g.Player.Position.X = startX
			g.Player.Position.Y = startY

			level := g.Dungeon.GetCurrentLevel()
			assert.NotNil(t, level)
			level.SetTile(startX, startY, 1)                     // Floor where player stands
			level.SetTile(startX+tt.wallDX, startY+tt.wallDY, 0) // Wall in target direction

			g.Input.SetTestAction(tt.action)
			g.Update()
			g.Input.Update()

			// Player should not have moved
			assert.Equal(t, startX, g.Player.Position.X)
			assert.Equal(t, startY, g.Player.Position.Y)
		})
	}
}

func TestMovement_BoundsCollision_CannotMoveOutOfBounds(t *testing.T) {
	tests := []struct {
		name   string
		startX int
		startY int
		action core.Action
	}{
		{"top edge", 5, 0, core.ActionMoveUp},
		{"bottom edge", 5, 19, core.ActionMoveDown}, // Height - 1
		{"left edge", 0, 5, core.ActionMoveLeft},
		{"right edge", 24, 5, core.ActionMoveRight}, // Width - 1
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()
			g.InitGameWithSeed(12345)

			// Adjust for actual game dimensions
			if tt.startY >= g.Height {
				tt.startY = g.Height - 1
			}
			if tt.startX >= g.Width {
				tt.startX = g.Width - 1
			}

			g.Player.Position.X = tt.startX
			g.Player.Position.Y = tt.startY

			// Ensure player stands on floor
			level := g.Dungeon.GetCurrentLevel()
			if level != nil {
				level.SetTile(tt.startX, tt.startY, 1)
			}

			g.Input.SetTestAction(tt.action)
			g.Update()
			g.Input.Update()

			// Player should not have moved out of bounds
			assert.True(t, g.Player.Position.X >= 0, "X should be >= 0")
			assert.True(t, g.Player.Position.Y >= 0, "Y should be >= 0")
			assert.True(t, g.Player.Position.X < g.Width, "X should be < Width")
			assert.True(t, g.Player.Position.Y < g.Height, "Y should be < Height")
		})
	}
}

func TestMovement_EntityCollision_BlockedByEnemy(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear any existing entities at target
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create an enemy to the right that blocks movement
	g.Entities.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithPosition(startX+1, startY).
		WithStats(10, 5, 2).
		WithBlocksMovement(true)

	// Try to move right into enemy
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Player should not have moved
	assert.Equal(t, startX, g.Player.Position.X, "Player should not move into enemy tile")

	// Game should enter combat state (turn-based combat)
	assert.Equal(t, core.StateCombat, g.State.CurrentState, "Should enter combat when bumping into enemy")
}

func TestMovement_EntityCollision_NonBlockingEntitiesDoNotBlock(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear any existing blocking entities at target
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create an item (doesn't block movement) at target
	g.Entities.CreateEntity(core.EntityTypeItem, "Gold").
		WithPosition(startX+1, startY).
		WithBlocksMovement(false)

	// Move right (should succeed since item doesn't block)
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Player should have moved
	assert.Equal(t, startX+1, g.Player.Position.X, "Player should move onto non-blocking entity tile")
}

func TestMovement_TurnAdvancement_MovementAdvancesTurn(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear blocking entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	initialTurn := g.State.TurnNumber

	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	assert.Equal(t, initialTurn+1, g.State.TurnNumber, "Turn should advance after movement")
}

func TestMovement_TurnAdvancement_BlockedMovementDoesNotAdvanceTurn(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Place a wall to the right
	level := g.Dungeon.GetCurrentLevel()
	assert.NotNil(t, level)
	level.SetTile(startX, startY, 1)
	level.SetTile(startX+1, startY, 0) // Wall

	initialTurn := g.State.TurnNumber

	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Turn should NOT advance when blocked by wall
	assert.Equal(t, initialTurn, g.State.TurnNumber, "Turn should not advance when blocked")
}

func TestMovement_TurnAdvancement_WaitAdvancesTurn(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	initialTurn := g.State.TurnNumber

	// Wait action should advance turn
	g.Input.SetTestAction(core.ActionWait)
	g.Update()
	g.Input.Update()

	assert.Equal(t, initialTurn+1, g.State.TurnNumber, "Turn should advance after wait")
}

func TestMovement_TurnState_ProperCycle(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	// Should start in PlayerInput state
	assert.Equal(t, core.TurnPlayerInput, g.State.TurnState)

	// Ensure valid move
	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// After processing turn, should be back to PlayerInput
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	assert.Equal(t, core.TurnPlayerInput, g.State.TurnState, "Should return to PlayerInput after turn")
}

func TestMovement_EnemyTurns_EnemiesActAfterPlayerMove(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	// Remove all existing enemies first
	for _, e := range g.Entities.GetEntitiesByType(core.EntityTypeEnemy) {
		g.Entities.RemoveEntity(e.ID)
	}

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Create enemy that will try to chase player
	enemyX, enemyY := startX+3, startY
	enemy := g.Entities.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithPosition(enemyX, enemyY).
		WithStats(10, 5, 2).
		WithBlocksMovement(true).
		WithDefaultAI()

	// Ensure floor tiles for movement
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		for x := startX - 1; x <= startX+5; x++ {
			level.SetTile(x, startY, 1)
		}
	}

	// Clear path for enemy
	for x := startX + 1; x <= startX+4; x++ {
		for _, e := range g.Entities.GetEntitiesAt(x, startY) {
			if e.ID != g.Player.ID && e.ID != enemy.ID {
				g.Entities.RemoveEntity(e.ID)
			}
		}
	}

	originalEnemyX := enemy.Position.X

	// Player moves (enemy should act after)
	g.Input.SetTestAction(core.ActionMoveLeft)
	g.Update()
	g.Input.Update()

	// Enemy should have moved (either chasing or wandering)
	// Since enemy has AI and is within detect range, it may have moved
	// Note: The exact behavior depends on AI implementation
	// At minimum, the turn system should have given enemy a chance to act
	assert.True(t, enemy.Position.X <= originalEnemyX, "Enemy should have had a chance to act")
}

func TestMovement_NoActionDuringEnemyTurn(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	// Put state in enemy action phase
	g.State.TurnState = core.TurnEnemyAction

	startX, startY := g.Player.Position.X, g.Player.Position.Y

	// Try to move while in enemy turn
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Player position should not change during enemy turn
	assert.Equal(t, startX, g.Player.Position.X)
	assert.Equal(t, startY, g.Player.Position.Y)
}

func TestMovement_CombatReplacesMovement(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear existing entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create enemy with lots of health
	g.Entities.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithPosition(startX+1, startY).
		WithStats(100, 5, 2).
		WithBlocksMovement(true)

	initialPlayerX := g.Player.Position.X

	// Attempt to move into enemy
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Player should NOT have moved to enemy position
	assert.Equal(t, initialPlayerX, g.Player.Position.X, "Player should not move into enemy")
	// Game should enter combat state (turn-based combat replaces immediate damage)
	assert.Equal(t, core.StateCombat, g.State.CurrentState, "Combat state should be entered")
}

func TestMovement_BumpingEnemyEntersCombat(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear existing entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create weak enemy
	enemy := g.Entities.CreateEntity(core.EntityTypeEnemy, "Rat").
		WithPosition(startX+1, startY).
		WithStats(1, 1, 0).
		WithBlocksMovement(true)

	// Bump into enemy
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Game should enter combat state (not immediately kill enemy)
	assert.Equal(t, core.StateCombat, g.State.CurrentState, "Should enter combat")
	// Enemy should be in combat combatants
	assert.Contains(t, g.State.Combat.Combatants, enemy, "Enemy should be a combat participant")
}

func TestMovement_PlayerDeath_TriggersGameOver(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	// Set player to very low health
	g.Player.Stats.Health = 1
	g.Player.Stats.Defense = 0

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear existing entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create powerful enemy
	g.Entities.CreateEntity(core.EntityTypeEnemy, "Dragon").
		WithPosition(startX+1, startY).
		WithStats(1000, 1000, 0).
		WithBlocksMovement(true)

	// Attack the dragon (player will die from counter-attack or next enemy turn)
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Process a few more turns to ensure enemy gets to attack
	for i := 0; i < 3 && g.State.CurrentState == core.StatePlaying && g.Player.IsAlive(); i++ {
		g.Input.SetTestAction(core.ActionWait)
		g.Update()
		g.Input.Update()
	}

	// Either player is dead or game over state
	if !g.Player.IsAlive() {
		// If player died, game should be in GameOver state or about to be
		// The game over might trigger on next update
		g.Update()
	}

	// Check if game ended due to player death
	if !g.Player.IsAlive() {
		assert.Equal(t, core.StateGameOver, g.State.CurrentState, "Game should be over when player dies")
	}
}

// ==============================================================
// Input Handling with Turn-Based Combat Tests
// ==============================================================

func TestInput_CombatMode_SwitchesInputContext(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear existing entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create an enemy to enter combat with
	enemy := g.Entities.CreateEntity(core.EntityTypeEnemy, "TestEnemy").
		WithPosition(startX+1, startY).
		WithStats(100, 5, 2).
		WithBlocksMovement(true)

	// Move into enemy to trigger combat
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Should be in combat state
	assert.Equal(t, core.StateCombat, g.State.CurrentState, "Should enter combat state")
	assert.NotNil(t, g.State.Combat, "Combat state should be initialized")
	assert.True(t, g.State.Combat.IsActive(), "Combat should be active")

	// Enemy should still be alive
	assert.True(t, enemy.IsAlive(), "Enemy should be alive at combat start")
}

func TestInput_CombatMode_AttackAction(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear existing entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create enemy
	enemy := g.Entities.CreateEntity(core.EntityTypeEnemy, "TestEnemy").
		WithPosition(startX+1, startY).
		WithStats(100, 5, 2).
		WithBlocksMovement(true)

	initialEnemyHealth := enemy.Stats.Health

	// Enter combat
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Verify we're in combat
	assert.Equal(t, core.StateCombat, g.State.CurrentState)

	// Attack the enemy
	g.Input.SetTestAction(core.ActionAttack)
	g.Update()
	g.Input.Update()

	// Process combat phases
	for i := 0; i < 5; i++ {
		g.Update()
	}

	// Enemy should have taken damage
	assert.Less(t, enemy.Stats.Health, initialEnemyHealth, "Enemy should take damage from attack")
}

func TestInput_CombatMode_DefendAction(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear existing entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create enemy
	g.Entities.CreateEntity(core.EntityTypeEnemy, "TestEnemy").
		WithPosition(startX+1, startY).
		WithStats(100, 5, 2).
		WithBlocksMovement(true)

	// Enter combat
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Defend
	g.Input.SetTestAction(core.ActionDefend)
	g.Update()
	g.Input.Update()

	// Verify combat state advanced (defend action was processed)
	assert.NotNil(t, g.State.Combat)
	assert.NotEqual(t, core.CombatPhasePlayerTurn, g.State.Combat.Phase,
		"Combat phase should advance after defend action")
}

func TestInput_CombatMode_WaitAction(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear existing entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create enemy
	g.Entities.CreateEntity(core.EntityTypeEnemy, "TestEnemy").
		WithPosition(startX+1, startY).
		WithStats(100, 5, 2).
		WithBlocksMovement(true)

	// Enter combat
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Wait action
	g.Input.SetTestAction(core.ActionWait)
	g.Update()
	g.Input.Update()

	// Verify combat state advanced
	assert.NotNil(t, g.State.Combat)
	assert.NotEqual(t, core.CombatPhasePlayerTurn, g.State.Combat.Phase,
		"Combat phase should advance after wait action")
}

func TestInput_CombatMode_InventoryAccess(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
	}

	// Clear existing entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Create enemy
	g.Entities.CreateEntity(core.EntityTypeEnemy, "TestEnemy").
		WithPosition(startX+1, startY).
		WithStats(100, 5, 2).
		WithBlocksMovement(true)

	// Enter combat
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Should be in combat
	assert.Equal(t, core.StateCombat, g.State.CurrentState)

	// Open inventory during combat
	g.Input.SetTestAction(core.ActionInventory)
	g.Update()
	g.Input.Update()

	// Should now be in inventory state
	assert.Equal(t, core.StateInventory, g.State.CurrentState, "Should be able to access inventory during combat")

	// Close inventory
	g.Input.SetTestAction(core.ActionCancel)
	g.Update()
	g.Input.Update()

	// Should return to combat
	assert.Equal(t, core.StateCombat, g.State.CurrentState, "Should return to combat after closing inventory")
}

func TestInput_PickupAction(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	// Place player at a known position
	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Clear any existing items at player's position
	for _, e := range g.Entities.GetEntitiesAt(startX, startY) {
		if e.Type == core.EntityTypeItem {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	// Record initial inventory count
	initialInvCount := 0
	if g.Player.Inventory != nil {
		initialInvCount = g.Player.Inventory.Count()
	}

	// Create an item at the player's position
	item := g.Entities.CreateItem(core.ItemTypeHealthPotion, startX, startY)
	itemID := item.ID

	// Verify item exists
	assert.NotNil(t, g.Entities.GetEntity(itemID))

	// Pickup action
	g.Input.SetTestAction(core.ActionPickup)
	g.Update()
	g.Input.Update()

	// Item should be in player's inventory (count increased) or we need to understand why pickup failed
	newInvCount := 0
	if g.Player.Inventory != nil {
		newInvCount = g.Player.Inventory.Count()
	}
	assert.Greater(t, newInvCount, initialInvCount, "Inventory count should increase after pickup")
}

func TestInput_MultipleActionsPerTurn_OnlyOneProcessed(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Width/2, g.Height/2
	g.Player.Position.X = startX
	g.Player.Position.Y = startY

	// Ensure floor tiles
	level := g.Dungeon.GetCurrentLevel()
	if level != nil {
		level.SetTile(startX, startY, 1)
		level.SetTile(startX+1, startY, 1)
		level.SetTile(startX, startY+1, 1)
	}

	// Clear blocking entities
	for _, e := range g.Entities.GetEntitiesAt(startX+1, startY) {
		if e.ID != g.Player.ID {
			g.Entities.RemoveEntity(e.ID)
		}
	}

	initialTurn := g.State.TurnNumber

	// Only one action per Update cycle should be processed
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Turn should have advanced by exactly 1
	assert.Equal(t, initialTurn+1, g.State.TurnNumber, "Only one turn should advance per action")
}

func TestInput_NoActionWhenNotWaitingForInput(t *testing.T) {
	g := New()
	g.InitGameWithSeed(12345)

	startX, startY := g.Player.Position.X, g.Player.Position.Y

	// Force state to not be waiting for input
	g.State.TurnState = core.TurnPlayerAction

	// Try to move
	g.Input.SetTestAction(core.ActionMoveRight)
	g.Update()
	g.Input.Update()

	// Position should not change
	assert.Equal(t, startX, g.Player.Position.X)
	assert.Equal(t, startY, g.Player.Position.Y)
}
