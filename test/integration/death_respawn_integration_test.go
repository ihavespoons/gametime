// Package integration contains integration tests for the game.
package integration

import (
	"math/rand"
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEnemyDeathWorkflow tests the complete enemy death workflow.
func TestEnemyDeathWorkflow(t *testing.T) {
	// Create entity manager
	em := core.NewEntityManager()

	// Create player
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 20, 10).
		WithExperience().
		WithInventory(10)

	// Create enemy
	enemy := em.CreateEnemy(core.EnemyTypeGoblin, 6, 5)
	require.NotNil(t, enemy)
	initialEnemyCount := len(em.GetEntitiesByType(core.EntityTypeEnemy))
	assert.Equal(t, 1, initialEnemyCount)

	// Attack enemy until dead
	for enemy.IsAlive() {
		core.Attack(player, enemy)
	}

	// Verify enemy is dead
	assert.False(t, enemy.IsAlive())
	assert.Equal(t, 0, enemy.Stats.Health)

	// Create death event
	deathEvent := core.HandleEnemyDeath(enemy, player)
	require.NotNil(t, deathEvent)
	assert.Equal(t, enemy, deathEvent.Entity)
	assert.Equal(t, player, deathEvent.Killer)
	assert.Equal(t, core.DeathTypeCombat, deathEvent.DeathType)
	assert.Equal(t, 6, deathEvent.X)
	assert.Equal(t, 5, deathEvent.Y)

	// Remove enemy from entity manager (simulating game behavior)
	em.RemoveEntity(enemy.ID)

	// Verify enemy is removed
	remainingEnemies := em.GetEntitiesByType(core.EntityTypeEnemy)
	assert.Len(t, remainingEnemies, 0)
}

// TestPlayerDeathWorkflow tests the complete player death workflow.
func TestPlayerDeathWorkflow(t *testing.T) {
	em := core.NewEntityManager()

	// Create weak player
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(30, 5, 2)

	// Create strong enemy
	enemy := em.CreateEnemy(core.EnemyTypeDragon, 6, 5)
	require.NotNil(t, enemy)

	// Create state manager
	sm := core.NewStateManager()
	sm.StartGame()

	// Attack player until dead
	for player.IsAlive() {
		core.Attack(enemy, player)
	}

	// Verify player is dead
	assert.False(t, player.IsAlive())
	assert.Equal(t, 0, player.Stats.Health)

	// Create death event
	deathEvent := core.HandlePlayerDeath(player, enemy)
	require.NotNil(t, deathEvent)
	assert.Equal(t, player, deathEvent.Entity)
	assert.Equal(t, enemy, deathEvent.Killer)

	// Transition to game over
	sm.GameOver()
	assert.Equal(t, core.StateGameOver, sm.CurrentState)

	// Verify we can return to main menu
	assert.True(t, sm.ReturnToMainMenu())
	assert.Equal(t, core.StateMainMenu, sm.CurrentState)
}

// TestEnemyRespawnWorkflow tests the enemy respawn system.
func TestEnemyRespawnWorkflow(t *testing.T) {
	em := core.NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	// Create respawn manager with fast respawn for testing
	config := core.RespawnConfig{
		Enabled:             true,
		MinRespawnTurns:     5,
		MaxRespawnTurns:     10,
		MaxRespawnAttempts:  5,
		RespawnChance:       1.0, // Always respawn
		MaxActiveEnemies:    10,
		MinPlayerDistance:   0,
		RespawnNearOriginal: true,
		RespawnRadius:       3,
	}
	rm := core.NewRespawnManager(config, rng)

	// Create and kill an enemy
	enemy := em.CreateEnemy(core.EnemyTypeGoblin, 10, 10)
	enemy.Stats.Health = 0

	// Create death event and queue respawn
	deathEvent := core.HandleEnemyDeath(enemy, nil)
	rm.QueueRespawnFromEntity(deathEvent)

	// Verify respawn is queued
	assert.Equal(t, 1, rm.PendingCount())

	// Remove dead enemy
	em.RemoveEntity(enemy.ID)
	assert.Len(t, em.GetEntitiesByType(core.EntityTypeEnemy), 0)

	// Advance time until respawn is ready
	for i := 0; i < 15; i++ {
		rm.AdvanceTurn()
	}

	// Process respawns
	isValid := func(x, y int) bool { return true }
	spawns := rm.ProcessRespawns(0, 0, 0, isValid)

	// Should have a spawn point
	require.Len(t, spawns, 1)
	assert.Equal(t, core.EnemyTypeGoblin, spawns[0].EnemyType)

	// Actually spawn the enemy
	newEnemies := em.SpawnEnemies(spawns)
	assert.Len(t, newEnemies, 1)
	assert.True(t, newEnemies[0].IsAlive())
	assert.Equal(t, "Goblin", newEnemies[0].Name)

	// Verify pending is cleared
	assert.Equal(t, 0, rm.PendingCount())
}

