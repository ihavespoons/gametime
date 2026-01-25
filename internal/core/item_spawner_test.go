package core

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultItemSpawnConfig(t *testing.T) {
	config := DefaultItemSpawnConfig()
	assert.Equal(t, 0, config.MinItemsPerRoom)
	assert.Equal(t, 2, config.MaxItemsPerRoom)
	assert.Equal(t, 0.5, config.ItemDensity)
	assert.Equal(t, 5, config.GoldMinAmount)
	assert.Equal(t, 50, config.GoldMaxAmount)
}

func TestGenerateItemSpawnPoints_Empty(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultItemSpawnConfig()

	// No rooms
	spawnPoints := GenerateItemSpawnPoints(nil, 0, 0, 0, rng, config)
	assert.Empty(t, spawnPoints)

	// Empty room slice
	spawnPoints = GenerateItemSpawnPoints([]Position{}, 0, 0, 0, rng, config)
	assert.Empty(t, spawnPoints)
}

func TestGenerateItemSpawnPoints_AvoidsPlayerSpawn(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultItemSpawnConfig()
	config.ItemDensity = 1.0 // Always spawn

	rooms := []Position{
		{X: 0, Y: 0}, // Player spawn
		{X: 1, Y: 0}, // Near player
		{X: 5, Y: 5}, // Far from player
	}

	spawnPoints := GenerateItemSpawnPoints(rooms, 0, 0, 0, rng, config)

	// Should not spawn at or near player position
	for _, sp := range spawnPoints {
		dist := ManhattanDist(sp.X, sp.Y, 0, 0)
		assert.GreaterOrEqual(t, dist, 2, "Item should not spawn too close to player")
	}
}

func TestGenerateItemSpawnPoints_SpawnsItems(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultItemSpawnConfig()
	config.ItemDensity = 1.0  // Always spawn
	config.MinItemsPerRoom = 1
	config.MaxItemsPerRoom = 2

	rooms := []Position{
		{X: 5, Y: 5},
		{X: 10, Y: 10},
		{X: 15, Y: 15},
	}

	spawnPoints := GenerateItemSpawnPoints(rooms, 0, 0, 0, rng, config)
	assert.NotEmpty(t, spawnPoints)
	assert.GreaterOrEqual(t, len(spawnPoints), 3) // At least one per room
}

func TestEntityManager_CreateItem(t *testing.T) {
	em := NewEntityManager()

	t.Run("create health potion", func(t *testing.T) {
		item := em.CreateItem(ItemTypeHealthPotion, 5, 5)
		assert.NotNil(t, item)
		assert.Equal(t, "Health Potion", item.Name)
		assert.Equal(t, EntityTypeItem, item.Type)
		assert.NotNil(t, item.Position)
		assert.Equal(t, 5, item.Position.X)
		assert.Equal(t, 5, item.Position.Y)
		assert.NotNil(t, item.Renderable)
		assert.NotNil(t, item.Item)
		assert.NotNil(t, item.Consumable)
		assert.Equal(t, 50, item.Consumable.Effect.HealAmount)
	})

	t.Run("create sword", func(t *testing.T) {
		item := em.CreateItem(ItemTypeSword, 10, 10)
		assert.NotNil(t, item)
		assert.Equal(t, "Iron Sword", item.Name)
		assert.NotNil(t, item.Equippable)
		assert.Equal(t, EquipSlotWeapon, item.Equippable.Slot)
		assert.Equal(t, 5, item.Equippable.AttackBonus)
		assert.Nil(t, item.Consumable)
	})

	t.Run("create gold stack", func(t *testing.T) {
		item := em.CreateItemWithStack(ItemTypeGold, 5, 5, 100)
		assert.NotNil(t, item)
		assert.Equal(t, "Gold", item.Name)
		assert.True(t, item.Item.Stackable)
		assert.Equal(t, 100, item.Item.StackCount)
	})

	t.Run("invalid item type", func(t *testing.T) {
		item := em.CreateItem(ItemType(9999), 5, 5)
		assert.Nil(t, item)
	})
}

