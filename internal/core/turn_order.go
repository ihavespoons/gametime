package core

import "sort"

// Initiative represents an entity's turn order priority.
// Higher values go first.
type Initiative struct {
	Entity   *Entity
	Value    int  // Initiative value (higher = goes first)
	HasActed bool // Whether this entity has acted this round
}

// TurnOrder manages turn order for combat encounters.
// It handles initiative calculation, turn cycling, and round management.
type TurnOrder struct {
	Participants []*Initiative
	CurrentIndex int
	RoundNumber  int
}

// NewTurnOrder creates a new turn order manager.
func NewTurnOrder() *TurnOrder {
	return &TurnOrder{
		Participants: make([]*Initiative, 0),
		CurrentIndex: 0,
		RoundNumber:  1,
	}
}

// CalculateInitiative computes initiative value for an entity.
// Formula: (Attack + Defense) / 2 + bonus for player
// This provides a simple speed-like stat based on combat capabilities.
func CalculateInitiative(entity *Entity) int {
	if entity == nil || entity.Stats == nil {
		return 0
	}

	base := (entity.GetTotalAttack() + entity.GetTotalDefense()) / 2

	// Player gets a slight initiative bonus
	if entity.Type == EntityTypePlayer {
		base += 5
	}

	return base
}

// AddParticipant adds an entity to the turn order.
func (to *TurnOrder) AddParticipant(entity *Entity) {
	if entity == nil {
		return
	}

	// Check if already in turn order
	for _, p := range to.Participants {
		if p.Entity.ID == entity.ID {
			return
		}
	}

	initiative := &Initiative{
		Entity:   entity,
		Value:    CalculateInitiative(entity),
		HasActed: false,
	}

	to.Participants = append(to.Participants, initiative)
	to.sortByInitiative()
}

// RemoveParticipant removes an entity from the turn order.
func (to *TurnOrder) RemoveParticipant(entityID EntityID) {
	for i, p := range to.Participants {
		if p.Entity.ID == entityID {
			to.Participants = append(to.Participants[:i], to.Participants[i+1:]...)

			// Adjust current index if needed
			if to.CurrentIndex >= len(to.Participants) && len(to.Participants) > 0 {
				to.CurrentIndex = 0
			}
			return
		}
	}
}

// GetCurrentEntity returns the entity whose turn it currently is.
func (to *TurnOrder) GetCurrentEntity() *Entity {
	if len(to.Participants) == 0 {
		return nil
	}

	if to.CurrentIndex >= len(to.Participants) {
		to.CurrentIndex = 0
	}

	return to.Participants[to.CurrentIndex].Entity
}

// AdvanceToNext moves to the next entity in turn order.
// Returns true if a new round has begun.
func (to *TurnOrder) AdvanceToNext() bool {
	if len(to.Participants) == 0 {
		return false
	}

	// Mark current as acted
	if to.CurrentIndex < len(to.Participants) {
		to.Participants[to.CurrentIndex].HasActed = true
	}

	// Find next entity that hasn't acted
	startIndex := to.CurrentIndex
	for {
		to.CurrentIndex = (to.CurrentIndex + 1) % len(to.Participants)

		// If we've looped back to start or found someone who hasn't acted
		if to.CurrentIndex == startIndex {
			// Everyone has acted - start new round
			return to.StartNewRound()
		}

		if !to.Participants[to.CurrentIndex].HasActed {
			break
		}
	}

	return false
}

// StartNewRound begins a new round, resetting all HasActed flags.
func (to *TurnOrder) StartNewRound() bool {
	if len(to.Participants) == 0 {
		return false
	}

	to.RoundNumber++
	to.CurrentIndex = 0

	for _, p := range to.Participants {
		p.HasActed = false
	}

	// Re-sort in case initiative changed (e.g., from buffs/debuffs)
	to.sortByInitiative()

	return true
}

// sortByInitiative sorts participants by initiative value (highest first).
func (to *TurnOrder) sortByInitiative() {
	sort.Slice(to.Participants, func(i, j int) bool {
		// Higher initiative goes first
		if to.Participants[i].Value != to.Participants[j].Value {
			return to.Participants[i].Value > to.Participants[j].Value
		}
		// Player wins ties
		if to.Participants[i].Entity.Type == EntityTypePlayer {
			return true
		}
		if to.Participants[j].Entity.Type == EntityTypePlayer {
			return false
		}
		// Otherwise sort by entity ID for consistency
		return to.Participants[i].Entity.ID < to.Participants[j].Entity.ID
	})
}

// IsEmpty returns true if there are no participants.
func (to *TurnOrder) IsEmpty() bool {
	return len(to.Participants) == 0
}

// Count returns the number of participants.
func (to *TurnOrder) Count() int {
	return len(to.Participants)
}

// GetParticipant returns a participant by entity ID.
func (to *TurnOrder) GetParticipant(entityID EntityID) *Initiative {
	for _, p := range to.Participants {
		if p.Entity.ID == entityID {
			return p
		}
	}
	return nil
}

// Clear removes all participants and resets the turn order.
func (to *TurnOrder) Clear() {
	to.Participants = make([]*Initiative, 0)
	to.CurrentIndex = 0
	to.RoundNumber = 1
}

// IsPlayerTurn returns true if it's currently the player's turn.
func (to *TurnOrder) IsPlayerTurn() bool {
	current := to.GetCurrentEntity()
	return current != nil && current.Type == EntityTypePlayer
}

// GetRemainingParticipants returns entities that haven't acted this round.
func (to *TurnOrder) GetRemainingParticipants() []*Entity {
	var remaining []*Entity
	for _, p := range to.Participants {
		if !p.HasActed && p.Entity.IsAlive() {
			remaining = append(remaining, p.Entity)
		}
	}
	return remaining
}

// UpdateInitiative recalculates initiative for all participants.
// Useful after stat changes from level-ups or equipment changes.
func (to *TurnOrder) UpdateInitiative() {
	for _, p := range to.Participants {
		p.Value = CalculateInitiative(p.Entity)
	}
	to.sortByInitiative()
}

// RemoveDeadParticipants removes entities that are no longer alive.
func (to *TurnOrder) RemoveDeadParticipants() {
	alive := make([]*Initiative, 0, len(to.Participants))
	for _, p := range to.Participants {
		if p.Entity.IsAlive() {
			alive = append(alive, p)
		}
	}

	// Check if current entity was removed
	currentEntity := to.GetCurrentEntity()
	to.Participants = alive

	// Adjust current index if needed
	if len(to.Participants) > 0 {
		// Try to find the current entity in new list
		found := false
		for i, p := range to.Participants {
			if currentEntity != nil && p.Entity.ID == currentEntity.ID {
				to.CurrentIndex = i
				found = true
				break
			}
		}
		if !found {
			to.CurrentIndex = 0
		}
	} else {
		to.CurrentIndex = 0
	}
}
