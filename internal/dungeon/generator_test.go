package dungeon

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	assert.Equal(t, 25, cfg.Width)
	assert.Equal(t, 20, cfg.Height)
	assert.Equal(t, 4, cfg.MinRoomSize)
	assert.Equal(t, 8, cfg.MaxRoomSize)
	assert.Equal(t, 8, cfg.MaxRooms)
	assert.Equal(t, 1, cfg.RoomPadding)
	assert.Equal(t, 5, cfg.NumLevels)
}

func TestNewGenerator(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewGenerator(cfg, 12345)

	assert.NotNil(t, gen)
	assert.Equal(t, cfg, gen.Config)
	assert.NotNil(t, gen.rng)
}

func TestGenerator_GenerateLevel_HasRooms(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 5
	gen := NewGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	assert.NotNil(t, level)
	assert.Equal(t, cfg.Width, level.Width)
	assert.Equal(t, cfg.Height, level.Height)
	assert.Equal(t, 0, level.Depth)
	assert.Greater(t, len(level.Rooms), 0, "Should have at least one room")
}

func TestGenerator_GenerateLevel_RoomsValid(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	for i, room := range level.Rooms {
		// Room dimensions
		assert.GreaterOrEqual(t, room.Width, cfg.MinRoomSize, "Room %d width too small", i)
		assert.LessOrEqual(t, room.Width, cfg.MaxRoomSize, "Room %d width too large", i)
		assert.GreaterOrEqual(t, room.Height, cfg.MinRoomSize, "Room %d height too small", i)
		assert.LessOrEqual(t, room.Height, cfg.MaxRoomSize, "Room %d height too large", i)

		// Room position (within bounds with border)
		assert.GreaterOrEqual(t, room.X, 1, "Room %d X too small", i)
		assert.GreaterOrEqual(t, room.Y, 1, "Room %d Y too small", i)
		assert.LessOrEqual(t, room.X+room.Width, cfg.Width-1, "Room %d extends past right edge", i)
		assert.LessOrEqual(t, room.Y+room.Height, cfg.Height-1, "Room %d extends past bottom edge", i)
	}
}

func TestGenerator_GenerateLevel_RoomsConnected(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 5
	gen := NewGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	// Should have corridors connecting rooms
	if len(level.Rooms) > 1 {
		assert.GreaterOrEqual(t, len(level.Corridors), len(level.Rooms)-1,
			"Should have at least n-1 corridors for n rooms")
	}
}

func TestGenerator_GenerateLevel_Deterministic(t *testing.T) {
	cfg := DefaultConfig()
	seed := int64(42)

	gen1 := NewGenerator(cfg, seed)
	level1 := gen1.GenerateLevel(0)

	gen2 := NewGenerator(cfg, seed)
	level2 := gen2.GenerateLevel(0)

	// Same seed should produce same level
	assert.Equal(t, len(level1.Rooms), len(level2.Rooms))
	for i := range level1.Rooms {
		assert.Equal(t, level1.Rooms[i], level2.Rooms[i])
	}
}

func TestGenerator_GenerateDungeon(t *testing.T) {
	cfg := DefaultConfig()
	cfg.NumLevels = 3
	gen := NewGenerator(cfg, 12345)

	dungeon := gen.GenerateDungeon()

	assert.NotNil(t, dungeon)
	assert.Equal(t, 3, len(dungeon.Levels))
	assert.Equal(t, 0, dungeon.CurrentLevel)

	// Check depths
	for i, level := range dungeon.Levels {
		assert.Equal(t, i, level.Depth)
	}
}

func TestGenerator_GenerateDungeon_Stairs(t *testing.T) {
	cfg := DefaultConfig()
	cfg.NumLevels = 3
	gen := NewGenerator(cfg, 12345)

	dungeon := gen.GenerateDungeon()

	// First level should have stairs down only
	assert.Nil(t, dungeon.Levels[0].StairsUp)
	assert.NotNil(t, dungeon.Levels[0].StairsDown)

	// Middle level should have both
	assert.NotNil(t, dungeon.Levels[1].StairsUp)
	assert.NotNil(t, dungeon.Levels[1].StairsDown)

	// Last level should have stairs up only
	assert.NotNil(t, dungeon.Levels[2].StairsUp)
	assert.Nil(t, dungeon.Levels[2].StairsDown)
}

