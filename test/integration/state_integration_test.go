// Package integration contains integration tests for the game.
package integration

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
)

// TestGameStateTransitions tests all valid game state transitions.
func TestGameStateTransitions(t *testing.T) {
	sm := core.NewStateManager()

	// Initial state should be Title
	assert.Equal(t, core.StateTitle, sm.CurrentState)

	// Title -> MainMenu (via OpenMainMenu)
	sm.OpenMainMenu()
	assert.Equal(t, core.StateMainMenu, sm.CurrentState)

	// MainMenu -> Playing (via StartGame)
	sm.StartGame()
	assert.Equal(t, core.StatePlaying, sm.CurrentState)
	assert.Equal(t, 1, sm.TurnNumber)
	assert.True(t, sm.IsPlaying())

	// Playing -> Paused
	assert.True(t, sm.TransitionTo(core.StatePaused))
	assert.Equal(t, core.StatePaused, sm.CurrentState)
	assert.Equal(t, core.StatePlaying, sm.PreviousState)

	// Paused -> Playing (via Resume)
	sm.Resume()
	assert.Equal(t, core.StatePlaying, sm.CurrentState)

	// Playing -> Inventory
	sm.ToggleInventory()
	assert.Equal(t, core.StateInventory, sm.CurrentState)

	// Inventory -> Playing (toggle back)
	sm.ToggleInventory()
	assert.Equal(t, core.StatePlaying, sm.CurrentState)

	// Playing -> GameOver
	sm.GameOver()
	assert.Equal(t, core.StateGameOver, sm.CurrentState)

	// GameOver -> MainMenu (via ReturnToMainMenu)
	assert.True(t, sm.ReturnToMainMenu())
	assert.Equal(t, core.StateMainMenu, sm.CurrentState)
}

// TestMainMenuTransitions tests main menu specific transitions.
func TestMainMenuTransitions(t *testing.T) {
	sm := core.NewStateManager()

	// Initial state should be Title
	assert.Equal(t, core.StateTitle, sm.CurrentState)

	// Title -> MainMenu
	sm.OpenMainMenu()
	assert.Equal(t, core.StateMainMenu, sm.CurrentState)

	// MainMenu -> Settings
	sm.OpenSettings()
	assert.Equal(t, core.StateSettings, sm.CurrentState)
	assert.Equal(t, core.StateMainMenu, sm.PreviousState)

	// Settings -> MainMenu (via CloseSettings)
	sm.CloseSettings()
	assert.Equal(t, core.StateMainMenu, sm.CurrentState)

	// MainMenu -> Title (via ReturnToTitle)
	assert.True(t, sm.ReturnToTitle())
	assert.Equal(t, core.StateTitle, sm.CurrentState)
}

// TestSettingsFromPause tests settings access from pause menu.
func TestSettingsFromPause(t *testing.T) {
	sm := core.NewStateManager()

	// Start game
	sm.OpenMainMenu()
	sm.StartGame()
	assert.Equal(t, core.StatePlaying, sm.CurrentState)

	// Pause
	sm.Pause()
	assert.Equal(t, core.StatePaused, sm.CurrentState)

	// Paused -> Settings
	sm.OpenSettings()
	assert.Equal(t, core.StateSettings, sm.CurrentState)
	assert.Equal(t, core.StatePaused, sm.PreviousState)

	// Settings -> Paused (via CloseSettings)
	sm.CloseSettings()
	assert.Equal(t, core.StatePaused, sm.CurrentState)

	// Resume
	sm.Resume()
	assert.Equal(t, core.StatePlaying, sm.CurrentState)
}

// TestReturnToMainMenuFromPause tests returning to main menu from pause.
func TestReturnToMainMenuFromPause(t *testing.T) {
	sm := core.NewStateManager()

	// Start game
	sm.OpenMainMenu()
	sm.StartGame()
	assert.Equal(t, core.StatePlaying, sm.CurrentState)

	// Pause
	sm.Pause()
	assert.Equal(t, core.StatePaused, sm.CurrentState)

	// Return to main menu
	assert.True(t, sm.ReturnToMainMenu())
	assert.Equal(t, core.StateMainMenu, sm.CurrentState)
}

