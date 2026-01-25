package core

// CombatActionType represents the type of action in combat.
type CombatActionType int

const (
	// CombatActionNone represents no action.
	CombatActionNone CombatActionType = iota
	// CombatActionAttack is a basic attack action.
	CombatActionAttack
	// CombatActionDefend raises defense temporarily.
	CombatActionDefend
	// CombatActionUseItem uses a consumable item.
	CombatActionUseItem
	// CombatActionFlee attempts to escape combat.
	CombatActionFlee
	// CombatActionWait skips the turn.
	CombatActionWait
	// CombatActionMove moves during combat.
	CombatActionMove
	// CombatActionSpecial uses a special ability.
	CombatActionSpecial
)

// String returns a human-readable name for the combat action type.
func (t CombatActionType) String() string {
	switch t {
	case CombatActionNone:
		return "None"
	case CombatActionAttack:
		return "Attack"
	case CombatActionDefend:
		return "Defend"
	case CombatActionUseItem:
		return "Use Item"
	case CombatActionFlee:
		return "Flee"
	case CombatActionWait:
		return "Wait"
	case CombatActionMove:
		return "Move"
	case CombatActionSpecial:
		return "Special"
	default:
		return "Unknown"
	}
}

// CombatAction represents an action to be executed in combat.
type CombatAction struct {
	Type     CombatActionType
	Actor    *Entity       // Who is performing the action
	Target   *Entity       // Target of the action (for attack, etc.)
	Item     *Entity       // Item to use (for CombatActionUseItem)
	TargetX  int           // Target position X (for movement)
	TargetY  int           // Target position Y (for movement)
	Priority int           // Higher priority executes first
}

// NewCombatAction creates a new combat action.
func NewCombatAction(actionType CombatActionType, actor *Entity) *CombatAction {
	return &CombatAction{
		Type:     actionType,
		Actor:    actor,
		Priority: 0,
	}
}

// WithTarget sets the target for the action.
func (ca *CombatAction) WithTarget(target *Entity) *CombatAction {
	ca.Target = target
	return ca
}

// WithItem sets the item for the action.
func (ca *CombatAction) WithItem(item *Entity) *CombatAction {
	ca.Item = item
	return ca
}

// WithPosition sets the target position for movement.
func (ca *CombatAction) WithPosition(x, y int) *CombatAction {
	ca.TargetX = x
	ca.TargetY = y
	return ca
}

// WithPriority sets the priority for the action.
func (ca *CombatAction) WithPriority(priority int) *CombatAction {
	ca.Priority = priority
	return ca
}

// IsValid returns true if the action has required components.
func (ca *CombatAction) IsValid() bool {
	if ca.Actor == nil || !ca.Actor.IsAlive() {
		return false
	}

	switch ca.Type {
	case CombatActionNone:
		return false
	case CombatActionAttack:
		return ca.Target != nil && ca.Target.IsAlive()
	case CombatActionUseItem:
		return ca.Item != nil
	case CombatActionMove:
		return true // Position validation done elsewhere
	default:
		return true
	}
}

// ActionQueue manages a queue of combat actions.
type ActionQueue struct {
	Actions []*CombatAction
}

// NewActionQueue creates a new action queue.
func NewActionQueue() *ActionQueue {
	return &ActionQueue{
		Actions: make([]*CombatAction, 0),
	}
}

// Enqueue adds an action to the queue.
func (aq *ActionQueue) Enqueue(action *CombatAction) {
	if action == nil {
		return
	}
	aq.Actions = append(aq.Actions, action)
}

// Dequeue removes and returns the next action from the queue.
func (aq *ActionQueue) Dequeue() *CombatAction {
	if len(aq.Actions) == 0 {
		return nil
	}

	action := aq.Actions[0]
	aq.Actions = aq.Actions[1:]
	return action
}

// Peek returns the next action without removing it.
func (aq *ActionQueue) Peek() *CombatAction {
	if len(aq.Actions) == 0 {
		return nil
	}
	return aq.Actions[0]
}

// IsEmpty returns true if the queue is empty.
func (aq *ActionQueue) IsEmpty() bool {
	return len(aq.Actions) == 0
}

// Clear removes all actions from the queue.
func (aq *ActionQueue) Clear() {
	aq.Actions = make([]*CombatAction, 0)
}

// Count returns the number of actions in the queue.
func (aq *ActionQueue) Count() int {
	return len(aq.Actions)
}

// RemoveActionsFor removes all actions for a specific entity.
func (aq *ActionQueue) RemoveActionsFor(entityID EntityID) {
	filtered := make([]*CombatAction, 0, len(aq.Actions))
	for _, action := range aq.Actions {
		if action.Actor != nil && action.Actor.ID != entityID {
			filtered = append(filtered, action)
		}
	}
	aq.Actions = filtered
}

// GetActionsFor returns all actions for a specific entity.
func (aq *ActionQueue) GetActionsFor(entityID EntityID) []*CombatAction {
	var result []*CombatAction
	for _, action := range aq.Actions {
		if action.Actor != nil && action.Actor.ID == entityID {
			result = append(result, action)
		}
	}
	return result
}

// HasActionFor returns true if the queue has an action for the given entity.
func (aq *ActionQueue) HasActionFor(entityID EntityID) bool {
	for _, action := range aq.Actions {
		if action.Actor != nil && action.Actor.ID == entityID {
			return true
		}
	}
	return false
}
