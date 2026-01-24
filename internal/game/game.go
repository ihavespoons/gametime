package game

import (
	"image/color"
	"math/rand"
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
	// Reset entity manager for new game
	g.Entities = core.NewEntityManager()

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
		WithBlocksMovement(true).
		WithExperience().
		WithInventory(20)

	// Spawn enemies on the first level
	g.spawnEnemiesForCurrentLevel(seed)

	g.State.StartGame()
}

// spawnEnemiesForCurrentLevel spawns enemies on the current dungeon level.
func (g *Game) spawnEnemiesForCurrentLevel(seed int64) {
	level := g.Dungeon.GetCurrentLevel()
	if level == nil {
		return
	}

	// Convert dungeon rooms to positions
	var roomCenters []core.Position
	for _, room := range level.Rooms {
		center := room.Center()
		roomCenters = append(roomCenters, core.Position{X: center.X, Y: center.Y})
	}

	playerX, playerY := g.Width/2, g.Height/2
	if g.Player != nil && g.Player.Position != nil {
		playerX = g.Player.Position.X
		playerY = g.Player.Position.Y
	}

	// Create RNG with seed based on level depth
	rng := rand.New(rand.NewSource(seed + int64(level.Depth*1000)))

	g.Entities.SpawnEnemiesForLevel(roomCenters, level.Depth, playerX, playerY, rng)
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

	switch {
	case core.IsMovementAction(action):
		g.handleMovement(action)
	case action == core.ActionPickup:
		g.handlePickup()
	case action == core.ActionWait:
		g.handleWait()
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
		// Handle combat with enemy
		if blocker.Type == core.EntityTypeEnemy && blocker.Stats != nil {
			g.handleCombat(g.Player, blocker)
			return
		}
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

// handleCombat processes combat between attacker and defender
func (g *Game) handleCombat(attacker, defender *core.Entity) {
	result := core.Attack(attacker, defender)
	g.State.AddMessage(result.Message)

	if result.DefenderDied {
		// Award experience if player killed the enemy
		if attacker.ID == g.Player.ID {
			xp := core.ExperienceForKill(defender)
			leveledUp, newLevel := g.Player.GainExperience(xp)
			g.State.AddMessage("Gained " + core.Itoa(xp) + " experience!")
			if leveledUp {
				g.State.AddMessage("Level up! You are now level " + core.Itoa(newLevel) + "!")
			}
		}

		// Remove dead entity
		g.Entities.RemoveEntity(defender.ID)
	}

	// Combat takes a turn
	g.ProcessTurn()

	// Check if player died
	if !g.Player.IsAlive() {
		g.State.GameOver()
	}
}

// handlePickup attempts to pick up an item at the player's position
func (g *Game) handlePickup() {
	if g.Player == nil || g.Player.Position == nil {
		return
	}

	// Find items at player's position
	entitiesAtPos := g.Entities.GetEntitiesAt(g.Player.Position.X, g.Player.Position.Y)
	for _, entity := range entitiesAtPos {
		if entity.Type == core.EntityTypeItem && entity.ID != g.Player.ID {
			if g.Player.PickupItem(entity) {
				// Remove from world (position no longer matters since it's in inventory)
				entity.Position = nil
				g.State.AddMessage("Picked up " + entity.Name)
				g.ProcessTurn()
				return
			}
			g.State.AddMessage("Inventory is full!")
			return
		}
	}
	g.State.AddMessage("Nothing to pick up here.")
}

// handleWait skips the player's turn
func (g *Game) handleWait() {
	g.State.AddMessage("You wait...")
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
	previousDepth := level.Depth

	switch tile {
	case dungeon.TileStairsDown:
		if g.Dungeon.GoDown() {
			g.State.AddMessage("You descend deeper into the dungeon...")
			newLevel := g.Dungeon.GetCurrentLevel()
			if newLevel != nil && newLevel.StairsUp != nil {
				g.Player.Position.X = newLevel.StairsUp.X
				g.Player.Position.Y = newLevel.StairsUp.Y
			}
			// Spawn enemies if entering a new level for the first time
			g.onLevelChange(previousDepth, newLevel.Depth)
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

// onLevelChange handles cleanup and spawning when changing levels.
func (g *Game) onLevelChange(fromDepth, toDepth int) {
	// Remove all enemies from the previous level
	enemies := g.Entities.GetEntitiesByType(core.EntityTypeEnemy)
	for _, enemy := range enemies {
		g.Entities.RemoveEntity(enemy.ID)
	}

	// Spawn enemies for the new level
	// Use a consistent seed based on level depth for reproducibility
	seed := time.Now().UnixNano() + int64(toDepth*1000)
	g.spawnEnemiesForCurrentLevel(seed)
}

// ProcessTurn advances the turn state and processes enemy actions.
func (g *Game) ProcessTurn() {
	g.State.AdvanceTurn() // PlayerInput -> PlayerAction
	g.State.AdvanceTurn() // PlayerAction -> EnemyAction

	// Process all enemy actions
	g.processEnemyTurns()

	g.State.AdvanceTurn() // EnemyAction -> PlayerInput (increments turn number)
}

// processEnemyTurns handles AI actions for all enemies.
func (g *Game) processEnemyTurns() {
	if g.Player == nil || !g.Player.IsAlive() {
		return
	}

	enemies := g.Entities.GetEntitiesByType(core.EntityTypeEnemy)
	for _, enemy := range enemies {
		if enemy == nil || !enemy.IsAlive() || enemy.AI == nil {
			continue
		}

		// Decide what action to take
		action := core.DecideAction(enemy, g.Player, g.canEnemyMoveTo)

		switch action.Type {
		case core.AIActionMove:
			g.moveEnemy(enemy, action.TargetX, action.TargetY)
		case core.AIActionAttack:
			g.enemyAttack(enemy, action.Target)
		}

		// Check if player died
		if !g.Player.IsAlive() {
			g.State.GameOver()
			return
		}
	}
}

// canEnemyMoveTo checks if an enemy can move to a position.
func (g *Game) canEnemyMoveTo(x, y int) bool {
	// Check bounds
	if !g.IsInBounds(x, y) {
		return false
	}

	// Check dungeon tile walkability
	if g.Dungeon != nil {
		level := g.Dungeon.GetCurrentLevel()
		if level != nil && !level.IsWalkable(x, y) {
			return false
		}
	}

	// Check for blocking entities (including player and other enemies)
	blocker := g.Entities.GetBlockingEntityAt(x, y)
	return blocker == nil
}

// moveEnemy moves an enemy to a new position.
func (g *Game) moveEnemy(enemy *core.Entity, newX, newY int) {
	if enemy.Position == nil {
		return
	}
	enemy.Position.X = newX
	enemy.Position.Y = newY
}

// enemyAttack handles an enemy attacking the player.
func (g *Game) enemyAttack(attacker, defender *core.Entity) {
	if attacker == nil || defender == nil {
		return
	}

	result := core.Attack(attacker, defender)
	g.State.AddMessage(result.Message)

	if result.DefenderDied && defender.ID == g.Player.ID {
		g.State.GameOver()
	}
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