// TestCombatStateTransitions tests combat-specific state transitions.
func TestCombatStateTransitions(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	sm := core.NewStateManager()
	sm.StartGame()

	// Playing -> Combat
	participants := []*core.Entity{player, enemy}
	assert.True(t, sm.EnterCombat(participants))
	assert.Equal(t, core.StateCombat, sm.CurrentState)
	assert.True(t, sm.IsInCombat())

	// Combat -> Inventory (pause inventory during combat)
	assert.True(t, sm.TransitionTo(core.StateInventory))
	assert.Equal(t, core.StateInventory, sm.CurrentState)

	// Inventory -> Combat
	assert.True(t, sm.TransitionTo(core.StateCombat))
	assert.Equal(t, core.StateCombat, sm.CurrentState)

	// Combat -> Playing (via ExitCombat)
	sm.ExitCombat()
	assert.Equal(t, core.StatePlaying, sm.CurrentState)
	assert.False(t, sm.IsInCombat())
}

// TestInvalidStateTransitions verifies invalid transitions are rejected.
func TestInvalidStateTransitions(t *testing.T) {
	sm := core.NewStateManager()

	// Cannot go directly from Title to Paused
	assert.False(t, sm.CanTransitionTo(core.StatePaused))
	assert.False(t, sm.TransitionTo(core.StatePaused))
	assert.Equal(t, core.StateTitle, sm.CurrentState)

	// Cannot go from Title to GameOver
	assert.False(t, sm.CanTransitionTo(core.StateGameOver))

	// Cannot go from Title to Inventory
	assert.False(t, sm.CanTransitionTo(core.StateInventory))

	// Cannot go from Title to Playing directly (must go through MainMenu)
	assert.False(t, sm.CanTransitionTo(core.StatePlaying))

	// Go to main menu and start game
	sm.OpenMainMenu()
	sm.StartGame()

	// Cannot go from Playing to Title directly
	assert.False(t, sm.CanTransitionTo(core.StateTitle))
	assert.False(t, sm.TransitionTo(core.StateTitle))
	assert.Equal(t, core.StatePlaying, sm.CurrentState)

	// Cannot go from Playing to MainMenu directly (must go through Paused)
	assert.False(t, sm.CanTransitionTo(core.StateMainMenu))
}

// TestTurnStateAdvancement tests turn state progression.
func TestTurnStateAdvancement(t *testing.T) {
	sm := core.NewStateManager()
	sm.StartGame()

	// Initial turn state
	assert.Equal(t, core.TurnPlayerInput, sm.TurnState)
	assert.True(t, sm.WaitingForInput())

	// Advance through turn states
	sm.AdvanceTurn()
	assert.Equal(t, core.TurnPlayerAction, sm.TurnState)
	assert.False(t, sm.WaitingForInput())

	sm.AdvanceTurn()
	assert.Equal(t, core.TurnEnemyAction, sm.TurnState)

	// Completing enemy action should advance turn number
	initialTurn := sm.TurnNumber
	sm.AdvanceTurn()
	assert.Equal(t, core.TurnPlayerInput, sm.TurnState)
	assert.Equal(t, initialTurn+1, sm.TurnNumber)

	// Reset should return to player input
	sm.AdvanceTurn() // PlayerAction
	sm.ResetToPlayerInput()
	assert.Equal(t, core.TurnPlayerInput, sm.TurnState)
}

