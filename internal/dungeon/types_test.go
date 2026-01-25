package dungeon

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTileType_IsWalkable(t *testing.T) {
	tests := []struct {
		name     string
		tile     TileType
		expected bool
	}{
		{"wall is not walkable", TileWall, false},
		{"floor is walkable", TileFloor, true},
		{"corridor is walkable", TileCorridor, true},
		{"door is walkable", TileDoor, true},
		{"stairs up is walkable", TileStairsUp, true},
		{"stairs down is walkable", TileStairsDown, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.tile.IsWalkable())
		})
	}
}

func TestTileType_IsTransparent(t *testing.T) {
	tests := []struct {
		name     string
		tile     TileType
		expected bool
	}{
		{"wall is not transparent", TileWall, false},
		{"floor is transparent", TileFloor, true},
		{"corridor is transparent", TileCorridor, true},
		{"door is not transparent", TileDoor, false},
		{"stairs up is transparent", TileStairsUp, true},
		{"stairs down is transparent", TileStairsDown, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.tile.IsTransparent())
		})
	}
}

func TestTileType_Glyph(t *testing.T) {
	tests := []struct {
		name     string
		tile     TileType
		expected rune
	}{
		{"wall glyph", TileWall, '#'},
		{"floor glyph", TileFloor, '.'},
		{"corridor glyph", TileCorridor, '.'},
		{"door glyph", TileDoor, '+'},
		{"stairs up glyph", TileStairsUp, '<'},
		{"stairs down glyph", TileStairsDown, '>'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.tile.Glyph())
		})
	}
}

func TestRoom_Center(t *testing.T) {
	room := Room{X: 0, Y: 0, Width: 10, Height: 8}
	center := room.Center()
	assert.Equal(t, 5, center.X)
	assert.Equal(t, 4, center.Y)

	room2 := Room{X: 5, Y: 3, Width: 6, Height: 4}
	center2 := room2.Center()
	assert.Equal(t, 8, center2.X)
	assert.Equal(t, 5, center2.Y)
}

func TestRoom_Contains(t *testing.T) {
	room := Room{X: 2, Y: 2, Width: 6, Height: 4}

	// Interior points (excluding walls)
	assert.True(t, room.Contains(3, 3))
	assert.True(t, room.Contains(5, 4))

	// Wall points (should not be contained)
	assert.False(t, room.Contains(2, 2))  // corner
	assert.False(t, room.Contains(7, 5))  // corner
	assert.False(t, room.Contains(4, 2))  // top wall
	assert.False(t, room.Contains(4, 5))  // bottom wall
	assert.False(t, room.Contains(2, 4))  // left wall
	assert.False(t, room.Contains(7, 4))  // right wall

	// Outside points
	assert.False(t, room.Contains(1, 1))
	assert.False(t, room.Contains(10, 10))
}

func TestRoom_ContainsInclusive(t *testing.T) {
	room := Room{X: 2, Y: 2, Width: 6, Height: 4}

	// Interior and wall points
	assert.True(t, room.ContainsInclusive(3, 3))
	assert.True(t, room.ContainsInclusive(2, 2))  // corner
	assert.True(t, room.ContainsInclusive(7, 5))  // corner
	assert.True(t, room.ContainsInclusive(4, 2))  // top wall

	// Outside points
	assert.False(t, room.ContainsInclusive(1, 1))
	assert.False(t, room.ContainsInclusive(8, 6))
}

func TestRoom_Intersects(t *testing.T) {
	room1 := Room{X: 0, Y: 0, Width: 5, Height: 5}

	// Overlapping room
	room2 := Room{X: 3, Y: 3, Width: 5, Height: 5}
	assert.True(t, room1.Intersects(room2))

	// Adjacent room (touching)
	room3 := Room{X: 5, Y: 0, Width: 5, Height: 5}
	assert.False(t, room1.Intersects(room3))

	// Distant room
	room4 := Room{X: 10, Y: 10, Width: 5, Height: 5}
	assert.False(t, room1.Intersects(room4))

	// Contained room
	room5 := Room{X: 1, Y: 1, Width: 2, Height: 2}
	assert.True(t, room1.Intersects(room5))
}

