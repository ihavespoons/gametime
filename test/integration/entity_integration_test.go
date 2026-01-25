// Package integration contains integration tests for the game.
package integration

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
)

// TestEntityManagerLifecycle tests entity creation and management.
func TestEntityManagerLifecycle(t *testing.T) {
	em := core.NewEntityManager()

	// Create various entity types
	player := em.CreateEntity(core.EntityTypePlayer, "Hero")
	enemy1 := em.CreateEntity(core.EntityTypeEnemy, "Goblin")
	enemy2 := em.CreateEntity(core.EntityTypeEnemy, "Orc")
	item := em.CreateEntity(core.EntityTypeItem, "Sword")

	// Verify unique IDs
	assert.NotEqual(t, player.ID, enemy1.ID)
	assert.NotEqual(t, enemy1.ID, enemy2.ID)
	assert.NotEqual(t, enemy2.ID, item.ID)

	// Verify count
	assert.Equal(t, 4, em.Count())

	// Verify retrieval
	assert.Equal(t, player, em.GetEntity(player.ID))
	assert.Equal(t, enemy1, em.GetEntity(enemy1.ID))

	// Verify type filtering
	enemies := em.GetEntitiesByType(core.EntityTypeEnemy)
	assert.Len(t, enemies, 2)

	// Remove entity
	em.RemoveEntity(enemy2.ID)
	assert.Equal(t, 3, em.Count())
	assert.Nil(t, em.GetEntity(enemy2.ID))
}

// TestEntityPositionQueries tests position-based entity queries.
func TestEntityPositionQueries(t *testing.T) {
	em := core.NewEntityManager()

	// Create entities at various positions
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").WithPosition(5, 5)
	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").WithPosition(5, 5)
	item := em.CreateEntity(core.EntityTypeItem, "Potion").WithPosition(5, 5)
	farEnemy := em.CreateEntity(core.EntityTypeEnemy, "Orc").WithPosition(10, 10)

	// Verify entities were created with correct positions
	assert.Equal(t, 5, player.Position.X)
	assert.Equal(t, 5, enemy.Position.X)

	// Query entities at position
	entitiesAt5_5 := em.GetEntitiesAt(5, 5)
	assert.Len(t, entitiesAt5_5, 3)

	// Query items at position
	itemsAt5_5 := em.GetItemsAt(5, 5)
	assert.Len(t, itemsAt5_5, 1)
	assert.Equal(t, item.ID, itemsAt5_5[0].ID)

	// Query entities in range
	entitiesInRange := em.GetEntitiesInRange(5, 5, 2)
	assert.Len(t, entitiesInRange, 3) // Player, enemy, item - not farEnemy

	entitiesInLargerRange := em.GetEntitiesInRange(5, 5, 10)
	assert.Len(t, entitiesInLargerRange, 4) // All entities

	// Verify far enemy not in small range
	for _, e := range entitiesInRange {
		assert.NotEqual(t, farEnemy.ID, e.ID)
	}
}

// TestBlockingEntityQueries tests blocking entity detection.
func TestBlockingEntityQueries(t *testing.T) {
	em := core.NewEntityManager()

	// Create blocking entity
	wall := em.CreateEntity(core.EntityTypeNPC, "Wall").
		WithPosition(5, 5).
		WithBlocksMovement(true)

	// Create non-blocking entity at same position
	item := em.CreateEntity(core.EntityTypeItem, "Potion").
		WithPosition(5, 5)

	// Create blocking entity at different position
	goblin := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithPosition(6, 5).
		WithBlocksMovement(true)

	// Query blocking entity at 5,5
	blocking := em.GetBlockingEntityAt(5, 5)
	assert.NotNil(t, blocking)
	assert.Equal(t, wall.ID, blocking.ID)

	// Item doesn't block
	assert.False(t, item.BlocksMovement)

	// No blocking entity at empty position
	noBlocking := em.GetBlockingEntityAt(0, 0)
	assert.Nil(t, noBlocking)

	// Goblin should block at its position
	goblinBlocking := em.GetBlockingEntityAt(6, 5)
	assert.NotNil(t, goblinBlocking)
	assert.Equal(t, goblin.ID, goblinBlocking.ID)
}

// TestEntityComponentChaining tests fluent component addition.
func TestEntityComponentChaining(t *testing.T) {
	em := core.NewEntityManager()

	// Create fully-loaded player using chaining
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithFullStats(100, 10, 5, 8).
		WithRenderable('@', 255, 255, 0, 255).
		WithExperience().
		WithInventory(20).
		WithEquipment().
		WithBlocksMovement(true)

	// Verify all components exist
	assert.NotNil(t, player.Position)
	assert.NotNil(t, player.Stats)
	assert.NotNil(t, player.Renderable)
	assert.NotNil(t, player.Experience)
	assert.NotNil(t, player.Inventory)
	assert.NotNil(t, player.Equipment)
	assert.True(t, player.BlocksMovement)

	// Verify stat values
	assert.Equal(t, 100, player.Stats.MaxHealth)
	assert.Equal(t, 10, player.Stats.Attack)
	assert.Equal(t, 5, player.Stats.Defense)
	assert.Equal(t, 8, player.Stats.Strength)

	// Verify position
	assert.Equal(t, 5, player.Position.X)
	assert.Equal(t, 5, player.Position.Y)

	// Verify renderable
	assert.Equal(t, '@', player.Renderable.Glyph)
}

