package core

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultSpawnConfig(t *testing.T) {
	config := DefaultSpawnConfig()

	assert.Equal(t, 0, config.MinEnemiesPerRoom)
	assert.Equal(t, 3, config.MaxEnemiesPerRoom)
	assert.Equal(t, 0.7, config.EnemyDensity)
}

func TestGenerateSpawnPoints_Empty(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultSpawnConfig()

	// No rooms
	points := GenerateSpawnPoints(nil, 0, 5, 5, rng, config)
	assert.Empty(t, points)

	points = GenerateSpawnPoints([]Position{}, 0, 5, 5, rng, config)
	assert.Empty(t, points)
}

func TestGenerateSpawnPoints_AvoidsPlayerSpawn(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultSpawnConfig()
	config.EnemyDensity = 1.0 // Always spawn
	config.MinEnemiesPerRoom = 1
	config.MaxEnemiesPerRoom = 1

	playerX, playerY := 5, 5
	rooms := []Position{
		{X: playerX, Y: playerY},     // Same as player
		{X: playerX + 1, Y: playerY}, // Too close
		{X: playerX, Y: playerY + 1}, // Too close
	}

	points := GenerateSpawnPoints(rooms, 0, playerX, playerY, rng, config)
	assert.Empty(t, points, "Should not spawn enemies near player")
}

func TestGenerateSpawnPoints_SpawnsEnemies(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultSpawnConfig()
	config.EnemyDensity = 1.0 // Always spawn
	config.MinEnemiesPerRoom = 1
	config.MaxEnemiesPerRoom = 2

	rooms := []Position{
		{X: 10, Y: 10},
		{X: 15, Y: 15},
		{X: 20, Y: 20},
	}

	points := GenerateSpawnPoints(rooms, 0, 5, 5, rng, config)

	assert.NotEmpty(t, points)
	assert.GreaterOrEqual(t, len(points), 3) // At least one per room
}

func TestGenerateSpawnPoints_DeeperLevelHasMoreEnemyTypes(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultSpawnConfig()
	config.EnemyDensity = 1.0
	config.MinEnemiesPerRoom = 5
	config.MaxEnemiesPerRoom = 5

	rooms := []Position{
		{X: 10, Y: 10},
		{X: 15, Y: 15},
		{X: 20, Y: 20},
	}

	// Generate many enemies at depth 4
	points := GenerateSpawnPoints(rooms, 4, 5, 5, rng, config)

	// Collect enemy types
	typeSet := make(map[EnemyType]bool)
	for _, p := range points {
		typeSet[p.EnemyType] = true
	}

	// At depth 4, all enemy types should be available
	// With 15 enemies, we should have several different types
	assert.Greater(t, len(typeSet), 1, "Should have variety of enemy types")
}

func TestEntityManager_SpawnEnemies(t *testing.T) {
	em := NewEntityManager()

	spawnPoints := []SpawnPoint{
		{X: 5, Y: 5, EnemyType: EnemyTypeGoblin},
		{X: 10, Y: 10, EnemyType: EnemyTypeRat},
		{X: 15, Y: 15, EnemyType: EnemyTypeSkeleton},
	}

	enemies := em.SpawnEnemies(spawnPoints)

	require.Len(t, enemies, 3)

	// Verify all enemies were created
	allEnemies := em.GetEntitiesByType(EntityTypeEnemy)
	assert.Len(t, allEnemies, 3)

	// Verify positions
	for i, enemy := range enemies {
		require.NotNil(t, enemy.Position)
		assert.Equal(t, spawnPoints[i].X, enemy.Position.X)
		assert.Equal(t, spawnPoints[i].Y, enemy.Position.Y)
	}
}

func TestEntityManager_SpawnEnemiesForLevel(t *testing.T) {
	em := NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	rooms := []Position{
		{X: 10, Y: 10},
		{X: 15, Y: 15},
		{X: 20, Y: 20},
	}

	enemies := em.SpawnEnemiesForLevel(rooms, 0, 5, 5, rng)

	assert.NotEmpty(t, enemies)

	// All should be enemies
	for _, enemy := range enemies {
		assert.Equal(t, EntityTypeEnemy, enemy.Type)
		assert.NotNil(t, enemy.Stats)
		assert.NotNil(t, enemy.AI)
		assert.True(t, enemy.BlocksMovement)
	}
}

func TestSpawnPoints_Reproducibility(t *testing.T) {
	config := DefaultSpawnConfig()
	config.EnemyDensity = 1.0
	config.MinEnemiesPerRoom = 2
	config.MaxEnemiesPerRoom = 2

	rooms := []Position{
		{X: 10, Y: 10},
		{X: 15, Y: 15},
	}

	// Same seed should produce same results
	rng1 := rand.New(rand.NewSource(12345))
	rng2 := rand.New(rand.NewSource(12345))

	points1 := GenerateSpawnPoints(rooms, 0, 5, 5, rng1, config)
	points2 := GenerateSpawnPoints(rooms, 0, 5, 5, rng2, config)

	require.Equal(t, len(points1), len(points2))

	for i := range points1 {
		assert.Equal(t, points1[i].X, points2[i].X)
		assert.Equal(t, points1[i].Y, points2[i].Y)
		assert.Equal(t, points1[i].EnemyType, points2[i].EnemyType)
	}
}
