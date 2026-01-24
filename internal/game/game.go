package game

import (
	"image/color"
	"time"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/ihavespoons/gametime/internal/dungeon"
	"github.com/ihavespoons/gametime/pkg/config"
	"github.com/ihavespoons/gametime/pkg/util"

	"github.com/hajimehoshi/ebiten/v2"
)

// Game represents the main game state and implements ebiten.Game interface.
type Game struct {
	// Width and Height in tiles
	Width  int
	Height int

	// Core systems
	Entities *core.EntityManager
	State    *core.StateManager
	Input    *InputHandler

	// Dungeon
	Dungeon *dungeon.Dungeon

	// Player reference for quick access
	Player *core.Entity
}

// New creates a new Game instance with default settings.
func New() *Game {
	g := &Game{
		Width:    config.TilesX(),
		Height:   config.TilesY(),
		Entities: core.NewEntityManager(),
		State:    core.NewStateManager(),
		Input:    NewInputHandler(),
	}
	return g
}

// InitGame sets up a new game with player and initial state.
func (g *Game) InitGame() {
	g.InitGameWithSeed(time.Now().UnixNano())
}

// InitGameWithSeed sets up a new game with a specific seed for reproducible dungeons.
func (g *Game) InitGameWithSeed(seed int64) {
	// Generate dungeon
	cfg := dungeon.DefaultConfig()
	cfg.Width = g.Width
	cfg.Height = g.Height
	generator := dungeon.NewBSPGenerator(cfg, seed)
	g.Dungeon = generator.GenerateDungeon()

	// Get spawn point from first level
	level := g.Dungeon.GetCurrentLevel()
	spawn := level.GetSpawnPoint()

	spawnX, spawnY := g.Width/2, g.Height/2
	if spawn != nil {
		spawnX, spawnY = spawn.X, spawn.Y
	}

	g.Player = g.Entities.CreateEntity(core.EntityTypePlayer, "Player").
		WithPosition(spawnX, spawnY).
		WithStats(100, 10, 5).
		WithRenderable('@', 255, 255, 255, 255).
		WithBlocksMovement(true)

	g.State.StartGame()
}

// Update handles game logic updates. Called every tick (60 times per second by default).
func (g *Game) Update() error {
	// Process input and get action
	action := g.Input.GetAction()

	// Handle state-specific logic
	switch g.State.CurrentState {
	case core.StateTitle:
		g.updateTitle(action)
	case core.StatePlaying:
		g.updatePlaying(action)
	case core.StatePaused:
		g.updatePaused(action)
	case core.StateGameOver:
		g.updateGameOver(action)
	case core.StateInventory:
		g.updateInventory(action)
	}

	// Update input handler at end of frame
	g.Input.Update()

	return nil
}

func (g *Game) updateTitle(action core.Action) {
	if action == core.ActionConfirm {
		g.InitGame()
	}
}

func (g *Game) updatePlaying(action core.Action) {
	if action == core.ActionPause {
		g.State.Pause()
		return
	}

	if action == core.ActionInventory {
		g.State.ToggleInventory()
		return
	}

	// Only process player input when waiting for it
	if !g.State.WaitingForInput() {
		return
	}

	if core.IsMovementAction(action) {
		g.handleMovement(action)
	}
}

func (g *Game) updatePaused(action core.Action) {
	if action == core.ActionPause || action == core.ActionCancel {
		g.State.Pause()
	}
}

func (g *Game) updateGameOver(action core.Action) {
	if action == core.ActionConfirm {
		// Reset game
		g.Entities = core.NewEntityManager()
		g.State = core.NewStateManager()
		g.Player = nil
		g.Dungeon = nil
	}
}

func (g *Game) updateInventory(action core.Action) {
	if action == core.ActionInventory || action == core.ActionCancel {
		g.State.ToggleInventory()
	}
}

