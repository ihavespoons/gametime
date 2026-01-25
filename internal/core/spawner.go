package core

import "math/rand"

// SpawnConfig configures enemy spawning for a dungeon level.
type SpawnConfig struct {
	MinEnemiesPerRoom int
	MaxEnemiesPerRoom int
	EnemyDensity      float64 // Probability of spawning in each room
	UseWeightedSpawn  bool    // Use weighted random selection for enemy types
	MinPlayerDistance int     // Minimum distance from player spawn
}

// DefaultSpawnConfig returns default spawn configuration.
func DefaultSpawnConfig() SpawnConfig {
	return SpawnConfig{
		MinEnemiesPerRoom: 0,
		MaxEnemiesPerRoom: 3,
		EnemyDensity:      0.7, // 70% of rooms have enemies
		UseWeightedSpawn:  true,
		MinPlayerDistance: 3,
	}
}

// EnemySpawnWeight defines spawn probability weight for an enemy type.
// Higher weights mean more common spawns.
type EnemySpawnWeight struct {
	Type   EnemyType
	Weight int
}

// GetEnemySpawnWeights returns spawn weights for enemies available at the given depth.
// Weaker enemies have higher weights (more common).
func GetEnemySpawnWeights(depth int) []EnemySpawnWeight {
	weights := []EnemySpawnWeight{}

	// Base weights - weaker enemies are more common
	allWeights := map[EnemyType]int{
		EnemyTypeRat:      50, // Very common
		EnemyTypeGoblin:   40, // Common
		EnemyTypeSkeleton: 25, // Moderate
		EnemyTypeOrc:      15, // Uncommon
		EnemyTypeTroll:    8,  // Rare
		EnemyTypeDragon:   3,  // Very rare
	}

	for _, enemyType := range GetEnemyTypesForLevel(depth) {
		if w, ok := allWeights[enemyType]; ok {
			weights = append(weights, EnemySpawnWeight{Type: enemyType, Weight: w})
		}
	}

	return weights
}

// SelectWeightedEnemy selects an enemy type using weighted random selection.
func SelectWeightedEnemy(weights []EnemySpawnWeight, rng *rand.Rand) EnemyType {
	if len(weights) == 0 {
		return EnemyTypeGoblin // Fallback
	}

	totalWeight := 0
	for _, w := range weights {
		totalWeight += w.Weight
	}

	if totalWeight <= 0 {
		return weights[0].Type
	}

	roll := rng.Intn(totalWeight)
	cumulative := 0

	for _, w := range weights {
		cumulative += w.Weight
		if roll < cumulative {
			return w.Type
		}
	}

	return weights[len(weights)-1].Type
}

// RoomBounds represents the boundaries of a room for spawn point generation.
type RoomBounds struct {
	X, Y          int
	Width, Height int
}

