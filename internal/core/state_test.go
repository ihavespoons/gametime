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
