package core

// CombatPhase represents the current phase of combat.
type CombatPhase int

const (
	// CombatPhaseNone means no active combat.
	CombatPhaseNone CombatPhase = iota
	// CombatPhaseInitiative is the phase where turn order is determined.
	CombatPhaseInitiative
	// CombatPhasePlayerTurn is waiting for player action selection.
	CombatPhasePlayerTurn
	// CombatPhaseEnemyTurn is processing enemy AI actions.
	CombatPhaseEnemyTurn
	// CombatPhaseExecution is executing queued actions.
	CombatPhaseExecution
	// CombatPhaseResolution is resolving combat effects and checking for end.
	CombatPhaseResolution
	// CombatPhaseVictory is when all enemies are defeated.
	CombatPhaseVictory
	// CombatPhaseDefeat is when the player dies.
	CombatPhaseDefeat
	// CombatPhaseFlee is when the player successfully escapes.
	CombatPhaseFlee
)

// String returns a human-readable name for the combat phase.
func (p CombatPhase) String() string {
	switch p {
	case CombatPhaseNone:
		return "None"
	case CombatPhaseInitiative:
		return "Initiative"
	case CombatPhasePlayerTurn:
		return "Player Turn"
	case CombatPhaseEnemyTurn:
		return "Enemy Turn"
	case CombatPhaseExecution:
		return "Execution"
	case CombatPhaseResolution:
		return "Resolution"
	case CombatPhaseVictory:
		return "Victory"
	case CombatPhaseDefeat:
		return "Defeat"
	case CombatPhaseFlee:
		return "Flee"
	default:
		return "Unknown"
	}
}

// CombatResult represents the outcome of a combat interaction.
type CombatResult struct {
	Attacker     *Entity
	Defender     *Entity
	Damage       int
	DefenderDied bool
	WasCritical  bool // Critical hit for extra damage
	WasBlocked   bool // Attack was partially blocked
	WasDodged    bool // Attack was dodged entirely
	Message      string
}

// CombatState manages an active combat encounter.
type CombatState struct {
	Phase       CombatPhase
	TurnOrder   *TurnOrder
	ActionQueue *ActionQueue
	Combatants  []*Entity
	Messages    []string

	// Temporary combat effects
	DefendingEntities map[EntityID]bool // Entities that chose to defend this round
}

// NewCombatState creates a new combat state.
func NewCombatState() *CombatState {
	return &CombatState{
		Phase:             CombatPhaseNone,
		TurnOrder:         NewTurnOrder(),
		ActionQueue:       NewActionQueue(),
		Combatants:        make([]*Entity, 0),
		Messages:          make([]string, 0),
		DefendingEntities: make(map[EntityID]bool),
	}
}

// StartCombat initializes combat with the given participants.
func (cs *CombatState) StartCombat(participants []*Entity) {
	cs.Clear()
	cs.Phase = CombatPhaseInitiative

	for _, p := range participants {
		if p != nil && p.IsAlive() {
			cs.Combatants = append(cs.Combatants, p)
			cs.TurnOrder.AddParticipant(p)
		}
	}

	cs.AddMessage("Combat begins!")
	cs.Phase = CombatPhasePlayerTurn
}

// EndCombat cleans up and ends the combat encounter.
func (cs *CombatState) EndCombat() {
	cs.Phase = CombatPhaseNone
	cs.Clear()
}

// Clear resets the combat state.
func (cs *CombatState) Clear() {
	cs.TurnOrder.Clear()
	cs.ActionQueue.Clear()
	cs.Combatants = make([]*Entity, 0)
	cs.Messages = make([]string, 0)
	cs.DefendingEntities = make(map[EntityID]bool)
}

// AddMessage adds a message to the combat log.
func (cs *CombatState) AddMessage(msg string) {
	cs.Messages = append(cs.Messages, msg)
	// Keep only the last 50 messages
	if len(cs.Messages) > 50 {
		cs.Messages = cs.Messages[len(cs.Messages)-50:]
	}
}

// GetRecentMessages returns the most recent combat messages.
func (cs *CombatState) GetRecentMessages(count int) []string {
	if count >= len(cs.Messages) {
		return cs.Messages
	}
	return cs.Messages[len(cs.Messages)-count:]
}

// IsActive returns true if combat is currently active.
func (cs *CombatState) IsActive() bool {
	return cs.Phase != CombatPhaseNone &&
		cs.Phase != CombatPhaseVictory &&
		cs.Phase != CombatPhaseDefeat &&
		cs.Phase != CombatPhaseFlee
}

// IsPlayerTurn returns true if it's the player's turn.
func (cs *CombatState) IsPlayerTurn() bool {
	return cs.Phase == CombatPhasePlayerTurn && cs.TurnOrder.IsPlayerTurn()
}

// GetCurrentActor returns the entity whose turn it is.
func (cs *CombatState) GetCurrentActor() *Entity {
	return cs.TurnOrder.GetCurrentEntity()
}

