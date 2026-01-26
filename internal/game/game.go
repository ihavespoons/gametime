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
	Entities    *core.EntityManager
	State       *core.StateManager
	Input       *InputHandler
	Renderer    *Renderer
	InventoryUI *InventoryUI
	Assets      *AssetManager
	Audio       *AudioManager
	Effects     *EffectsManager

	// UI components
	HUD        *HUD
	Menu       *MenuUI
	CombatUI   *CombatUI
	MainMenu   *MainMenuUI
	SettingsUI *SettingsUI

	// Dungeon
	Dungeon *dungeon.Dungeon

	// Player reference for quick access
	Player *core.Entity

	// Track if a game is in progress (for Continue option in main menu)
	GameInProgress bool
}

// New creates a new Game instance with default settings.
func New() *Game {
	g := &Game{
		Width:          config.TilesX(),
		Height:         config.TilesY(),
		Entities:       core.NewEntityManager(),
		State:          core.NewStateManager(),
		Input:          NewInputHandler(),
		Renderer:       NewRenderer(),
		InventoryUI:    NewInventoryUI(),
		Assets:         NewAssetManager(DefaultAssetPath()),
		Audio:          NewAudioManager(DefaultAudioPath()),
		Effects:        NewEffectsManager(),
		HUD:            NewHUD(),
		Menu:           NewMenuUI(),
		CombatUI:       NewCombatUI(),
		MainMenu:       NewMainMenuUI(),
		SettingsUI:     NewSettingsUI(),
		GameInProgress: false,
	}

	// Load default assets and transfer to renderer
	g.Assets.LoadDefaultAssets()
	g.Assets.TransferToRenderer(g.Renderer)

	// Load default sounds
	g.Audio.LoadDefaultSounds()

	// Load default music and ambient sounds
	g.Audio.LoadDefaultMusic()
	g.Audio.LoadDefaultAmbient()

	// Sync audio settings
	g.Audio.SetSoundVolume(g.SettingsUI.Settings.SoundVolume)
	g.Audio.SetMusicVolume(g.SettingsUI.Settings.MusicVolume)

	// Start title music
	g.Audio.PlayMusic(MusicTitle)

	return g
}

// NewWithAssetPath creates a new Game instance with a custom asset path.
func NewWithAssetPath(assetPath string) *Game {
	g := &Game{
		Width:          config.TilesX(),
		Height:         config.TilesY(),
		Entities:       core.NewEntityManager(),
		State:          core.NewStateManager(),
		Input:          NewInputHandler(),
		Renderer:       NewRenderer(),
		InventoryUI:    NewInventoryUI(),
		Assets:         NewAssetManager(assetPath),
		Audio:          NewAudioManager(DefaultAudioPath()),
		Effects:        NewEffectsManager(),
		HUD:            NewHUD(),
		Menu:           NewMenuUI(),
		CombatUI:       NewCombatUI(),
		MainMenu:       NewMainMenuUI(),
		SettingsUI:     NewSettingsUI(),
		GameInProgress: false,
	}

	// Load default assets and transfer to renderer
	g.Assets.LoadDefaultAssets()
	g.Assets.TransferToRenderer(g.Renderer)

	// Load default sounds
	g.Audio.LoadDefaultSounds()

	// Load default music and ambient sounds
	g.Audio.LoadDefaultMusic()
	g.Audio.LoadDefaultAmbient()

	// Sync audio settings
	g.Audio.SetSoundVolume(g.SettingsUI.Settings.SoundVolume)
	g.Audio.SetMusicVolume(g.SettingsUI.Settings.MusicVolume)

	// Start title music
	g.Audio.PlayMusic(MusicTitle)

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
		WithSprite("player", 0, 0, core.RPGSpriteWidth, core.RPGSpriteHeight).
		WithAnimation(4, 8.0). // 4 frames at 8 FPS
		WithBlocksMovement(true).
		WithExperience().
		WithInventory(20).
		WithEquipment()

	// Spawn enemies and items on the first level
	g.spawnEnemiesForCurrentLevel(seed)
	g.spawnItemsForCurrentLevel(seed)

	// Compute initial field of view
	g.UpdateFOV()

	g.State.StartGame()
}

// spawnEnemiesForCurrentLevel spawns enemies on the current dungeon level.
func (g *Game) spawnEnemiesForCurrentLevel(seed int64) {
	level := g.Dungeon.GetCurrentLevel()
	if level == nil {
		return
	}

	// Convert dungeon rooms to RoomBounds for better placement
	var roomBounds []core.RoomBounds
	for _, room := range level.Rooms {
		roomBounds = append(roomBounds, core.RoomBounds{
			X:      room.X,
			Y:      room.Y,
			Width:  room.Width,
			Height: room.Height,
		})
	}

	playerX, playerY := g.Width/2, g.Height/2
	if g.Player != nil && g.Player.Position != nil {
		playerX = g.Player.Position.X
		playerY = g.Player.Position.Y
	}

	// Create RNG with seed based on level depth
	rng := rand.New(rand.NewSource(seed + int64(level.Depth*1000)))

	// Use room-aware spawning with walkability validation
	isWalkable := func(x, y int) bool {
		return level.IsWalkable(x, y)
	}

	g.Entities.SpawnEnemiesForLevelWithRooms(roomBounds, level.Depth, playerX, playerY, rng, isWalkable)
}

// spawnItemsForCurrentLevel spawns items on the current dungeon level.
func (g *Game) spawnItemsForCurrentLevel(seed int64) {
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

	// Create RNG with seed based on level depth (different offset from enemies)
	rng := rand.New(rand.NewSource(seed + int64(level.Depth*1000) + 500))

	g.Entities.SpawnItemsForLevel(roomCenters, level.Depth, playerX, playerY, rng)
}