// TestMessageLog tests state manager message logging.
func TestMessageLog(t *testing.T) {
	sm := core.NewStateManager()
	sm.StartGame()

	// Should have welcome message
	messages := sm.GetRecentMessages(10)
	assert.Len(t, messages, 1)
	assert.Contains(t, messages[0], "Welcome")

	// Add more messages
	sm.AddMessage("You found a sword!")
	sm.AddMessage("You picked up gold.")
	sm.AddMessage("Enemy spotted!")

	messages = sm.GetRecentMessages(2)
	assert.Len(t, messages, 2)
	assert.Equal(t, "You picked up gold.", messages[0])
	assert.Equal(t, "Enemy spotted!", messages[1])

	// Clear messages
	sm.ClearMessages()
	messages = sm.GetRecentMessages(10)
	assert.Len(t, messages, 0)
}

// TestCombatPhaseProgression tests combat phase advancement.
func TestCombatPhaseProgression(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	sm := core.NewStateManager()
	sm.StartGame()

	sm.EnterCombat([]*core.Entity{player, enemy})

	// Starts at PlayerTurn
	assert.Equal(t, core.CombatPhasePlayerTurn, sm.Combat.Phase)
	assert.True(t, sm.IsCombatPlayerTurn())

	// Advance: PlayerTurn -> Execution
	sm.Combat.AdvancePhase()
	assert.Equal(t, core.CombatPhaseExecution, sm.Combat.Phase)

	// Advance: Execution -> Resolution
	sm.Combat.AdvancePhase()
	assert.Equal(t, core.CombatPhaseResolution, sm.Combat.Phase)

	// Advance: Resolution -> Next entity's turn
	sm.Combat.AdvancePhase()
	// Should be either PlayerTurn or EnemyTurn based on initiative
	phase := sm.Combat.Phase
	assert.True(t, phase == core.CombatPhasePlayerTurn || phase == core.CombatPhaseEnemyTurn)
}

// TestCombatPhaseFleeTransition tests fleeing from combat.
func TestCombatPhaseFleeTransition(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	sm := core.NewStateManager()
	sm.StartGame()

	sm.EnterCombat([]*core.Entity{player, enemy})

	// Simulate successful flee
	sm.Combat.Phase = core.CombatPhaseFlee

	// Handle flee
	sm.HandleCombatFlee()
	assert.Equal(t, core.StatePlaying, sm.CurrentState)
	assert.False(t, sm.IsInCombat())
}

// TestPauseResumePreservesState tests that pausing preserves game state.
func TestPauseResumePreservesState(t *testing.T) {
	sm := core.NewStateManager()
	sm.StartGame()

	// Advance some turns
	for i := 0; i < 5; i++ {
		sm.AdvanceTurn()
		sm.AdvanceTurn()
		sm.AdvanceTurn()
	}

	initialTurn := sm.TurnNumber
	sm.AddMessage("Before pause")

	// Pause
	sm.Pause()
	assert.Equal(t, core.StatePaused, sm.CurrentState)

	// Turn number should be preserved
	assert.Equal(t, initialTurn, sm.TurnNumber)

	// Messages should be preserved
	messages := sm.GetRecentMessages(10)
	assert.Contains(t, messages[len(messages)-1], "Before pause")

	// Resume
	sm.Pause() // Toggle back
	assert.Equal(t, core.StatePlaying, sm.CurrentState)
	assert.Equal(t, initialTurn, sm.TurnNumber)
}

// TestStateTransitionFromCombat tests transitions out of combat.
func TestStateTransitionFromCombat(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	sm := core.NewStateManager()
	sm.StartGame()
	sm.EnterCombat([]*core.Entity{player, enemy})

	// Can pause from combat
	assert.True(t, sm.CanTransitionTo(core.StatePaused))

	// Can go to game over from combat
	assert.True(t, sm.CanTransitionTo(core.StateGameOver))

	// Can view inventory from combat
	assert.True(t, sm.CanTransitionTo(core.StateInventory))

	// Can return to playing from combat
	assert.True(t, sm.CanTransitionTo(core.StatePlaying))

	// Cannot go directly to title from combat
	assert.False(t, sm.CanTransitionTo(core.StateTitle))
}