func TestRoom_IntersectsWithPadding(t *testing.T) {
	room1 := Room{X: 0, Y: 0, Width: 5, Height: 5}

	// Adjacent room with no padding - should not intersect
	room2 := Room{X: 5, Y: 0, Width: 5, Height: 5}
	assert.False(t, room1.IntersectsWithPadding(room2, 0))

	// Adjacent room with padding=1 - should intersect
	assert.True(t, room1.IntersectsWithPadding(room2, 1))

	// Distant room with padding
	room3 := Room{X: 8, Y: 0, Width: 5, Height: 5}
	assert.False(t, room1.IntersectsWithPadding(room3, 1))
	assert.True(t, room1.IntersectsWithPadding(room3, 4))
}

func TestNewLevel(t *testing.T) {
	level := NewLevel(20, 15, 0)

	assert.Equal(t, 20, level.Width)
	assert.Equal(t, 15, level.Height)
	assert.Equal(t, 0, level.Depth)
	assert.Equal(t, 15, len(level.Tiles))
	assert.Equal(t, 20, len(level.Tiles[0]))

	// All tiles should be walls
	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			assert.Equal(t, TileWall, level.GetTile(x, y))
		}
	}
}

func TestLevel_GetSetTile(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Set and get a tile
	level.SetTile(5, 5, TileFloor)
	assert.Equal(t, TileFloor, level.GetTile(5, 5))

	// Out of bounds should return wall
	assert.Equal(t, TileWall, level.GetTile(-1, 0))
	assert.Equal(t, TileWall, level.GetTile(0, -1))
	assert.Equal(t, TileWall, level.GetTile(10, 5))
	assert.Equal(t, TileWall, level.GetTile(5, 10))

	// Setting out of bounds should be safe (no-op)
	level.SetTile(-1, 0, TileFloor)
	level.SetTile(100, 100, TileFloor)
}

func TestLevel_InBounds(t *testing.T) {
	level := NewLevel(10, 8, 0)

	assert.True(t, level.InBounds(0, 0))
	assert.True(t, level.InBounds(9, 7))
	assert.True(t, level.InBounds(5, 4))

	assert.False(t, level.InBounds(-1, 0))
	assert.False(t, level.InBounds(0, -1))
	assert.False(t, level.InBounds(10, 0))
	assert.False(t, level.InBounds(0, 8))
}

func TestLevel_IsWalkable(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Wall is not walkable
	assert.False(t, level.IsWalkable(5, 5))

	// Floor is walkable
	level.SetTile(5, 5, TileFloor)
	assert.True(t, level.IsWalkable(5, 5))

	// Out of bounds is not walkable
	assert.False(t, level.IsWalkable(-1, -1))
}

func TestLevel_CarveRoom(t *testing.T) {
	level := NewLevel(20, 15, 0)
	room := Room{X: 2, Y: 2, Width: 6, Height: 4}

	level.CarveRoom(room)

	// Room should be added
	assert.Equal(t, 1, len(level.Rooms))
	assert.Equal(t, room, level.Rooms[0])

	// Interior should be floor
	for y := room.Y + 1; y < room.Y+room.Height-1; y++ {
		for x := room.X + 1; x < room.X+room.Width-1; x++ {
			assert.Equal(t, TileFloor, level.GetTile(x, y), "Expected floor at (%d, %d)", x, y)
		}
	}

	// Walls should remain walls
	assert.Equal(t, TileWall, level.GetTile(room.X, room.Y))
}

func TestLevel_CarveCorridor(t *testing.T) {
	level := NewLevel(20, 15, 0)
	start := Point{X: 2, Y: 2}
	end := Point{X: 8, Y: 6}

	corridor := level.CarveCorridor(start, end)

	// Corridor should be added
	assert.Equal(t, 1, len(level.Corridors))
	assert.True(t, len(corridor.Points) > 0)

	// All corridor tiles should be set
	for _, p := range corridor.Points {
		assert.Equal(t, TileCorridor, level.GetTile(p.X, p.Y), "Expected corridor at (%d, %d)", p.X, p.Y)
	}

	// Start and end should be included
	assert.Equal(t, TileCorridor, level.GetTile(start.X, start.Y))
	assert.Equal(t, TileCorridor, level.GetTile(end.X, end.Y))
}

type mockRNG struct {
	value int
}

func (m *mockRNG) Intn(n int) int {
	if n == 0 {
		return 0
	}
	return m.value % n
}

func TestLevel_GetRandomFloorTile(t *testing.T) {
	level := NewLevel(10, 10, 0)
	rng := &mockRNG{value: 0}

	// No floor tiles
	p := level.GetRandomFloorTile(rng)
	assert.Nil(t, p)

	// Add some floor tiles
	level.SetTile(3, 3, TileFloor)
	level.SetTile(5, 5, TileFloor)
	level.SetTile(7, 7, TileFloor)

	p = level.GetRandomFloorTile(rng)
	assert.NotNil(t, p)
	assert.Equal(t, TileFloor, level.GetTile(p.X, p.Y))
}

