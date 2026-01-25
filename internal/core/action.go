package core

// Action represents a player action.
type Action int

const (
	ActionNone Action = iota
	ActionMoveUp
	ActionMoveDown
	ActionMoveLeft
	ActionMoveRight
	ActionConfirm
	ActionCancel
	ActionPause
	ActionInventory
	ActionPickup
	ActionUseItem
	ActionDropItem
	ActionEquipItem
	ActionUnequipItem
	ActionSwitchMode // Switch between inventory/equipment modes
	ActionWait
	// Combat-specific actions
	ActionAttack  // Attack in combat
	ActionDefend  // Defend in combat
	ActionFlee    // Flee from combat
	ActionSpecial // Use special ability
	// Stair interaction
	ActionUseStairsUp   // Use stairs to go up (<)
	ActionUseStairsDown // Use stairs to go down (>)
)

// Direction represents a cardinal direction.
type Direction int

const (
	DirNone Direction = iota
	DirUp
	DirDown
	DirLeft
	DirRight
)

// DeltaX returns the x offset for this direction.
func (d Direction) DeltaX() int {
	switch d {
	case DirLeft:
		return -1
	case DirRight:
		return 1
	default:
		return 0
	}
}

// DeltaY returns the y offset for this direction.
func (d Direction) DeltaY() int {
	switch d {
	case DirUp:
		return -1
	case DirDown:
		return 1
	default:
		return 0
	}
}

// GetDirection returns the direction from a movement action.
func GetDirection(action Action) Direction {
	switch action {
	case ActionMoveUp:
		return DirUp
	case ActionMoveDown:
		return DirDown
	case ActionMoveLeft:
		return DirLeft
	case ActionMoveRight:
		return DirRight
	default:
		return DirNone
	}
}

// IsMovementAction returns true if the action is a movement action.
func IsMovementAction(action Action) bool {
	switch action {
	case ActionMoveUp, ActionMoveDown, ActionMoveLeft, ActionMoveRight:
		return true
	default:
		return false
	}
}

// IsCombatAction returns true if the action is a combat-specific action.
func IsCombatAction(action Action) bool {
	switch action {
	case ActionAttack, ActionDefend, ActionFlee, ActionSpecial:
		return true
	default:
		return false
	}
}