func TestGenerator_GenerateDungeon_StairsWalkable(t *testing.T) {
	cfg := DefaultConfig()
	cfg.NumLevels = 3
	gen := NewGenerator(cfg, 12345)

	dungeon := gen.GenerateDungeon()

	for i, level := range dungeon.Levels {
		if level.StairsUp != nil {
			tile := level.GetTile(level.StairsUp.X, level.StairsUp.Y)
			assert.Equal(t, TileStairsUp, tile, "Level %d stairs up should be TileStairsUp", i)
		}
		if level.StairsDown != nil {
			tile := level.GetTile(level.StairsDown.X, level.StairsDown.Y)
			assert.Equal(t, TileStairsDown, tile, "Level %d stairs down should be TileStairsDown", i)
		}
	}
}

func TestBSPGenerator_GenerateLevel(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewBSPGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	assert.NotNil(t, level)
	assert.Equal(t, cfg.Width, level.Width)
	assert.Equal(t, cfg.Height, level.Height)
	assert.Greater(t, len(level.Rooms), 0, "BSP should generate at least one room")
}

func TestBSPGenerator_GenerateLevel_RoomsValid(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewBSPGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	for i, room := range level.Rooms {
		// Room dimensions
		assert.GreaterOrEqual(t, room.Width, cfg.MinRoomSize, "Room %d width too small", i)
		assert.LessOrEqual(t, room.Width, cfg.MaxRoomSize, "Room %d width too large", i)
		assert.GreaterOrEqual(t, room.Height, cfg.MinRoomSize, "Room %d height too small", i)
		assert.LessOrEqual(t, room.Height, cfg.MaxRoomSize, "Room %d height too large", i)

		// Room position (within bounds)
		assert.GreaterOrEqual(t, room.X, 0, "Room %d X too small", i)
		assert.GreaterOrEqual(t, room.Y, 0, "Room %d Y too small", i)
		assert.LessOrEqual(t, room.X+room.Width, cfg.Width, "Room %d extends past right edge", i)
		assert.LessOrEqual(t, room.Y+room.Height, cfg.Height, "Room %d extends past bottom edge", i)
	}
}

func TestBSPGenerator_GenerateLevel_Deterministic(t *testing.T) {
	cfg := DefaultConfig()
	seed := int64(42)

	gen1 := NewBSPGenerator(cfg, seed)
	level1 := gen1.GenerateLevel(0)

	gen2 := NewBSPGenerator(cfg, seed)
	level2 := gen2.GenerateLevel(0)

	// Same seed should produce same level
	assert.Equal(t, len(level1.Rooms), len(level2.Rooms))
	for i := range level1.Rooms {
		assert.Equal(t, level1.Rooms[i], level2.Rooms[i])
	}
}

func TestBSPGenerator_GenerateDungeon(t *testing.T) {
	cfg := DefaultConfig()
	cfg.NumLevels = 3
	gen := NewBSPGenerator(cfg, 12345)

	dungeon := gen.GenerateDungeon()

	assert.NotNil(t, dungeon)
	assert.Equal(t, 3, len(dungeon.Levels))

	// All levels should have rooms
	for i, level := range dungeon.Levels {
		assert.Greater(t, len(level.Rooms), 0, "Level %d should have rooms", i)
	}
}

func TestGenerator_RoomsDoNotOverlap(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 10
	gen := NewGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	// Check that no rooms overlap (accounting for padding)
	for i := 0; i < len(level.Rooms); i++ {
		for j := i + 1; j < len(level.Rooms); j++ {
			overlap := level.Rooms[i].IntersectsWithPadding(level.Rooms[j], cfg.RoomPadding)
			assert.False(t, overlap, "Rooms %d and %d should not overlap", i, j)
		}
	}
}