func TestLevel_GetSpawnPoint(t *testing.T) {
	level := NewLevel(20, 15, 0)

	// No rooms or stairs
	p := level.GetSpawnPoint()
	assert.Nil(t, p)

	// Add a room
	room := Room{X: 2, Y: 2, Width: 6, Height: 4}
	level.CarveRoom(room)
	p = level.GetSpawnPoint()
	assert.NotNil(t, p)
	center := room.Center()
	assert.Equal(t, center.X, p.X)
	assert.Equal(t, center.Y, p.Y)

	// Stairs up takes priority
	stairsUp := Point{X: 10, Y: 10}
	level.StairsUp = &stairsUp
	p = level.GetSpawnPoint()
	assert.Equal(t, 10, p.X)
	assert.Equal(t, 10, p.Y)
}

func TestDungeon_Navigation(t *testing.T) {
	dungeon := NewDungeon(3)

	level1 := NewLevel(10, 10, 0)
	level2 := NewLevel(10, 10, 1)
	level3 := NewLevel(10, 10, 2)

	dungeon.AddLevel(level1)
	dungeon.AddLevel(level2)
	dungeon.AddLevel(level3)

	// Start at level 0
	assert.Equal(t, 0, dungeon.CurrentLevel)
	assert.Equal(t, level1, dungeon.GetCurrentLevel())

	// Go down
	assert.True(t, dungeon.GoDown())
	assert.Equal(t, 1, dungeon.CurrentLevel)
	assert.Equal(t, level2, dungeon.GetCurrentLevel())

	// Go down again
	assert.True(t, dungeon.GoDown())
	assert.Equal(t, 2, dungeon.CurrentLevel)
	assert.Equal(t, level3, dungeon.GetCurrentLevel())

	// Can't go down further
	assert.False(t, dungeon.GoDown())
	assert.Equal(t, 2, dungeon.CurrentLevel)

	// Go up
	assert.True(t, dungeon.GoUp())
	assert.Equal(t, 1, dungeon.CurrentLevel)

	// Go up again
	assert.True(t, dungeon.GoUp())
	assert.Equal(t, 0, dungeon.CurrentLevel)

	// Can't go up further
	assert.False(t, dungeon.GoUp())
	assert.Equal(t, 0, dungeon.CurrentLevel)
}

func TestDungeon_EmptyNavigation(t *testing.T) {
	dungeon := NewDungeon(3)

	assert.Nil(t, dungeon.GetCurrentLevel())
	assert.False(t, dungeon.GoDown())
	assert.False(t, dungeon.GoUp())
}

// Tests for visibility and fog of war

func TestLevel_Visibility_InitialState(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// All tiles should start as not visible and not explored
	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			assert.False(t, level.IsVisible(x, y), "Tile (%d,%d) should not be visible initially", x, y)
			assert.False(t, level.IsExplored(x, y), "Tile (%d,%d) should not be explored initially", x, y)
		}
	}
}

func TestLevel_SetVisible(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Set a tile visible
	level.SetVisible(5, 5)

	assert.True(t, level.IsVisible(5, 5))
	assert.True(t, level.IsExplored(5, 5))

	// Adjacent tiles should still be hidden
	assert.False(t, level.IsVisible(4, 5))
	assert.False(t, level.IsVisible(6, 5))
}

func TestLevel_ClearVisible(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Set multiple tiles visible
	level.SetVisible(3, 3)
	level.SetVisible(5, 5)
	level.SetVisible(7, 7)

	// Clear visibility
	level.ClearVisible()

	// Tiles should no longer be visible but should still be explored
	assert.False(t, level.IsVisible(3, 3))
	assert.False(t, level.IsVisible(5, 5))
	assert.False(t, level.IsVisible(7, 7))

	assert.True(t, level.IsExplored(3, 3))
	assert.True(t, level.IsExplored(5, 5))
	assert.True(t, level.IsExplored(7, 7))
}

func TestLevel_IsOpaque(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Walls are opaque
	assert.True(t, level.IsOpaque(5, 5))

	// Floor is transparent
	level.SetTile(5, 5, TileFloor)
	assert.False(t, level.IsOpaque(5, 5))

	// Corridor is transparent
	level.SetTile(6, 5, TileCorridor)
	assert.False(t, level.IsOpaque(6, 5))

	// Door is opaque
	level.SetTile(7, 5, TileDoor)
	assert.True(t, level.IsOpaque(7, 5))

	// Out of bounds is opaque
	assert.True(t, level.IsOpaque(-1, -1))
	assert.True(t, level.IsOpaque(100, 100))
}