func (g *Game) handleMovement(action core.Action) {
	if g.Player == nil || g.Player.Position == nil {
		return
	}

	dir := core.GetDirection(action)
	newX := g.Player.Position.X + dir.DeltaX()
	newY := g.Player.Position.Y + dir.DeltaY()

	// Check bounds
	if !g.IsInBounds(newX, newY) {
		return
	}

	// Check dungeon tile walkability
	if g.Dungeon != nil {
		level := g.Dungeon.GetCurrentLevel()
		if level != nil && !level.IsWalkable(newX, newY) {
			return
		}
	}

	// Check for blocking entity
	blocker := g.Entities.GetBlockingEntityAt(newX, newY)
	if blocker != nil && blocker.ID != g.Player.ID {
		// Could trigger combat here in the future
		g.State.AddMessage("Blocked by " + blocker.Name)
		return
	}

	// Move player
	g.Player.Position.X = newX
	g.Player.Position.Y = newY

	// Check for stairs interaction
	g.checkStairs()

	// Advance turn after successful move
	g.ProcessTurn()
}

// checkStairs checks if the player is on stairs and handles level transitions
func (g *Game) checkStairs() {
	if g.Dungeon == nil || g.Player == nil || g.Player.Position == nil {
		return
	}

	level := g.Dungeon.GetCurrentLevel()
	if level == nil {
		return
	}

	tile := level.GetTile(g.Player.Position.X, g.Player.Position.Y)

	switch tile {
	case dungeon.TileStairsDown:
		if g.Dungeon.GoDown() {
			g.State.AddMessage("You descend deeper into the dungeon...")
			newLevel := g.Dungeon.GetCurrentLevel()
			if newLevel != nil && newLevel.StairsUp != nil {
				g.Player.Position.X = newLevel.StairsUp.X
				g.Player.Position.Y = newLevel.StairsUp.Y
			}
		}
	case dungeon.TileStairsUp:
		if g.Dungeon.GoUp() {
			g.State.AddMessage("You ascend to the level above...")
			newLevel := g.Dungeon.GetCurrentLevel()
			if newLevel != nil && newLevel.StairsDown != nil {
				g.Player.Position.X = newLevel.StairsDown.X
				g.Player.Position.Y = newLevel.StairsDown.Y
			}
		}
	}
}

// ProcessTurn advances the turn state and processes enemy actions.
func (g *Game) ProcessTurn() {
	g.State.AdvanceTurn() // PlayerInput -> PlayerAction
	g.State.AdvanceTurn() // PlayerAction -> EnemyAction
	g.State.AdvanceTurn() // EnemyAction -> PlayerInput (increments turn number)
}

// IsInBounds checks if a position is within the game map.
func (g *Game) IsInBounds(x, y int) bool {
	return x >= 0 && x < g.Width && y >= 0 && y < g.Height
}

// GetDistance returns the Manhattan distance between two positions.
func (g *Game) GetDistance(x1, y1, x2, y2 int) int {
	return util.ManhattanDistance(x1, y1, x2, y2)
}

// GetCurrentLevel returns the current dungeon level, or nil if no dungeon exists.
func (g *Game) GetCurrentLevel() *dungeon.Level {
	if g.Dungeon == nil {
		return nil
	}
	return g.Dungeon.GetCurrentLevel()
}

// GetCurrentDepth returns the current dungeon depth (0-indexed).
func (g *Game) GetCurrentDepth() int {
	if g.Dungeon == nil {
		return 0
	}
	return g.Dungeon.CurrentLevel
}

// Draw renders the game screen. Called every frame.
func (g *Game) Draw(screen *ebiten.Image) {
	// Background color based on state
	var bgColor color.RGBA
	switch g.State.CurrentState {
	case core.StateTitle:
		bgColor = color.RGBA{R: 30, G: 30, B: 50, A: 255}
	case core.StatePlaying:
		bgColor = color.RGBA{R: 20, G: 20, B: 30, A: 255}
	case core.StatePaused:
		bgColor = color.RGBA{R: 40, G: 40, B: 60, A: 255}
	case core.StateGameOver:
		bgColor = color.RGBA{R: 50, G: 20, B: 20, A: 255}
	case core.StateInventory:
		bgColor = color.RGBA{R: 30, G: 40, B: 30, A: 255}
	default:
		bgColor = color.RGBA{R: 20, G: 20, B: 30, A: 255}
	}
	screen.Fill(bgColor)
}

// Layout returns the game's logical screen dimensions.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return config.ScreenWidth, config.ScreenHeight
}
