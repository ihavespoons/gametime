package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewEntity(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "TestPlayer")

	assert.Equal(t, EntityID(1), entity.ID)
	assert.Equal(t, EntityTypePlayer, entity.Type)
	assert.Equal(t, "TestPlayer", entity.Name)
	assert.Nil(t, entity.Position)
	assert.Nil(t, entity.Stats)
	assert.Nil(t, entity.Renderable)
	assert.False(t, entity.BlocksMovement)
}

func TestEntity_WithPosition(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").WithPosition(5, 10)

	assert.NotNil(t, entity.Position)
	assert.Equal(t, 5, entity.Position.X)
	assert.Equal(t, 10, entity.Position.Y)
}

func TestEntity_WithStats(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").WithStats(100, 10, 5)

	assert.NotNil(t, entity.Stats)
	assert.Equal(t, 100, entity.Stats.MaxHealth)
	assert.Equal(t, 100, entity.Stats.Health)
	assert.Equal(t, 10, entity.Stats.Attack)
	assert.Equal(t, 5, entity.Stats.Defense)
}

func TestEntity_WithRenderable(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").WithRenderable('@', 255, 128, 64, 255)

	assert.NotNil(t, entity.Renderable)
	assert.Equal(t, '@', entity.Renderable.Glyph)
	assert.Equal(t, uint8(255), entity.Renderable.R)
	assert.Equal(t, uint8(128), entity.Renderable.G)
	assert.Equal(t, uint8(64), entity.Renderable.B)
	assert.Equal(t, uint8(255), entity.Renderable.A)
}

func TestEntity_WithBlocksMovement(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").WithBlocksMovement(true)
	assert.True(t, entity.BlocksMovement)

	entity2 := NewEntity(2, EntityTypeItem, "Item").WithBlocksMovement(false)
	assert.False(t, entity2.BlocksMovement)
}

func TestEntity_IsAlive(t *testing.T) {
	tests := []struct {
		name     string
		entity   *Entity
		expected bool
	}{
		{
			name:     "entity without stats",
			entity:   NewEntity(1, EntityTypePlayer, "Test"),
			expected: false,
		},
		{
			name:     "entity with health > 0",
			entity:   NewEntity(1, EntityTypePlayer, "Test").WithStats(100, 10, 5),
			expected: true,
		},
		{
			name: "entity with health = 0",
			entity: func() *Entity {
				e := NewEntity(1, EntityTypePlayer, "Test").WithStats(100, 10, 5)
				e.Stats.Health = 0
				return e
			}(),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.entity.IsAlive())
		})
	}
}

func TestEntity_TakeDamage(t *testing.T) {
	t.Run("reduces health", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Test").WithStats(100, 10, 5)
		entity.TakeDamage(30)
		assert.Equal(t, 70, entity.Stats.Health)
	})

	t.Run("health cannot go below 0", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Test").WithStats(100, 10, 5)
		entity.TakeDamage(150)
		assert.Equal(t, 0, entity.Stats.Health)
	})

	t.Run("no-op without stats", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Test")
		entity.TakeDamage(10) // Should not panic
	})
}

func TestEntity_Heal(t *testing.T) {
	t.Run("increases health", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Test").WithStats(100, 10, 5)
		entity.Stats.Health = 50
		entity.Heal(30)
		assert.Equal(t, 80, entity.Stats.Health)
	})

	t.Run("cannot exceed max health", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Test").WithStats(100, 10, 5)
		entity.Stats.Health = 90
		entity.Heal(50)
		assert.Equal(t, 100, entity.Stats.Health)
	})

	t.Run("no-op without stats", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Test")
		entity.Heal(10) // Should not panic
	})
}

func TestEntityManager_CreateEntity(t *testing.T) {
	em := NewEntityManager()

	e1 := em.CreateEntity(EntityTypePlayer, "Player")
	e2 := em.CreateEntity(EntityTypeEnemy, "Goblin")

	assert.NotEqual(t, e1.ID, e2.ID)
	assert.Equal(t, 2, em.Count())
}