// Update handles game logic updates. Called every tick (60 times per second by default).
func (g *Game) Update() error {
	// Update visual effects
	g.Effects.Update()

	// Process input - use combat-specific input when in combat
	var action core.Action
	if g.State.CurrentState == core.StateCombat {
		action = g.Input.GetCombatAction()
	} else {
		action = g.Input.GetAction()
	}

	// Handle state-specific logic
	switch g.State.CurrentState {
	case core.StateTitle:
		g.updateTitle(action)
	case core.StateMainMenu:
		g.updateMainMenu(action)
	case core.StatePlaying:
		g.updatePlaying(action)
	case core.StatePaused:
		g.updatePaused(action)
	case core.StateSettings:
		g.updateSettings(action)
	case core.StateGameOver:
		g.updateGameOver(action)
	case core.StateInventory:
		g.updateInventory(action)
	case core.StateCombat:
		g.updateCombat(action)
	}

	// Update input handler at end of frame
	g.Input.Update()

	return nil
}

func (g *Game) updateTitle(action core.Action) {
	if action == core.ActionConfirm {
		g.Audio.PlaySound(SoundMenuConfirm)
		g.State.OpenMainMenu()
		g.updateMusicForState()
	}
}

func (g *Game) updateMainMenu(action core.Action) {
	// Handle navigation
	if action == core.ActionMoveUp {
		g.Audio.PlaySound(SoundMenuSelect)
		g.MainMenu.MoveSelection(-1)
		return
	}
	if action == core.ActionMoveDown {
		g.Audio.PlaySound(SoundMenuSelect)
		g.MainMenu.MoveSelection(1)
		return
	}

	// Handle cancel - return to title
	if action == core.ActionCancel {
		g.Audio.PlaySound(SoundMenuCancel)
		g.State.ReturnToTitle()
		g.updateMusicForState()
		return
	}

	// Handle selection
	if action == core.ActionConfirm {
		if !g.MainMenu.IsOptionActive() {
			return
		}

		switch g.MainMenu.GetSelectedOption() {
		case MainMenuNewGame:
			g.Audio.PlaySound(SoundGameStart)
			g.InitGame()
			g.GameInProgress = true
			g.MainMenu.SetHasSaveGame(true)
			g.updateMusicForState()
		case MainMenuContinue:
			// Resume the existing game
			if g.GameInProgress && g.Player != nil {
				g.Audio.PlaySound(SoundMenuConfirm)
				g.State.SetState(core.StatePlaying)
				g.updateMusicForState()
			}
		case MainMenuSettings:
			g.Audio.PlaySound(SoundMenuConfirm)
			g.State.OpenSettings()
		case MainMenuQuit:
			g.Audio.PlaySound(SoundMenuCancel)
			// Return to title screen
			g.State.ReturnToTitle()
			g.updateMusicForState()
		}
	}
}

func (g *Game) updateSettings(action core.Action) {
	// Handle navigation
	if action == core.ActionMoveUp {
		g.Audio.PlaySound(SoundMenuSelect)
		g.SettingsUI.MoveSelection(-1)
		return
	}
	if action == core.ActionMoveDown {
		g.Audio.PlaySound(SoundMenuSelect)
		g.SettingsUI.MoveSelection(1)
		return
	}

	// Handle value adjustment
	if action == core.ActionMoveLeft {
		g.SettingsUI.AdjustValue(-1)
		g.syncAudioSettings()
		g.Audio.PlaySound(SoundMenuSelect)
		return
	}
	if action == core.ActionMoveRight {
		g.SettingsUI.AdjustValue(1)
		g.syncAudioSettings()
		g.Audio.PlaySound(SoundMenuSelect)
		return
	}

	// Handle cancel or back button
	if action == core.ActionCancel || (action == core.ActionConfirm && g.SettingsUI.IsBackSelected()) {
		g.Audio.PlaySound(SoundMenuCancel)
		g.State.CloseSettings()
		return
	}

	// Handle confirm for toggle options
	if action == core.ActionConfirm {
		if g.SettingsUI.GetSelectedOption() == SettingsShowFPS {
			g.Audio.PlaySound(SoundMenuConfirm)
			g.SettingsUI.AdjustValue(1) // Toggle
		}
	}
}

// syncAudioSettings syncs the settings UI volume values to the audio manager.
func (g *Game) syncAudioSettings() {
	g.Audio.SetSoundVolume(g.SettingsUI.Settings.SoundVolume)
	g.Audio.SetMusicVolume(g.SettingsUI.Settings.MusicVolume)
}

// updateMusicForState updates the background music based on the current game state.
func (g *Game) updateMusicForState() {
	switch g.State.CurrentState {
	case core.StateTitle:
		g.Audio.PlayMusic(MusicTitle)
		g.Audio.StopAmbient()
	case core.StateMainMenu:
		g.Audio.PlayMusic(MusicMainMenu)
		g.Audio.StopAmbient()
	case core.StatePlaying:
		g.Audio.PlayMusic(MusicExploration)
		g.Audio.PlayAmbient(AmbientDungeon)
	case core.StateCombat:
		g.Audio.PlayMusic(MusicCombat)
		g.Audio.StopAmbient()
	case core.StateGameOver:
		g.Audio.PlayMusic(MusicDefeat)
		g.Audio.StopAmbient()
	case core.StatePaused:
		// Keep current music but at lower volume could be an option
		// For now, we continue current music
	case core.StateInventory:
		// Keep current music playing while in inventory
	case core.StateSettings:
		// Keep current music playing while in settings
	}
}

func (g *Game) updatePlaying(action core.Action) {
	if action == core.ActionPause {
		g.Audio.PlaySound(SoundPause)
		g.State.Pause()
		// Music continues playing while paused
		return
	}

	if action == core.ActionInventory {
		g.Audio.PlaySound(SoundMenuConfirm)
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
	case action == core.ActionUseItem:
		g.handleUseItem()
	case action == core.ActionDropItem:
		g.handleDropItem()
	case action == core.ActionEquipItem:
		g.handleEquipItem()
	case action == core.ActionWait:
		g.handleWait()
	case action == core.ActionUseStairsUp:
		g.handleUseStairsUp()
	case action == core.ActionUseStairsDown:
		g.handleUseStairsDown()
	}
}

