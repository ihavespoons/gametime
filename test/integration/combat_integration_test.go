// Package integration contains integration tests for the game.
// These tests verify that multiple components work together correctly.
package integration

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCombatEncounterWorkflow tests a complete combat encounter from start to finish.
func TestCombatEncounterWorkflow(t *testing.T) {
	// Create entity manager
	em := core.NewEntityManager()

	// Create player with full equipment capability
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithExperience().
		WithInventory(10).
		WithEquipment()

	// Create enemy
	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithPosition(6, 5).
		WithStats(30, 5, 2).
		WithDefaultAI()

	// Create state manager and enter combat
	sm := core.NewStateManager()
	sm.StartGame()

	// Verify we can enter combat
	participants := []*core.Entity{player, enemy}
	assert.True(t, sm.EnterCombat(participants))
	assert.Equal(t, core.StateCombat, sm.CurrentState)
	assert.True(t, sm.IsInCombat())

	// Verify combat state is properly initialized
	assert.Equal(t, core.CombatPhasePlayerTurn, sm.GetCombatPhase())
	assert.Equal(t, 2, sm.Combat.TurnOrder.Count())

	// Simulate combat: player attacks enemy
	result := core.Attack(player, enemy)
	assert.True(t, result.Damage > 0)
	assert.Contains(t, result.Message, "attacks")

	// Verify enemy took damage
	assert.Less(t, enemy.Stats.Health, 30)

	// Continue attacking until enemy is dead
	for enemy.IsAlive() {
		core.Attack(player, enemy)
	}

	// Verify enemy is dead
	assert.False(t, enemy.IsAlive())
	assert.Equal(t, 0, enemy.Stats.Health)

	// Check combat end condition
	ended := sm.Combat.CheckCombatEnd(player)
	assert.True(t, ended)
	assert.Equal(t, core.CombatPhaseVictory, sm.Combat.Phase)

	// Handle victory and exit combat
	sm.HandleCombatVictory()
	assert.Equal(t, core.StatePlaying, sm.CurrentState)
	assert.False(t, sm.IsInCombat())
}

// TestCombatDefeatWorkflow tests player death in combat.
func TestCombatDefeatWorkflow(t *testing.T) {
	em := core.NewEntityManager()

	// Create weak player
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(20, 5, 2)

	// Create strong enemy
	enemy := em.CreateEntity(core.EntityTypeEnemy, "Dragon").
		WithPosition(6, 5).
		WithStats(100, 20, 10)

	sm := core.NewStateManager()
	sm.StartGame()

	participants := []*core.Entity{player, enemy}
	sm.EnterCombat(participants)

	// Enemy attacks player until dead
	for player.IsAlive() {
		core.Attack(enemy, player)
	}

	assert.False(t, player.IsAlive())

	// Check combat end for defeat
	ended := sm.Combat.CheckCombatEnd(player)
	assert.True(t, ended)
	assert.Equal(t, core.CombatPhaseDefeat, sm.Combat.Phase)

	// Handle defeat
	sm.HandleCombatDefeat()
	assert.Equal(t, core.StateGameOver, sm.CurrentState)
}

// TestMultiEnemyCombat tests combat with multiple enemies.
func TestMultiEnemyCombat(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 15, 8).
		WithExperience()

	// Create multiple enemies
	enemies := make([]*core.Entity, 3)
	for i := 0; i < 3; i++ {
		enemies[i] = em.CreateEntity(core.EntityTypeEnemy, "Goblin").
			WithPosition(6+i, 5).
			WithStats(20, 5, 2)
	}

	sm := core.NewStateManager()
	sm.StartGame()

	participants := append([]*core.Entity{player}, enemies...)
	sm.EnterCombat(participants)

	// Verify all participants are in turn order
	assert.Equal(t, 4, sm.Combat.TurnOrder.Count())
	assert.Equal(t, 3, len(sm.Combat.GetLivingEnemies()))

	// Kill each enemy one by one
	for _, enemy := range enemies {
		for enemy.IsAlive() {
			core.Attack(player, enemy)
		}
		// Remove dead combatant
		sm.Combat.RemoveCombatant(enemy.ID)
	}

	// Verify victory
	assert.Equal(t, 0, len(sm.Combat.GetLivingEnemies()))
	ended := sm.Combat.CheckCombatEnd(player)
	assert.True(t, ended)
	assert.Equal(t, core.CombatPhaseVictory, sm.Combat.Phase)
}

// TestDefendModifierInCombat tests defending reduces damage.
func TestDefendModifierInCombat(t *testing.T) {
	em := core.NewEntityManager()

	attacker := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(50, 10, 5)

	defender := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 8, 5)

	// Calculate normal damage
	normalDamage := core.CalculateDamage(attacker, defender)

	// Calculate damage with defender defending
	defendingDamage := core.CalculateDamageWithModifiers(attacker, defender, true)

	// Defending should reduce damage by ~50%
	assert.Less(t, defendingDamage, normalDamage)
	assert.Equal(t, normalDamage/2, defendingDamage)
}