func TestEntityManager_GetEntity(t *testing.T) {
	em := NewEntityManager()
	created := em.CreateEntity(EntityTypePlayer, "Player")

	found := em.GetEntity(created.ID)
	assert.Equal(t, created, found)

	notFound := em.GetEntity(9999)
	assert.Nil(t, notFound)
}

func TestEntityManager_RemoveEntity(t *testing.T) {
	em := NewEntityManager()
	e := em.CreateEntity(EntityTypePlayer, "Player")

	em.RemoveEntity(e.ID)

	assert.Nil(t, em.GetEntity(e.ID))
	assert.Equal(t, 0, em.Count())
}

func TestEntityManager_GetEntities(t *testing.T) {
	em := NewEntityManager()
	em.CreateEntity(EntityTypePlayer, "Player")
	em.CreateEntity(EntityTypeEnemy, "Goblin")
	em.CreateEntity(EntityTypeItem, "Sword")

	entities := em.GetEntities()
	assert.Len(t, entities, 3)
}

func TestEntityManager_GetEntitiesAt(t *testing.T) {
	em := NewEntityManager()
	e1 := em.CreateEntity(EntityTypePlayer, "Player").WithPosition(5, 5)
	em.CreateEntity(EntityTypeEnemy, "Goblin").WithPosition(10, 10)
	e3 := em.CreateEntity(EntityTypeItem, "Gold").WithPosition(5, 5)

	at55 := em.GetEntitiesAt(5, 5)
	assert.Len(t, at55, 2)
	assert.Contains(t, at55, e1)
	assert.Contains(t, at55, e3)

	atEmpty := em.GetEntitiesAt(0, 0)
	assert.Len(t, atEmpty, 0)
}

func TestEntityManager_GetBlockingEntityAt(t *testing.T) {
	em := NewEntityManager()
	em.CreateEntity(EntityTypeItem, "Gold").WithPosition(5, 5).WithBlocksMovement(false)
	blocker := em.CreateEntity(EntityTypeEnemy, "Goblin").WithPosition(5, 5).WithBlocksMovement(true)

	found := em.GetBlockingEntityAt(5, 5)
	assert.Equal(t, blocker, found)

	notFound := em.GetBlockingEntityAt(0, 0)
	assert.Nil(t, notFound)
}

func TestEntityManager_GetEntitiesByType(t *testing.T) {
	em := NewEntityManager()
	em.CreateEntity(EntityTypePlayer, "Player")
	em.CreateEntity(EntityTypeEnemy, "Goblin1")
	em.CreateEntity(EntityTypeEnemy, "Goblin2")
	em.CreateEntity(EntityTypeItem, "Sword")

	enemies := em.GetEntitiesByType(EntityTypeEnemy)
	assert.Len(t, enemies, 2)

	players := em.GetEntitiesByType(EntityTypePlayer)
	assert.Len(t, players, 1)
}

// Tests for new components

func TestEntity_WithSprite(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").WithSprite("player.png", 0, 0, 32, 32)

	assert.NotNil(t, entity.Sprite)
	assert.Equal(t, "player.png", entity.Sprite.SpriteSheet)
	assert.Equal(t, 0, entity.Sprite.SpriteX)
	assert.Equal(t, 0, entity.Sprite.SpriteY)
	assert.Equal(t, 32, entity.Sprite.Width)
	assert.Equal(t, 32, entity.Sprite.Height)
	assert.Equal(t, 1, entity.Sprite.AnimationFrames)
}

func TestEntity_WithAnimation(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").
		WithSprite("player.png", 0, 0, 32, 32).
		WithAnimation(4, 10.0)

	assert.Equal(t, 4, entity.Sprite.AnimationFrames)
	assert.Equal(t, 10.0, entity.Sprite.AnimationSpeed)
}

func TestEntity_WithAnimation_NoSprite(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").WithAnimation(4, 10.0)
	assert.Nil(t, entity.Sprite)
}