func (g *Game) updatePaused(action core.Action) {
	// Handle navigation
	if action == core.ActionMoveUp {
		g.Audio.PlaySound(SoundMenuSelect)
		g.Menu.MovePauseSelection(-1)
		return
	}
	if action == core.ActionMoveDown {
		g.Audio.PlaySound(SoundMenuSelect)
		g.Menu.MovePauseSelection(1)
		return
	}

	// Handle quick resume with P
	if action == core.ActionPause {
		g.Audio.PlaySound(SoundUnpause)
		g.State.Pause()
		g.Menu.ResetPauseSelection()
		g.updateMusicForState()
		return
	}

	// Handle cancel - resume game
	if action == core.ActionCancel {
		g.Audio.PlaySound(SoundUnpause)
		g.State.Pause()
		g.Menu.ResetPauseSelection()
		g.updateMusicForState()
		return
	}

	// Handle selection
	if action == core.ActionConfirm {
		switch g.Menu.GetPauseSelectedOption() {
		case PauseMenuResume:
			g.Audio.PlaySound(SoundUnpause)
			g.State.Pause()
			g.Menu.ResetPauseSelection()
			g.updateMusicForState()
		case PauseMenuSettings:
			g.Audio.PlaySound(SoundMenuConfirm)
			g.State.OpenSettings()
		case PauseMenuMainMenu:
			g.Audio.PlaySound(SoundMenuConfirm)
			// Return to main menu, keeping game state for continue
			g.State.ReturnToMainMenu()
			g.Menu.ResetPauseSelection()
			g.updateMusicForState()
		}
	}
}

func (g *Game) updateGameOver(action core.Action) {
	if action == core.ActionConfirm {
		g.Audio.PlaySound(SoundMenuConfirm)
		// Reset game and go to main menu
		g.Entities = core.NewEntityManager()
		g.State = core.NewStateManager()
		g.Player = nil
		g.Dungeon = nil
		g.GameInProgress = false
		g.MainMenu.SetHasSaveGame(false)
		g.MainMenu.ResetSelection()
		g.State.OpenMainMenu()
		g.updateMusicForState()
	}
}

func (g *Game) updateInventory(action core.Action) {
	// Use inventory-specific action handling only if no action was provided
	if action == core.ActionNone {
		action = g.Input.GetInventoryAction()
	}

	// Handle mouse input for inventory
	g.handleInventoryMouse()

	if action == core.ActionInventory || action == core.ActionCancel {
		g.Audio.PlaySound(SoundMenuCancel)
		g.State.ToggleInventory()
		g.InventoryUI.ResetSelection()
		g.InventoryUI.CancelDrag()
		return
	}

	// Handle mode switching with Tab
	if action == core.ActionSwitchMode {
		g.InventoryUI.ToggleMode()
		return
	}

	// Handle navigation based on current mode
	if core.IsMovementAction(action) {
		dir := core.GetDirection(action)
		if g.InventoryUI.IsEquipmentMode() {
			g.InventoryUI.MoveEquipmentSelection(dir)
		} else {
			itemCount := 0
			if g.Player != nil && g.Player.Inventory != nil {
				itemCount = g.Player.Inventory.Count()
			}
			g.InventoryUI.MoveSelection(dir, itemCount)
		}
		return
	}

	// Handle actions based on mode
	if g.InventoryUI.IsEquipmentMode() {
		// Equipment mode actions
		switch action {
		case core.ActionUnequipItem:
			g.handleUnequipSelectedItem()
		}
	} else {
		// Inventory mode actions
		switch action {
		case core.ActionUseItem:
			g.handleUseSelectedItem()
		case core.ActionDropItem:
			g.handleDropSelectedItem()
		case core.ActionEquipItem:
			g.handleEquipSelectedItem()
		}
	}
}

// updateCombat handles combat state updates.
func (g *Game) updateCombat(action core.Action) {
	combat := g.State.Combat
	if combat == nil || !combat.IsActive() {
		g.State.ExitCombat()
		g.updateMusicForState()
		return
	}

	// Handle combat end conditions
	if combat.CheckCombatEnd(g.Player) {
		switch combat.Phase {
		case core.CombatPhaseVictory:
			g.handleCombatVictory()
		case core.CombatPhaseDefeat:
			g.Audio.PlaySound(SoundDefeat)
			g.State.HandleCombatDefeat()
			g.updateMusicForState()
		case core.CombatPhaseFlee:
			g.State.HandleCombatFlee()
			g.updateMusicForState()
		}
		return
	}

	// Handle inventory access during combat
	if action == core.ActionInventory {
		g.State.ToggleInventory()
		return
	}

	// Process based on current combat phase
	switch combat.Phase {
	case core.CombatPhasePlayerTurn:
		g.handleCombatPlayerTurn(action)
	case core.CombatPhaseEnemyTurn:
		g.processCombatEnemyTurn()
	case core.CombatPhaseExecution:
		g.processCombatExecution()
	case core.CombatPhaseResolution:
		g.processCombatResolution()
	}
}

// enterCombatWith starts combat with an enemy.
func (g *Game) enterCombatWith(enemy *core.Entity) {
	if g.Player == nil || enemy == nil {
		return
	}

	participants := []*core.Entity{g.Player, enemy}
	if g.State.EnterCombat(participants) {
		g.Audio.PlaySound(SoundCombatStart)
		g.State.AddMessage("Combat with " + enemy.Name + "!")
		g.updateMusicForState()
	}
}