// TestCombatExperienceReward tests experience is calculated correctly for kills.
func TestCombatExperienceReward(t *testing.T) {
	em := core.NewEntityManager()

	// Create player at level 1
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5).
		WithExperience()

	require.Equal(t, 1, player.Experience.Level)
	require.Equal(t, 0, player.Experience.Current)

	// Create enemies with different stats
	weakEnemy := em.CreateEntity(core.EntityTypeEnemy, "Rat").
		WithStats(10, 2, 1)

	strongEnemy := em.CreateEntity(core.EntityTypeEnemy, "Orc").
		WithStats(50, 10, 8).
		WithExperience()
	strongEnemy.Experience.Level = 3

	// Calculate experience
	weakXP := core.ExperienceForKill(weakEnemy)
	strongXP := core.ExperienceForKill(strongEnemy)

	// Stronger enemy should give more XP
	assert.Greater(t, strongXP, weakXP)

	// Test total XP for multiple enemies
	enemies := []*core.Entity{weakEnemy, strongEnemy}
	totalXP := core.TotalExperienceForCombat(enemies)
	assert.Equal(t, weakXP+strongXP, totalXP)

	// Award XP to player
	leveledUp, newLevel := player.GainExperience(totalXP)
	if leveledUp {
		assert.Equal(t, 2, newLevel)
	}
	assert.GreaterOrEqual(t, player.Experience.Current, 0)
}

// TestFleeChanceCalculation tests flee chance calculation.
func TestFleeChanceCalculation(t *testing.T) {
	em := core.NewEntityManager()

	// Fast player vs slow enemies
	fastPlayer := em.CreateEntity(core.EntityTypePlayer, "Rogue").
		WithStats(50, 5, 10) // High defense (used as speed proxy)

	slowEnemies := []*core.Entity{
		em.CreateEntity(core.EntityTypeEnemy, "Zombie").WithStats(50, 8, 2),
		em.CreateEntity(core.EntityTypeEnemy, "Zombie").WithStats(50, 8, 2),
	}

	fleeChance := core.CalculateFleeChance(fastPlayer, slowEnemies)
	assert.GreaterOrEqual(t, fleeChance, 10)
	assert.LessOrEqual(t, fleeChance, 90)

	// Slow player vs fast enemies
	slowPlayer := em.CreateEntity(core.EntityTypePlayer, "Warrior").
		WithStats(100, 15, 2) // Low defense

	fastEnemies := []*core.Entity{
		em.CreateEntity(core.EntityTypeEnemy, "Wolf").WithStats(30, 6, 8),
	}

	lowFleeChance := core.CalculateFleeChance(slowPlayer, fastEnemies)

	// Fast player should have better flee chance
	assert.Greater(t, fleeChance, lowFleeChance)
}

// TestCombatActionExecution tests combat action queue execution.
func TestCombatActionExecution(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5).
		WithInventory(10)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	cs := core.NewCombatState()
	cs.StartCombat([]*core.Entity{player, enemy})

	// Create and execute attack action
	attackAction := &core.CombatAction{
		Type:   core.CombatActionAttack,
		Actor:  player,
		Target: enemy,
	}

	result := core.ExecuteCombatAction(attackAction, cs)
	assert.Contains(t, result.Message, "attacks")
	assert.Greater(t, result.Damage, 0)

	// Create and execute defend action
	defendAction := &core.CombatAction{
		Type:  core.CombatActionDefend,
		Actor: player,
	}

	defendResult := core.ExecuteCombatAction(defendAction, cs)
	assert.Contains(t, defendResult.Message, "defensive stance")
	assert.True(t, cs.IsDefending(player.ID))

	// Create wait action
	waitAction := &core.CombatAction{
		Type:  core.CombatActionWait,
		Actor: player,
	}

	waitResult := core.ExecuteCombatAction(waitAction, cs)
	assert.Contains(t, waitResult.Message, "waits")
}

// TestCombatWithConsumables tests using items during combat.
func TestCombatWithConsumables(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10)

	// Create a health potion and add to inventory
	potion := em.CreateItem(core.ItemTypeHealthPotion, 0, 0)
	require.NotNil(t, potion)
	require.NotNil(t, potion.Consumable)

	player.PickupItem(potion)
	assert.Equal(t, 1, player.Inventory.Count())

	// Damage player first
	player.TakeDamage(50)
	assert.Equal(t, 50, player.Stats.Health)

	// Create combat state
	cs := core.NewCombatState()
	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").WithStats(30, 5, 2)
	cs.StartCombat([]*core.Entity{player, enemy})

	// Create use item action
	useItemAction := &core.CombatAction{
		Type:  core.CombatActionUseItem,
		Actor: player,
		Item:  potion,
	}

	result := core.ExecuteCombatAction(useItemAction, cs)
	assert.Contains(t, result.Message, "uses")

	// Player should be healed
	assert.Greater(t, player.Stats.Health, 50)

	// Potion should be consumed
	assert.Equal(t, 0, player.Inventory.Count())
}
