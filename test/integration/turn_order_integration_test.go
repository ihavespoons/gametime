// Package integration contains integration tests for the game.
package integration

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTurnOrderInitiativeCalculation tests initiative calculation.
func TestTurnOrderInitiativeCalculation(t *testing.T) {
	em := core.NewEntityManager()

	// Create entities with different stats
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 8) // Attack 10, Defense 8

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 3) // Attack 5, Defense 3

	// Calculate initiatives
	playerInit := core.CalculateInitiative(player)
	enemyInit := core.CalculateInitiative(enemy)

	// Player should have higher initiative (better stats + player bonus)
	assert.Greater(t, playerInit, enemyInit)

	// Player gets +5 bonus, so:
	// Player: (10+8)/2 + 5 = 14
	// Enemy: (5+3)/2 = 4
	expectedPlayerInit := (10+8)/2 + 5
	expectedEnemyInit := (5 + 3) / 2

	assert.Equal(t, expectedPlayerInit, playerInit)
	assert.Equal(t, expectedEnemyInit, enemyInit)
}

// TestTurnOrderSorting tests that turn order is sorted by initiative.
func TestTurnOrderSorting(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 8)

	enemy1 := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 3)

	enemy2 := em.CreateEntity(core.EntityTypeEnemy, "Orc").
		WithStats(50, 8, 6)

	to := core.NewTurnOrder()
	to.AddParticipant(enemy1)
	to.AddParticipant(player)
	to.AddParticipant(enemy2)

	// First should be highest initiative (player with bonus)
	current := to.GetCurrentEntity()
	assert.Equal(t, player.ID, current.ID)
}

// TestTurnOrderCycling tests advancing through turn order.
func TestTurnOrderCycling(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	to := core.NewTurnOrder()
	to.AddParticipant(player)
	to.AddParticipant(enemy)

	// Record order of turns
	var turnOrder []core.EntityID
	turnOrder = append(turnOrder, to.GetCurrentEntity().ID)

	// Advance to next
	to.AdvanceToNext()
	turnOrder = append(turnOrder, to.GetCurrentEntity().ID)

	// Advance again - should start new round
	newRound := to.AdvanceToNext()
	assert.True(t, newRound)
	assert.Equal(t, 2, to.RoundNumber)

	// Should be back to first entity
	assert.Equal(t, turnOrder[0], to.GetCurrentEntity().ID)
}

// TestTurnOrderRemoveParticipant tests removing combatants.
func TestTurnOrderRemoveParticipant(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy1 := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	enemy2 := em.CreateEntity(core.EntityTypeEnemy, "Orc").
		WithStats(50, 8, 4)

	to := core.NewTurnOrder()
	to.AddParticipant(player)
	to.AddParticipant(enemy1)
	to.AddParticipant(enemy2)

	assert.Equal(t, 3, to.Count())

	// Remove enemy1
	to.RemoveParticipant(enemy1.ID)
	assert.Equal(t, 2, to.Count())

	// Verify enemy1 is not in turn order
	participant := to.GetParticipant(enemy1.ID)
	assert.Nil(t, participant)

	// Other participants still exist
	assert.NotNil(t, to.GetParticipant(player.ID))
	assert.NotNil(t, to.GetParticipant(enemy2.ID))
}

// TestTurnOrderRemoveDeadParticipants tests removing dead entities.
func TestTurnOrderRemoveDeadParticipants(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	to := core.NewTurnOrder()
	to.AddParticipant(player)
	to.AddParticipant(enemy)

	assert.Equal(t, 2, to.Count())

	// Kill enemy
	enemy.TakeDamage(100)
	assert.False(t, enemy.IsAlive())

	// Remove dead participants
	to.RemoveDeadParticipants()

	assert.Equal(t, 1, to.Count())
	assert.NotNil(t, to.GetParticipant(player.ID))
	assert.Nil(t, to.GetParticipant(enemy.ID))
}

// TestTurnOrderPlayerTurnDetection tests player turn detection.
func TestTurnOrderPlayerTurnDetection(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 50, 50) // High stats so enemy might go first

	to := core.NewTurnOrder()
	to.AddParticipant(player)
	to.AddParticipant(enemy)

	// Check if it's player's turn based on current entity
	if to.GetCurrentEntity().Type == core.EntityTypePlayer {
		assert.True(t, to.IsPlayerTurn())
	} else {
		assert.False(t, to.IsPlayerTurn())
	}
}