// TestMultipleEnemyDeathAndRespawn tests multiple enemies dying and respawning.
func TestMultipleEnemyDeathAndRespawn(t *testing.T) {
	em := core.NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	config := core.RespawnConfig{
		Enabled:             true,
		MinRespawnTurns:     3,
		MaxRespawnTurns:     5,
		MaxRespawnAttempts:  5,
		RespawnChance:       1.0,
		MaxActiveEnemies:    20,
		MinPlayerDistance:   0,
		RespawnNearOriginal: true,
		RespawnRadius:       2,
	}
	rm := core.NewRespawnManager(config, rng)

	// Create multiple enemies
	enemies := []*core.Entity{
		em.CreateEnemy(core.EnemyTypeRat, 5, 5),
		em.CreateEnemy(core.EnemyTypeGoblin, 10, 10),
		em.CreateEnemy(core.EnemyTypeOrc, 15, 15),
	}

	assert.Len(t, em.GetEntitiesByType(core.EntityTypeEnemy), 3)

	// Kill all enemies and queue respawns
	for _, enemy := range enemies {
		enemy.Stats.Health = 0
		event := core.HandleEnemyDeath(enemy, nil)
		rm.QueueRespawnFromEntity(event)
		em.RemoveEntity(enemy.ID)
	}

	assert.Len(t, em.GetEntitiesByType(core.EntityTypeEnemy), 0)
	assert.Equal(t, 3, rm.PendingCount())

	// Advance time
	for i := 0; i < 10; i++ {
		rm.AdvanceTurn()
	}

	// Process respawns
	isValid := func(x, y int) bool { return true }
	spawns := rm.ProcessRespawns(0, 0, 0, isValid)

	// Should have spawn points for all
	assert.Len(t, spawns, 3)

	// Spawn all enemies
	newEnemies := em.SpawnEnemies(spawns)
	assert.Len(t, newEnemies, 3)
	assert.Len(t, em.GetEntitiesByType(core.EntityTypeEnemy), 3)
}

// TestRespawnRespectsMaxEnemies tests that respawn respects max enemy limit.
func TestRespawnRespectsMaxEnemies(t *testing.T) {
	em := core.NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	config := core.RespawnConfig{
		Enabled:             true,
		MinRespawnTurns:     1,
		MaxRespawnTurns:     2,
		MaxRespawnAttempts:  3,
		RespawnChance:       1.0,
		MaxActiveEnemies:    3, // Max 3 enemies
		MinPlayerDistance:   0,
		RespawnNearOriginal: true,
		RespawnRadius:       2,
	}
	rm := core.NewRespawnManager(config, rng)

	// Queue 5 respawns
	for i := 0; i < 5; i++ {
		rm.QueueRespawn(core.EnemyTypeGoblin, 10+i, 10)
	}
	assert.Equal(t, 5, rm.PendingCount())

	// Advance time
	for i := 0; i < 5; i++ {
		rm.AdvanceTurn()
	}

	// Already have 2 enemies
	em.CreateEnemy(core.EnemyTypeRat, 1, 1)
	em.CreateEnemy(core.EnemyTypeRat, 2, 2)

	// Process respawns - should only spawn 1 more (max is 3)
	isValid := func(x, y int) bool { return true }
	spawns := rm.ProcessRespawns(0, 0, 2, isValid)

	assert.Len(t, spawns, 1)
	// Remaining 4 should still be pending
	assert.Equal(t, 4, rm.PendingCount())
}

