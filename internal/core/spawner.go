package core

import "math/rand"

// SpawnConfig configures enemy spawning for a dungeon level.
type SpawnConfig struct {
	MinEnemiesPerRoom int
	MaxEnemiesPerRoom int
	EnemyDensity      float64 // Probability of spawning in each room
}

// DefaultSpawnConfig returns default spawn configuration.
func DefaultSpawnConfig() SpawnConfig {
	return SpawnConfig{
		MinEnemiesPerRoom: 0,
		MaxEnemiesPerRoom: 3,
		EnemyDensity:      0.7, // 70% of rooms have enemies
	}
}

// SpawnPoint represents a location where an enemy can spawn.
type SpawnPoint struct {
	X, Y      int
	EnemyType EnemyType
}

// GenerateSpawnPoints generates spawn points for a dungeon level.
// rooms should be a list of room centers or spawn-valid positions.
// depth is the dungeon depth (0-indexed) affecting which enemies can spawn.
// playerX, playerY is the player spawn position to avoid spawning on.
func GenerateSpawnPoints(rooms []Position, depth int, playerX, playerY int, rng *rand.Rand, config SpawnConfig) []SpawnPoint {
	if rng == nil {
		rng = rand.New(rand.NewSource(0))
	}

	// Get available enemy types for this depth
	availableTypes := GetEnemyTypesForLevel(depth)
	if len(availableTypes) == 0 {
		return nil
	}

	var spawnPoints []SpawnPoint

	for _, room := range rooms {
		// Skip if too close to player spawn
		if ManhattanDist(room.X, room.Y, playerX, playerY) < 3 {
			continue
		}

		// Check if this room should have enemies
		if rng.Float64() > config.EnemyDensity {
			continue
		}

		// Determine number of enemies in this room
		numEnemies := config.MinEnemiesPerRoom
		if config.MaxEnemiesPerRoom > config.MinEnemiesPerRoom {
			numEnemies += rng.Intn(config.MaxEnemiesPerRoom - config.MinEnemiesPerRoom + 1)
		}

		// Add spawn points for this room
		for i := 0; i < numEnemies; i++ {
			// Pick random enemy type from available ones
			enemyType := availableTypes[rng.Intn(len(availableTypes))]

			// Offset position slightly for multiple enemies in same room
			offsetX := 0
			offsetY := 0
			if i > 0 {
				offsetX = rng.Intn(3) - 1
				offsetY = rng.Intn(3) - 1
			}

			spawnPoints = append(spawnPoints, SpawnPoint{
				X:         room.X + offsetX,
				Y:         room.Y + offsetY,
				EnemyType: enemyType,
			})
		}
	}

	return spawnPoints
}

// SpawnEnemies creates enemies at the given spawn points.
func (em *EntityManager) SpawnEnemies(spawnPoints []SpawnPoint) []*Entity {
	var enemies []*Entity
	for _, sp := range spawnPoints {
		enemy := em.CreateEnemy(sp.EnemyType, sp.X, sp.Y)
		enemies = append(enemies, enemy)
	}
	return enemies
}

// SpawnEnemiesForLevel is a convenience function to spawn enemies for a level.
// It takes room centers, dungeon depth, player position, and RNG.
func (em *EntityManager) SpawnEnemiesForLevel(rooms []Position, depth int, playerX, playerY int, rng *rand.Rand) []*Entity {
	config := DefaultSpawnConfig()
	// Increase difficulty with depth
	config.MinEnemiesPerRoom = depth / 2
	config.MaxEnemiesPerRoom = 2 + depth
	if config.MaxEnemiesPerRoom > 5 {
		config.MaxEnemiesPerRoom = 5
	}

	spawnPoints := GenerateSpawnPoints(rooms, depth, playerX, playerY, rng, config)
	return em.SpawnEnemies(spawnPoints)
}