func TestLevel_ComputeFOV_EmptyRoom(t *testing.T) {
	level := NewLevel(15, 15, 0)

	// Create a small open room (floor only)
	for y := 2; y < 13; y++ {
		for x := 2; x < 13; x++ {
			level.SetTile(x, y, TileFloor)
		}
	}

	// Compute FOV from center with radius 5
	level.ComputeFOV(7, 7, 5)

	// Center should be visible
	assert.True(t, level.IsVisible(7, 7))

	// Tiles within radius should be visible
	assert.True(t, level.IsVisible(7, 5))
	assert.True(t, level.IsVisible(7, 9))
	assert.True(t, level.IsVisible(5, 7))
	assert.True(t, level.IsVisible(9, 7))

	// Tiles outside radius should not be visible
	assert.False(t, level.IsVisible(7, 1))
	assert.False(t, level.IsVisible(7, 13))
}

func TestLevel_ComputeFOV_WallBlocking(t *testing.T) {
	level := NewLevel(15, 15, 0)

	// Create a corridor with a wall blocking it
	// Floor from x=2 to x=12 at y=7
	for x := 2; x < 13; x++ {
		level.SetTile(x, 7, TileFloor)
	}
	// Put a wall at x=7 to block LOS
	level.SetTile(7, 7, TileWall)

	// Compute FOV from left side of wall
	level.ComputeFOV(4, 7, 10)

	// Left side of wall should be visible
	assert.True(t, level.IsVisible(4, 7))
	assert.True(t, level.IsVisible(5, 7))
	assert.True(t, level.IsVisible(6, 7))

	// The wall itself should be visible
	assert.True(t, level.IsVisible(7, 7))

	// Right side of wall should NOT be visible (blocked)
	assert.False(t, level.IsVisible(8, 7))
	assert.False(t, level.IsVisible(9, 7))
	assert.False(t, level.IsVisible(10, 7))
}

func TestLevel_HasLineOfSight_ClearPath(t *testing.T) {
	level := NewLevel(15, 15, 0)

	// Create a clear corridor
	for x := 2; x < 13; x++ {
		level.SetTile(x, 7, TileFloor)
	}

	// Clear line of sight
	assert.True(t, level.HasLineOfSight(3, 7, 11, 7))
	assert.True(t, level.HasLineOfSight(11, 7, 3, 7)) // Reverse direction
}

func TestLevel_HasLineOfSight_BlockedByWall(t *testing.T) {
	level := NewLevel(15, 15, 0)

	// Create a corridor with wall in middle
	for x := 2; x < 13; x++ {
		level.SetTile(x, 7, TileFloor)
	}
	level.SetTile(7, 7, TileWall)

	// Line of sight should be blocked
	assert.False(t, level.HasLineOfSight(3, 7, 11, 7))
	assert.False(t, level.HasLineOfSight(11, 7, 3, 7))

	// LOS to the wall itself should work
	assert.True(t, level.HasLineOfSight(3, 7, 7, 7))
}

func TestLevel_HasLineOfSight_SamePosition(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Same position always has LOS
	assert.True(t, level.HasLineOfSight(5, 5, 5, 5))
}

func TestLevel_HasLineOfSight_AdjacentPositions(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Adjacent floor tiles
	level.SetTile(5, 5, TileFloor)
	level.SetTile(6, 5, TileFloor)

	assert.True(t, level.HasLineOfSight(5, 5, 6, 5))
}

func TestLevel_HasLineOfSight_DiagonalPath(t *testing.T) {
	level := NewLevel(15, 15, 0)

	// Create an open area
	for y := 2; y < 13; y++ {
		for x := 2; x < 13; x++ {
			level.SetTile(x, y, TileFloor)
		}
	}

	// Diagonal line of sight
	assert.True(t, level.HasLineOfSight(3, 3, 11, 11))
	assert.True(t, level.HasLineOfSight(11, 3, 3, 11))
}