func TestEntity_WithSpriteFlip(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").
		WithSprite("player.png", 0, 0, 32, 32).
		WithSpriteFlip(true, false)

	assert.True(t, entity.Sprite.FlipHorizontal)
	assert.False(t, entity.Sprite.FlipVertical)
}

func TestEntity_WithVelocity(t *testing.T) {
	entity := NewEntity(1, EntityTypeProjectile, "Arrow").WithVelocity(1, 0, 2.0)

	assert.NotNil(t, entity.Velocity)
	assert.Equal(t, 1, entity.Velocity.DX)
	assert.Equal(t, 0, entity.Velocity.DY)
	assert.Equal(t, 2.0, entity.Velocity.Speed)
}

func TestEntity_WithAI(t *testing.T) {
	entity := NewEntity(1, EntityTypeEnemy, "Goblin").WithAI(AITypeChase, 8)

	assert.NotNil(t, entity.AI)
	assert.Equal(t, AITypeChase, entity.AI.Type)
	assert.Equal(t, 8, entity.AI.DetectionRange)
	assert.Equal(t, 0, entity.AI.AlertLevel)
}

func TestEntity_WithPatrolPoints(t *testing.T) {
	points := []Position{{X: 0, Y: 0}, {X: 5, Y: 5}, {X: 0, Y: 5}}
	entity := NewEntity(1, EntityTypeEnemy, "Guard").
		WithAI(AITypePatrol, 5).
		WithPatrolPoints(points)

	assert.Len(t, entity.AI.PatrolPoints, 3)
	assert.Equal(t, 5, entity.AI.PatrolPoints[1].X)
}

func TestEntity_WithTarget(t *testing.T) {
	entity := NewEntity(1, EntityTypeEnemy, "Hunter").
		WithAI(AITypeChase, 10).
		WithTarget(EntityID(42))

	assert.Equal(t, EntityID(42), entity.AI.TargetID)
}

func TestEntity_WithInventory(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Hero").WithInventory(10)

	assert.NotNil(t, entity.Inventory)
	assert.Equal(t, 10, entity.Inventory.MaxItems)
	assert.Empty(t, entity.Inventory.Items)
}

func TestEntity_WithItem(t *testing.T) {
	entity := NewEntity(1, EntityTypeItem, "Health Potion").WithItem(50, "heal", 25)

	assert.NotNil(t, entity.Item)
	assert.Equal(t, 50, entity.Item.Value)
	assert.Equal(t, "heal", entity.Item.UseEffect)
	assert.Equal(t, 25, entity.Item.EffectPower)
	assert.False(t, entity.Item.Stackable)
}

func TestEntity_WithStackable(t *testing.T) {
	entity := NewEntity(1, EntityTypeItem, "Gold").
		WithItem(1, "", 0).
		WithStackable(99)

	assert.True(t, entity.Item.Stackable)
	assert.Equal(t, 99, entity.Item.MaxStack)
}

func TestEntity_WithBlocksSight(t *testing.T) {
	entity := NewEntity(1, EntityTypeContainer, "Wall").WithBlocksSight(true)
	assert.True(t, entity.BlocksSight)
}

func TestEntity_WithHidden(t *testing.T) {
	entity := NewEntity(1, EntityTypeTrap, "Pit Trap").WithHidden(true)
	assert.True(t, entity.IsHidden)
}

func TestEntityManager_GetEntitiesWithAI(t *testing.T) {
	em := NewEntityManager()
	em.CreateEntity(EntityTypePlayer, "Player")
	em.CreateEntity(EntityTypeEnemy, "Goblin1").WithAI(AITypeChase, 8)
	em.CreateEntity(EntityTypeEnemy, "Goblin2").WithAI(AITypeWander, 5)
	em.CreateEntity(EntityTypeItem, "Sword")

	aiEntities := em.GetEntitiesWithAI()
	assert.Len(t, aiEntities, 2)
}

func TestEntityManager_GetEntitiesWithInventory(t *testing.T) {
	em := NewEntityManager()
	em.CreateEntity(EntityTypePlayer, "Player").WithInventory(20)
	em.CreateEntity(EntityTypeEnemy, "Goblin")
	em.CreateEntity(EntityTypeContainer, "Chest").WithInventory(10)

	invEntities := em.GetEntitiesWithInventory()
	assert.Len(t, invEntities, 2)
}