// handleCombatPlayerTurn processes player input during their combat turn.
func (g *Game) handleCombatPlayerTurn(action core.Action) {
	combat := g.State.Combat

	if action == core.ActionNone {
		return
	}

	// Get the first living enemy as default target
	enemies := combat.GetLivingEnemies()
	var target *core.Entity
	if len(enemies) > 0 {
		target = enemies[0]
	}

	switch action {
	case core.ActionAttack:
		if target != nil {
			g.Audio.PlaySound(SoundPlayerAttack)
			combatAction := core.NewCombatAction(core.CombatActionAttack, g.Player).WithTarget(target)
			combat.ActionQueue.Enqueue(combatAction)
			combat.AddMessage(g.Player.Name + " prepares to attack " + target.Name)
			combat.AdvancePhase()
		} else {
			combat.AddMessage("No target to attack!")
		}

	case core.ActionDefend:
		g.Audio.PlaySound(SoundBlock)
		combatAction := core.NewCombatAction(core.CombatActionDefend, g.Player)
		combat.ActionQueue.Enqueue(combatAction)
		combat.AddMessage(g.Player.Name + " takes a defensive stance")
		combat.AdvancePhase()

	case core.ActionUseItem:
		g.handleCombatUseItem()

	case core.ActionFlee:
		g.handleCombatFlee()

	case core.ActionWait:
		combatAction := core.NewCombatAction(core.CombatActionWait, g.Player)
		combat.ActionQueue.Enqueue(combatAction)
		combat.AddMessage(g.Player.Name + " waits")
		combat.AdvancePhase()
	}
}

// handleCombatUseItem uses an item during combat.
func (g *Game) handleCombatUseItem() {
	combat := g.State.Combat

	if g.Player == nil || g.Player.Inventory == nil {
		return
	}

	// Find first consumable item
	for _, item := range g.Player.Inventory.Items {
		if item != nil && item.Consumable != nil {
			combatAction := core.NewCombatAction(core.CombatActionUseItem, g.Player).WithItem(item)
			combat.ActionQueue.Enqueue(combatAction)
			combat.AddMessage(g.Player.Name + " prepares to use " + item.Name)
			combat.AdvancePhase()
			return
		}
	}
	combat.AddMessage("No usable items!")
}

// handleCombatFlee attempts to flee from combat.
func (g *Game) handleCombatFlee() {
	combat := g.State.Combat

	enemies := combat.GetLivingEnemies()
	fleeChance := core.CalculateFleeChance(g.Player, enemies)

	// Simple random check using turn number as pseudo-random seed
	randomValue := (g.State.TurnNumber * 17) % 100
	if randomValue < fleeChance {
		g.Audio.PlaySound(SoundFlee)
		combat.Phase = core.CombatPhaseFlee
		combat.AddMessage("You successfully flee!")
	} else {
		g.Audio.PlaySound(SoundMiss)
		combat.AddMessage("Failed to flee!")
		// Fleeing takes a turn even on failure
		combatAction := core.NewCombatAction(core.CombatActionWait, g.Player)
		combat.ActionQueue.Enqueue(combatAction)
		combat.AdvancePhase()
	}
}

// processCombatEnemyTurn handles enemy AI during combat.
func (g *Game) processCombatEnemyTurn() {
	combat := g.State.Combat
	currentActor := combat.GetCurrentActor()

	if currentActor == nil || currentActor.Type != core.EntityTypeEnemy {
		combat.AdvancePhase()
		return
	}

	if !currentActor.IsAlive() {
		combat.TurnOrder.AdvanceToNext()
		return
	}

	// Enemy AI decides action
	var action *core.CombatAction

	// Check if player is in attack range (adjacent)
	if g.isAdjacent(currentActor, g.Player) {
		g.Audio.PlaySound(SoundEnemyAttack)
		action = core.NewCombatAction(core.CombatActionAttack, currentActor).WithTarget(g.Player)
		combat.AddMessage(currentActor.Name + " attacks!")
	} else {
		// Not adjacent - either wait or move toward player
		action = core.NewCombatAction(core.CombatActionWait, currentActor)
		combat.AddMessage(currentActor.Name + " prepares for battle")
	}

	combat.ActionQueue.Enqueue(action)
	combat.AdvancePhase()
}

// processCombatExecution executes queued combat actions.
func (g *Game) processCombatExecution() {
	combat := g.State.Combat

	for !combat.ActionQueue.IsEmpty() {
		action := combat.ActionQueue.Dequeue()
		if action == nil {
			continue
		}

		result := core.ExecuteCombatAction(action, combat)

		// Play appropriate sound and trigger visual effects based on result
		if result.Damage > 0 {
			if result.WasCritical {
				g.Audio.PlaySound(SoundCriticalHit)
				g.Effects.TriggerScreenShake(20, 1.5) // Strong shake for critical hits
			} else if result.Defender != nil && result.Defender.Type == core.EntityTypeEnemy {
				g.Audio.PlaySound(SoundEnemyHit)
				g.Effects.TriggerScreenShake(8, 0.5) // Light shake for hitting enemies
			} else {
				g.Audio.PlaySound(SoundPlayerHit)
				g.Effects.TriggerScreenShake(12, 0.8) // Medium shake for player getting hit
			}

			// Add damage number
			if result.Defender != nil && result.Defender.Position != nil {
				clr := color.RGBA{R: 255, G: 50, B: 50, A: 255} // Red for damage
				if result.WasCritical {
					clr = color.RGBA{R: 255, G: 200, B: 0, A: 255} // Gold for critical
				}
				g.Effects.AddDamageNumber(result.Damage, result.Defender.Position.X, result.Defender.Position.Y, clr)
			}
		} else if result.WasBlocked {
			g.Audio.PlaySound(SoundBlock)
		} else if result.WasDodged {
			g.Audio.PlaySound(SoundMiss)
		}

		// Add result message to both combat and main message log
		if result.Message != "" {
			combat.AddMessage(result.Message)
			g.State.AddMessage(result.Message)
		}

		// Handle death
		if result.DefenderDied && result.Defender != nil {
			if result.Defender.Type == core.EntityTypeEnemy {
				// Award XP for killing enemy
				xp := core.ExperienceForKill(result.Defender)
				g.Audio.PlaySound(SoundXPGain)
				leveledUp, newLevel := g.Player.GainExperience(xp)
				g.State.AddMessage("Gained " + core.Itoa(xp) + " XP!")
				combat.AddMessage("Gained " + core.Itoa(xp) + " XP!")
				if leveledUp {
					g.Audio.PlaySound(SoundLevelUp)
					g.State.AddMessage("Level up! Now level " + core.Itoa(newLevel) + "!")
					combat.AddMessage("Level up! Now level " + core.Itoa(newLevel) + "!")
				}

				// Drop loot
				g.dropEnemyLoot(result.Defender)

				// Remove from combat and game
				combat.RemoveCombatant(result.Defender.ID)
				g.Entities.RemoveEntity(result.Defender.ID)
			}
		}
	}

	combat.AdvancePhase()
}