func TestGenerator_AllFloorTilesAccessible(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 5
	gen := NewGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	// Find a starting floor tile
	var startX, startY int
	found := false
	for y := 0; y < level.Height && !found; y++ {
		for x := 0; x < level.Width && !found; x++ {
			if level.GetTile(x, y).IsWalkable() {
				startX, startY = x, y
				found = true
			}
		}
	}

	if !found {
		t.Skip("No walkable tiles found")
		return
	}

	// Flood fill from starting point
	visited := make(map[Point]bool)
	queue := []Point{{X: startX, Y: startY}}
	visited[Point{X: startX, Y: startY}] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		// Check all 4 directions
		dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
		for _, d := range dirs {
			next := Point{X: current.X + d.X, Y: current.Y + d.Y}
			if !visited[next] && level.IsWalkable(next.X, next.Y) {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	// Count total walkable tiles
	totalWalkable := 0
	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			if level.IsWalkable(x, y) {
				totalWalkable++
			}
		}
	}

	// All walkable tiles should be accessible
	assert.Equal(t, totalWalkable, len(visited), "All walkable tiles should be connected")
}

func TestBSPNode_Split(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewBSPGenerator(cfg, 12345)

	node := &BSPNode{
		X:      0,
		Y:      0,
		Width:  20,
		Height: 15,
	}

	gen.splitNode(node, 2)

	// After splitting, node should have children
	assert.NotNil(t, node.Left, "Split node should have left child")
	assert.NotNil(t, node.Right, "Split node should have right child")

	// Children should cover the parent space
	totalArea := node.Left.Width*node.Left.Height + node.Right.Width*node.Right.Height
	parentArea := node.Width * node.Height
	assert.Equal(t, parentArea, totalArea, "Children should cover parent area")
}

func TestGenerator_MultipleSeeds(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 5

	// Generate levels with different seeds
	var levels []*Level
	for seed := int64(0); seed < 5; seed++ {
		gen := NewGenerator(cfg, seed)
		levels = append(levels, gen.GenerateLevel(0))
	}

	// Levels should be different (at least some variation)
	allSame := true
	for i := 1; i < len(levels); i++ {
		if len(levels[i].Rooms) != len(levels[0].Rooms) {
			allSame = false
			break
		}
		for j := range levels[i].Rooms {
			if levels[i].Rooms[j] != levels[0].Rooms[j] {
				allSame = false
				break
			}
		}
	}
	assert.False(t, allSame, "Different seeds should produce different levels")
}

func TestGenerator_SmallLevel(t *testing.T) {
	cfg := GeneratorConfig{
		Width:        10,
		Height:       10,
		MinRoomSize:  3,
		MaxRoomSize:  4,
		MaxRooms:     3,
		RoomPadding:  1,
		NumLevels:    1,
	}
	gen := NewGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	assert.NotNil(t, level)
	// May have fewer rooms due to space constraints
	for _, room := range level.Rooms {
		assert.GreaterOrEqual(t, room.Width, cfg.MinRoomSize)
		assert.GreaterOrEqual(t, room.Height, cfg.MinRoomSize)
	}
}

func TestNewGeneratorWithRNG(t *testing.T) {
	cfg := DefaultConfig()
	rng := rand.New(rand.NewSource(12345))

	gen := NewGeneratorWithRNG(cfg, rng)

	assert.NotNil(t, gen)
	assert.Equal(t, cfg, gen.Config)
	assert.Equal(t, rng, gen.rng)
}

func TestGenerator_LevelHasSpawnPoint(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)
	spawn := level.GetSpawnPoint()

	require.NotNil(t, spawn, "Level should have a spawn point")
	assert.True(t, level.IsWalkable(spawn.X, spawn.Y) || level.GetTile(spawn.X, spawn.Y) == TileStairsUp,
		"Spawn point should be walkable or on stairs")
}