func TestLevel_ComputeFOV_PreservesExplored(t *testing.T) {
	level := NewLevel(15, 15, 0)

	// Create an open room
	for y := 2; y < 13; y++ {
		for x := 2; x < 13; x++ {
			level.SetTile(x, y, TileFloor)
		}
	}

	// Compute FOV from one position
	level.ComputeFOV(3, 7, 3)
	assert.True(t, level.IsExplored(4, 7))
	assert.True(t, level.IsExplored(5, 7))

	// Move and compute new FOV
	level.ComputeFOV(11, 7, 3)

	// Old tiles should still be explored but not visible
	assert.True(t, level.IsExplored(4, 7))
	assert.False(t, level.IsVisible(4, 7))

	// New tiles should be visible and explored
	assert.True(t, level.IsVisible(10, 7))
	assert.True(t, level.IsExplored(10, 7))
}

// Edge case tests for TileType
func TestTileType_EdgeCases(t *testing.T) {
	t.Run("unknown tile type is not walkable", func(t *testing.T) {
		unknownTile := TileType(999)
		assert.False(t, unknownTile.IsWalkable())
	})

	t.Run("unknown tile type is not transparent", func(t *testing.T) {
		unknownTile := TileType(999)
		assert.False(t, unknownTile.IsTransparent())
	})

	t.Run("unknown tile type has space glyph", func(t *testing.T) {
		unknownTile := TileType(999)
		assert.Equal(t, ' ', unknownTile.Glyph())
	})
}

// Edge case tests for Room
func TestRoom_EdgeCases(t *testing.T) {
	t.Run("minimum size room 1x1", func(t *testing.T) {
		room := Room{X: 0, Y: 0, Width: 1, Height: 1}
		center := room.Center()
		assert.Equal(t, 0, center.X)
		assert.Equal(t, 0, center.Y)
	})

	t.Run("room 2x2 center", func(t *testing.T) {
		room := Room{X: 0, Y: 0, Width: 2, Height: 2}
		center := room.Center()
		assert.Equal(t, 1, center.X)
		assert.Equal(t, 1, center.Y)
	})

	t.Run("odd dimension room center", func(t *testing.T) {
		room := Room{X: 0, Y: 0, Width: 5, Height: 7}
		center := room.Center()
		assert.Equal(t, 2, center.X) // 0 + 5/2 = 2
		assert.Equal(t, 3, center.Y) // 0 + 7/2 = 3
	})

	t.Run("Contains with 2x2 room returns false for all points", func(t *testing.T) {
		// 2x2 room has no interior (all walls)
		room := Room{X: 0, Y: 0, Width: 2, Height: 2}
		assert.False(t, room.Contains(0, 0))
		assert.False(t, room.Contains(0, 1))
		assert.False(t, room.Contains(1, 0))
		assert.False(t, room.Contains(1, 1))
	})

	t.Run("ContainsInclusive with 2x2 room returns true for all room points", func(t *testing.T) {
		room := Room{X: 0, Y: 0, Width: 2, Height: 2}
		assert.True(t, room.ContainsInclusive(0, 0))
		assert.True(t, room.ContainsInclusive(0, 1))
		assert.True(t, room.ContainsInclusive(1, 0))
		assert.True(t, room.ContainsInclusive(1, 1))
		assert.False(t, room.ContainsInclusive(2, 0))
	})

	t.Run("Intersects touching rooms", func(t *testing.T) {
		room1 := Room{X: 0, Y: 0, Width: 5, Height: 5}
		room2 := Room{X: 5, Y: 0, Width: 5, Height: 5}
		assert.False(t, room1.Intersects(room2)) // Touching but not overlapping
	})

	t.Run("Intersects overlapping rooms", func(t *testing.T) {
		room1 := Room{X: 0, Y: 0, Width: 5, Height: 5}
		room2 := Room{X: 4, Y: 4, Width: 5, Height: 5}
		assert.True(t, room1.Intersects(room2))
	})

	t.Run("IntersectsWithPadding touching rooms with padding", func(t *testing.T) {
		room1 := Room{X: 0, Y: 0, Width: 5, Height: 5}
		room2 := Room{X: 5, Y: 0, Width: 5, Height: 5}
		assert.True(t, room1.IntersectsWithPadding(room2, 1))  // Padding makes them intersect
		assert.False(t, room1.IntersectsWithPadding(room2, 0)) // No padding
	})

	t.Run("IntersectsWithPadding distant rooms", func(t *testing.T) {
		room1 := Room{X: 0, Y: 0, Width: 5, Height: 5}
		room2 := Room{X: 10, Y: 10, Width: 5, Height: 5}
		assert.False(t, room1.IntersectsWithPadding(room2, 2))
	})
}