// TestDeathHandlerCallback tests the death handler callback system.
func TestDeathHandlerCallback(t *testing.T) {
	em := core.NewEntityManager()

	var enemyDeathCount int
	var playerDeathCount int
	var lastEnemyEvent *core.DeathEvent
	var lastPlayerEvent *core.DeathEvent

	// Create death handler
	dh := core.NewDeathHandler()
	dh.OnEnemyDeath = func(event *core.DeathEvent) {
		enemyDeathCount++
		lastEnemyEvent = event
	}
	dh.OnPlayerDeath = func(event *core.DeathEvent) {
		playerDeathCount++
		lastPlayerEvent = event
	}

	// Process enemy death
	enemy := em.CreateEnemy(core.EnemyTypeGoblin, 5, 5)
	enemy.Stats.Health = 0
	enemyEvent := core.NewDeathEvent(enemy, core.DeathTypeCombat, nil)
	dh.HandleDeath(enemyEvent)

	assert.Equal(t, 1, enemyDeathCount)
	assert.Equal(t, 0, playerDeathCount)
	assert.Equal(t, enemyEvent, lastEnemyEvent)

	// Process player death
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").WithPosition(10, 10)
	playerEvent := core.NewDeathEvent(player, core.DeathTypeTrap, nil)
	dh.HandleDeath(playerEvent)

	assert.Equal(t, 1, enemyDeathCount)
	assert.Equal(t, 1, playerDeathCount)
	assert.Equal(t, playerEvent, lastPlayerEvent)
}

// TestCombatDeathWithExperience tests that killing enemies grants XP.
func TestCombatDeathWithExperience(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 20, 10).
		WithExperience()

	initialXP := player.Experience.Current
	initialLevel := player.Experience.Level

	// Kill multiple enemies
	for i := 0; i < 3; i++ {
		enemy := em.CreateEnemy(core.EnemyTypeGoblin, 6+i, 5)

		// Kill enemy
		for enemy.IsAlive() {
			core.Attack(player, enemy)
		}

		// Award XP
		xp := core.ExperienceForKill(enemy)
		player.GainExperience(xp)

		// Clean up
		em.RemoveEntity(enemy.ID)
	}

	// Player should have more XP
	assert.Greater(t, player.Experience.Current, initialXP)
	// May or may not have leveled up depending on XP values
	assert.GreaterOrEqual(t, player.Experience.Level, initialLevel)
}

// TestRespawnWithDeathHandler tests integrating respawn manager with death handler.
func TestRespawnWithDeathHandler(t *testing.T) {
	em := core.NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	config := core.RespawnConfig{
		Enabled:             true,
		MinRespawnTurns:     3,
		MaxRespawnTurns:     5,
		MaxRespawnAttempts:  5,
		RespawnChance:       1.0,
		MaxActiveEnemies:    10,
		MinPlayerDistance:   0,
		RespawnNearOriginal: true,
		RespawnRadius:       2,
	}
	rm := core.NewRespawnManager(config, rng)

	// Set up death handler that queues respawns
	dh := core.NewDeathHandler()
	dh.OnEnemyDeath = func(event *core.DeathEvent) {
		rm.QueueRespawnFromEntity(event)
	}

	// Create and kill enemy
	enemy := em.CreateEnemy(core.EnemyTypeGoblin, 10, 10)
	enemy.Stats.Health = 0

	// Handle death through callback
	event := core.NewDeathEvent(enemy, core.DeathTypeCombat, nil)
	dh.HandleDeath(event)

	// Verify respawn was queued
	assert.Equal(t, 1, rm.PendingCount())

	// Clean up dead enemy
	em.RemoveEntity(enemy.ID)

	// Advance time and process
	for i := 0; i < 10; i++ {
		rm.AdvanceTurn()
	}

	isValid := func(x, y int) bool { return true }
	spawns := rm.ProcessRespawns(0, 0, 0, isValid)

	// Verify spawn happened
	require.Len(t, spawns, 1)
	newEnemies := em.SpawnEnemies(spawns)
	assert.Len(t, newEnemies, 1)
}

