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
