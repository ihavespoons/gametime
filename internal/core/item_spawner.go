package core

import "math/rand"

// ItemSpawnConfig configures item spawning for a dungeon level.
type ItemSpawnConfig struct {
	MinItemsPerRoom int
	MaxItemsPerRoom int
	ItemDensity     float64 // Probability of spawning items in each room
	GoldMinAmount   int
	GoldMaxAmount   int
}

// DefaultItemSpawnConfig returns default item spawn configuration.
func DefaultItemSpawnConfig() ItemSpawnConfig {
	return ItemSpawnConfig{
		MinItemsPerRoom: 0,
		MaxItemsPerRoom: 2,
		ItemDensity:     0.5, // 50% of rooms have items
		GoldMinAmount:   5,
		GoldMaxAmount:   50,
	}
}

// ItemSpawnPoint represents a location where an item can spawn.
type ItemSpawnPoint struct {
	X        int
	Y        int
	ItemType ItemType
	Count    int // For stackable items
}

// GenerateItemSpawnPoints generates spawn points for items on a dungeon level.
func GenerateItemSpawnPoints(rooms []Position, depth int, playerX, playerY int, rng *rand.Rand, config ItemSpawnConfig) []ItemSpawnPoint {
	if rng == nil {
		rng = rand.New(rand.NewSource(0))
	}

	// Get available item types for this depth
	availableTypes := GetItemTypesForDepth(depth)
	if len(availableTypes) == 0 {
		return nil
	}

	// Build a weighted list of items
	type weightedItem struct {
		itemType ItemType
		weight   int
	}
	var weightedItems []weightedItem
	totalWeight := 0
	for _, itemType := range availableTypes {
		if def, ok := ItemDefinitions[itemType]; ok && def.DropWeight > 0 {
			weightedItems = append(weightedItems, weightedItem{itemType, def.DropWeight})
			totalWeight += def.DropWeight
		}
	}

	if totalWeight == 0 {
		return nil
	}

	var spawnPoints []ItemSpawnPoint

	for _, room := range rooms {
		// Skip if too close to player spawn
		if ManhattanDist(room.X, room.Y, playerX, playerY) < 2 {
			continue
		}

		// Check if this room should have items
		if rng.Float64() > config.ItemDensity {
			continue
		}

		// Determine number of items in this room
		numItems := config.MinItemsPerRoom
		if config.MaxItemsPerRoom > config.MinItemsPerRoom {
			numItems += rng.Intn(config.MaxItemsPerRoom - config.MinItemsPerRoom + 1)
		}

		// Add spawn points for this room
		for i := 0; i < numItems; i++ {
			// Pick random item type from weighted list
			roll := rng.Intn(totalWeight)
			var selectedType ItemType
			cumWeight := 0
			for _, wi := range weightedItems {
				cumWeight += wi.weight
				if roll < cumWeight {
					selectedType = wi.itemType
					break
				}
			}

			// Offset position slightly for multiple items in same room
			offsetX := 0
			offsetY := 0
			if i > 0 {
				offsetX = rng.Intn(3) - 1
				offsetY = rng.Intn(3) - 1
			}

			// Determine stack count for gold/stackable items
			count := 1
			if _, ok := ItemDefinitions[selectedType]; ok {
				if selectedType == ItemTypeGold {
					count = config.GoldMinAmount + rng.Intn(config.GoldMaxAmount-config.GoldMinAmount+1)
					// Increase gold with depth
					count = count * (1 + depth/2)
				}
			}

			spawnPoints = append(spawnPoints, ItemSpawnPoint{
				X:        room.X + offsetX,
				Y:        room.Y + offsetY,
				ItemType: selectedType,
				Count:    count,
			})
		}
	}

	return spawnPoints
}

// SpawnItems creates items at the given spawn points.
func (em *EntityManager) SpawnItems(spawnPoints []ItemSpawnPoint) []*Entity {
	var items []*Entity
	for _, sp := range spawnPoints {
		var item *Entity
		if sp.Count > 1 {
			item = em.CreateItemWithStack(sp.ItemType, sp.X, sp.Y, sp.Count)
		} else {
			item = em.CreateItem(sp.ItemType, sp.X, sp.Y)
		}
		if item != nil {
			items = append(items, item)
		}
	}
	return items
}

// SpawnItemsForLevel is a convenience function to spawn items for a level.
func (em *EntityManager) SpawnItemsForLevel(rooms []Position, depth int, playerX, playerY int, rng *rand.Rand) []*Entity {
	config := DefaultItemSpawnConfig()
	// Adjust config based on depth
	config.ItemDensity = 0.5 + float64(depth)*0.05 // More items at deeper levels
	if config.ItemDensity > 0.8 {
		config.ItemDensity = 0.8
	}
	config.MaxItemsPerRoom = 2 + depth/2
	if config.MaxItemsPerRoom > 5 {
		config.MaxItemsPerRoom = 5
	}

	spawnPoints := GenerateItemSpawnPoints(rooms, depth, playerX, playerY, rng, config)
	return em.SpawnItems(spawnPoints)
}

