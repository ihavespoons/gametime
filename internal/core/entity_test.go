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

// Tests for Experience component
func TestNewExperience(t *testing.T) {
	exp := NewExperience()
	assert.Equal(t, 1, exp.Level)
	assert.Equal(t, 0, exp.Current)
	assert.Equal(t, 100, exp.ToNextLvl)
}

func TestExperience_Add(t *testing.T) {
	tests := []struct {
		name           string
		amount         int
		expectedLvlUp  bool
		expectedCurXP  int
	}{
		{"add positive xp without level up", 50, false, 50},
		{"add xp to reach threshold", 100, true, 100},
		{"add zero xp", 0, false, 0},
		{"add negative xp", -10, false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exp := NewExperience()
			leveledUp := exp.Add(tt.amount)
			assert.Equal(t, tt.expectedLvlUp, leveledUp)
			assert.Equal(t, tt.expectedCurXP, exp.Current)
		})
	}
}

func TestExperience_LevelUp(t *testing.T) {
	exp := NewExperience()
	exp.Current = 120 // Some overflow

	newLevel := exp.LevelUp()

	assert.Equal(t, 2, newLevel)
	assert.Equal(t, 2, exp.Level)
	assert.Equal(t, 20, exp.Current) // 120 - 100
	assert.Equal(t, 150, exp.ToNextLvl) // 100 + 50%
}

func TestEntity_WithExperience(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").WithExperience()
	assert.NotNil(t, entity.Experience)
	assert.Equal(t, 1, entity.Experience.Level)
}

func TestEntity_GainExperience(t *testing.T) {
	t.Run("no experience component", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Test")
		leveledUp, level := entity.GainExperience(100)
		assert.False(t, leveledUp)
		assert.Equal(t, 0, level)
	})

	t.Run("gain xp without level up", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Test").WithExperience().WithStats(100, 10, 5)
		leveledUp, level := entity.GainExperience(50)
		assert.False(t, leveledUp)
		assert.Equal(t, 1, level)
		assert.Equal(t, 50, entity.Experience.Current)
	})

	t.Run("level up increases stats", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Test").WithExperience().WithStats(100, 10, 5)
		leveledUp, level := entity.GainExperience(100)
		assert.True(t, leveledUp)
		assert.Equal(t, 2, level)
		// Stats should increase on level up
		assert.Equal(t, 110, entity.Stats.MaxHealth)
		assert.Equal(t, 110, entity.Stats.Health)
		assert.Equal(t, 12, entity.Stats.Attack)
		assert.Equal(t, 6, entity.Stats.Defense)
	})
}

// Tests for Inventory component
func TestNewInventory(t *testing.T) {
	inv := NewInventory(10)
	assert.Equal(t, 10, inv.Capacity)
	assert.Equal(t, 0, inv.Count())
	assert.False(t, inv.IsFull())
}

func TestInventory_AddItem(t *testing.T) {
	inv := NewInventory(2)
	item1 := NewEntity(1, EntityTypeItem, "Potion 1")
	item2 := NewEntity(2, EntityTypeItem, "Potion 2")
	item3 := NewEntity(3, EntityTypeItem, "Potion 3")

	assert.True(t, inv.AddItem(item1))
	assert.True(t, inv.AddItem(item2))
	assert.True(t, inv.IsFull())
	assert.False(t, inv.AddItem(item3))
}

func TestInventory_GetItem(t *testing.T) {
	inv := NewInventory(5)
	item := NewEntity(42, EntityTypeItem, "Sword")
	inv.AddItem(item)

	found := inv.GetItem(42)
	assert.NotNil(t, found)
	assert.Equal(t, "Sword", found.Name)

	notFound := inv.GetItem(99)
	assert.Nil(t, notFound)
}

func TestInventory_RemoveItem(t *testing.T) {
	inv := NewInventory(5)
	item := NewEntity(42, EntityTypeItem, "Sword")
	inv.AddItem(item)

	removed := inv.RemoveItem(42)
	assert.NotNil(t, removed)
	assert.Equal(t, "Sword", removed.Name)
	assert.Equal(t, 0, inv.Count())

	removedAgain := inv.RemoveItem(42)
	assert.Nil(t, removedAgain)
}