func TestEntityManager_GetVisibleEntitiesAt(t *testing.T) {
	em := NewEntityManager()
	em.CreateEntity(EntityTypeEnemy, "Goblin").WithPosition(5, 5)
	em.CreateEntity(EntityTypeTrap, "Hidden Trap").WithPosition(5, 5).WithHidden(true)
	em.CreateEntity(EntityTypeItem, "Gold").WithPosition(5, 5)

	visible := em.GetVisibleEntitiesAt(5, 5)
	assert.Len(t, visible, 2) // Trap is hidden
}

func TestEntityManager_GetItemsAt(t *testing.T) {
	em := NewEntityManager()
	em.CreateEntity(EntityTypeEnemy, "Goblin").WithPosition(5, 5)
	em.CreateEntity(EntityTypeItem, "Gold").WithPosition(5, 5)
	em.CreateEntity(EntityTypeItem, "Sword").WithPosition(5, 5)
	em.CreateEntity(EntityTypeItem, "Potion").WithPosition(10, 10)

	items := em.GetItemsAt(5, 5)
	assert.Len(t, items, 2)
}

func TestEntityManager_GetEntitiesInRange(t *testing.T) {
	em := NewEntityManager()
	em.CreateEntity(EntityTypePlayer, "Player").WithPosition(5, 5)
	em.CreateEntity(EntityTypeEnemy, "Near").WithPosition(6, 5)
	em.CreateEntity(EntityTypeEnemy, "Far").WithPosition(10, 10)
	em.CreateEntity(EntityTypeEnemy, "Corner").WithPosition(7, 7)

	inRange := em.GetEntitiesInRange(5, 5, 2)
	assert.Len(t, inRange, 3) // Player, Near, and Corner (7,7 is within Chebyshev distance 2)
}

func TestEntityManager_AddToInventory(t *testing.T) {
	em := NewEntityManager()
	player := em.CreateEntity(EntityTypePlayer, "Player").WithInventory(10).WithPosition(5, 5)
	item := em.CreateEntity(EntityTypeItem, "Sword").WithPosition(5, 5)

	success := em.AddToInventory(player.ID, item.ID)
	assert.True(t, success)
	assert.Contains(t, player.Inventory.Items, item.ID)
	assert.Nil(t, item.Position) // Position removed
}

func TestEntityManager_AddToInventory_FullInventory(t *testing.T) {
	em := NewEntityManager()
	player := em.CreateEntity(EntityTypePlayer, "Player").WithInventory(1).WithPosition(5, 5)
	item1 := em.CreateEntity(EntityTypeItem, "Sword").WithPosition(5, 5)
	item2 := em.CreateEntity(EntityTypeItem, "Shield").WithPosition(5, 5)

	em.AddToInventory(player.ID, item1.ID)
	success := em.AddToInventory(player.ID, item2.ID)
	assert.False(t, success)
	assert.Len(t, player.Inventory.Items, 1)
}

func TestEntityManager_AddToInventory_Stacking(t *testing.T) {
	em := NewEntityManager()
	player := em.CreateEntity(EntityTypePlayer, "Player").WithInventory(10)
	gold1 := em.CreateEntity(EntityTypeItem, "Gold").WithItem(1, "", 0).WithStackable(99)
	gold1.Item.StackCount = 5
	gold2 := em.CreateEntity(EntityTypeItem, "Gold").WithItem(1, "", 0).WithStackable(99)
	gold2.Item.StackCount = 10

	em.AddToInventory(player.ID, gold1.ID)
	em.AddToInventory(player.ID, gold2.ID)

	assert.Len(t, player.Inventory.Items, 1) // Stacked
	assert.Equal(t, 15, gold1.Item.StackCount)
}

