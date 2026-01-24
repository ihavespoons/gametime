package core

import (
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
