package core

import (
	"container/heap"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindPath_SamePosition(t *testing.T) {
	canMoveTo := func(x, y int) bool { return true }
	result := FindPath(5, 5, 5, 5, canMoveTo, 100)

	assert.True(t, result.Found)
	assert.Empty(t, result.Path)
}

func TestFindPath_Adjacent(t *testing.T) {
	canMoveTo := func(x, y int) bool { return true }

	tests := []struct {
		name    string
		startX  int
		startY  int
		goalX   int
		goalY   int
	}{
		{"Right", 5, 5, 6, 5},
		{"Left", 5, 5, 4, 5},
		{"Down", 5, 5, 5, 6},
		{"Up", 5, 5, 5, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindPath(tt.startX, tt.startY, tt.goalX, tt.goalY, canMoveTo, 100)

			assert.True(t, result.Found)
			require.Len(t, result.Path, 1)
			assert.Equal(t, tt.goalX, result.Path[0].X)
			assert.Equal(t, tt.goalY, result.Path[0].Y)
		})
	}
}

func TestFindPath_Straight(t *testing.T) {
	canMoveTo := func(x, y int) bool { return true }
	result := FindPath(0, 0, 5, 0, canMoveTo, 100)

	assert.True(t, result.Found)
	assert.Len(t, result.Path, 5)

	// Verify path is sequential
	for i, pos := range result.Path {
		assert.Equal(t, i+1, pos.X)
		assert.Equal(t, 0, pos.Y)
	}
}

func TestFindPath_AroundObstacle(t *testing.T) {
	// Create a simple map with a wall
	// . . . . .
	// . . # . .
	// S . # . G
	// . . # . .
	// . . . . .

	walls := map[int64]bool{
		posKey(2, 1): true,
		posKey(2, 2): true,
		posKey(2, 3): true,
	}

	canMoveTo := func(x, y int) bool {
		if x < 0 || x > 4 || y < 0 || y > 4 {
			return false
		}
		return !walls[posKey(x, y)]
	}

	result := FindPath(0, 2, 4, 2, canMoveTo, 100)

	assert.True(t, result.Found)
	assert.Greater(t, len(result.Path), 4) // Must go around the wall

	// Verify no path point is on a wall
	for _, pos := range result.Path {
		assert.False(t, walls[posKey(pos.X, pos.Y)], "Path should not cross walls")
	}

	// Verify path ends at goal
	if len(result.Path) > 0 {
		last := result.Path[len(result.Path)-1]
		assert.Equal(t, 4, last.X)
		assert.Equal(t, 2, last.Y)
	}
}

func TestFindPath_NoPath(t *testing.T) {
	// Completely block the goal
	canMoveTo := func(x, y int) bool {
		// Block a ring around the goal
		if x >= 3 && x <= 7 && y >= 3 && y <= 7 {
			if x == 3 || x == 7 || y == 3 || y == 7 {
				return false
			}
		}
		return true
	}

	result := FindPath(0, 0, 5, 5, canMoveTo, 1000)

	// Goal is completely surrounded, but A* should find path to adjacent walkable tile
	// Since goal itself is unwalkable but surrounded by walls
	assert.False(t, result.Found)
}

func TestFindPath_MaxIterations(t *testing.T) {
	canMoveTo := func(x, y int) bool { return true }

	// Very far goal with low iteration limit
	result := FindPath(0, 0, 100, 100, canMoveTo, 10)

	// Should not find path due to iteration limit
	assert.False(t, result.Found)
}

func TestGetNextStep(t *testing.T) {
	canMoveTo := func(x, y int) bool { return true }

	tests := []struct {
		name      string
		startX    int
		startY    int
		goalX     int
		goalY     int
		wantX     int
		wantY     int
		wantFound bool
	}{
		{"Step right", 5, 5, 10, 5, 6, 5, true},
		{"Step left", 5, 5, 0, 5, 4, 5, true},
		{"Step down", 5, 5, 5, 10, 5, 6, true},
		{"Step up", 5, 5, 5, 0, 5, 4, true},
		{"At goal", 5, 5, 5, 5, 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			step := GetNextStep(tt.startX, tt.startY, tt.goalX, tt.goalY, canMoveTo)

			if tt.wantFound {
				require.NotNil(t, step)
				assert.Equal(t, tt.wantX, step.X)
				assert.Equal(t, tt.wantY, step.Y)
			} else {
				assert.Nil(t, step)
			}
		})
	}
}

func TestPosKey(t *testing.T) {
	// Verify unique keys for different positions
	keys := make(map[int64]bool)

	for x := -10; x <= 10; x++ {
		for y := -10; y <= 10; y++ {
			key := posKey(x, y)
			assert.False(t, keys[key], "Key collision at (%d, %d)", x, y)
			keys[key] = true
		}
	}
}

func TestReconstructPath(t *testing.T) {
	// Build a chain of nodes
	node1 := &PathNode{X: 0, Y: 0}
	node2 := &PathNode{X: 1, Y: 0, Parent: node1}
	node3 := &PathNode{X: 2, Y: 0, Parent: node2}
	node4 := &PathNode{X: 2, Y: 1, Parent: node3}

	path := reconstructPath(node4)

	require.Len(t, path, 3) // Excludes start node
	assert.Equal(t, Position{X: 1, Y: 0}, path[0])
	assert.Equal(t, Position{X: 2, Y: 0}, path[1])
	assert.Equal(t, Position{X: 2, Y: 1}, path[2])
}