// Edge case tests for Level
func TestLevel_EdgeCases(t *testing.T) {
	t.Run("NewLevel with zero dimensions", func(t *testing.T) {
		level := NewLevel(0, 0, 0)
		assert.Equal(t, 0, level.Width)
		assert.Equal(t, 0, level.Height)
	})

	t.Run("GetTile out of bounds returns TileWall", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		assert.Equal(t, TileWall, level.GetTile(-1, 0))
		assert.Equal(t, TileWall, level.GetTile(0, -1))
		assert.Equal(t, TileWall, level.GetTile(10, 0))
		assert.Equal(t, TileWall, level.GetTile(0, 10))
		assert.Equal(t, TileWall, level.GetTile(100, 100))
	})

	t.Run("SetTile out of bounds does nothing", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		level.SetTile(-1, 0, TileFloor)  // Should not panic
		level.SetTile(10, 10, TileFloor) // Should not panic
		// Original state preserved
		assert.Equal(t, TileWall, level.GetTile(0, 0))
	})

	t.Run("InBounds boundary checks", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		assert.True(t, level.InBounds(0, 0))
		assert.True(t, level.InBounds(9, 9))
		assert.False(t, level.InBounds(-1, 0))
		assert.False(t, level.InBounds(0, -1))
		assert.False(t, level.InBounds(10, 0))
		assert.False(t, level.InBounds(0, 10))
	})

	t.Run("IsWalkable for out of bounds returns false", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		assert.False(t, level.IsWalkable(-1, 0))
		assert.False(t, level.IsWalkable(0, -1))
		assert.False(t, level.IsWalkable(10, 0))
		assert.False(t, level.IsWalkable(0, 10))
	})

	t.Run("IsOpaque for out of bounds returns true", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		assert.True(t, level.IsOpaque(-1, 0))
		assert.True(t, level.IsOpaque(100, 100))
	})

	t.Run("IsVisible for out of bounds returns false", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		assert.False(t, level.IsVisible(-1, 0))
		assert.False(t, level.IsVisible(100, 100))
	})

	t.Run("IsExplored for out of bounds returns false", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		assert.False(t, level.IsExplored(-1, 0))
		assert.False(t, level.IsExplored(100, 100))
	})

	t.Run("SetVisible for out of bounds does nothing", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		level.SetVisible(-1, 0)  // Should not panic
		level.SetVisible(10, 10) // Should not panic
	})

	t.Run("GetSpawnPoint with no rooms and no stairs", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		spawn := level.GetSpawnPoint()
		assert.Nil(t, spawn)
	})

	t.Run("GetSpawnPoint prefers stairs over room center", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		level.CarveRoom(Room{X: 0, Y: 0, Width: 5, Height: 5})
		stairsUp := Point{X: 8, Y: 8}
		level.StairsUp = &stairsUp
		spawn := level.GetSpawnPoint()
		require.NotNil(t, spawn)
		assert.Equal(t, 8, spawn.X)
		assert.Equal(t, 8, spawn.Y)
	})

	t.Run("CarveRoom with minimum valid room", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		room := Room{X: 2, Y: 2, Width: 3, Height: 3}
		level.CarveRoom(room)
		assert.Len(t, level.Rooms, 1)
		// Only center should be floor (3x3 with walls leaves 1x1 interior)
		assert.Equal(t, TileFloor, level.GetTile(3, 3))
	})

	t.Run("CarveCorridor same start and end", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		start := Point{X: 5, Y: 5}
		corridor := level.CarveCorridor(start, start)
		assert.Equal(t, TileCorridor, level.GetTile(5, 5))
		assert.Len(t, corridor.Points, 1)
	})

	t.Run("CarveCorridor horizontal line", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		start := Point{X: 2, Y: 5}
		end := Point{X: 7, Y: 5}
		corridor := level.CarveCorridor(start, end)
		// All points along corridor should be TileCorridor
		for x := 2; x <= 7; x++ {
			assert.Equal(t, TileCorridor, level.GetTile(x, 5))
		}
		assert.Len(t, corridor.Points, 6)
	})

	t.Run("CarveCorridor vertical line", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		start := Point{X: 5, Y: 2}
		end := Point{X: 5, Y: 7}
		corridor := level.CarveCorridor(start, end)
		for y := 2; y <= 7; y++ {
			assert.Equal(t, TileCorridor, level.GetTile(5, y))
		}
		assert.Len(t, corridor.Points, 6)
	})

	t.Run("CarveCorridor L-shaped path", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		start := Point{X: 2, Y: 2}
		end := Point{X: 7, Y: 7}
		level.CarveCorridor(start, end)
		// Should have corridor along horizontal then vertical
		for x := 2; x <= 7; x++ {
			assert.Equal(t, TileCorridor, level.GetTile(x, 2))
		}
		for y := 2; y <= 7; y++ {
			assert.Equal(t, TileCorridor, level.GetTile(7, y))
		}
	})

	t.Run("ComputeFOV with zero radius", func(t *testing.T) {
		level := NewLevel(10, 10, 0)
		level.SetTile(5, 5, TileFloor)
		level.ComputeFOV(5, 5, 0)
		// Only origin should be visible
		assert.True(t, level.IsVisible(5, 5))
		// Adjacent should not be visible
		assert.False(t, level.IsVisible(5, 4))
		assert.False(t, level.IsVisible(4, 5))
	})
}

