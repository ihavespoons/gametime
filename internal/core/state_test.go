package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGameState_String(t *testing.T) {
	tests := []struct {
		state    GameState
		expected string
	}{
		{StateTitle, "Title"},
		{StatePlaying, "Playing"},
		{StatePaused, "Paused"},
		{StateGameOver, "GameOver"},
		{StateInventory, "Inventory"},
		{GameState(99), "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.state.String())
		})
	}
}

func TestTurnState_String(t *testing.T) {
	tests := []struct {
		state    TurnState
		expected string
	}{
		{TurnPlayerInput, "PlayerInput"},
		{TurnPlayerAction, "PlayerAction"},
		{TurnEnemyAction, "EnemyAction"},
		{TurnState(99), "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.state.String())
		})
	}
}

func TestActionResult(t *testing.T) {
	t.Run("success result", func(t *testing.T) {
		result := SuccessResult("Action completed")
		assert.True(t, result.Success)
		assert.Equal(t, "Action completed", result.Message)
	})

	t.Run("fail result", func(t *testing.T) {
		result := FailResult("Action failed")
		assert.False(t, result.Success)
		assert.Equal(t, "Action failed", result.Message)
	})
}

func TestNewStateManager(t *testing.T) {
	sm := NewStateManager()

	assert.Equal(t, StateTitle, sm.CurrentState)
	assert.Equal(t, TurnPlayerInput, sm.TurnState)
	assert.Equal(t, 0, sm.TurnNumber)
	assert.NotNil(t, sm.Messages)
	assert.Len(t, sm.Messages, 0)
}

func TestStateManager_SetState(t *testing.T) {
	sm := NewStateManager()
	sm.SetState(StatePlaying)
	assert.Equal(t, StatePlaying, sm.CurrentState)
}

func TestStateManager_IsPlaying(t *testing.T) {
	sm := NewStateManager()
	assert.False(t, sm.IsPlaying())

	sm.SetState(StatePlaying)
	assert.True(t, sm.IsPlaying())
}

func TestStateManager_StartGame(t *testing.T) {
	sm := NewStateManager()
	sm.StartGame()

	assert.Equal(t, StatePlaying, sm.CurrentState)
	assert.Equal(t, TurnPlayerInput, sm.TurnState)
	assert.Equal(t, 1, sm.TurnNumber)
	assert.Len(t, sm.Messages, 1)
	assert.Contains(t, sm.Messages[0], "Welcome")
}

func TestStateManager_Pause(t *testing.T) {
	sm := NewStateManager()

	// Can't pause from title
	sm.Pause()
	assert.Equal(t, StateTitle, sm.CurrentState)

	// Can pause from playing
	sm.SetState(StatePlaying)
	sm.Pause()
	assert.Equal(t, StatePaused, sm.CurrentState)

	// Can unpause
	sm.Pause()
	assert.Equal(t, StatePlaying, sm.CurrentState)
}

func TestStateManager_GameOver(t *testing.T) {
	sm := NewStateManager()
	sm.StartGame()
	sm.GameOver()

	assert.Equal(t, StateGameOver, sm.CurrentState)
}

func TestStateManager_ToggleInventory(t *testing.T) {
	sm := NewStateManager()

	// Can't open inventory from title
	sm.ToggleInventory()
	assert.Equal(t, StateTitle, sm.CurrentState)

	// Can open from playing
	sm.SetState(StatePlaying)
	sm.ToggleInventory()
	assert.Equal(t, StateInventory, sm.CurrentState)

	// Can close
	sm.ToggleInventory()
	assert.Equal(t, StatePlaying, sm.CurrentState)
}

func TestStateManager_AdvanceTurn(t *testing.T) {
	sm := NewStateManager()
	sm.StartGame()

	assert.Equal(t, TurnPlayerInput, sm.TurnState)
	assert.Equal(t, 1, sm.TurnNumber)

	sm.AdvanceTurn()
	assert.Equal(t, TurnPlayerAction, sm.TurnState)
	assert.Equal(t, 1, sm.TurnNumber)

	sm.AdvanceTurn()
	assert.Equal(t, TurnEnemyAction, sm.TurnState)
	assert.Equal(t, 1, sm.TurnNumber)

	sm.AdvanceTurn()
	assert.Equal(t, TurnPlayerInput, sm.TurnState)
	assert.Equal(t, 2, sm.TurnNumber)
}

