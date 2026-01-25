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
	assert.True(t, config.UseWeightedSpawn)
	assert.Equal(t, 3, config.MinPlayerDistance)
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

func TestGetEnemySpawnWeights(t *testing.T) {
	tests := []struct {
		name       string
		depth      int
		wantMinLen int
	}{
		{"Level 0", 0, 2}, // Rat and Goblin
		{"Level 1", 1, 3}, // Adds Skeleton
		{"Level 2", 2, 4}, // Adds Orc
		{"Level 3", 3, 5}, // Adds Troll
		{"Level 4", 4, 6}, // Adds Dragon
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			weights := GetEnemySpawnWeights(tt.depth)
			assert.GreaterOrEqual(t, len(weights), tt.wantMinLen)

			// Verify all weights are positive
			for _, w := range weights {
				assert.Greater(t, w.Weight, 0, "Weight should be positive for %v", w.Type)
			}
		})
	}
}

func TestSelectWeightedEnemy(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	// Test with empty weights
	t.Run("Empty weights", func(t *testing.T) {
		result := SelectWeightedEnemy([]EnemySpawnWeight{}, rng)
		assert.Equal(t, EnemyTypeGoblin, result, "Should return Goblin as fallback")
	})

	// Test with single weight
	t.Run("Single weight", func(t *testing.T) {
		weights := []EnemySpawnWeight{{Type: EnemyTypeRat, Weight: 10}}
		result := SelectWeightedEnemy(weights, rng)
		assert.Equal(t, EnemyTypeRat, result)
	})

	// Test weighted distribution over many iterations
	t.Run("Weighted distribution", func(t *testing.T) {
		weights := []EnemySpawnWeight{
			{Type: EnemyTypeRat, Weight: 80},    // 80%
			{Type: EnemyTypeGoblin, Weight: 20}, // 20%
		}

		counts := make(map[EnemyType]int)
		iterations := 1000

		for i := 0; i < iterations; i++ {
			result := SelectWeightedEnemy(weights, rng)
			counts[result]++
		}

		// Rat should appear significantly more than Goblin
		assert.Greater(t, counts[EnemyTypeRat], counts[EnemyTypeGoblin],
			"Rat (weight 80) should appear more often than Goblin (weight 20)")

		// Rough check: Rat should be around 80% (with some variance)
		ratPct := float64(counts[EnemyTypeRat]) / float64(iterations) * 100
		assert.InDelta(t, 80.0, ratPct, 10.0, "Rat should appear ~80%% of the time")
	})
}

func TestRoomBounds_GetFloorTiles(t *testing.T) {
	t.Run("With nil walkable check", func(t *testing.T) {
		room := RoomBounds{X: 0, Y: 0, Width: 5, Height: 5}
		tiles := room.GetFloorTiles(nil)

		// Interior is 3x3 (excluding walls)
		assert.Len(t, tiles, 9)
	})

	t.Run("With walkable check", func(t *testing.T) {
		room := RoomBounds{X: 0, Y: 0, Width: 5, Height: 5}
		// Only even coordinates are walkable
		isWalkable := func(x, y int) bool {
			return x%2 == 0 && y%2 == 0
		}
		tiles := room.GetFloorTiles(isWalkable)

		// Should only include tiles where both coords are even
		for _, tile := range tiles {
			assert.Equal(t, 0, tile.X%2, "X should be even")
			assert.Equal(t, 0, tile.Y%2, "Y should be even")
		}
	})

	t.Run("Small room", func(t *testing.T) {
		room := RoomBounds{X: 0, Y: 0, Width: 3, Height: 3}
		tiles := room.GetFloorTiles(nil)

		// Interior is only 1x1
		assert.Len(t, tiles, 1)
		assert.Equal(t, Position{X: 1, Y: 1}, tiles[0])
	})

	t.Run("Too small room", func(t *testing.T) {
		room := RoomBounds{X: 0, Y: 0, Width: 2, Height: 2}
		tiles := room.GetFloorTiles(nil)

		// No interior tiles
		assert.Empty(t, tiles)
	})
}

func TestGenerateSpawnPointsWithRooms(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultSpawnConfig()
	config.EnemyDensity = 1.0 // Always spawn
	config.MinEnemiesPerRoom = 2
	config.MaxEnemiesPerRoom = 3

	rooms := []RoomBounds{
		{X: 0, Y: 0, Width: 6, Height: 6},   // 4x4 interior = 16 tiles
		{X: 10, Y: 10, Width: 5, Height: 5}, // 3x3 interior = 9 tiles
	}

	isWalkable := func(x, y int) bool { return true }

	points := GenerateSpawnPointsWithRooms(rooms, 0, 50, 50, rng, config, isWalkable)

	assert.NotEmpty(t, points)
	assert.GreaterOrEqual(t, len(points), 4) // At least 2 per room

	// Verify no duplicate positions
	positions := make(map[Position]bool)
	for _, p := range points {
		pos := Position{X: p.X, Y: p.Y}
		assert.False(t, positions[pos], "Should not have duplicate positions")
		positions[pos] = true
	}
}