func TestEntity_WithInventory(t *testing.T) {
	entity := NewEntity(1, EntityTypePlayer, "Test").WithInventory(20)
	assert.NotNil(t, entity.Inventory)
	assert.Equal(t, 20, entity.Inventory.Capacity)
}

func TestEntity_PickupItem(t *testing.T) {
	t.Run("no inventory", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player")
		item := NewEntity(2, EntityTypeItem, "Potion")
		assert.False(t, entity.PickupItem(item))
	})

	t.Run("successful pickup", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithInventory(5)
		item := NewEntity(2, EntityTypeItem, "Potion")
		assert.True(t, entity.PickupItem(item))
		assert.Equal(t, 1, entity.Inventory.Count())
	})

	t.Run("inventory full", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithInventory(1)
		item1 := NewEntity(2, EntityTypeItem, "Potion 1")
		item2 := NewEntity(3, EntityTypeItem, "Potion 2")
		entity.PickupItem(item1)
		assert.False(t, entity.PickupItem(item2))
	})
}

func TestEntity_DropItem(t *testing.T) {
	t.Run("no inventory", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player")
		assert.Nil(t, entity.DropItem(42))
	})

	t.Run("item not found", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithInventory(5)
		assert.Nil(t, entity.DropItem(42))
	})

	t.Run("successful drop", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithInventory(5)
		item := NewEntity(42, EntityTypeItem, "Sword")
		entity.PickupItem(item)

		dropped := entity.DropItem(42)
		assert.NotNil(t, dropped)
		assert.Equal(t, "Sword", dropped.Name)
		assert.Equal(t, 0, entity.Inventory.Count())
	})
}

// Tests for Consumable component and UseItem
func TestEntity_WithConsumable(t *testing.T) {
	effect := ItemEffect{HealAmount: 50, AttackBonus: 5}
	item := NewEntity(1, EntityTypeItem, "Potion").WithConsumable(effect)

	assert.NotNil(t, item.Consumable)
	assert.Equal(t, 50, item.Consumable.Effect.HealAmount)
	assert.Equal(t, 5, item.Consumable.Effect.AttackBonus)
}

func TestEntity_UseItem(t *testing.T) {
	t.Run("no inventory", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithStats(100, 10, 5)
		assert.False(t, entity.UseItem(42))
	})

	t.Run("item not found", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithInventory(5).WithStats(100, 10, 5)
		assert.False(t, entity.UseItem(42))
	})

	t.Run("item not consumable", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithInventory(5).WithStats(100, 10, 5)
		sword := NewEntity(42, EntityTypeItem, "Sword")
		entity.PickupItem(sword)
		assert.False(t, entity.UseItem(42))
		assert.Equal(t, 1, entity.Inventory.Count()) // Item still there
	})

	t.Run("use healing potion", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithInventory(5).WithStats(100, 10, 5)
		entity.TakeDamage(50)
		assert.Equal(t, 50, entity.Stats.Health)

		potion := NewEntity(42, EntityTypeItem, "Health Potion").
			WithConsumable(ItemEffect{HealAmount: 30})
		entity.PickupItem(potion)

		assert.True(t, entity.UseItem(42))
		assert.Equal(t, 80, entity.Stats.Health)
		assert.Equal(t, 0, entity.Inventory.Count())
	})

	t.Run("use buff item", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithInventory(5).WithStats(100, 10, 5)
		buff := NewEntity(42, EntityTypeItem, "Strength Potion").
			WithConsumable(ItemEffect{AttackBonus: 5, DefenseBonus: 2})
		entity.PickupItem(buff)

		assert.True(t, entity.UseItem(42))
		assert.Equal(t, 15, entity.Stats.Attack)
		assert.Equal(t, 7, entity.Stats.Defense)
	})

	t.Run("use damage item", func(t *testing.T) {
		entity := NewEntity(1, EntityTypePlayer, "Player").WithInventory(5).WithStats(100, 10, 5)
		poison := NewEntity(42, EntityTypeItem, "Poison").
			WithConsumable(ItemEffect{DamageAmount: 20})
		entity.PickupItem(poison)

		assert.True(t, entity.UseItem(42))
		assert.Equal(t, 80, entity.Stats.Health)
	})
}