// SetDefending marks an entity as defending this round.
func (cs *CombatState) SetDefending(entityID EntityID) {
	cs.DefendingEntities[entityID] = true
}

// IsDefending returns true if the entity is defending this round.
func (cs *CombatState) IsDefending(entityID EntityID) bool {
	return cs.DefendingEntities[entityID]
}

// ClearDefending clears all defending flags (called at start of new round).
func (cs *CombatState) ClearDefending() {
	cs.DefendingEntities = make(map[EntityID]bool)
}

// RemoveCombatant removes an entity from combat.
func (cs *CombatState) RemoveCombatant(entityID EntityID) {
	cs.TurnOrder.RemoveParticipant(entityID)
	cs.ActionQueue.RemoveActionsFor(entityID)

	// Remove from combatants list
	for i, c := range cs.Combatants {
		if c.ID == entityID {
			cs.Combatants = append(cs.Combatants[:i], cs.Combatants[i+1:]...)
			break
		}
	}
}

// GetLivingEnemies returns all living enemy combatants.
func (cs *CombatState) GetLivingEnemies() []*Entity {
	var enemies []*Entity
	for _, c := range cs.Combatants {
		if c.Type == EntityTypeEnemy && c.IsAlive() {
			enemies = append(enemies, c)
		}
	}
	return enemies
}

// CheckCombatEnd checks if combat should end and updates phase accordingly.
func (cs *CombatState) CheckCombatEnd(player *Entity) bool {
	// Check player defeat
	if player == nil || !player.IsAlive() {
		cs.Phase = CombatPhaseDefeat
		cs.AddMessage("You have been defeated!")
		return true
	}

	// Check victory (all enemies dead)
	enemies := cs.GetLivingEnemies()
	if len(enemies) == 0 {
		cs.Phase = CombatPhaseVictory
		cs.AddMessage("Victory! All enemies defeated!")
		return true
	}

	return false
}

// AdvancePhase moves to the next combat phase.
func (cs *CombatState) AdvancePhase() {
	switch cs.Phase {
	case CombatPhasePlayerTurn:
		cs.Phase = CombatPhaseExecution
	case CombatPhaseEnemyTurn:
		cs.Phase = CombatPhaseExecution
	case CombatPhaseExecution:
		cs.Phase = CombatPhaseResolution
	case CombatPhaseResolution:
		// Determine next turn
		newRound := cs.TurnOrder.AdvanceToNext()
		if newRound {
			cs.ClearDefending() // Clear defend status at start of new round
		}

		current := cs.TurnOrder.GetCurrentEntity()
		if current != nil {
			if current.Type == EntityTypePlayer {
				cs.Phase = CombatPhasePlayerTurn
			} else {
				cs.Phase = CombatPhaseEnemyTurn
			}
		}
	}
}

// CalculateDamage computes damage dealt from attacker to defender.
// Uses the formula: damage = max(1, (attack + strength/2) - defense/2)
// Includes equipment bonuses and strength modifier.
func CalculateDamage(attacker, defender *Entity) int {
	if attacker.Stats == nil || defender.Stats == nil {
		return 0
	}

	// Use total attack and defense (includes equipment bonuses)
	attack := attacker.GetTotalAttack()
	defense := defender.GetTotalDefense()
	strength := attacker.GetTotalStrength()

	// Strength adds bonus damage (half of strength value)
	damage := attack + strength/2 - defense/2
	if damage < 1 {
		damage = 1 // Minimum damage
	}
	return damage
}

// Attack performs a combat interaction between attacker and defender.
// Returns the result of the combat.
func Attack(attacker, defender *Entity) CombatResult {
	result := CombatResult{
		Attacker: attacker,
		Defender: defender,
	}

	if attacker.Stats == nil || defender.Stats == nil {
		result.Message = "Invalid combat participants"
		return result
	}

	if !attacker.IsAlive() {
		result.Message = attacker.Name + " cannot attack (dead)"
		return result
	}

	if !defender.IsAlive() {
		result.Message = defender.Name + " is already dead"
		return result
	}

	result.Damage = CalculateDamage(attacker, defender)
	defender.TakeDamage(result.Damage)

	if !defender.IsAlive() {
		result.DefenderDied = true
		result.Message = attacker.Name + " attacks " + defender.Name + " for " +
			Itoa(result.Damage) + " damage, killing them!"
	} else {
		result.Message = attacker.Name + " attacks " + defender.Name + " for " +
			Itoa(result.Damage) + " damage (" + Itoa(defender.Stats.Health) + " HP remaining)"
	}

	return result
}

// CalculateDamageWithModifiers computes damage with defending status considered.
// If defender is defending, they take 50% less damage.
func CalculateDamageWithModifiers(attacker, defender *Entity, defenderIsDefending bool) int {
	baseDamage := CalculateDamage(attacker, defender)

	if defenderIsDefending {
		// Defending reduces damage by 50%
		baseDamage = baseDamage / 2
		if baseDamage < 1 {
			baseDamage = 1
		}
	}

	return baseDamage
}

