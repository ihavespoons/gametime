package core

// GameState represents the current state of the game.
type GameState int

const (
	// StateTitle is the title/menu screen.
	StateTitle GameState = iota
	// StatePlaying is the main gameplay state.
	StatePlaying
	// StatePaused is when the game is paused.
	StatePaused
	// StateGameOver is when the player has died.
	StateGameOver
	// StateInventory is when viewing inventory.
	StateInventory
)

// String returns a human-readable name for the game state.
func (s GameState) String() string {
	switch s {
	case StateTitle:
		return "Title"
	case StatePlaying:
		return "Playing"
	case StatePaused:
		return "Paused"
	case StateGameOver:
		return "GameOver"
	case StateInventory:
		return "Inventory"
	default:
		return "Unknown"
	}
}

// TurnState tracks turn-based game progress.
type TurnState int

const (
	// TurnPlayerInput is waiting for player input.
	TurnPlayerInput TurnState = iota
	// TurnPlayerAction is processing player action.
	TurnPlayerAction
	// TurnEnemyAction is processing enemy actions.
	TurnEnemyAction
)

// String returns a human-readable name for the turn state.
func (t TurnState) String() string {
	switch t {
	case TurnPlayerInput:
		return "PlayerInput"
	case TurnPlayerAction:
		return "PlayerAction"
	case TurnEnemyAction:
		return "EnemyAction"
	default:
		return "Unknown"
	}
}

// ActionResult represents the outcome of an action.
type ActionResult struct {
	Success bool
	Message string
}

// SuccessResult creates a successful action result.
func SuccessResult(message string) ActionResult {
	return ActionResult{Success: true, Message: message}
}

// FailResult creates a failed action result.
func FailResult(message string) ActionResult {
	return ActionResult{Success: false, Message: message}
}

// StateManager manages game state transitions and turn-based logic.
type StateManager struct {
	CurrentState  GameState
	PreviousState GameState
	TurnState     TurnState
	TurnNumber    int
	Messages      []string
}

// ValidTransition checks if a state transition is allowed.
func ValidTransition(from, to GameState) bool {
	// Define allowed transitions
	switch from {
	case StateTitle:
		return to == StatePlaying
	case StatePlaying:
		return to == StatePaused || to == StateGameOver || to == StateInventory
	case StatePaused:
		return to == StatePlaying || to == StateTitle
	case StateGameOver:
		return to == StateTitle
	case StateInventory:
		return to == StatePlaying
	}
	return false
}

// CanTransitionTo returns true if transitioning to the target state is valid.
func (sm *StateManager) CanTransitionTo(target GameState) bool {
	return ValidTransition(sm.CurrentState, target)
}

// NewStateManager creates a new state manager.
func NewStateManager() *StateManager {
	return &StateManager{
		CurrentState:  StateTitle,
		PreviousState: StateTitle,
		TurnState:     TurnPlayerInput,
		TurnNumber:    0,
		Messages:      make([]string, 0),
	}
}

// SetState changes the current game state without validation.
// For validated transitions, use TransitionTo instead.
func (sm *StateManager) SetState(state GameState) {
	sm.PreviousState = sm.CurrentState
	sm.CurrentState = state
}

// TransitionTo attempts to change state with validation.
// Returns true if the transition was successful, false if invalid.
func (sm *StateManager) TransitionTo(state GameState) bool {
	if !ValidTransition(sm.CurrentState, state) {
		return false
	}
	sm.PreviousState = sm.CurrentState
	sm.CurrentState = state
	return true
}

// IsPlaying returns true if the game is in playing state.
func (sm *StateManager) IsPlaying() bool {
	return sm.CurrentState == StatePlaying
}

// StartGame transitions from title to playing.
func (sm *StateManager) StartGame() {
	sm.PreviousState = sm.CurrentState
	sm.CurrentState = StatePlaying
	sm.TurnState = TurnPlayerInput
	sm.TurnNumber = 1
	sm.Messages = []string{"Welcome to the dungeon!"}
}

// Pause toggles between playing and paused states.
func (sm *StateManager) Pause() {
	if sm.CurrentState == StatePlaying {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StatePaused
	} else if sm.CurrentState == StatePaused {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StatePlaying
	}
}

// Resume returns from paused state to playing.
func (sm *StateManager) Resume() {
	if sm.CurrentState == StatePaused {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StatePlaying
	}
}

// ReturnToTitle transitions to title screen from valid states.
func (sm *StateManager) ReturnToTitle() bool {
	if sm.CurrentState == StatePaused || sm.CurrentState == StateGameOver {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StateTitle
		sm.TurnState = TurnPlayerInput
		sm.TurnNumber = 0
		return true
	}
	return false
}

// GameOver transitions to game over state.
func (sm *StateManager) GameOver() {
	sm.PreviousState = sm.CurrentState
	sm.CurrentState = StateGameOver
}

// ToggleInventory toggles inventory view.
func (sm *StateManager) ToggleInventory() {
	if sm.CurrentState == StatePlaying {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StateInventory
	} else if sm.CurrentState == StateInventory {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StatePlaying
	}
}

// AdvanceTurn moves the turn state forward.
func (sm *StateManager) AdvanceTurn() {
	switch sm.TurnState {
	case TurnPlayerInput:
		sm.TurnState = TurnPlayerAction
	case TurnPlayerAction:
		sm.TurnState = TurnEnemyAction
	case TurnEnemyAction:
		sm.TurnState = TurnPlayerInput
		sm.TurnNumber++
	}
}

// ResetToPlayerInput sets turn state to waiting for player input.
func (sm *StateManager) ResetToPlayerInput() {
	sm.TurnState = TurnPlayerInput
}

// WaitingForInput returns true if waiting for player input.
func (sm *StateManager) WaitingForInput() bool {
	return sm.TurnState == TurnPlayerInput
}

// AddMessage adds a message to the message log.
func (sm *StateManager) AddMessage(message string) {
	sm.Messages = append(sm.Messages, message)
	// Keep only the last 100 messages
	if len(sm.Messages) > 100 {
		sm.Messages = sm.Messages[len(sm.Messages)-100:]
	}
}

// GetRecentMessages returns the most recent messages.
func (sm *StateManager) GetRecentMessages(count int) []string {
	if count >= len(sm.Messages) {
		return sm.Messages
	}
	return sm.Messages[len(sm.Messages)-count:]
}

// ClearMessages clears all messages.
func (sm *StateManager) ClearMessages() {
	sm.Messages = make([]string, 0)
}