// TestEntityExperienceAndLevelUp tests experience and leveling system.
func TestEntityExperienceAndLevelUp(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5).
		WithExperience()

	// Initial state
	assert.Equal(t, 1, player.GetLevel())
	assert.Equal(t, 0, player.Experience.Current)
	assert.Equal(t, 100, player.Experience.ToNextLvl)

	// Record initial stats
	initialMaxHealth := player.Stats.MaxHealth
	initialAttack := player.Stats.Attack
	initialDefense := player.Stats.Defense

	// Gain some XP (not enough to level)
	leveledUp, newLevel := player.GainExperience(50)
	assert.False(t, leveledUp)
	assert.Equal(t, 1, newLevel)
	assert.Equal(t, 50, player.Experience.Current)

	// Gain enough XP to level up
	leveledUp, newLevel = player.GainExperience(60)
	assert.True(t, leveledUp)
	assert.Equal(t, 2, newLevel)
	assert.Equal(t, 2, player.GetLevel())

	// Stats should have increased
	assert.Greater(t, player.Stats.MaxHealth, initialMaxHealth)
	assert.Greater(t, player.Stats.Attack, initialAttack)
	assert.Greater(t, player.Stats.Defense, initialDefense)

	// XP requirement should have increased
	assert.Greater(t, player.Experience.ToNextLvl, 100)
}

// TestEntityHealthManagement tests damage and healing.
func TestEntityHealthManagement(t *testing.T) {
	em := core.NewEntityManager()

	entity := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5)

	// Full health
	assert.True(t, entity.IsAlive())
	assert.Equal(t, 100, entity.Stats.Health)

	// Take damage
	entity.TakeDamage(30)
	assert.True(t, entity.IsAlive())
	assert.Equal(t, 70, entity.Stats.Health)

	// Heal
	entity.Heal(20)
	assert.Equal(t, 90, entity.Stats.Health)

	// Heal beyond max
	entity.Heal(50)
	assert.Equal(t, 100, entity.Stats.Health) // Capped at max

	// Fatal damage
	entity.TakeDamage(150)
	assert.False(t, entity.IsAlive())
	assert.Equal(t, 0, entity.Stats.Health) // Clamped to 0
}

// TestEntityAIComponent tests AI component functionality.
func TestEntityAIComponent(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5)

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithPosition(6, 5).
		WithStats(30, 5, 2).
		WithDefaultAI()

	assert.NotNil(t, enemy.AI)
	assert.Equal(t, core.AIBehaviorChase, enemy.AI.Behavior)
	assert.Equal(t, 8, enemy.AI.DetectRange)
	assert.Equal(t, 6, enemy.AI.AggroRange)

	// Simple movement test function
	canMoveTo := func(x, y int) bool {
		return x >= 0 && x < 20 && y >= 0 && y < 20
	}

	// Enemy adjacent to player should attack
	action := core.DecideAction(enemy, player, canMoveTo)
	assert.Equal(t, core.AIActionAttack, action.Type)
	assert.Equal(t, player, action.Target)

	// Move enemy away
	enemy.Position.X = 10
	action = core.DecideAction(enemy, player, canMoveTo)
	// Should either move toward player or idle if not aggro'd
	assert.True(t, action.Type == core.AIActionMove || action.Type == core.AIActionIdle)
}

// TestEntityAIBehaviors tests different AI behaviors.
func TestEntityAIBehaviors(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5)

	canMoveTo := func(x, y int) bool { return true }

	t.Run("Chase behavior", func(t *testing.T) {
		chaser := em.CreateEntity(core.EntityTypeEnemy, "Chaser").
			WithPosition(10, 5).
			WithStats(30, 5, 2).
			WithDefaultAI()

		chaser.AI.Behavior = core.AIBehaviorChase
		chaser.AI.IsAggro = true

		action := core.DecideAction(chaser, player, canMoveTo)
		assert.Equal(t, core.AIActionMove, action.Type)
		// Should move closer to player (X decreases from 10 toward 5)
		assert.Less(t, action.TargetX, chaser.Position.X)
	})

	t.Run("Guard behavior", func(t *testing.T) {
		guard := em.CreateEntity(core.EntityTypeEnemy, "Guard").
			WithPosition(15, 5).
			WithStats(30, 5, 2)

		guard.AI = core.NewAIComponent().
			WithBehavior(core.AIBehaviorGuard).
			WithHomePosition(15, 5).
			WithAggroRange(3)

		// Player far away - should idle at home
		action := core.DecideAction(guard, player, canMoveTo)
		assert.Equal(t, core.AIActionIdle, action.Type)
	})
}