func TestEntityManager_SpawnItems(t *testing.T) {
	em := NewEntityManager()
	spawnPoints := []ItemSpawnPoint{
		{X: 5, Y: 5, ItemType: ItemTypeHealthPotion, Count: 1},
		{X: 10, Y: 10, ItemType: ItemTypeGold, Count: 50},
	}

	items := em.SpawnItems(spawnPoints)
	assert.Len(t, items, 2)
	assert.Equal(t, "Health Potion", items[0].Name)
	assert.Equal(t, "Gold", items[1].Name)
	assert.Equal(t, 50, items[1].Item.StackCount)
}

func TestEntityManager_SpawnItemsForLevel(t *testing.T) {
	em := NewEntityManager()
	rng := rand.New(rand.NewSource(42))
	rooms := []Position{
		{X: 5, Y: 5},
		{X: 10, Y: 10},
		{X: 15, Y: 15},
		{X: 20, Y: 20},
	}

	items := em.SpawnItemsForLevel(rooms, 0, 0, 0, rng)
	assert.NotEmpty(t, items)
}

func TestDefaultEnemyLoot(t *testing.T) {
	tests := []struct {
		enemyType   EnemyType
		minChance   float64
	}{
		{EnemyTypeRat, 0.3},
		{EnemyTypeGoblin, 0.5},
		{EnemyTypeSkeleton, 0.6},
		{EnemyTypeOrc, 0.7},
		{EnemyTypeTroll, 0.8},
		{EnemyTypeDragon, 1.0},
	}

	for _, tt := range tests {
		t.Run(Itoa(int(tt.enemyType)), func(t *testing.T) {
			loot := DefaultEnemyLoot(tt.enemyType)
			assert.GreaterOrEqual(t, loot.DropChance, tt.minChance)
			assert.NotEmpty(t, loot.Entries)
		})
	}
}

func TestRollLoot(t *testing.T) {
	t.Run("dragon always drops", func(t *testing.T) {
		dropped := false
		for i := 0; i < 10; i++ {
			rng := rand.New(rand.NewSource(int64(i)))
			_, _, drop := RollLoot(EnemyTypeDragon, rng)
			if drop {
				dropped = true
				break
			}
		}
		assert.True(t, dropped, "Dragon should drop loot")
	})

	t.Run("returns valid item type", func(t *testing.T) {
		rng := rand.New(rand.NewSource(42))
		itemType, count, drop := RollLoot(EnemyTypeGoblin, rng)
		if drop {
			assert.GreaterOrEqual(t, count, 1)
			_, ok := ItemDefinitions[itemType]
			assert.True(t, ok, "Dropped item should have a valid definition")
		}
	})
}

func TestEntityManager_DropLoot(t *testing.T) {
	em := NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	// Run multiple times to get a drop
	var droppedItem *Entity
	for i := 0; i < 20; i++ {
		rng = rand.New(rand.NewSource(int64(i)))
		droppedItem = em.DropLoot(EnemyTypeDragon, 5, 5, rng)
		if droppedItem != nil {
			break
		}
	}

	assert.NotNil(t, droppedItem)
	assert.NotNil(t, droppedItem.Position)
	assert.Equal(t, 5, droppedItem.Position.X)
	assert.Equal(t, 5, droppedItem.Position.Y)
}

func TestItemSpawnPoints_Reproducibility(t *testing.T) {
	rooms := []Position{
		{X: 5, Y: 5},
		{X: 10, Y: 10},
		{X: 15, Y: 15},
	}
	config := DefaultItemSpawnConfig()
	config.ItemDensity = 0.8

	// Same seed should produce same results
	rng1 := rand.New(rand.NewSource(12345))
	rng2 := rand.New(rand.NewSource(12345))

	points1 := GenerateItemSpawnPoints(rooms, 0, 0, 0, rng1, config)
	points2 := GenerateItemSpawnPoints(rooms, 0, 0, 0, rng2, config)

	assert.Equal(t, len(points1), len(points2))
	for i := range points1 {
		assert.Equal(t, points1[i].X, points2[i].X)
		assert.Equal(t, points1[i].Y, points2[i].Y)
		assert.Equal(t, points1[i].ItemType, points2[i].ItemType)
	}
}