// processCombatResolution resolves end of turn and checks for combat end.
func (g *Game) processCombatResolution() {
	combat := g.State.Combat

	// Clean up dead participants
	combat.TurnOrder.RemoveDeadParticipants()

	// Check for combat end
	if combat.CheckCombatEnd(g.Player) {
		return
	}

	// Advance to next turn
	combat.AdvancePhase()
}

// handleCombatVictory processes victory in combat.
func (g *Game) handleCombatVictory() {
	g.Audio.PlaySound(SoundVictory)
	g.Audio.PlayMusic(MusicVictory) // Play victory music briefly
	g.State.AddMessage("Victory!")
	g.State.HandleCombatVictory()
	g.updateMusicForState() // Switch back to exploration music
	g.ProcessTurn()         // Process a turn for any waiting enemies
}

// isAdjacent checks if two entities are adjacent (Manhattan distance of 1).
func (g *Game) isAdjacent(a, b *core.Entity) bool {
	if a == nil || b == nil || a.Position == nil || b.Position == nil {
		return false
	}
	return core.ManhattanDist(a.Position.X, a.Position.Y, b.Position.X, b.Position.Y) == 1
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
		// Handle combat with enemy - enter turn-based combat
		if blocker.Type == core.EntityTypeEnemy && blocker.Stats != nil {
			g.enterCombatWith(blocker)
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

// handleCombat processes combat between attacker and defender (quick combat for non-turn-based scenarios)
func (g *Game) handleCombat(attacker, defender *core.Entity) {
	result := core.Attack(attacker, defender)
	g.State.AddMessage(result.Message)

	// Play appropriate sound and trigger visual effects
	if result.Damage > 0 {
		if defender.Type == core.EntityTypeEnemy {
			g.Audio.PlaySound(SoundEnemyHit)
			g.Effects.TriggerScreenShake(8, 0.5)
		} else {
			g.Audio.PlaySound(SoundPlayerHit)
			g.Effects.TriggerScreenShake(12, 0.8)
		}

		// Add damage number
		if defender.Position != nil {
			clr := color.RGBA{R: 255, G: 50, B: 50, A: 255}
			g.Effects.AddDamageNumber(result.Damage, defender.Position.X, defender.Position.Y, clr)
		}
	}

	if result.DefenderDied {
		// Award experience if player killed the enemy
		if attacker.ID == g.Player.ID {
			xp := core.ExperienceForKill(defender)
			g.Audio.PlaySound(SoundXPGain)
			leveledUp, newLevel := g.Player.GainExperience(xp)
			g.State.AddMessage("Gained " + core.Itoa(xp) + " experience!")
			if leveledUp {
				g.Audio.PlaySound(SoundLevelUp)
				g.State.AddMessage("Level up! You are now level " + core.Itoa(newLevel) + "!")
			}

			// Drop loot from killed enemy
			if defender.Type == core.EntityTypeEnemy && defender.Position != nil {
				g.dropEnemyLoot(defender)
			}
		}

		// Remove dead entity
		g.Entities.RemoveEntity(defender.ID)
	}

	// Combat takes a turn
	g.ProcessTurn()

	// Check if player died
	if !g.Player.IsAlive() {
		g.Audio.PlaySound(SoundGameOver)
		g.State.GameOver()
		g.updateMusicForState()
	}
}

// handleQuickCombat processes a single attack without entering full turn-based combat.
// Used for quick encounters where full combat flow is not needed.
func (g *Game) handleQuickCombat(attacker, defender *core.Entity) {
	g.handleCombat(attacker, defender)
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
			// Use AddToInventory which handles stacking properly
			itemName := entity.Name
			stackCount := 1
			if entity.Item != nil && entity.Item.Stackable {
				stackCount = entity.Item.StackCount
			}

			if g.Entities.AddToInventory(g.Player.ID, entity.ID) {
				g.Audio.PlaySound(SoundItemPickup)
				if stackCount > 1 {
					g.State.AddMessage("Picked up " + itemName + " (x" + core.Itoa(stackCount) + ")")
				} else {
					g.State.AddMessage("Picked up " + itemName)
				}
				g.ProcessTurn()
				return
			}
			g.Audio.PlaySound(SoundInventoryFull)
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

// handleUseItem uses the first consumable item in inventory.
func (g *Game) handleUseItem() {
	if g.Player == nil || g.Player.Inventory == nil {
		return
	}

	// Find first consumable item
	for _, item := range g.Player.Inventory.Items {
		if item != nil && item.Consumable != nil {
			if g.Player.UseItem(item.ID) {
				g.Audio.PlaySound(SoundPotionUse)
				g.State.AddMessage("You used " + item.Name)
				if g.State.CurrentState == core.StatePlaying {
					g.ProcessTurn()
				}
				return
			}
		}
	}
	g.State.AddMessage("No usable items in inventory.")
}

// handleDropItem drops the first item in inventory.
func (g *Game) handleDropItem() {
	if g.Player == nil || g.Player.Inventory == nil || g.Player.Position == nil {
		return
	}

	if g.Player.Inventory.Count() == 0 {
		g.State.AddMessage("Inventory is empty.")
		return
	}

	// Drop first item
	for _, item := range g.Player.Inventory.Items {
		if item != nil {
			if g.Entities.DropItem(g.Player.ID, item.ID) {
				g.Audio.PlaySound(SoundItemDrop)
				g.State.AddMessage("You dropped " + item.Name)
				if g.State.CurrentState == core.StatePlaying {
					g.ProcessTurn()
				}
				return
			}
		}
	}
}

// handleEquipItem equips the first equippable item in inventory.
func (g *Game) handleEquipItem() {
	if g.Player == nil || g.Player.Inventory == nil || g.Player.Equipment == nil {
		return
	}

	// Find first equippable item
	for _, item := range g.Player.Inventory.Items {
		if item != nil && item.Equippable != nil {
			previousItem, success := g.Player.EquipItem(item.ID)
			if success {
				g.Audio.PlaySound(SoundItemEquip)
				g.State.AddMessage("You equipped " + item.Name)
				if previousItem != nil {
					g.State.AddMessage("(Unequipped " + previousItem.Name + ")")
				}
				if g.State.CurrentState == core.StatePlaying {
					g.ProcessTurn()
				}
				return
			}
		}
	}
	g.State.AddMessage("No equippable items in inventory.")
}

// handleUseSelectedItem uses the currently selected item in inventory UI.
func (g *Game) handleUseSelectedItem() {
	if g.Player == nil || g.Player.Inventory == nil {
		return
	}

	item := g.InventoryUI.GetSelectedItem(g.Player)
	if item == nil {
		g.State.AddMessage("No item selected.")
		return
	}

	if item.Consumable == nil {
		g.State.AddMessage("Cannot use " + item.Name)
		return
	}

	if g.Player.UseItem(item.ID) {
		g.Audio.PlaySound(SoundPotionUse)
		g.State.AddMessage("You used " + item.Name)
		// Adjust selection if item was removed
		if g.InventoryUI.SelectedIndex >= g.Player.Inventory.Count() {
			g.InventoryUI.SelectedIndex = max(0, g.Player.Inventory.Count()-1)
		}
	}
}

// handleDropSelectedItem drops the currently selected item in inventory UI.
func (g *Game) handleDropSelectedItem() {
	if g.Player == nil || g.Player.Inventory == nil || g.Player.Position == nil {
		return
	}

	item := g.InventoryUI.GetSelectedItem(g.Player)
	if item == nil {
		g.State.AddMessage("No item selected.")
		return
	}

	if g.Entities.DropItem(g.Player.ID, item.ID) {
		g.Audio.PlaySound(SoundItemDrop)
		g.State.AddMessage("You dropped " + item.Name)
		// Adjust selection if item was removed
		if g.InventoryUI.SelectedIndex >= g.Player.Inventory.Count() {
			g.InventoryUI.SelectedIndex = max(0, g.Player.Inventory.Count()-1)
		}
	}
}

// handleEquipSelectedItem equips the currently selected item in inventory UI.
func (g *Game) handleEquipSelectedItem() {
	if g.Player == nil || g.Player.Inventory == nil || g.Player.Equipment == nil {
		return
	}

	item := g.InventoryUI.GetSelectedItem(g.Player)
	if item == nil {
		g.State.AddMessage("No item selected.")
		return
	}

	if item.Equippable == nil {
		g.State.AddMessage("Cannot equip " + item.Name)
		return
	}

	previousItem, success := g.Player.EquipItem(item.ID)
	if success {
		g.Audio.PlaySound(SoundItemEquip)
		g.State.AddMessage("You equipped " + item.Name)
		if previousItem != nil {
			g.State.AddMessage("(Unequipped " + previousItem.Name + ")")
		}
		// Adjust selection if item was moved
		if g.InventoryUI.SelectedIndex >= g.Player.Inventory.Count() {
			g.InventoryUI.SelectedIndex = max(0, g.Player.Inventory.Count()-1)
		}
	}
}

// handleUnequipSelectedItem unequips the item from the selected equipment slot.
func (g *Game) handleUnequipSelectedItem() {
	if g.Player == nil || g.Player.Inventory == nil || g.Player.Equipment == nil {
		return
	}

	slot := g.InventoryUI.GetSelectedEquipmentSlot()
	if slot == core.EquipSlotNone {
		g.State.AddMessage("Invalid equipment slot.")
		return
	}

	// Check if there's an item in the slot
	item := g.Player.Equipment.GetSlot(slot)
	if item == nil {
		g.State.AddMessage("Nothing equipped in that slot.")
		return
	}

	// Try to unequip
	if g.Player.UnequipItem(slot) {
		g.Audio.PlaySound(SoundItemUnequip)
		g.State.AddMessage("Unequipped " + item.Name)
	} else {
		g.Audio.PlaySound(SoundInventoryFull)
		g.State.AddMessage("Inventory is full, cannot unequip.")
	}
}

// handleInventoryMouse handles mouse input for the inventory screen
func (g *Game) handleInventoryMouse() {
	if g.Player == nil {
		return
	}

	mouseX, mouseY := g.Input.GetMousePosition()

	// Update inventory UI mouse state (for hover and tooltips)
	g.InventoryUI.UpdateMouse(mouseX, mouseY, g.Player)

	// Handle drag start
	if g.Input.IsLeftMouseJustPressed() && !g.InventoryUI.IsDragging() {
		g.InventoryUI.StartDrag(mouseX, mouseY, g.Player)
	}

	// Handle drag end
	if g.Input.IsLeftMouseJustReleased() && g.InventoryUI.IsDragging() {
		actionType, sourceIndex, targetIndex, success := g.InventoryUI.EndDrag(mouseX, mouseY, g.Player)
		if success {
			g.handleInventoryDragAction(actionType, sourceIndex, targetIndex)
		}
	}

	// Handle click selection (when not dragging)
	if g.Input.IsLeftMouseJustPressed() && !g.InventoryUI.IsDragging() {
		g.InventoryUI.HandleMouseClick(mouseX, mouseY, g.Player)
	}
}

// handleInventoryDragAction processes the result of a drag-and-drop operation
func (g *Game) handleInventoryDragAction(actionType, sourceIndex, targetIndex int) {
	if g.Player == nil || g.Player.Inventory == nil {
		return
	}

	switch actionType {
	case 1: // Swap inventory items
		g.swapInventoryItems(sourceIndex, targetIndex)
	case 2: // Equip from inventory (sourceIndex is inventory, targetIndex is slot)
		g.equipFromInventoryToSlot(sourceIndex, targetIndex)
	case 3: // Unequip to inventory (sourceIndex is equipment slot, targetIndex is inventory)
		g.unequipToInventory(sourceIndex)
	case 4: // Swap equipment slots (not typically used)
		// Equipment to equipment swaps are not standard, ignore
	}
}

// swapInventoryItems swaps two items in the inventory
func (g *Game) swapInventoryItems(indexA, indexB int) {
	if g.Player == nil || g.Player.Inventory == nil {
		return
	}

	items := g.Player.Inventory.Items
	if indexA < 0 || indexB < 0 {
		return
	}

	// Extend slice if needed
	maxIndex := max(indexA, indexB)
	for len(items) <= maxIndex {
		items = append(items, nil)
	}

	// Swap
	items[indexA], items[indexB] = items[indexB], items[indexA]
	g.Player.Inventory.Items = items

	// Remove trailing nils
	g.cleanupInventory()
}

// cleanupInventory removes trailing nil entries from the inventory
func (g *Game) cleanupInventory() {
	if g.Player == nil || g.Player.Inventory == nil {
		return
	}

	items := g.Player.Inventory.Items
	lastNonNil := -1
	for i := len(items) - 1; i >= 0; i-- {
		if items[i] != nil {
			lastNonNil = i
			break
		}
	}
	if lastNonNil < len(items)-1 {
		g.Player.Inventory.Items = items[:lastNonNil+1]
	}
}

// equipFromInventoryToSlot equips an item from inventory to a specific equipment slot
func (g *Game) equipFromInventoryToSlot(inventoryIndex, slotIndex int) {
	if g.Player == nil || g.Player.Inventory == nil || g.Player.Equipment == nil {
		return
	}

	if inventoryIndex < 0 || inventoryIndex >= len(g.Player.Inventory.Items) {
		return
	}

	item := g.Player.Inventory.Items[inventoryIndex]
	if item == nil || item.Equippable == nil {
		g.State.AddMessage("Cannot equip that item.")
		return
	}

	// Get the target slot from index
	slots := []core.EquipmentSlot{
		core.EquipSlotWeapon,
		core.EquipSlotHead,
		core.EquipSlotBody,
		core.EquipSlotHands,
		core.EquipSlotFeet,
		core.EquipSlotAccessory,
	}
	if slotIndex < 0 || slotIndex >= len(slots) {
		return
	}
	targetSlot := slots[slotIndex]

	// Check if item matches the target slot
	if item.Equippable.Slot != targetSlot {
		g.State.AddMessage(item.Name + " cannot be equipped in that slot.")
		return
	}

	// Equip the item
	previousItem, success := g.Player.EquipItem(item.ID)
	if success {
		g.State.AddMessage("Equipped " + item.Name)
		if previousItem != nil {
			g.State.AddMessage("(Unequipped " + previousItem.Name + ")")
		}
	}
}

// unequipToInventory unequips an item from an equipment slot to inventory
func (g *Game) unequipToInventory(slotIndex int) {
	if g.Player == nil || g.Player.Inventory == nil || g.Player.Equipment == nil {
		return
	}

	slots := []core.EquipmentSlot{
		core.EquipSlotWeapon,
		core.EquipSlotHead,
		core.EquipSlotBody,
		core.EquipSlotHands,
		core.EquipSlotFeet,
		core.EquipSlotAccessory,
	}
	if slotIndex < 0 || slotIndex >= len(slots) {
		return
	}
	slot := slots[slotIndex]

	item := g.Player.Equipment.GetSlot(slot)
	if item == nil {
		return
	}

	if g.Player.UnequipItem(slot) {
		g.State.AddMessage("Unequipped " + item.Name)
	} else {
		g.State.AddMessage("Inventory is full.")
	}
}

// dropEnemyLoot drops loot from a killed enemy.
func (g *Game) dropEnemyLoot(enemy *core.Entity) {
	if enemy == nil || enemy.Position == nil {
		return
	}

	// Determine enemy type based on name (simple matching)
	var enemyType core.EnemyType
	switch enemy.Name {
	case "Rat":
		enemyType = core.EnemyTypeRat
	case "Goblin":
		enemyType = core.EnemyTypeGoblin
	case "Skeleton":
		enemyType = core.EnemyTypeSkeleton
	case "Orc":
		enemyType = core.EnemyTypeOrc
	case "Troll":
		enemyType = core.EnemyTypeTroll
	case "Dragon":
		enemyType = core.EnemyTypeDragon
	default:
		enemyType = core.EnemyTypeGoblin
	}

	// Create RNG for loot drop
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Attempt to drop loot
	droppedItem := g.Entities.DropLoot(enemyType, enemy.Position.X, enemy.Position.Y, rng)
	if droppedItem != nil {
		g.State.AddMessage(enemy.Name + " dropped " + droppedItem.Name + "!")
	}
}

// checkStairs checks if the player is on stairs and shows a hint message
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
		g.State.AddMessage("You see stairs going down. Press > to descend.")
	case dungeon.TileStairsUp:
		g.State.AddMessage("You see stairs going up. Press < to ascend.")
	}
}

// handleUseStairsDown handles the player using stairs to descend
func (g *Game) handleUseStairsDown() {
	if g.Dungeon == nil || g.Player == nil || g.Player.Position == nil {
		return
	}

	level := g.Dungeon.GetCurrentLevel()
	if level == nil {
		return
	}

	tile := level.GetTile(g.Player.Position.X, g.Player.Position.Y)
	if tile != dungeon.TileStairsDown {
		g.State.AddMessage("There are no stairs going down here.")
		return
	}

	previousDepth := level.Depth
	if g.Dungeon.GoDown() {
		g.Audio.PlaySound(SoundStairsDown)
		g.State.AddMessage("You descend deeper into the dungeon...")
		newLevel := g.Dungeon.GetCurrentLevel()
		if newLevel != nil && newLevel.StairsUp != nil {
			g.Player.Position.X = newLevel.StairsUp.X
			g.Player.Position.Y = newLevel.StairsUp.Y
		}
		// Spawn enemies if entering a new level for the first time
		g.onLevelChange(previousDepth, newLevel.Depth)
		g.ProcessTurn()
	} else {
		g.State.AddMessage("You cannot descend any further.")
	}
}

// handleUseStairsUp handles the player using stairs to ascend
func (g *Game) handleUseStairsUp() {
	if g.Dungeon == nil || g.Player == nil || g.Player.Position == nil {
		return
	}

	level := g.Dungeon.GetCurrentLevel()
	if level == nil {
		return
	}

	tile := level.GetTile(g.Player.Position.X, g.Player.Position.Y)
	if tile != dungeon.TileStairsUp {
		g.State.AddMessage("There are no stairs going up here.")
		return
	}

	if g.Dungeon.GoUp() {
		g.Audio.PlaySound(SoundStairsUp)
		g.State.AddMessage("You ascend to the level above...")
		newLevel := g.Dungeon.GetCurrentLevel()
		if newLevel != nil && newLevel.StairsDown != nil {
			g.Player.Position.X = newLevel.StairsDown.X
			g.Player.Position.Y = newLevel.StairsDown.Y
		}
		g.UpdateFOV()
		g.ProcessTurn()
	} else {
		g.State.AddMessage("You cannot ascend any further.")
	}
}

// onLevelChange handles cleanup and spawning when changing levels.
func (g *Game) onLevelChange(fromDepth, toDepth int) {
	// Remove all enemies and items from the previous level
	enemies := g.Entities.GetEntitiesByType(core.EntityTypeEnemy)
	for _, enemy := range enemies {
		g.Entities.RemoveEntity(enemy.ID)
	}

	// Remove items that are on the floor (not in inventory)
	items := g.Entities.GetEntitiesByType(core.EntityTypeItem)
	for _, item := range items {
		if item.Position != nil {
			g.Entities.RemoveEntity(item.ID)
		}
	}

	// Spawn enemies and items for the new level
	// Use a consistent seed based on level depth for reproducibility
	seed := time.Now().UnixNano() + int64(toDepth*1000)
	g.spawnEnemiesForCurrentLevel(seed)
	g.spawnItemsForCurrentLevel(seed)

	// Update field of view for the new level
	g.UpdateFOV()
}

// ProcessTurn advances the turn state and processes enemy actions.
func (g *Game) ProcessTurn() {
	g.State.AdvanceTurn() // PlayerInput -> PlayerAction
	g.State.AdvanceTurn() // PlayerAction -> EnemyAction

	// Process all enemy actions
	g.processEnemyTurns()

	// Update field of view after player and enemies have moved
	g.UpdateFOV()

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

		// Decide what action to take, using line of sight checks
		action := core.DecideActionWithLOS(enemy, g.Player, g.canEnemyMoveTo, g.hasLineOfSight)

		switch action.Type {
		case core.AIActionMove:
			g.moveEnemy(enemy, action.TargetX, action.TargetY)
		case core.AIActionAttack:
			g.enemyAttack(enemy, action.Target)
		}

		// Check if player died
		if !g.Player.IsAlive() {
			g.State.GameOver()
			g.updateMusicForState()
			return
		}
	}
}