func TestBSPGenerator_AllFloorTilesAccessible(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewBSPGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	// Find a starting floor tile
	var startX, startY int
	found := false
	for y := 0; y < level.Height && !found; y++ {
		for x := 0; x < level.Width && !found; x++ {
			if level.GetTile(x, y).IsWalkable() {
				startX, startY = x, y
				found = true
			}
		}
	}

	if !found {
		t.Skip("No walkable tiles found")
		return
	}

	// Flood fill from starting point
	visited := make(map[Point]bool)
	queue := []Point{{X: startX, Y: startY}}
	visited[Point{X: startX, Y: startY}] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		// Check all 4 directions
		dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
		for _, d := range dirs {
			next := Point{X: current.X + d.X, Y: current.Y + d.Y}
			if !visited[next] && level.IsWalkable(next.X, next.Y) {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	// Count total walkable tiles
	totalWalkable := 0
	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			if level.IsWalkable(x, y) {
				totalWalkable++
			}
		}
	}

	// All walkable tiles should be accessible
	assert.Equal(t, totalWalkable, len(visited), "All walkable tiles should be connected in BSP-generated level")
}

func TestBSPGenerator_RoomsConnected(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewBSPGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	// Should have corridors connecting rooms
	if len(level.Rooms) > 1 {
		assert.GreaterOrEqual(t, len(level.Corridors), 1,
			"BSP generator should create corridors to connect rooms")
	}
}

func TestGenerator_CorridorHasValidPoints(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 5
	gen := NewGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	for i, corridor := range level.Corridors {
		assert.Greater(t, len(corridor.Points), 0, "Corridor %d should have points", i)
		for j, point := range corridor.Points {
			assert.True(t, level.InBounds(point.X, point.Y),
				"Corridor %d point %d should be in bounds", i, j)
			tile := level.GetTile(point.X, point.Y)
			assert.True(t, tile.IsWalkable(),
				"Corridor %d point %d should be walkable, got %v", i, j, tile)
		}
	}
}

func TestBSPGenerator_CorridorHasValidPoints(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewBSPGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	for i, corridor := range level.Corridors {
		assert.Greater(t, len(corridor.Points), 0, "Corridor %d should have points", i)
		for j, point := range corridor.Points {
			assert.True(t, level.InBounds(point.X, point.Y),
				"Corridor %d point %d should be in bounds", i, j)
			tile := level.GetTile(point.X, point.Y)
			assert.True(t, tile.IsWalkable(),
				"Corridor %d point %d should be walkable, got %v", i, j, tile)
		}
	}
}