func TestGenerateSpawnPointsWithRooms_AvoidsPlayer(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultSpawnConfig()
	config.EnemyDensity = 1.0
	config.MinEnemiesPerRoom = 5
	config.MaxEnemiesPerRoom = 5
	config.MinPlayerDistance = 3

	// Player is at center of first room
	rooms := []RoomBounds{
		{X: 0, Y: 0, Width: 6, Height: 6}, // Center at (3, 3)
	}

	isWalkable := func(x, y int) bool { return true }

	points := GenerateSpawnPointsWithRooms(rooms, 0, 3, 3, rng, config, isWalkable)

	// Room center is player location, so no enemies should spawn
	assert.Empty(t, points, "Should not spawn enemies near player")
}

func TestValidateSpawnPoints(t *testing.T) {
	points := []SpawnPoint{
		{X: 1, Y: 1, EnemyType: EnemyTypeRat},
		{X: 2, Y: 2, EnemyType: EnemyTypeGoblin},
		{X: 3, Y: 3, EnemyType: EnemyTypeSkeleton},
		{X: 2, Y: 2, EnemyType: EnemyTypeOrc}, // Duplicate position
	}

	t.Run("Nil validator", func(t *testing.T) {
		result := ValidateSpawnPoints(points, nil)
		assert.Equal(t, points, result)
	})

	t.Run("Filter invalid positions", func(t *testing.T) {
		// Only positions where both coords are odd are valid
		isValid := func(x, y int) bool {
			return x%2 == 1 && y%2 == 1
		}

		result := ValidateSpawnPoints(points, isValid)
		assert.Len(t, result, 2) // Only (1,1) and (3,3)

		for _, p := range result {
			assert.Equal(t, 1, p.X%2, "X should be odd")
			assert.Equal(t, 1, p.Y%2, "Y should be odd")
		}
	})

	t.Run("Remove duplicates", func(t *testing.T) {
		result := ValidateSpawnPoints(points, func(x, y int) bool { return true })
		assert.Len(t, result, 3) // 4 points but one is duplicate

		// Check no duplicates
		positions := make(map[Position]bool)
		for _, p := range result {
			pos := Position{X: p.X, Y: p.Y}
			assert.False(t, positions[pos], "Should not have duplicates")
			positions[pos] = true
		}
	})
}

func TestSpawnEnemiesForLevelWithRooms(t *testing.T) {
	em := NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	rooms := []RoomBounds{
		{X: 5, Y: 5, Width: 6, Height: 6},
		{X: 15, Y: 15, Width: 5, Height: 5},
	}

	isWalkable := func(x, y int) bool { return true }

	enemies := em.SpawnEnemiesForLevelWithRooms(rooms, 0, 0, 0, rng, isWalkable)

	assert.NotEmpty(t, enemies)

	// All should be enemies with proper components
	for _, enemy := range enemies {
		assert.Equal(t, EntityTypeEnemy, enemy.Type)
		assert.NotNil(t, enemy.Stats)
		assert.NotNil(t, enemy.AI)
		assert.True(t, enemy.BlocksMovement)
	}

	// Verify no duplicate positions
	positions := make(map[Position]bool)
	for _, enemy := range enemies {
		pos := *enemy.Position
		assert.False(t, positions[pos], "Enemies should not overlap")
		positions[pos] = true
	}
}

func TestSpawnEnemiesWithConfig(t *testing.T) {
	em := NewEntityManager()
	rng := rand.New(rand.NewSource(42))

	rooms := []Position{
		{X: 10, Y: 10},
		{X: 15, Y: 15},
	}

	config := SpawnConfig{
		MinEnemiesPerRoom: 1,
		MaxEnemiesPerRoom: 2,
		EnemyDensity:      1.0,
		UseWeightedSpawn:  false,
		MinPlayerDistance: 3,
	}

	// Only spawn on even coordinates
	isValid := func(x, y int) bool {
		return x%2 == 0 && y%2 == 0
	}

	enemies := em.SpawnEnemiesWithConfig(rooms, 0, 0, 0, rng, config, isValid)

	// Verify all enemies are on valid positions
	for _, enemy := range enemies {
		assert.Equal(t, 0, enemy.Position.X%2, "Enemy X should be even")
		assert.Equal(t, 0, enemy.Position.Y%2, "Enemy Y should be even")
	}
}

func TestWeightedSpawnDistribution(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	config := DefaultSpawnConfig()
	config.EnemyDensity = 1.0
	config.MinEnemiesPerRoom = 10
	config.MaxEnemiesPerRoom = 10
	config.UseWeightedSpawn = true

	// Generate lots of spawn points to check distribution
	rooms := make([]Position, 20)
	for i := range rooms {
		rooms[i] = Position{X: i*10 + 10, Y: i*10 + 10}
	}

	points := GenerateSpawnPoints(rooms, 0, 0, 0, rng, config)

	// Count enemy types
	typeCounts := make(map[EnemyType]int)
	for _, p := range points {
		typeCounts[p.EnemyType]++
	}

	// At depth 0, only Rat and Goblin available
	// Rat (weight 50) should be more common than Goblin (weight 40)
	assert.Greater(t, typeCounts[EnemyTypeRat], 0, "Should have rats")
	assert.Greater(t, typeCounts[EnemyTypeGoblin], 0, "Should have goblins")

	// No higher level enemies should appear
	assert.Equal(t, 0, typeCounts[EnemyTypeSkeleton], "Skeleton shouldn't spawn at depth 0")
	assert.Equal(t, 0, typeCounts[EnemyTypeOrc], "Orc shouldn't spawn at depth 0")
}