// hasLineOfSight checks if there's a clear line of sight between two points in the current level.
func (g *Game) hasLineOfSight(x1, y1, x2, y2 int) bool {
	if g.Dungeon == nil {
		return true
	}
	level := g.Dungeon.GetCurrentLevel()
	if level == nil {
		return true
	}
	return level.HasLineOfSight(x1, y1, x2, y2)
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

	// Play hit sound and visual effects
	if result.Damage > 0 {
		g.Audio.PlaySound(SoundPlayerHit)
		g.Effects.TriggerScreenShake(12, 0.8)

		// Add damage number
		if defender.Position != nil {
			clr := color.RGBA{R: 255, G: 50, B: 50, A: 255}
			g.Effects.AddDamageNumber(result.Damage, defender.Position.X, defender.Position.Y, clr)
		}
	}

	if result.DefenderDied && defender.ID == g.Player.ID {
		g.Audio.PlaySound(SoundGameOver)
		g.State.GameOver()
		g.updateMusicForState()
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

// UpdateFOV recalculates the field of view from the player's position.
func (g *Game) UpdateFOV() {
	if g.Player == nil || g.Player.Position == nil || g.Dungeon == nil {
		return
	}
	level := g.Dungeon.GetCurrentLevel()
	if level == nil {
		return
	}
	level.ComputeFOV(g.Player.Position.X, g.Player.Position.Y, config.VisionRadius)
}

// Draw renders the game screen. Called every frame.
func (g *Game) Draw(screen *ebiten.Image) {
	g.Renderer.Draw(screen, g)
}

// Layout returns the game's logical screen dimensions.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return config.ScreenWidth, config.ScreenHeight
}