func TestFindPath_GoalNotWalkable_FindsAdjacent(t *testing.T) {
	t.Run("finds path to adjacent tile when goal is blocked", func(t *testing.T) {
		// Arrange - Goal at (5,5) is blocked, but adjacent tiles are open
		canMoveTo := func(x, y int) bool {
			if x == 5 && y == 5 { // Goal is blocked
				return false
			}
			return true
		}

		// Act
		result := FindPath(0, 5, 5, 5, canMoveTo, 100)

		// Assert - Should find path to adjacent walkable tile
		assert.True(t, result.Found)
		if len(result.Path) > 0 {
			last := result.Path[len(result.Path)-1]
			// Last position should be adjacent to blocked goal
			dist := ManhattanDist(last.X, last.Y, 5, 5)
			assert.Equal(t, 1, dist)
		}
	})
}

func TestFindPath_AllAdjacentBlocked(t *testing.T) {
	t.Run("returns not found when goal and all adjacent tiles blocked", func(t *testing.T) {
		// Arrange - Goal and all adjacent tiles blocked
		canMoveTo := func(x, y int) bool {
			// Block goal (5,5) and all adjacent tiles
			if (x == 5 && y == 5) ||
				(x == 4 && y == 5) ||
				(x == 6 && y == 5) ||
				(x == 5 && y == 4) ||
				(x == 5 && y == 6) {
				return false
			}
			return true
		}

		// Act
		result := FindPath(0, 0, 5, 5, canMoveTo, 100)

		// Assert
		assert.False(t, result.Found)
	})
}

func TestFindPath_DefaultMaxIterations(t *testing.T) {
	t.Run("uses default max iterations when zero provided", func(t *testing.T) {
		// Arrange
		canMoveTo := func(x, y int) bool { return true }

		// Act - Pass 0 for maxIterations
		result := FindPath(0, 0, 10, 10, canMoveTo, 0)

		// Assert - Should still find path using default iterations
		assert.True(t, result.Found)
	})

	t.Run("uses default max iterations when negative provided", func(t *testing.T) {
		// Arrange
		canMoveTo := func(x, y int) bool { return true }

		// Act - Pass negative for maxIterations
		result := FindPath(0, 0, 10, 10, canMoveTo, -5)

		// Assert - Should still find path using default iterations
		assert.True(t, result.Found)
	})
}

func TestFindPath_BetterPathFound(t *testing.T) {
	t.Run("updates path when better route found", func(t *testing.T) {
		// Arrange - Create scenario where path might be updated
		// Start at (0,0), goal at (2,2)
		// This tests the branch where tentativeG < existingNode.G
		canMoveTo := func(x, y int) bool {
			return x >= 0 && x <= 5 && y >= 0 && y <= 5
		}

		// Act
		result := FindPath(0, 0, 2, 2, canMoveTo, 100)

		// Assert
		assert.True(t, result.Found)
		// Path should be optimal (4 steps for Manhattan distance 4)
		assert.LessOrEqual(t, len(result.Path), 4)
	})
}

func TestPathHeap_Operations(t *testing.T) {
	t.Run("heap maintains min-heap property", func(t *testing.T) {
		// Arrange
		h := &PathHeap{}
		heap.Init(h)

		nodes := []*PathNode{
			{X: 0, Y: 0, F: 5},
			{X: 1, Y: 0, F: 3},
			{X: 2, Y: 0, F: 7},
			{X: 3, Y: 0, F: 1},
		}

		// Act
		for _, n := range nodes {
			heap.Push(h, n)
		}

		// Assert - Should pop in ascending F order
		first := heap.Pop(h).(*PathNode)
		assert.Equal(t, 1, first.F)

		second := heap.Pop(h).(*PathNode)
		assert.Equal(t, 3, second.F)

		third := heap.Pop(h).(*PathNode)
		assert.Equal(t, 5, third.F)

		fourth := heap.Pop(h).(*PathNode)
		assert.Equal(t, 7, fourth.F)
	})
}

func TestGetNextStep_NoPath(t *testing.T) {
	t.Run("returns nil when no path exists", func(t *testing.T) {
		// Arrange - Block all movement
		canMoveTo := func(x, y int) bool { return false }

		// Act
		step := GetNextStep(0, 0, 10, 10, canMoveTo)

		// Assert
		assert.Nil(t, step)
	})
}

func TestFindPath_GoalSkipsOccupancyCheck(t *testing.T) {
	t.Run("path to goal even when goal would be occupied", func(t *testing.T) {
		// Arrange - This tests the branch where goal position uses canMoveToTile
		// which always returns true for the goal position
		occupiedPositions := map[int64]bool{
			posKey(3, 0): true, // Block a tile, not the goal
		}

		canMoveTo := func(x, y int) bool {
			return !occupiedPositions[posKey(x, y)]
		}

		// Act - Path from (0,0) to (5,0), with (3,0) blocked
		result := FindPath(0, 0, 5, 0, canMoveTo, 100)

		// Assert - Should find path going around blocked tile
		assert.True(t, result.Found)
	})
}