// TestActionQueueBasics tests action queue functionality.
func TestActionQueueBasics(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	aq := core.NewActionQueue()

	// Queue some actions
	action1 := &core.CombatAction{
		Type:   core.CombatActionAttack,
		Actor:  player,
		Target: enemy,
	}

	action2 := &core.CombatAction{
		Type:  core.CombatActionDefend,
		Actor: enemy,
	}

	aq.Enqueue(action1)
	aq.Enqueue(action2)

	assert.Equal(t, 2, aq.Count())

	// Dequeue should return in order
	dequeued := aq.Dequeue()
	require.NotNil(t, dequeued)
	assert.Equal(t, core.CombatActionAttack, dequeued.Type)
	assert.Equal(t, player.ID, dequeued.Actor.ID)

	dequeued = aq.Dequeue()
	require.NotNil(t, dequeued)
	assert.Equal(t, core.CombatActionDefend, dequeued.Type)

	// Queue should be empty now
	assert.Equal(t, 0, aq.Count())
	assert.Nil(t, aq.Dequeue())
}

// TestActionQueueRemoveActionsFor tests removing actions for a specific entity.
func TestActionQueueRemoveActionsFor(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy1 := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	enemy2 := em.CreateEntity(core.EntityTypeEnemy, "Orc").
		WithStats(50, 8, 4)

	aq := core.NewActionQueue()

	// Queue actions from different entities
	aq.Enqueue(&core.CombatAction{Type: core.CombatActionAttack, Actor: enemy1, Target: player})
	aq.Enqueue(&core.CombatAction{Type: core.CombatActionDefend, Actor: player})
	aq.Enqueue(&core.CombatAction{Type: core.CombatActionAttack, Actor: enemy2, Target: player})

	assert.Equal(t, 3, aq.Count())

	// Remove enemy1's actions
	aq.RemoveActionsFor(enemy1.ID)

	assert.Equal(t, 2, aq.Count())

	// Verify remaining actions
	action := aq.Dequeue()
	assert.Equal(t, player.ID, action.Actor.ID)

	action = aq.Dequeue()
	assert.Equal(t, enemy2.ID, action.Actor.ID)
}

// TestCombatStateWithTurnOrder tests combat state managing turn order.
func TestCombatStateWithTurnOrder(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	cs := core.NewCombatState()
	cs.StartCombat([]*core.Entity{player, enemy})

	// Both should be in turn order
	assert.Equal(t, 2, cs.TurnOrder.Count())
	assert.Equal(t, 2, len(cs.Combatants))

	// Should be active
	assert.True(t, cs.IsActive())

	// Current actor should exist
	current := cs.GetCurrentActor()
	assert.NotNil(t, current)
}

// TestCombatStateRemoveCombatant tests removing combatants from combat.
func TestCombatStateRemoveCombatant(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy1 := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	enemy2 := em.CreateEntity(core.EntityTypeEnemy, "Orc").
		WithStats(50, 8, 4)

	cs := core.NewCombatState()
	cs.StartCombat([]*core.Entity{player, enemy1, enemy2})

	assert.Equal(t, 3, cs.TurnOrder.Count())
	assert.Equal(t, 2, len(cs.GetLivingEnemies()))

	// Remove enemy1
	cs.RemoveCombatant(enemy1.ID)

	assert.Equal(t, 2, cs.TurnOrder.Count())
	assert.Equal(t, 1, len(cs.GetLivingEnemies()))
}

// TestCombatStateDefending tests defending status in combat.
func TestCombatStateDefending(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	cs := core.NewCombatState()
	cs.StartCombat([]*core.Entity{player})

	// Initially not defending
	assert.False(t, cs.IsDefending(player.ID))

	// Set defending
	cs.SetDefending(player.ID)
	assert.True(t, cs.IsDefending(player.ID))

	// Clear defending
	cs.ClearDefending()
	assert.False(t, cs.IsDefending(player.ID))
}

// TestFullCombatRound tests a full round of combat with turn order.
func TestFullCombatRound(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(50, 5, 2)

	cs := core.NewCombatState()
	cs.StartCombat([]*core.Entity{player, enemy})

	initialRound := cs.TurnOrder.RoundNumber
	entitiesActed := 0

	// Process full round
	for {
		current := cs.GetCurrentActor()
		if current == nil {
			break
		}

		// Simulate action
		if current.Type == core.EntityTypePlayer {
			// Player attacks
			result := core.Attack(player, enemy)
			cs.AddMessage(result.Message)
		} else {
			// Enemy attacks
			result := core.Attack(enemy, player)
			cs.AddMessage(result.Message)
		}

		entitiesActed++
		newRound := cs.TurnOrder.AdvanceToNext()

		if newRound {
			break
		}
	}

	// Should have advanced to next round
	assert.Equal(t, initialRound+1, cs.TurnOrder.RoundNumber)

	// Both entities should have acted
	assert.Equal(t, 2, entitiesActed)

	// Combat messages should exist
	messages := cs.GetRecentMessages(10)
	assert.GreaterOrEqual(t, len(messages), 2)
}

