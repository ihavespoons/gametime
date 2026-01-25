package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateInitiative(t *testing.T) {
	tests := []struct {
		name       string
		entityType EntityType
		attack     int
		defense    int
		expected   int
	}{
		{"player with stats", EntityTypePlayer, 10, 6, 13}, // (10+6)/2 + 5 = 13
		{"enemy with stats", EntityTypeEnemy, 10, 6, 8},    // (10+6)/2 = 8
		{"high stats", EntityTypeEnemy, 20, 10, 15},        // (20+10)/2 = 15
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := NewEntity(1, tt.entityType, "Test").WithStats(100, tt.attack, tt.defense)
			init := CalculateInitiative(entity)
			assert.Equal(t, tt.expected, init)
		})
	}
}

func TestCalculateInitiative_NilEntity(t *testing.T) {
	assert.Equal(t, 0, CalculateInitiative(nil))

	entity := NewEntity(1, EntityTypeEnemy, "Test")
	assert.Equal(t, 0, CalculateInitiative(entity)) // No stats
}

func TestNewTurnOrder(t *testing.T) {
	to := NewTurnOrder()

	assert.NotNil(t, to)
	assert.Empty(t, to.Participants)
	assert.Equal(t, 0, to.CurrentIndex)
	assert.Equal(t, 1, to.RoundNumber)
}

func TestTurnOrder_AddParticipant(t *testing.T) {
	to := NewTurnOrder()
	entity1 := NewEntity(1, EntityTypePlayer, "Player").WithStats(100, 10, 5)
	entity2 := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 8, 4)

	to.AddParticipant(entity1)
	to.AddParticipant(entity2)

	assert.Equal(t, 2, to.Count())

	// Should not add duplicates
	to.AddParticipant(entity1)
	assert.Equal(t, 2, to.Count())

	// Should not add nil
	to.AddParticipant(nil)
	assert.Equal(t, 2, to.Count())
}

func TestTurnOrder_SortsByInitiative(t *testing.T) {
	to := NewTurnOrder()

	// Create entities with different initiative values
	slowEnemy := NewEntity(1, EntityTypeEnemy, "Slow").WithStats(50, 4, 2)   // Init: 3
	fastEnemy := NewEntity(2, EntityTypeEnemy, "Fast").WithStats(50, 20, 10) // Init: 15
	player := NewEntity(3, EntityTypePlayer, "Hero").WithStats(100, 10, 6)   // Init: 13

	// Add in random order
	to.AddParticipant(slowEnemy)
	to.AddParticipant(player)
	to.AddParticipant(fastEnemy)

	// Should be sorted by initiative (highest first)
	assert.Equal(t, fastEnemy.ID, to.Participants[0].Entity.ID)
	assert.Equal(t, player.ID, to.Participants[1].Entity.ID)
	assert.Equal(t, slowEnemy.ID, to.Participants[2].Entity.ID)
}

func TestTurnOrder_PlayerWinsTies(t *testing.T) {
	to := NewTurnOrder()

	// Create player and enemy with same attack/defense
	enemy := NewEntity(1, EntityTypeEnemy, "Enemy").WithStats(50, 10, 10) // Init: 10
	player := NewEntity(2, EntityTypePlayer, "Hero").WithStats(100, 5, 5) // Init: 10 (5+5=10/2=5 + 5 = 10)

	to.AddParticipant(enemy)
	to.AddParticipant(player)

	// Player should be first due to tie-breaking
	assert.Equal(t, player.ID, to.Participants[0].Entity.ID)
}

func TestTurnOrder_RemoveParticipant(t *testing.T) {
	to := NewTurnOrder()
	entity1 := NewEntity(1, EntityTypePlayer, "Player").WithStats(100, 10, 5)
	entity2 := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 8, 4)

	to.AddParticipant(entity1)
	to.AddParticipant(entity2)
	assert.Equal(t, 2, to.Count())

	to.RemoveParticipant(entity1.ID)
	assert.Equal(t, 1, to.Count())
	assert.Nil(t, to.GetParticipant(entity1.ID))
}

func TestTurnOrder_GetCurrentEntity(t *testing.T) {
	to := NewTurnOrder()
	assert.Nil(t, to.GetCurrentEntity())

	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	to.AddParticipant(player)

	current := to.GetCurrentEntity()
	assert.NotNil(t, current)
	assert.Equal(t, player.ID, current.ID)
}

func TestTurnOrder_AdvanceToNext(t *testing.T) {
	to := NewTurnOrder()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 20, 10) // Higher init
	enemy := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 5, 5)     // Lower init

	to.AddParticipant(player)
	to.AddParticipant(enemy)

	// Player should be first
	assert.Equal(t, player.ID, to.GetCurrentEntity().ID)

	// Advance to next
	newRound := to.AdvanceToNext()
	assert.False(t, newRound)
	assert.Equal(t, enemy.ID, to.GetCurrentEntity().ID)

	// Advance again - should start new round
	newRound = to.AdvanceToNext()
	assert.True(t, newRound)
	assert.Equal(t, 2, to.RoundNumber)
	assert.Equal(t, player.ID, to.GetCurrentEntity().ID)
}

func TestTurnOrder_IsPlayerTurn(t *testing.T) {
	to := NewTurnOrder()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 20, 10)
	enemy := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 5, 5)

	to.AddParticipant(player)
	to.AddParticipant(enemy)

	assert.True(t, to.IsPlayerTurn())

	to.AdvanceToNext()
	assert.False(t, to.IsPlayerTurn())
}

func TestTurnOrder_Clear(t *testing.T) {
	to := NewTurnOrder()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	to.AddParticipant(player)
	to.RoundNumber = 5

	to.Clear()

	assert.Empty(t, to.Participants)
	assert.Equal(t, 0, to.CurrentIndex)
	assert.Equal(t, 1, to.RoundNumber)
}

func TestTurnOrder_GetRemainingParticipants(t *testing.T) {
	to := NewTurnOrder()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 20, 10)
	enemy := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 5, 5)

	to.AddParticipant(player)
	to.AddParticipant(enemy)

	remaining := to.GetRemainingParticipants()
	assert.Equal(t, 2, len(remaining))

	// Mark player as acted
	to.Participants[0].HasActed = true
	remaining = to.GetRemainingParticipants()
	assert.Equal(t, 1, len(remaining))
	assert.Equal(t, enemy.ID, remaining[0].ID)
}

func TestTurnOrder_RemoveDeadParticipants(t *testing.T) {
	to := NewTurnOrder()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 20, 10)
	enemy := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 5, 5)

	to.AddParticipant(player)
	to.AddParticipant(enemy)

	// Kill the enemy
	enemy.Stats.Health = 0

	to.RemoveDeadParticipants()

	assert.Equal(t, 1, to.Count())
	assert.Equal(t, player.ID, to.Participants[0].Entity.ID)
}

func TestTurnOrder_UpdateInitiative(t *testing.T) {
	to := NewTurnOrder()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 20, 10) // Initially faster

	to.AddParticipant(player)
	to.AddParticipant(enemy)

	// Enemy should be first
	assert.Equal(t, enemy.ID, to.Participants[0].Entity.ID)

	// Buff player's attack
	player.Stats.Attack = 30

	to.UpdateInitiative()

	// Now player should be first
	assert.Equal(t, player.ID, to.Participants[0].Entity.ID)
}