func TestStateManager_ResetToPlayerInput(t *testing.T) {
	sm := NewStateManager()
	sm.TurnState = TurnEnemyAction

	sm.ResetToPlayerInput()
	assert.Equal(t, TurnPlayerInput, sm.TurnState)
}

func TestStateManager_WaitingForInput(t *testing.T) {
	sm := NewStateManager()

	assert.True(t, sm.WaitingForInput())

	sm.TurnState = TurnPlayerAction
	assert.False(t, sm.WaitingForInput())
}

func TestStateManager_Messages(t *testing.T) {
	sm := NewStateManager()

	sm.AddMessage("Message 1")
	sm.AddMessage("Message 2")
	sm.AddMessage("Message 3")

	assert.Len(t, sm.Messages, 3)

	recent := sm.GetRecentMessages(2)
	assert.Len(t, recent, 2)
	assert.Equal(t, "Message 2", recent[0])
	assert.Equal(t, "Message 3", recent[1])

	// Request more than available
	all := sm.GetRecentMessages(10)
	assert.Len(t, all, 3)

	sm.ClearMessages()
	assert.Len(t, sm.Messages, 0)
}

func TestStateManager_MessageLimit(t *testing.T) {
	sm := NewStateManager()

	// Add more than 100 messages
	for i := 0; i < 110; i++ {
		sm.AddMessage("Message")
	}

	assert.Len(t, sm.Messages, 100)
}