// Edge case tests for Dungeon
func TestDungeon_EdgeCases(t *testing.T) {
	t.Run("NewDungeon with zero levels", func(t *testing.T) {
		dungeon := NewDungeon(0)
		assert.NotNil(t, dungeon)
		assert.Equal(t, 0, dungeon.CurrentLevel)
		assert.Len(t, dungeon.Levels, 0)
	})

	t.Run("GetCurrentLevel with no levels returns nil", func(t *testing.T) {
		dungeon := NewDungeon(0)
		assert.Nil(t, dungeon.GetCurrentLevel())
	})

	t.Run("GetCurrentLevel with negative index returns nil", func(t *testing.T) {
		dungeon := NewDungeon(1)
		dungeon.CurrentLevel = -1
		assert.Nil(t, dungeon.GetCurrentLevel())
	})

	t.Run("GetCurrentLevel with index beyond levels returns nil", func(t *testing.T) {
		dungeon := NewDungeon(1)
		dungeon.AddLevel(NewLevel(10, 10, 0))
		dungeon.CurrentLevel = 5
		assert.Nil(t, dungeon.GetCurrentLevel())
	})

	t.Run("GoDown at last level returns false", func(t *testing.T) {
		dungeon := NewDungeon(2)
		dungeon.AddLevel(NewLevel(10, 10, 0))
		dungeon.AddLevel(NewLevel(10, 10, 1))
		dungeon.CurrentLevel = 1
		assert.False(t, dungeon.GoDown())
		assert.Equal(t, 1, dungeon.CurrentLevel)
	})

	t.Run("GoUp at first level returns false", func(t *testing.T) {
		dungeon := NewDungeon(2)
		dungeon.AddLevel(NewLevel(10, 10, 0))
		dungeon.AddLevel(NewLevel(10, 10, 1))
		dungeon.CurrentLevel = 0
		assert.False(t, dungeon.GoUp())
		assert.Equal(t, 0, dungeon.CurrentLevel)
	})

	t.Run("GoDown then GoUp returns to same level", func(t *testing.T) {
		dungeon := NewDungeon(3)
		dungeon.AddLevel(NewLevel(10, 10, 0))
		dungeon.AddLevel(NewLevel(10, 10, 1))
		dungeon.AddLevel(NewLevel(10, 10, 2))

		assert.Equal(t, 0, dungeon.CurrentLevel)
		assert.True(t, dungeon.GoDown())
		assert.Equal(t, 1, dungeon.CurrentLevel)
		assert.True(t, dungeon.GoUp())
		assert.Equal(t, 0, dungeon.CurrentLevel)
	})
}

// Edge case tests for GetRandomFloorTile
func TestLevel_GetRandomFloorTile_EdgeCases(t *testing.T) {
	t.Run("no floor tiles returns nil", func(t *testing.T) {
		level := NewLevel(5, 5, 0)
		rng := &mockRNG{value: 0}
		tile := level.GetRandomFloorTile(rng)
		assert.Nil(t, tile)
	})

	t.Run("single floor tile always returns that tile", func(t *testing.T) {
		level := NewLevel(5, 5, 0)
		level.SetTile(2, 2, TileFloor)
		rng := &mockRNG{value: 0}
		tile := level.GetRandomFloorTile(rng)
		require.NotNil(t, tile)
		assert.Equal(t, 2, tile.X)
		assert.Equal(t, 2, tile.Y)
	})

	t.Run("multiple floor tiles uses RNG", func(t *testing.T) {
		level := NewLevel(5, 5, 0)
		level.SetTile(1, 1, TileFloor)
		level.SetTile(3, 3, TileFloor)
		rng := &mockRNG{value: 1}
		tile := level.GetRandomFloorTile(rng)
		require.NotNil(t, tile)
		// Second floor tile found (depends on iteration order)
		assert.True(t, (tile.X == 1 && tile.Y == 1) || (tile.X == 3 && tile.Y == 3))
	})

	t.Run("corridor tiles are not returned as floor tiles", func(t *testing.T) {
		level := NewLevel(5, 5, 0)
		level.SetTile(2, 2, TileCorridor)
		rng := &mockRNG{value: 0}
		tile := level.GetRandomFloorTile(rng)
		assert.Nil(t, tile) // TileCorridor is not TileFloor
	})
}

