package core

// GameState represents the current state of the game.
type GameState int

const (
	// StateTitle is the title/menu screen.
	StateTitle GameState = iota
	// StateMainMenu is the main menu with options.
	StateMainMenu
	// StatePlaying is the main gameplay state.
	StatePlaying
	// StatePaused is when the game is paused.
	StatePaused
	// StateSettings is when viewing settings.
	StateSettings
	// StateGameOver is when the player has died.
	StateGameOver
	// StateInventory is when viewing inventory.
	StateInventory
	// StateCombat is when in active turn-based combat.
	StateCombat
)

// String returns a human-readable name for the game state.
func (s GameState) String() string {
	switch s {
	case StateTitle:
		return "Title"
	case StateMainMenu:
		return "MainMenu"
	case StatePlaying:
		return "Playing"
	case StatePaused:
		return "Paused"
	case StateSettings:
		return "Settings"
	case StateGameOver:
		return "GameOver"
	case StateInventory:
		return "Inventory"
	case StateCombat:
		return "Combat"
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

	// Combat state
	Combat *CombatState
}

// ValidTransition checks if a state transition is allowed.
func ValidTransition(from, to GameState) bool {
	// Define allowed transitions
	switch from {
	case StateTitle:
		return to == StateMainMenu
	case StateMainMenu:
		return to == StatePlaying || to == StateSettings || to == StateTitle
	case StatePlaying:
		return to == StatePaused || to == StateGameOver || to == StateInventory || to == StateCombat
	case StatePaused:
		return to == StatePlaying || to == StateMainMenu || to == StateSettings || to == StateCombat
	case StateSettings:
		return to == StateMainMenu || to == StatePaused
	case StateGameOver:
		return to == StateMainMenu
	case StateInventory:
		return to == StatePlaying || to == StateCombat
	case StateCombat:
		return to == StatePlaying || to == StateGameOver || to == StateInventory || to == StatePaused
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
		Combat:        NewCombatState(),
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

// StartGame transitions from main menu to playing.
func (sm *StateManager) StartGame() {
	sm.PreviousState = sm.CurrentState
	sm.CurrentState = StatePlaying
	sm.TurnState = TurnPlayerInput
	sm.TurnNumber = 1
	sm.Messages = []string{"Welcome to the dungeon!"}
}

// OpenMainMenu transitions to the main menu from title screen.
func (sm *StateManager) OpenMainMenu() {
	if sm.CurrentState == StateTitle {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StateMainMenu
	}
}

// OpenSettings transitions to settings screen.
func (sm *StateManager) OpenSettings() {
	if sm.CurrentState == StateMainMenu || sm.CurrentState == StatePaused {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StateSettings
	}
}

// CloseSettings returns from settings to the previous state.
func (sm *StateManager) CloseSettings() {
	if sm.CurrentState == StateSettings {
		sm.CurrentState = sm.PreviousState
	}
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
	if sm.CurrentState == StateMainMenu {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StateTitle
		sm.TurnState = TurnPlayerInput
		sm.TurnNumber = 0
		return true
	}
	return false
}

// ReturnToMainMenu transitions to main menu from valid states.
func (sm *StateManager) ReturnToMainMenu() bool {
	if sm.CurrentState == StatePaused || sm.CurrentState == StateGameOver {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StateMainMenu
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
	if sm.CurrentState == StatePlaying || sm.CurrentState == StateCombat {
		sm.PreviousState = sm.CurrentState
		sm.CurrentState = StateInventory
	} else if sm.CurrentState == StateInventory {
		sm.CurrentState = sm.PreviousState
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

// EnterCombat transitions to combat state with the given participants.
func (sm *StateManager) EnterCombat(participants []*Entity) bool {
	if sm.CurrentState != StatePlaying {
		return false
	}

	sm.PreviousState = sm.CurrentState
	sm.CurrentState = StateCombat
	sm.Combat.StartCombat(participants)
	sm.AddMessage("Combat begins!")

	return true
}

// ExitCombat transitions out of combat back to playing state.
func (sm *StateManager) ExitCombat() {
	if sm.CurrentState != StateCombat {
		return
	}

	sm.Combat.EndCombat()
	sm.PreviousState = sm.CurrentState
	sm.CurrentState = StatePlaying
}

// IsInCombat returns true if currently in combat state.
func (sm *StateManager) IsInCombat() bool {
	return sm.CurrentState == StateCombat && sm.Combat.IsActive()
}

// GetCombatPhase returns the current combat phase.
func (sm *StateManager) GetCombatPhase() CombatPhase {
	if sm.Combat == nil {
		return CombatPhaseNone
	}
	return sm.Combat.Phase
}

// IsCombatPlayerTurn returns true if it's the player's turn in combat.
func (sm *StateManager) IsCombatPlayerTurn() bool {
	return sm.CurrentState == StateCombat && sm.Combat.IsPlayerTurn()
}

// HandleCombatVictory processes combat victory and returns to playing state.
func (sm *StateManager) HandleCombatVictory() {
	if sm.Combat.Phase != CombatPhaseVictory {
		return
	}

	sm.AddMessage("Victory!")
	sm.ExitCombat()
}

// HandleCombatDefeat processes combat defeat and transitions to game over.
func (sm *StateManager) HandleCombatDefeat() {
	if sm.Combat.Phase != CombatPhaseDefeat {
		return
	}

	sm.Combat.EndCombat()
	sm.PreviousState = sm.CurrentState
	sm.CurrentState = StateGameOver
}

// HandleCombatFlee processes fleeing from combat.
func (sm *StateManager) HandleCombatFlee() {
	if sm.Combat.Phase != CombatPhaseFlee {
		return
	}

	sm.AddMessage("You fled from combat!")
	sm.ExitCombat()
}