// GetFloorTiles returns all valid floor tile positions within the room bounds.
// Uses the IsWalkable callback to validate positions.
func (r RoomBounds) GetFloorTiles(isWalkable func(x, y int) bool) []Position {
	tiles := []Position{}

	// Interior tiles only (excluding walls at the boundary)
	for y := r.Y + 1; y < r.Y+r.Height-1; y++ {
		for x := r.X + 1; x < r.X+r.Width-1; x++ {
			if isWalkable == nil || isWalkable(x, y) {
				tiles = append(tiles, Position{X: x, Y: y})
			}
		}
	}

	return tiles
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

	// Get weighted spawn table if enabled
	var weights []EnemySpawnWeight
	if config.UseWeightedSpawn {
		weights = GetEnemySpawnWeights(depth)
	}

	minDist := config.MinPlayerDistance
	if minDist <= 0 {
		minDist = 3 // Default minimum distance
	}

	var spawnPoints []SpawnPoint

	for _, room := range rooms {
		// Skip if too close to player spawn
		if ManhattanDist(room.X, room.Y, playerX, playerY) < minDist {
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
			// Pick enemy type using weighted or uniform selection
			var enemyType EnemyType
			if config.UseWeightedSpawn && len(weights) > 0 {
				enemyType = SelectWeightedEnemy(weights, rng)
			} else {
				enemyType = availableTypes[rng.Intn(len(availableTypes))]
			}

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

// GenerateSpawnPointsWithRooms generates spawn points using full room information
// for better placement throughout room interiors.
func GenerateSpawnPointsWithRooms(rooms []RoomBounds, depth int, playerX, playerY int, rng *rand.Rand, config SpawnConfig, isWalkable func(x, y int) bool) []SpawnPoint {
	if rng == nil {
		rng = rand.New(rand.NewSource(0))
	}

	// Get available enemy types for this depth
	availableTypes := GetEnemyTypesForLevel(depth)
	if len(availableTypes) == 0 {
		return nil
	}

	// Get weighted spawn table if enabled
	var weights []EnemySpawnWeight
	if config.UseWeightedSpawn {
		weights = GetEnemySpawnWeights(depth)
	}

	minDist := config.MinPlayerDistance
	if minDist <= 0 {
		minDist = 3
	}

	var spawnPoints []SpawnPoint
	usedPositions := make(map[Position]bool)

	// Mark player position as used
	usedPositions[Position{X: playerX, Y: playerY}] = true

	for _, room := range rooms {
		// Get room center for distance check
		centerX := room.X + room.Width/2
		centerY := room.Y + room.Height/2

		// Skip if room center is too close to player spawn
		if ManhattanDist(centerX, centerY, playerX, playerY) < minDist {
			continue
		}

		// Check if this room should have enemies
		if rng.Float64() > config.EnemyDensity {
			continue
		}

		// Get valid floor tiles in this room
		floorTiles := room.GetFloorTiles(isWalkable)
		if len(floorTiles) == 0 {
			continue
		}

		// Shuffle floor tiles for random placement
		rng.Shuffle(len(floorTiles), func(i, j int) {
			floorTiles[i], floorTiles[j] = floorTiles[j], floorTiles[i]
		})

		// Determine number of enemies in this room
		numEnemies := config.MinEnemiesPerRoom
		if config.MaxEnemiesPerRoom > config.MinEnemiesPerRoom {
			numEnemies += rng.Intn(config.MaxEnemiesPerRoom - config.MinEnemiesPerRoom + 1)
		}

		// Don't spawn more enemies than available tiles
		if numEnemies > len(floorTiles) {
			numEnemies = len(floorTiles)
		}

		tileIndex := 0
		for i := 0; i < numEnemies && tileIndex < len(floorTiles); i++ {
			// Find next unused tile
			for tileIndex < len(floorTiles) && usedPositions[floorTiles[tileIndex]] {
				tileIndex++
			}
			if tileIndex >= len(floorTiles) {
				break
			}

			pos := floorTiles[tileIndex]
			tileIndex++

			// Skip if too close to player
			if ManhattanDist(pos.X, pos.Y, playerX, playerY) < minDist {
				continue
			}

			// Pick enemy type using weighted or uniform selection
			var enemyType EnemyType
			if config.UseWeightedSpawn && len(weights) > 0 {
				enemyType = SelectWeightedEnemy(weights, rng)
			} else {
				enemyType = availableTypes[rng.Intn(len(availableTypes))]
			}

			usedPositions[pos] = true
			spawnPoints = append(spawnPoints, SpawnPoint{
				X:         pos.X,
				Y:         pos.Y,
				EnemyType: enemyType,
			})
		}
	}

	return spawnPoints
}

// ValidateSpawnPoints filters spawn points to only include valid positions.
// isValid returns true if a position is valid for spawning.
func ValidateSpawnPoints(points []SpawnPoint, isValid func(x, y int) bool) []SpawnPoint {
	if isValid == nil {
		return points
	}

	valid := make([]SpawnPoint, 0, len(points))
	usedPositions := make(map[Position]bool)

	for _, p := range points {
		pos := Position{X: p.X, Y: p.Y}
		if isValid(p.X, p.Y) && !usedPositions[pos] {
			valid = append(valid, p)
			usedPositions[pos] = true
		}
	}

	return valid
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

// SpawnEnemiesForLevelWithRooms spawns enemies using full room bounds for better placement.
func (em *EntityManager) SpawnEnemiesForLevelWithRooms(rooms []RoomBounds, depth int, playerX, playerY int, rng *rand.Rand, isWalkable func(x, y int) bool) []*Entity {
	config := DefaultSpawnConfig()
	// Increase difficulty with depth
	config.MinEnemiesPerRoom = depth / 2
	config.MaxEnemiesPerRoom = 2 + depth
	if config.MaxEnemiesPerRoom > 5 {
		config.MaxEnemiesPerRoom = 5
	}

	spawnPoints := GenerateSpawnPointsWithRooms(rooms, depth, playerX, playerY, rng, config, isWalkable)
	return em.SpawnEnemies(spawnPoints)
}

// SpawnEnemiesWithConfig spawns enemies using custom configuration and validation.
func (em *EntityManager) SpawnEnemiesWithConfig(rooms []Position, depth int, playerX, playerY int, rng *rand.Rand, config SpawnConfig, isValid func(x, y int) bool) []*Entity {
	spawnPoints := GenerateSpawnPoints(rooms, depth, playerX, playerY, rng, config)
	validPoints := ValidateSpawnPoints(spawnPoints, isValid)
	return em.SpawnEnemies(validPoints)
}