// LootTable represents possible drops from an enemy.
type LootTable struct {
	Entries    []LootEntry
	DropChance float64 // Chance that any drop occurs
}

// LootEntry represents a single possible drop.
type LootEntry struct {
	ItemType   ItemType
	Weight     int // Relative weight
	MinCount   int
	MaxCount   int
}

// DefaultEnemyLoot returns the default loot table for an enemy type.
func DefaultEnemyLoot(enemyType EnemyType) LootTable {
	switch enemyType {
	case EnemyTypeRat:
		return LootTable{
			DropChance: 0.3,
			Entries: []LootEntry{
				{ItemTypeGold, 50, 1, 5},
				{ItemTypeFood, 30, 1, 1},
			},
		}
	case EnemyTypeGoblin:
		return LootTable{
			DropChance: 0.5,
			Entries: []LootEntry{
				{ItemTypeGold, 40, 5, 15},
				{ItemTypeHealthPotion, 20, 1, 1},
				{ItemTypeDagger, 15, 1, 1},
				{ItemTypeLeatherCap, 10, 1, 1},
				{ItemTypeLeatherGloves, 10, 1, 1},
			},
		}
	case EnemyTypeSkeleton:
		return LootTable{
			DropChance: 0.6,
			Entries: []LootEntry{
				{ItemTypeGold, 30, 10, 25},
				{ItemTypeHealthPotion, 15, 1, 1},
				{ItemTypeSword, 15, 1, 1},
				{ItemTypeIronHelm, 10, 1, 1},
				{ItemTypeChainmail, 10, 1, 1},
				{ItemTypeKey, 5, 1, 1},
			},
		}
	case EnemyTypeOrc:
		return LootTable{
			DropChance: 0.7,
			Entries: []LootEntry{
				{ItemTypeGold, 25, 20, 50},
				{ItemTypeHealthPotion, 15, 1, 2},
				{ItemTypeAxe, 15, 1, 1},
				{ItemTypeChainmail, 10, 1, 1},
				{ItemTypeIronGauntlets, 10, 1, 1},
				{ItemTypeStrengthPotion, 10, 1, 1},
			},
		}
	case EnemyTypeTroll:
		return LootTable{
			DropChance: 0.8,
			Entries: []LootEntry{
				{ItemTypeGold, 20, 50, 100},
				{ItemTypeHealthPotion, 10, 1, 2},
				{ItemTypeMace, 15, 1, 1},
				{ItemTypePlateMail, 10, 1, 1},
				{ItemTypeSteelHelm, 10, 1, 1},
				{ItemTypeDefensePotion, 10, 1, 1},
				{ItemTypeRing, 5, 1, 1},
			},
		}
	case EnemyTypeDragon:
		return LootTable{
			DropChance: 1.0, // Always drops
			Entries: []LootEntry{
				{ItemTypeGold, 15, 100, 250},
				{ItemTypeGem, 15, 1, 3},
				{ItemTypeStaff, 15, 1, 1},
				{ItemTypePlateMail, 10, 1, 1},
				{ItemTypeSteelHelm, 10, 1, 1},
				{ItemTypeRing, 10, 1, 1},
				{ItemTypeAmulet, 10, 1, 1},
				{ItemTypeHealthPotion, 10, 2, 3},
			},
		}
	default:
		return LootTable{
			DropChance: 0.3,
			Entries: []LootEntry{
				{ItemTypeGold, 100, 1, 10},
			},
		}
	}
}

// RollLoot determines what an enemy drops on death.
func RollLoot(enemyType EnemyType, rng *rand.Rand) (ItemType, int, bool) {
	if rng == nil {
		rng = rand.New(rand.NewSource(0))
	}

	lootTable := DefaultEnemyLoot(enemyType)

	// Check if drop occurs
	if rng.Float64() > lootTable.DropChance {
		return 0, 0, false
	}

	// Calculate total weight
	totalWeight := 0
	for _, entry := range lootTable.Entries {
		totalWeight += entry.Weight
	}
	if totalWeight == 0 {
		return 0, 0, false
	}

	// Roll for item
	roll := rng.Intn(totalWeight)
	cumWeight := 0
	for _, entry := range lootTable.Entries {
		cumWeight += entry.Weight
		if roll < cumWeight {
			count := entry.MinCount
			if entry.MaxCount > entry.MinCount {
				count += rng.Intn(entry.MaxCount - entry.MinCount + 1)
			}
			return entry.ItemType, count, true
		}
	}

	return 0, 0, false
}

// DropLoot creates a loot drop at the given position.
func (em *EntityManager) DropLoot(enemyType EnemyType, x, y int, rng *rand.Rand) *Entity {
	itemType, count, shouldDrop := RollLoot(enemyType, rng)
	if !shouldDrop {
		return nil
	}

	if count > 1 {
		return em.CreateItemWithStack(itemType, x, y, count)
	}
	return em.CreateItem(itemType, x, y)
}