// TestTurnOrderUpdateInitiative tests initiative recalculation.
func TestTurnOrderUpdateInitiative(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5).
		WithEquipment().
		WithInventory(10)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 15, 15) // High stats to potentially beat player

	to := core.NewTurnOrder()
	to.AddParticipant(player)
	to.AddParticipant(enemy)

	// Get initial order
	initialFirst := to.GetCurrentEntity()

	// Boost player's stats significantly
	player.Stats.Attack += 50
	player.Stats.Defense += 50

	// Update initiative
	to.UpdateInitiative()

	// Player should now definitely be first with boosted stats
	assert.Equal(t, player.ID, to.GetCurrentEntity().ID)

	// If player was already first, reduce stats and test enemy going first
	if initialFirst.ID == player.ID {
		player.Stats.Attack = 1
		player.Stats.Defense = 1
		to.UpdateInitiative()

		// With terrible stats, player might still be first due to +5 bonus
		// but initiative values should have changed
		playerInit := to.GetParticipant(player.ID).Value
		enemyInit := to.GetParticipant(enemy.ID).Value

		// Player: (1+1)/2 + 5 = 6
		// Enemy: (15+15)/2 = 15
		assert.Equal(t, 6, playerInit)
		assert.Equal(t, 15, enemyInit)
	}
}

// TestGetRemainingParticipants tests getting entities that haven't acted.
func TestGetRemainingParticipants(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy1 := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	enemy2 := em.CreateEntity(core.EntityTypeEnemy, "Orc").
		WithStats(50, 8, 4)

	to := core.NewTurnOrder()
	to.AddParticipant(player)
	to.AddParticipant(enemy1)
	to.AddParticipant(enemy2)

	// All should be remaining at start
	remaining := to.GetRemainingParticipants()
	assert.Len(t, remaining, 3)

	// After first entity acts
	to.AdvanceToNext()
	remaining = to.GetRemainingParticipants()
	assert.Len(t, remaining, 2)

	// After second entity acts
	to.AdvanceToNext()
	remaining = to.GetRemainingParticipants()
	assert.Len(t, remaining, 1)
}

// TestCombatMessaging tests combat state message logging.
func TestCombatMessaging(t *testing.T) {
	cs := core.NewCombatState()

	// Add messages
	cs.AddMessage("Combat begins!")
	cs.AddMessage("Player attacks Goblin for 10 damage")
	cs.AddMessage("Goblin attacks Player for 5 damage")

	// Get recent messages (last 2)
	messages := cs.GetRecentMessages(2)
	assert.Len(t, messages, 2)
	// GetRecentMessages returns the last N messages in order
	assert.Contains(t, messages[0], "Player attacks Goblin")
	assert.Contains(t, messages[1], "Goblin attacks Player")

	// Get all messages
	allMessages := cs.GetRecentMessages(10)
	assert.Len(t, allMessages, 3)
	assert.Contains(t, allMessages[0], "Combat begins!")
	assert.Contains(t, allMessages[1], "Player attacks Goblin")
	assert.Contains(t, allMessages[2], "Goblin attacks Player")
}

// TestCombatPhaseAdvancementWithTurnOrder tests phase transitions.
func TestCombatPhaseAdvancementWithTurnOrder(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	cs := core.NewCombatState()
	cs.StartCombat([]*core.Entity{player, enemy})

	// Start at player turn (after initiative)
	assert.Equal(t, core.CombatPhasePlayerTurn, cs.Phase)

	// Player acts -> Execution
	cs.AdvancePhase()
	assert.Equal(t, core.CombatPhaseExecution, cs.Phase)

	// Execute -> Resolution
	cs.AdvancePhase()
	assert.Equal(t, core.CombatPhaseResolution, cs.Phase)

	// Resolution -> Next turn (advances turn order)
	cs.AdvancePhase()

	// Should be either PlayerTurn or EnemyTurn
	assert.True(t,
		cs.Phase == core.CombatPhasePlayerTurn ||
			cs.Phase == core.CombatPhaseEnemyTurn)
}