func TestValidTransition(t *testing.T) {
	tests := []struct {
		name     string
		from     GameState
		to       GameState
		expected bool
	}{
		// Valid transitions from Title
		{"Title to MainMenu", StateTitle, StateMainMenu, true},
		{"Title to Playing", StateTitle, StatePlaying, false},
		{"Title to Paused", StateTitle, StatePaused, false},
		{"Title to GameOver", StateTitle, StateGameOver, false},
		{"Title to Inventory", StateTitle, StateInventory, false},

		// Valid transitions from MainMenu
		{"MainMenu to Playing", StateMainMenu, StatePlaying, true},
		{"MainMenu to Settings", StateMainMenu, StateSettings, true},
		{"MainMenu to Title", StateMainMenu, StateTitle, true},
		{"MainMenu to Paused", StateMainMenu, StatePaused, false},

		// Valid transitions from Playing
		{"Playing to Paused", StatePlaying, StatePaused, true},
		{"Playing to GameOver", StatePlaying, StateGameOver, true},
		{"Playing to Inventory", StatePlaying, StateInventory, true},
		{"Playing to Title", StatePlaying, StateTitle, false},
		{"Playing to MainMenu", StatePlaying, StateMainMenu, false},

		// Valid transitions from Paused
		{"Paused to Playing", StatePaused, StatePlaying, true},
		{"Paused to MainMenu", StatePaused, StateMainMenu, true},
		{"Paused to Settings", StatePaused, StateSettings, true},
		{"Paused to Title", StatePaused, StateTitle, false},
		{"Paused to GameOver", StatePaused, StateGameOver, false},
		{"Paused to Inventory", StatePaused, StateInventory, false},

		// Valid transitions from Settings
		{"Settings to MainMenu", StateSettings, StateMainMenu, true},
		{"Settings to Paused", StateSettings, StatePaused, true},
		{"Settings to Playing", StateSettings, StatePlaying, false},

		// Valid transitions from GameOver
		{"GameOver to MainMenu", StateGameOver, StateMainMenu, true},
		{"GameOver to Title", StateGameOver, StateTitle, false},
		{"GameOver to Playing", StateGameOver, StatePlaying, false},
		{"GameOver to Paused", StateGameOver, StatePaused, false},

		// Valid transitions from Inventory
		{"Inventory to Playing", StateInventory, StatePlaying, true},
		{"Inventory to Paused", StateInventory, StatePaused, false},
		{"Inventory to Title", StateInventory, StateTitle, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidTransition(tt.from, tt.to)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestStateManager_CanTransitionTo(t *testing.T) {
	sm := NewStateManager()

	// From Title (initial state)
	assert.True(t, sm.CanTransitionTo(StateMainMenu))
	assert.False(t, sm.CanTransitionTo(StatePlaying))
	assert.False(t, sm.CanTransitionTo(StatePaused))
	assert.False(t, sm.CanTransitionTo(StateGameOver))

	// After going to main menu and starting game
	sm.OpenMainMenu()
	sm.StartGame()
	assert.True(t, sm.CanTransitionTo(StatePaused))
	assert.True(t, sm.CanTransitionTo(StateGameOver))
	assert.True(t, sm.CanTransitionTo(StateInventory))
	assert.False(t, sm.CanTransitionTo(StateTitle))
	assert.False(t, sm.CanTransitionTo(StateMainMenu))
}

func TestStateManager_TransitionTo(t *testing.T) {
	t.Run("valid transition", func(t *testing.T) {
		sm := NewStateManager()
		result := sm.TransitionTo(StateMainMenu)
		assert.True(t, result)
		assert.Equal(t, StateMainMenu, sm.CurrentState)
		assert.Equal(t, StateTitle, sm.PreviousState)
	})

	t.Run("invalid transition", func(t *testing.T) {
		sm := NewStateManager()
		result := sm.TransitionTo(StatePaused)
		assert.False(t, result)
		assert.Equal(t, StateTitle, sm.CurrentState) // State unchanged
	})

	t.Run("chain of transitions", func(t *testing.T) {
		sm := NewStateManager()

		// Title -> MainMenu
		assert.True(t, sm.TransitionTo(StateMainMenu))
		assert.Equal(t, StateMainMenu, sm.CurrentState)
		assert.Equal(t, StateTitle, sm.PreviousState)

		// MainMenu -> Playing
		assert.True(t, sm.TransitionTo(StatePlaying))
		assert.Equal(t, StatePlaying, sm.CurrentState)
		assert.Equal(t, StateMainMenu, sm.PreviousState)

		// Playing -> Paused
		assert.True(t, sm.TransitionTo(StatePaused))
		assert.Equal(t, StatePaused, sm.CurrentState)
		assert.Equal(t, StatePlaying, sm.PreviousState)

		// Paused -> Playing
		assert.True(t, sm.TransitionTo(StatePlaying))
		assert.Equal(t, StatePlaying, sm.CurrentState)
		assert.Equal(t, StatePaused, sm.PreviousState)

		// Playing -> GameOver
		assert.True(t, sm.TransitionTo(StateGameOver))
		assert.Equal(t, StateGameOver, sm.CurrentState)
		assert.Equal(t, StatePlaying, sm.PreviousState)

		// GameOver -> MainMenu
		assert.True(t, sm.TransitionTo(StateMainMenu))
		assert.Equal(t, StateMainMenu, sm.CurrentState)
		assert.Equal(t, StateGameOver, sm.PreviousState)
	})
}

func TestStateManager_PreviousState(t *testing.T) {
	sm := NewStateManager()

	// Initial state
	assert.Equal(t, StateTitle, sm.PreviousState)

	// After StartGame
	sm.StartGame()
	assert.Equal(t, StateTitle, sm.PreviousState)

	// After Pause
	sm.Pause()
	assert.Equal(t, StatePlaying, sm.PreviousState)

	// After Resume (via Pause toggle)
	sm.Pause()
	assert.Equal(t, StatePaused, sm.PreviousState)
}

func TestStateManager_Resume(t *testing.T) {
	t.Run("resume from paused", func(t *testing.T) {
		sm := NewStateManager()
		sm.StartGame()
		sm.Pause()
		assert.Equal(t, StatePaused, sm.CurrentState)

		sm.Resume()
		assert.Equal(t, StatePlaying, sm.CurrentState)
		assert.Equal(t, StatePaused, sm.PreviousState)
	})

	t.Run("resume does nothing if not paused", func(t *testing.T) {
		sm := NewStateManager()
		sm.StartGame()
		sm.Resume() // Should do nothing
		assert.Equal(t, StatePlaying, sm.CurrentState)
	})
}

func TestStateManager_ReturnToTitle(t *testing.T) {
	t.Run("from main menu", func(t *testing.T) {
		sm := NewStateManager()
		sm.OpenMainMenu()

		result := sm.ReturnToTitle()
		assert.True(t, result)
		assert.Equal(t, StateTitle, sm.CurrentState)
		assert.Equal(t, StateMainMenu, sm.PreviousState)
		assert.Equal(t, 0, sm.TurnNumber)
	})

	t.Run("from paused fails", func(t *testing.T) {
		sm := NewStateManager()
		sm.OpenMainMenu()
		sm.StartGame()
		sm.Pause()

		result := sm.ReturnToTitle()
		assert.False(t, result)
		assert.Equal(t, StatePaused, sm.CurrentState)
	})

	t.Run("from game over fails", func(t *testing.T) {
		sm := NewStateManager()
		sm.OpenMainMenu()
		sm.StartGame()
		sm.GameOver()

		result := sm.ReturnToTitle()
		assert.False(t, result)
		assert.Equal(t, StateGameOver, sm.CurrentState)
	})

	t.Run("from playing fails", func(t *testing.T) {
		sm := NewStateManager()
		sm.OpenMainMenu()
		sm.StartGame()

		result := sm.ReturnToTitle()
		assert.False(t, result)
		assert.Equal(t, StatePlaying, sm.CurrentState)
	})

	t.Run("from title fails", func(t *testing.T) {
		sm := NewStateManager()

		result := sm.ReturnToTitle()
		assert.False(t, result)
		assert.Equal(t, StateTitle, sm.CurrentState)
	})
}

func TestStateManager_ReturnToMainMenu(t *testing.T) {
	t.Run("from paused", func(t *testing.T) {
		sm := NewStateManager()
		sm.OpenMainMenu()
		sm.StartGame()
		sm.Pause()

		result := sm.ReturnToMainMenu()
		assert.True(t, result)
		assert.Equal(t, StateMainMenu, sm.CurrentState)
		assert.Equal(t, StatePaused, sm.PreviousState)
		assert.Equal(t, 0, sm.TurnNumber)
	})

	t.Run("from game over", func(t *testing.T) {
		sm := NewStateManager()
		sm.OpenMainMenu()
		sm.StartGame()
		sm.GameOver()

		result := sm.ReturnToMainMenu()
		assert.True(t, result)
		assert.Equal(t, StateMainMenu, sm.CurrentState)
		assert.Equal(t, StateGameOver, sm.PreviousState)
	})

	t.Run("from playing fails", func(t *testing.T) {
		sm := NewStateManager()
		sm.OpenMainMenu()
		sm.StartGame()

		result := sm.ReturnToMainMenu()
		assert.False(t, result)
		assert.Equal(t, StatePlaying, sm.CurrentState)
	})
}

func TestStateManager_SetState_UpdatesPreviousState(t *testing.T) {
	sm := NewStateManager()

	sm.SetState(StatePlaying)
	assert.Equal(t, StateTitle, sm.PreviousState)

	sm.SetState(StatePaused)
	assert.Equal(t, StatePlaying, sm.PreviousState)

	sm.SetState(StateGameOver)
	assert.Equal(t, StatePaused, sm.PreviousState)
}

func TestStateManager_GameOver_TracksPreviousState(t *testing.T) {
	sm := NewStateManager()
	sm.StartGame()

	sm.GameOver()
	assert.Equal(t, StateGameOver, sm.CurrentState)
	assert.Equal(t, StatePlaying, sm.PreviousState)
}

func TestStateManager_ToggleInventory_TracksPreviousState(t *testing.T) {
	sm := NewStateManager()
	sm.StartGame()

	// Open inventory
	sm.ToggleInventory()
	assert.Equal(t, StateInventory, sm.CurrentState)
	assert.Equal(t, StatePlaying, sm.PreviousState)

	// Close inventory - returns to previous state without changing PreviousState
	sm.ToggleInventory()
	assert.Equal(t, StatePlaying, sm.CurrentState)
	// PreviousState remains StatePlaying (the state before opening inventory)
	assert.Equal(t, StatePlaying, sm.PreviousState)
}

// Tests for combat state management
func TestGameState_Combat(t *testing.T) {
	assert.Equal(t, "Combat", StateCombat.String())
}

func TestValidTransition_Combat(t *testing.T) {
	tests := []struct {
		name     string
		from     GameState
		to       GameState
		expected bool
	}{
		// Transitions to Combat
		{"Playing to Combat", StatePlaying, StateCombat, true},
		{"Title to Combat", StateTitle, StateCombat, false},
		{"Paused to Combat", StatePaused, StateCombat, true},
		{"Inventory to Combat", StateInventory, StateCombat, true},

		// Transitions from Combat
		{"Combat to Playing", StateCombat, StatePlaying, true},
		{"Combat to GameOver", StateCombat, StateGameOver, true},
		{"Combat to Inventory", StateCombat, StateInventory, true},
		{"Combat to Paused", StateCombat, StatePaused, true},
		{"Combat to Title", StateCombat, StateTitle, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidTransition(tt.from, tt.to)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestStateManager_EnterCombat(t *testing.T) {
	sm := NewStateManager()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	// Cannot enter combat from title
	result := sm.EnterCombat([]*Entity{player, enemy})
	assert.False(t, result)
	assert.Equal(t, StateTitle, sm.CurrentState)

	// Can enter combat from playing
	sm.StartGame()
	result = sm.EnterCombat([]*Entity{player, enemy})
	assert.True(t, result)
	assert.Equal(t, StateCombat, sm.CurrentState)
	assert.True(t, sm.Combat.IsActive())
}

func TestStateManager_ExitCombat(t *testing.T) {
	sm := NewStateManager()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	sm.StartGame()
	sm.EnterCombat([]*Entity{player, enemy})
	assert.Equal(t, StateCombat, sm.CurrentState)

	sm.ExitCombat()
	assert.Equal(t, StatePlaying, sm.CurrentState)
	assert.False(t, sm.Combat.IsActive())
}

func TestStateManager_IsInCombat(t *testing.T) {
	sm := NewStateManager()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	assert.False(t, sm.IsInCombat())

	sm.StartGame()
	assert.False(t, sm.IsInCombat())

	sm.EnterCombat([]*Entity{player, enemy})
	assert.True(t, sm.IsInCombat())

	sm.ExitCombat()
	assert.False(t, sm.IsInCombat())
}

func TestStateManager_GetCombatPhase(t *testing.T) {
	sm := NewStateManager()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	assert.Equal(t, CombatPhaseNone, sm.GetCombatPhase())

	sm.StartGame()
	sm.EnterCombat([]*Entity{player, enemy})
	assert.Equal(t, CombatPhasePlayerTurn, sm.GetCombatPhase())
}

func TestStateManager_IsCombatPlayerTurn(t *testing.T) {
	sm := NewStateManager()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 20, 10)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	assert.False(t, sm.IsCombatPlayerTurn())

	sm.StartGame()
	sm.EnterCombat([]*Entity{player, enemy})
	assert.True(t, sm.IsCombatPlayerTurn())
}

func TestStateManager_HandleCombatVictory(t *testing.T) {
	sm := NewStateManager()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	sm.StartGame()
	sm.EnterCombat([]*Entity{player, enemy})
	sm.Combat.Phase = CombatPhaseVictory

	sm.HandleCombatVictory()
	assert.Equal(t, StatePlaying, sm.CurrentState)
	assert.False(t, sm.Combat.IsActive())
}

func TestStateManager_HandleCombatDefeat(t *testing.T) {
	sm := NewStateManager()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	sm.StartGame()
	sm.EnterCombat([]*Entity{player, enemy})
	sm.Combat.Phase = CombatPhaseDefeat

	sm.HandleCombatDefeat()
	assert.Equal(t, StateGameOver, sm.CurrentState)
}

func TestStateManager_HandleCombatFlee(t *testing.T) {
	sm := NewStateManager()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	sm.StartGame()
	sm.EnterCombat([]*Entity{player, enemy})
	sm.Combat.Phase = CombatPhaseFlee

	sm.HandleCombatFlee()
	assert.Equal(t, StatePlaying, sm.CurrentState)
	assert.False(t, sm.Combat.IsActive())
}

func TestNewStateManager_HasCombatState(t *testing.T) {
	sm := NewStateManager()
	assert.NotNil(t, sm.Combat)
}