func TestEntityManager_RemoveFromInventory(t *testing.T) {
	em := NewEntityManager()
	player := em.CreateEntity(EntityTypePlayer, "Player").WithInventory(10)
	item := em.CreateEntity(EntityTypeItem, "Sword")

	em.AddToInventory(player.ID, item.ID)
	success := em.RemoveFromInventory(player.ID, item.ID)

	assert.True(t, success)
	assert.Empty(t, player.Inventory.Items)
}

func TestEntityManager_DropItem(t *testing.T) {
	em := NewEntityManager()
	player := em.CreateEntity(EntityTypePlayer, "Player").WithInventory(10).WithPosition(5, 5)
	item := em.CreateEntity(EntityTypeItem, "Sword")

	em.AddToInventory(player.ID, item.ID)
	success := em.DropItem(player.ID, item.ID)

	assert.True(t, success)
	assert.Empty(t, player.Inventory.Items)
	assert.NotNil(t, item.Position)
	assert.Equal(t, 5, item.Position.X)
	assert.Equal(t, 5, item.Position.Y)
}

func TestEntityManager_UpdateAnimation(t *testing.T) {
	em := NewEntityManager()
	entity := em.CreateEntity(EntityTypePlayer, "Player").
		WithSprite("player.png", 0, 0, 32, 32).
		WithAnimation(4, 10.0) // 10 fps = 0.1s per frame

	// Advance by 0.15 seconds (should advance 1 frame)
	em.UpdateAnimation(0.15)
	assert.Equal(t, 1, entity.Sprite.CurrentFrame)

	// Advance by 0.3 more seconds (should advance 3 frames, wrapping around)
	em.UpdateAnimation(0.3)
	assert.Equal(t, 0, entity.Sprite.CurrentFrame) // 1 + 3 = 4, wraps to 0
}

func TestNewEntityTypes(t *testing.T) {
	em := NewEntityManager()
	npc := em.CreateEntity(EntityTypeNPC, "Shopkeeper")
	proj := em.CreateEntity(EntityTypeProjectile, "Arrow")
	effect := em.CreateEntity(EntityTypeEffect, "Explosion")
	trap := em.CreateEntity(EntityTypeTrap, "Spike Trap")
	container := em.CreateEntity(EntityTypeContainer, "Chest")

	assert.Equal(t, EntityTypeNPC, npc.Type)
	assert.Equal(t, EntityTypeProjectile, proj.Type)
	assert.Equal(t, EntityTypeEffect, effect.Type)
	assert.Equal(t, EntityTypeTrap, trap.Type)
	assert.Equal(t, EntityTypeContainer, container.Type)
}

func TestAITypes(t *testing.T) {
	tests := []struct {
		aiType AIType
		name   string
	}{
		{AITypeNone, "None"},
		{AITypeWander, "Wander"},
		{AITypeChase, "Chase"},
		{AITypeFlee, "Flee"},
		{AITypePatrol, "Patrol"},
		{AITypeStationary, "Stationary"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := NewEntity(1, EntityTypeEnemy, "Test").WithAI(tt.aiType, 5)
			assert.Equal(t, tt.aiType, entity.AI.Type)
		})
	}
}

func TestEntityBuilderChaining(t *testing.T) {
	// Test comprehensive builder chain
	entity := NewEntity(1, EntityTypeEnemy, "Boss").
		WithPosition(10, 10).
		WithStats(500, 30, 15).
		WithRenderable('B', 255, 0, 0, 255).
		WithSprite("boss.png", 0, 0, 64, 64).
		WithAnimation(8, 12.0).
		WithAI(AITypeChase, 15).
		WithBlocksMovement(true).
		WithBlocksSight(false).
		WithInventory(5)

	assert.NotNil(t, entity.Position)
	assert.NotNil(t, entity.Stats)
	assert.NotNil(t, entity.Renderable)
	assert.NotNil(t, entity.Sprite)
	assert.NotNil(t, entity.AI)
	assert.NotNil(t, entity.Inventory)
	assert.True(t, entity.BlocksMovement)
	assert.False(t, entity.BlocksSight)
	assert.Equal(t, 8, entity.Sprite.AnimationFrames)
}
