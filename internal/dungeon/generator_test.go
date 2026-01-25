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

func TestGenerator_placeStairsUp_FallbackToFirstRoom(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewGenerator(cfg, 12345)

	// Create a level with rooms
	level := gen.GenerateLevel(0)

	// Create a "previous level" with no stairs down (nil)
	prevLevel := NewLevel(cfg.Width, cfg.Height, 0)
	prevLevel.Rooms = level.Rooms
	prevLevel.StairsDown = nil

	// Clear the current level's stairs
	level.StairsUp = nil

	// Call placeStairsUp - should fallback to first room
	gen.placeStairsUp(level, prevLevel)

	assert.NotNil(t, level.StairsUp, "Should have placed stairs up")
	// Stairs should be at first room center
	if len(level.Rooms) > 0 {
		center := level.Rooms[0].Center()
		assert.Equal(t, center.X, level.StairsUp.X)
		assert.Equal(t, center.Y, level.StairsUp.Y)
	}
}

func TestGenerator_placeStairsDown_SingleRoom(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewGenerator(cfg, 12345)

	// Create a level with only one room
	level := NewLevel(cfg.Width, cfg.Height, 0)
	room := Room{X: 5, Y: 5, Width: 5, Height: 5}
	level.Rooms = []Room{room}

	// Carve the room
	for y := room.Y; y < room.Y+room.Height; y++ {
		for x := room.X; x < room.X+room.Width; x++ {
			level.SetTile(x, y, TileFloor)
		}
	}

	// Place stairs up at room center first
	center := room.Center()
	level.StairsUp = &center
	level.SetTile(center.X, center.Y, TileStairsUp)

	gen.placeStairsDown(level)

	assert.NotNil(t, level.StairsDown, "Should have placed stairs down")
	// Stairs down should be offset from stairs up
	assert.NotEqual(t, level.StairsUp.X, level.StairsDown.X, "Stairs down should be offset")
}

func TestGenerator_placeStairsDown_NoRooms(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewGenerator(cfg, 12345)

	// Create a level with no rooms
	level := NewLevel(cfg.Width, cfg.Height, 0)
	level.Rooms = []Room{}

	gen.placeStairsDown(level)

	// Should not crash and stairs should remain nil
	assert.Nil(t, level.StairsDown, "Should not place stairs down when no rooms")
}

func TestGenerator_findNearestFloor(t *testing.T) {
	cfg := DefaultConfig()
	gen := NewGenerator(cfg, 12345)

	t.Run("target is floor tile", func(t *testing.T) {
		level := NewLevel(cfg.Width, cfg.Height, 0)
		level.SetTile(5, 5, TileFloor)

		target := Point{X: 5, Y: 5}
		result := gen.findNearestFloor(level, target)

		require.NotNil(t, result)
		assert.Equal(t, 5, result.X)
		assert.Equal(t, 5, result.Y)
	})

	t.Run("finds nearest floor when target is wall", func(t *testing.T) {
		level := NewLevel(cfg.Width, cfg.Height, 0)
		// All walls except one floor tile nearby
		level.SetTile(7, 5, TileFloor)

		target := Point{X: 5, Y: 5}
		result := gen.findNearestFloor(level, target)

		require.NotNil(t, result)
		assert.Equal(t, 7, result.X)
		assert.Equal(t, 5, result.Y)
	})

	t.Run("returns nil when no floor tiles", func(t *testing.T) {
		level := NewLevel(cfg.Width, cfg.Height, 0)
		// All walls

		target := Point{X: 5, Y: 5}
		result := gen.findNearestFloor(level, target)

		assert.Nil(t, result)
	})
}

func TestGenerator_abs(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{5, 5},
		{-5, 5},
		{0, 0},
		{-100, 100},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, abs(tt.input))
	}
}