// AttackWithModifiers performs combat with additional modifiers.
func AttackWithModifiers(attacker, defender *Entity, defenderIsDefending bool) CombatResult {
	result := CombatResult{
		Attacker: attacker,
		Defender: defender,
	}

	if attacker.Stats == nil || defender.Stats == nil {
		result.Message = "Invalid combat participants"
		return result
	}

	if !attacker.IsAlive() {
		result.Message = attacker.Name + " cannot attack (dead)"
		return result
	}

	if !defender.IsAlive() {
		result.Message = defender.Name + " is already dead"
		return result
	}

	result.Damage = CalculateDamageWithModifiers(attacker, defender, defenderIsDefending)
	result.WasBlocked = defenderIsDefending

	defender.TakeDamage(result.Damage)

	if !defender.IsAlive() {
		result.DefenderDied = true
		if result.WasBlocked {
			result.Message = attacker.Name + " attacks " + defender.Name + " for " +
				Itoa(result.Damage) + " damage (blocked), killing them!"
		} else {
			result.Message = attacker.Name + " attacks " + defender.Name + " for " +
				Itoa(result.Damage) + " damage, killing them!"
		}
	} else {
		if result.WasBlocked {
			result.Message = attacker.Name + " attacks " + defender.Name + " for " +
				Itoa(result.Damage) + " damage (blocked) (" + Itoa(defender.Stats.Health) + " HP remaining)"
		} else {
			result.Message = attacker.Name + " attacks " + defender.Name + " for " +
				Itoa(result.Damage) + " damage (" + Itoa(defender.Stats.Health) + " HP remaining)"
		}
	}

	return result
}

// CalculateFleeChance calculates the chance of fleeing (0-100).
// Based on player speed vs enemy speed approximation.
func CalculateFleeChance(player *Entity, enemies []*Entity) int {
	if player == nil || player.Stats == nil {
		return 0
	}

	playerSpeed := player.GetTotalDefense() // Use defense as a proxy for agility

	avgEnemySpeed := 0
	if len(enemies) > 0 {
		for _, e := range enemies {
			if e != nil && e.Stats != nil {
				avgEnemySpeed += e.GetTotalDefense()
			}
		}
		avgEnemySpeed /= len(enemies)
	}

	// Base flee chance: 50% + (player speed - avg enemy speed) * 5%
	chance := 50 + (playerSpeed-avgEnemySpeed)*5

	// Clamp between 10% and 90%
	if chance < 10 {
		chance = 10
	}
	if chance > 90 {
		chance = 90
	}

	return chance
}

// ExperienceForKill calculates experience gained for killing an entity.
// Base formula: 10 * enemy level + enemy attack + enemy defense
func ExperienceForKill(enemy *Entity) int {
	if enemy.Stats == nil {
		return 10
	}

	level := 1
	if enemy.Experience != nil {
		level = enemy.Experience.Level
	}

	return 10*level + enemy.Stats.Attack + enemy.Stats.Defense
}

// TotalExperienceForCombat calculates total XP for defeating multiple enemies.
func TotalExperienceForCombat(enemies []*Entity) int {
	total := 0
	for _, e := range enemies {
		total += ExperienceForKill(e)
	}
	return total
}

// Itoa is a simple integer to string converter
func Itoa(n int) string {
	if n == 0 {
		return "0"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}

	if negative {
		digits = append([]byte{'-'}, digits...)
	}

	return string(digits)
}

// ExecuteCombatAction executes a single combat action and returns the result.
func ExecuteCombatAction(action *CombatAction, combatState *CombatState) CombatResult {
	result := CombatResult{}

	if action == nil || action.Actor == nil {
		result.Message = "Invalid action"
		return result
	}

	switch action.Type {
	case CombatActionAttack:
		if action.Target == nil {
			result.Message = action.Actor.Name + " has no target"
			return result
		}
		defenderDefending := combatState != nil && combatState.IsDefending(action.Target.ID)
		result = AttackWithModifiers(action.Actor, action.Target, defenderDefending)

	case CombatActionDefend:
		if combatState != nil {
			combatState.SetDefending(action.Actor.ID)
		}
		result.Message = action.Actor.Name + " takes a defensive stance"

	case CombatActionUseItem:
		if action.Item != nil && action.Actor.UseItem(action.Item.ID) {
			result.Message = action.Actor.Name + " uses " + action.Item.Name
		} else {
			result.Message = action.Actor.Name + " failed to use item"
		}

	case CombatActionWait:
		result.Message = action.Actor.Name + " waits"

	case CombatActionFlee:
		result.Message = action.Actor.Name + " attempts to flee"
		// Actual flee logic handled by game loop

	default:
		result.Message = action.Actor.Name + " does nothing"
	}

	return result
}