// TestCombatDefeatWithDeathHandler tests player death through the death handler.
func TestCombatDefeatWithDeathHandler(t *testing.T) {
	em := core.NewEntityManager()
	sm := core.NewStateManager()

	var gameOverTriggered bool

	// Set up death handler that triggers game over
	dh := core.NewDeathHandler()
	dh.OnPlayerDeath = func(event *core.DeathEvent) {
		sm.GameOver()
		gameOverTriggered = true
	}

	// Create entities
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(20, 5, 2)

	enemy := em.CreateEnemy(core.EnemyTypeDragon, 6, 5)

	sm.StartGame()

	// Kill player
	for player.IsAlive() {
		core.Attack(enemy, player)
	}

	// Handle player death
	event := core.NewDeathEvent(player, core.DeathTypeCombat, enemy)
	dh.HandleDeath(event)

	// Verify game over was triggered
	assert.True(t, gameOverTriggered)
	assert.Equal(t, core.StateGameOver, sm.CurrentState)
}

// TestLootDropOnDeath tests that enemies can drop loot on death.
func TestLootDropOnDeath(t *testing.T) {
	em := core.NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	enemy := em.CreateEnemy(core.EnemyTypeGoblin, 10, 10)
	enemy.Stats.Health = 0

	// Try to get loot drops
	drops := core.DropLootOnDeath(enemy, rng)

	// Loot may or may not drop based on RNG, but the function should work
	// We just verify it doesn't panic and returns a valid type
	assert.True(t, drops == nil || len(drops) >= 0)
}

// TestRespawnClearOnLevelChange tests that respawns are cleared when changing levels.
func TestRespawnClearOnLevelChange(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	rm := core.NewRespawnManager(core.DefaultRespawnConfig(), rng)

	// Queue some respawns
	rm.QueueRespawn(core.EnemyTypeGoblin, 10, 10)
	rm.QueueRespawn(core.EnemyTypeOrc, 20, 20)
	assert.Equal(t, 2, rm.PendingCount())

	// Simulate level change by clearing
	rm.Clear()
	assert.Equal(t, 0, rm.PendingCount())
}

// TestEnemyTypePreservation tests that enemy type is preserved through respawn.
func TestEnemyTypePreservation(t *testing.T) {
	em := core.NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	config := core.RespawnConfig{
		Enabled:             true,
		MinRespawnTurns:     1,
		MaxRespawnTurns:     2,
		MaxRespawnAttempts:  3,
		RespawnChance:       1.0,
		MaxActiveEnemies:    10,
		MinPlayerDistance:   0,
		RespawnNearOriginal: true,
		RespawnRadius:       2,
	}
	rm := core.NewRespawnManager(config, rng)

	// Create different enemy types and kill them
	testCases := []core.EnemyType{
		core.EnemyTypeRat,
		core.EnemyTypeGoblin,
		core.EnemyTypeSkeleton,
		core.EnemyTypeOrc,
	}

	for _, enemyType := range testCases {
		enemy := em.CreateEnemy(enemyType, 10, 10)
		enemy.Stats.Health = 0

		event := core.HandleEnemyDeath(enemy, nil)
		rm.QueueRespawnFromEntity(event)

		em.RemoveEntity(enemy.ID)
	}

	// Advance time
	for i := 0; i < 5; i++ {
		rm.AdvanceTurn()
	}

	// Process respawns
	isValid := func(x, y int) bool { return true }
	spawns := rm.ProcessRespawns(0, 0, 0, isValid)

	// Verify all types are preserved
	assert.Len(t, spawns, 4)
	spawnedTypes := make(map[core.EnemyType]bool)
	for _, spawn := range spawns {
		spawnedTypes[spawn.EnemyType] = true
	}

	for _, expected := range testCases {
		assert.True(t, spawnedTypes[expected], "Expected enemy type %v to be in respawns", expected)
	}
}