// TestEntityVisibility tests hidden/visible entities.
func TestEntityVisibility(t *testing.T) {
	em := core.NewEntityManager()

	visible := em.CreateEntity(core.EntityTypeEnemy, "Visible").
		WithPosition(5, 5)

	hidden := em.CreateEntity(core.EntityTypeEnemy, "Hidden").
		WithPosition(5, 5).
		WithHidden(true)

	// Get visible entities
	visibleEntities := em.GetVisibleEntitiesAt(5, 5)
	assert.Len(t, visibleEntities, 1)
	assert.Equal(t, visible.ID, visibleEntities[0].ID)

	// All entities at position (includes hidden)
	allEntities := em.GetEntitiesAt(5, 5)
	assert.Len(t, allEntities, 2)

	// Reveal hidden entity
	hidden.IsHidden = false
	visibleEntities = em.GetVisibleEntitiesAt(5, 5)
	assert.Len(t, visibleEntities, 2)
}

// TestEntityWithAIQueries tests querying entities with AI.
func TestEntityWithAIQueries(t *testing.T) {
	em := core.NewEntityManager()

	// Create entities with and without AI
	em.CreateEntity(core.EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	em.CreateEntity(core.EntityTypeEnemy, "Goblin").WithStats(30, 5, 2).WithDefaultAI()
	em.CreateEntity(core.EntityTypeEnemy, "Orc").WithStats(50, 8, 4).WithDefaultAI()
	em.CreateEntity(core.EntityTypeItem, "Sword")

	// Query entities with AI
	aiEntities := em.GetEntitiesWithAI()
	assert.Len(t, aiEntities, 2)

	for _, e := range aiEntities {
		assert.NotNil(t, e.AI)
		assert.Equal(t, core.EntityTypeEnemy, e.Type)
	}
}

// TestEntityWithInventoryQueries tests querying entities with inventories.
func TestEntityWithInventoryQueries(t *testing.T) {
	em := core.NewEntityManager()

	// Create entities with and without inventory
	em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5).
		WithInventory(20)

	em.CreateEntity(core.EntityTypeNPC, "Merchant").
		WithInventory(50)

	em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	// Query entities with inventory
	invEntities := em.GetEntitiesWithInventory()
	assert.Len(t, invEntities, 2)

	for _, e := range invEntities {
		assert.NotNil(t, e.Inventory)
	}
}

// TestEntityPlayerStats tests consolidated player stats.
func TestEntityPlayerStats(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithStats(100, 10, 5).
		WithExperience().
		WithEquipment()

	// Get player stats
	stats := player.GetPlayerStats()
	assert.NotNil(t, stats)

	assert.Equal(t, 100, stats.Health)
	assert.Equal(t, 100, stats.MaxHealth)
	assert.Equal(t, 10, stats.Attack)
	assert.Equal(t, 5, stats.Defense)
	assert.Equal(t, 1, stats.Level)

	// Equip item and verify effective stats change
	sword := em.CreateItem(core.ItemTypeSword, 0, 0)
	player.Inventory = core.NewInventory(10)
	player.PickupItem(sword)
	player.EquipItem(sword.ID)

	newStats := player.GetPlayerStats()
	assert.Greater(t, newStats.EffectiveAttack, stats.Attack)
}

// TestCombatDamageCalculation tests damage calculation with various stats.
func TestCombatDamageCalculation(t *testing.T) {
	em := core.NewEntityManager()

	attacker := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithFullStats(100, 10, 5, 8)

	defender := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(50, 5, 3)

	// Calculate damage
	damage := core.CalculateDamage(attacker, defender)

	// Formula: damage = max(1, (attack + strength/2) - defense/2)
	// Expected: (10 + 8/2) - 3/2 = (10 + 4) - 1 = 13
	expectedDamage := (10 + 8/2) - 3/2
	if expectedDamage < 1 {
		expectedDamage = 1
	}
	assert.Equal(t, expectedDamage, damage)
}

// TestManhattanDistance tests distance calculation.
func TestManhattanDistance(t *testing.T) {
	tests := []struct {
		x1, y1, x2, y2 int
		expected       int
	}{
		{0, 0, 0, 0, 0},
		{0, 0, 1, 0, 1},
		{0, 0, 0, 1, 1},
		{0, 0, 1, 1, 2},
		{0, 0, 3, 4, 7},
		{5, 5, 2, 1, 7},
		{-1, -1, 1, 1, 4},
	}

	for _, tt := range tests {
		result := core.ManhattanDist(tt.x1, tt.y1, tt.x2, tt.y2)
		assert.Equal(t, tt.expected, result,
			"ManhattanDist(%d,%d,%d,%d) = %d, want %d",
			tt.x1, tt.y1, tt.x2, tt.y2, result, tt.expected)
	}
}