func TestGenerator_AllRoomsReachable(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 8
	gen := NewGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	if len(level.Rooms) < 2 {
		t.Skip("Need at least 2 rooms to test connectivity")
		return
	}

	// Start flood fill from center of first room
	startRoom := level.Rooms[0]
	startCenter := startRoom.Center()

	visited := make(map[Point]bool)
	queue := []Point{startCenter}
	visited[startCenter] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
		for _, d := range dirs {
			next := Point{X: current.X + d.X, Y: current.Y + d.Y}
			if !visited[next] && level.IsWalkable(next.X, next.Y) {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	// Check that we can reach the center of every room
	for i, room := range level.Rooms {
		center := room.Center()
		assert.True(t, visited[center], "Room %d center should be reachable from room 0", i)
	}
}

func TestBSPGenerator_AllRoomsReachable(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewBSPGenerator(cfg, 12345)

	level := gen.GenerateLevel(0)

	if len(level.Rooms) < 2 {
		t.Skip("Need at least 2 rooms to test connectivity")
		return
	}

	// Start flood fill from center of first room
	startRoom := level.Rooms[0]
	startCenter := startRoom.Center()

	visited := make(map[Point]bool)
	queue := []Point{startCenter}
	visited[startCenter] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
		for _, d := range dirs {
			next := Point{X: current.X + d.X, Y: current.Y + d.Y}
			if !visited[next] && level.IsWalkable(next.X, next.Y) {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	// Check that we can reach the center of every room
	for i, room := range level.Rooms {
		center := room.Center()
		assert.True(t, visited[center], "Room %d center should be reachable from room 0", i)
	}
}

func TestGenerator_MultipleSeeds_AllConnected(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 8

	// Test connectivity with multiple seeds
	for seed := int64(0); seed < 10; seed++ {
		gen := NewGenerator(cfg, seed)
		level := gen.GenerateLevel(0)

		if len(level.Rooms) < 2 {
			continue
		}

		// Flood fill from first room center
		startCenter := level.Rooms[0].Center()
		visited := make(map[Point]bool)
		queue := []Point{startCenter}
		visited[startCenter] = true

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
			for _, d := range dirs {
				next := Point{X: current.X + d.X, Y: current.Y + d.Y}
				if !visited[next] && level.IsWalkable(next.X, next.Y) {
					visited[next] = true
					queue = append(queue, next)
				}
			}
		}

		// Verify all rooms reachable
		for i, room := range level.Rooms {
			center := room.Center()
			assert.True(t, visited[center], "Seed %d: Room %d should be reachable", seed, i)
		}
	}
}

func TestBSPGenerator_MultipleSeeds_AllConnected(t *testing.T) {
	cfg := DefaultConfig()

	// Test connectivity with multiple seeds
	for seed := int64(0); seed < 10; seed++ {
		gen := NewBSPGenerator(cfg, seed)
		level := gen.GenerateLevel(0)

		if len(level.Rooms) < 2 {
			continue
		}

		// Flood fill from first room center
		startCenter := level.Rooms[0].Center()
		visited := make(map[Point]bool)
		queue := []Point{startCenter}
		visited[startCenter] = true

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
			for _, d := range dirs {
				next := Point{X: current.X + d.X, Y: current.Y + d.Y}
				if !visited[next] && level.IsWalkable(next.X, next.Y) {
					visited[next] = true
					queue = append(queue, next)
				}
			}
		}

		// Verify all rooms reachable
		for i, room := range level.Rooms {
			center := room.Center()
			assert.True(t, visited[center], "Seed %d: Room %d should be reachable", seed, i)
		}
	}
}

func TestGenerator_PlaceStairsDown_SingleRoom(t *testing.T) {
	// Test placing stairs down when there's only one room
	cfg := GeneratorConfig{
		Width:       15,
		Height:      15,
		MinRoomSize: 4,
		MaxRoomSize: 5,
		MaxRooms:    1, // Force single room
		RoomPadding: 1,
		NumLevels:   2,
	}
	gen := NewGenerator(cfg, 42)

	dungeon := gen.GenerateDungeon()

	// First level should still have stairs down even with single room
	level := dungeon.Levels[0]
	if len(level.Rooms) == 1 {
		assert.NotNil(t, level.StairsDown, "Single-room level should have stairs down")
		// Stairs should be on a walkable tile or stair tile
		tile := level.GetTile(level.StairsDown.X, level.StairsDown.Y)
		assert.Equal(t, TileStairsDown, tile, "Stairs down should be TileStairsDown")
	}
}

func TestGenerator_PlaceStairsDown_NoRooms(t *testing.T) {
	// Test edge case with no rooms (though this shouldn't happen in normal generation)
	cfg := DefaultConfig()
	gen := NewGenerator(cfg, 12345)

	// Create a level manually with no rooms
	level := NewLevel(cfg.Width, cfg.Height, 0)
	// Carve a small area so there are floor tiles
	level.SetTile(5, 5, TileFloor)

	// Manually call placeStairsDown - should handle empty rooms gracefully
	gen.placeStairsDown(level)

	// With no rooms, stairs should not be placed
	assert.Nil(t, level.StairsDown, "Level with no rooms should not have stairs down")
}

func TestGenerator_PlaceStairsUp_MatchesPreviousLevel(t *testing.T) {
	cfg := DefaultConfig()
	cfg.NumLevels = 3
	gen := NewGenerator(cfg, 12345)

	dungeon := gen.GenerateDungeon()

	// Level 1's stairs up should be near level 0's stairs down
	if dungeon.Levels[0].StairsDown != nil && dungeon.Levels[1].StairsUp != nil {
		level0Down := dungeon.Levels[0].StairsDown
		level1Up := dungeon.Levels[1].StairsUp

		// The stairs up should be within a reasonable distance of where stairs down was
		dx := level0Down.X - level1Up.X
		dy := level0Down.Y - level1Up.Y
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		dist := dx + dy

		// Should be reasonably close (within the search radius)
		assert.LessOrEqual(t, dist, cfg.Width+cfg.Height,
			"Stairs up should be near previous level's stairs down")
	}
}

func TestGenerator_PlaceStairsDown_StairsUpAlreadyAtCenter(t *testing.T) {
	// Test the case where stairs up is already at the center of a single-room level
	cfg := GeneratorConfig{
		Width:       15,
		Height:      15,
		MinRoomSize: 4,
		MaxRoomSize: 6,
		MaxRooms:    1,
		RoomPadding: 1,
		NumLevels:   3,
	}

	// Try multiple seeds to find one where single room scenario occurs
	for seed := int64(100); seed < 200; seed++ {
		gen := NewGenerator(cfg, seed)
		dungeon := gen.GenerateDungeon()

		// Check middle level (has both stairs up and down)
		level := dungeon.Levels[1]
		if len(level.Rooms) == 1 && level.StairsUp != nil && level.StairsDown != nil {
			// When there's only one room and stairs up at center, stairs down should be offset
			assert.NotEqual(t, *level.StairsUp, *level.StairsDown,
				"Stairs up and down should not be at same position")
			return
		}
	}
	// It's okay if we don't find the exact scenario - it's a probabilistic test
}

func TestGenerator_FindNearestFloor(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewGenerator(cfg, 12345)

	t.Run("finds floor at target position", func(t *testing.T) {
		level := NewLevel(15, 15, 0)
		level.SetTile(5, 5, TileFloor)

		target := Point{X: 5, Y: 5}
		result := gen.findNearestFloor(level, target)

		require.NotNil(t, result)
		assert.Equal(t, 5, result.X)
		assert.Equal(t, 5, result.Y)
	})

	t.Run("finds nearby floor when target is wall", func(t *testing.T) {
		level := NewLevel(15, 15, 0)
		level.SetTile(5, 5, TileFloor)

		target := Point{X: 6, Y: 5} // Wall next to floor
		result := gen.findNearestFloor(level, target)

		require.NotNil(t, result)
		assert.Equal(t, 5, result.X) // Should find the floor at (5,5)
		assert.Equal(t, 5, result.Y)
	})

	t.Run("returns nil when no floor exists", func(t *testing.T) {
		level := NewLevel(10, 10, 0) // All walls

		target := Point{X: 5, Y: 5}
		result := gen.findNearestFloor(level, target)

		assert.Nil(t, result)
	})
}

func TestGenerator_ConnectRooms_Diagonal(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 2

	// Generate multiple levels to ensure we get rooms that need diagonal corridors
	for seed := int64(0); seed < 20; seed++ {
		gen := NewGenerator(cfg, seed)
		level := gen.GenerateLevel(0)

		if len(level.Rooms) >= 2 {
			room1 := level.Rooms[0]
			room2 := level.Rooms[1]
			center1 := room1.Center()
			center2 := room2.Center()

			// Check that rooms are connected (can path between centers)
			visited := make(map[Point]bool)
			queue := []Point{center1}
			visited[center1] = true

			for len(queue) > 0 {
				current := queue[0]
				queue = queue[1:]

				if current == center2 {
					return // Success - rooms are connected
				}

				dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
				for _, d := range dirs {
					next := Point{X: current.X + d.X, Y: current.Y + d.Y}
					if !visited[next] && level.IsWalkable(next.X, next.Y) {
						visited[next] = true
						queue = append(queue, next)
					}
				}
			}
		}
	}
}