// Tests for GetVisibilityState

func TestLevel_GetVisibilityState(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Initially all tiles are unseen
	assert.Equal(t, core.VisibilityUnseen, level.GetVisibilityState(5, 5))

	// Set a tile visible - should be visible
	level.SetVisible(5, 5)
	assert.Equal(t, core.VisibilityVisible, level.GetVisibilityState(5, 5))

	// Clear visibility - should be seen (fog of war)
	level.ClearVisible()
	assert.Equal(t, core.VisibilitySeen, level.GetVisibilityState(5, 5))

	// Unexplored tile should still be unseen
	assert.Equal(t, core.VisibilityUnseen, level.GetVisibilityState(3, 3))
}

func TestLevel_GetVisibilityState_OutOfBounds(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Out of bounds should return unseen
	assert.Equal(t, core.VisibilityUnseen, level.GetVisibilityState(-1, 0))
	assert.Equal(t, core.VisibilityUnseen, level.GetVisibilityState(0, -1))
	assert.Equal(t, core.VisibilityUnseen, level.GetVisibilityState(10, 0))
	assert.Equal(t, core.VisibilityUnseen, level.GetVisibilityState(0, 10))
	assert.Equal(t, core.VisibilityUnseen, level.GetVisibilityState(100, 100))
}

func TestLevel_GetVisibilityState_WithFOV(t *testing.T) {
	level := NewLevel(15, 15, 0)

	// Create an open room
	for y := 2; y < 13; y++ {
		for x := 2; x < 13; x++ {
			level.SetTile(x, y, TileFloor)
		}
	}

	// Compute FOV from one position
	level.ComputeFOV(5, 7, 3)

	// Tiles in FOV should be visible
	assert.Equal(t, core.VisibilityVisible, level.GetVisibilityState(5, 7))
	assert.Equal(t, core.VisibilityVisible, level.GetVisibilityState(6, 7))

	// Tiles outside FOV should be unseen
	assert.Equal(t, core.VisibilityUnseen, level.GetVisibilityState(12, 7))

	// Move to new position and compute new FOV
	level.ComputeFOV(10, 7, 3)

	// Old tiles should now be seen (fog of war)
	assert.Equal(t, core.VisibilitySeen, level.GetVisibilityState(5, 7))

	// New tiles should be visible
	assert.Equal(t, core.VisibilityVisible, level.GetVisibilityState(10, 7))
}

func TestLevel_GetVisibilityState_AllStates(t *testing.T) {
	level := NewLevel(10, 10, 0)

	// Set multiple tiles visible
	level.SetVisible(1, 1)
	level.SetVisible(2, 2)
	level.SetVisible(3, 3)

	// All should be visible
	assert.Equal(t, core.VisibilityVisible, level.GetVisibilityState(1, 1))
	assert.Equal(t, core.VisibilityVisible, level.GetVisibilityState(2, 2))
	assert.Equal(t, core.VisibilityVisible, level.GetVisibilityState(3, 3))

	// Clear visibility
	level.ClearVisible()

	// All should now be seen (fog of war)
	assert.Equal(t, core.VisibilitySeen, level.GetVisibilityState(1, 1))
	assert.Equal(t, core.VisibilitySeen, level.GetVisibilityState(2, 2))
	assert.Equal(t, core.VisibilitySeen, level.GetVisibilityState(3, 3))

	// Set one tile visible again
	level.SetVisible(2, 2)
	assert.Equal(t, core.VisibilitySeen, level.GetVisibilityState(1, 1))
	assert.Equal(t, core.VisibilityVisible, level.GetVisibilityState(2, 2))
	assert.Equal(t, core.VisibilitySeen, level.GetVisibilityState(3, 3))

	// Never explored tiles should be unseen
	assert.Equal(t, core.VisibilityUnseen, level.GetVisibilityState(9, 9))
}
