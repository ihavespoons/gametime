package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewVisionMap(t *testing.T) {
	vm := NewVisionMap(10, 8, 5)

	assert.Equal(t, 10, vm.Width)
	assert.Equal(t, 8, vm.Height)
	assert.Equal(t, 5, vm.VisionRadius)
	assert.Equal(t, 8, len(vm.Visible))
	assert.Equal(t, 10, len(vm.Visible[0]))
	assert.Equal(t, 8, len(vm.Explored))
	assert.Equal(t, 10, len(vm.Explored[0]))
}

func TestVisionMap_InBounds(t *testing.T) {
	vm := NewVisionMap(10, 8, 5)

	assert.True(t, vm.InBounds(0, 0))
	assert.True(t, vm.InBounds(9, 7))
	assert.True(t, vm.InBounds(5, 4))

	assert.False(t, vm.InBounds(-1, 0))
	assert.False(t, vm.InBounds(0, -1))
	assert.False(t, vm.InBounds(10, 0))
	assert.False(t, vm.InBounds(0, 8))
}

func TestVisionMap_SetVisible(t *testing.T) {
	vm := NewVisionMap(10, 10, 5)

	// Initially not visible or explored
	assert.False(t, vm.IsVisible(5, 5))
	assert.False(t, vm.IsExplored(5, 5))

	// Set visible
	vm.SetVisible(5, 5)

	assert.True(t, vm.IsVisible(5, 5))
	assert.True(t, vm.IsExplored(5, 5))

	// Out of bounds should be safe
	vm.SetVisible(-1, -1)
	vm.SetVisible(100, 100)
}

func TestVisionMap_ClearVisible(t *testing.T) {
	vm := NewVisionMap(10, 10, 5)

	// Set some tiles visible
	vm.SetVisible(3, 3)
	vm.SetVisible(5, 5)
	vm.SetVisible(7, 7)

	// Clear visibility
	vm.ClearVisible()

	// Should not be visible but still explored
	assert.False(t, vm.IsVisible(3, 3))
	assert.False(t, vm.IsVisible(5, 5))
	assert.False(t, vm.IsVisible(7, 7))

	assert.True(t, vm.IsExplored(3, 3))
	assert.True(t, vm.IsExplored(5, 5))
	assert.True(t, vm.IsExplored(7, 7))
}

func TestVisionMap_Reset(t *testing.T) {
	vm := NewVisionMap(10, 10, 5)

	// Set some tiles visible
	vm.SetVisible(5, 5)

	// Reset
	vm.Reset()

	// Should not be visible or explored
	assert.False(t, vm.IsVisible(5, 5))
	assert.False(t, vm.IsExplored(5, 5))
}

func TestVisionMap_ComputeFOV_NoBlockers(t *testing.T) {
	vm := NewVisionMap(20, 20, 5)

	// No tiles within bounds block sight, but treat out-of-bounds as opaque
	isOpaque := func(x, y int) bool { return !vm.InBounds(x, y) }

	vm.ComputeFOV(10, 10, isOpaque)

	// Center should be visible
	assert.True(t, vm.IsVisible(10, 10))

	// Tiles within radius should be visible (cardinal directions)
	assert.True(t, vm.IsVisible(10, 8))
	assert.True(t, vm.IsVisible(10, 12))
	assert.True(t, vm.IsVisible(8, 10))
	assert.True(t, vm.IsVisible(12, 10))

	// Tiles at edge of radius
	assert.True(t, vm.IsVisible(10, 5))
	assert.True(t, vm.IsVisible(10, 15))

	// Tiles outside radius should not be visible
	assert.False(t, vm.IsVisible(10, 4))
	assert.False(t, vm.IsVisible(10, 16))
}

func TestVisionMap_ComputeFOV_WithBlockers(t *testing.T) {
	vm := NewVisionMap(20, 20, 10)

	// Wall at x=12, y=10, also treat out-of-bounds as opaque
	isOpaque := func(x, y int) bool {
		if !vm.InBounds(x, y) {
			return true
		}
		return x == 12 && y == 10
	}

	vm.ComputeFOV(10, 10, isOpaque)

	// Center and tiles before wall should be visible
	assert.True(t, vm.IsVisible(10, 10))
	assert.True(t, vm.IsVisible(11, 10))
	assert.True(t, vm.IsVisible(12, 10)) // The wall itself is visible

	// Tiles behind wall should not be visible
	assert.False(t, vm.IsVisible(13, 10))
	assert.False(t, vm.IsVisible(14, 10))
}

func TestHasLineOfSight_ClearPath(t *testing.T) {
	isOpaque := func(x, y int) bool { return false }

	// Clear line of sight
	assert.True(t, HasLineOfSight(0, 0, 5, 5, isOpaque))
	assert.True(t, HasLineOfSight(5, 5, 0, 0, isOpaque))
	assert.True(t, HasLineOfSight(0, 0, 10, 0, isOpaque))
	assert.True(t, HasLineOfSight(0, 0, 0, 10, isOpaque))
}

func TestHasLineOfSight_Blocked(t *testing.T) {
	// Wall at (5, 0)
	isOpaque := func(x, y int) bool {
		return x == 5 && y == 0
	}

	// Horizontal line blocked by wall
	assert.False(t, HasLineOfSight(0, 0, 10, 0, isOpaque))
	assert.False(t, HasLineOfSight(10, 0, 0, 0, isOpaque))

	// Line of sight to the wall should work
	assert.True(t, HasLineOfSight(0, 0, 5, 0, isOpaque))
}

func TestHasLineOfSight_SamePosition(t *testing.T) {
	isOpaque := func(x, y int) bool { return true }

	// Same position always has LOS
	assert.True(t, HasLineOfSight(5, 5, 5, 5, isOpaque))
}

func TestHasLineOfSight_AdjacentPositions(t *testing.T) {
	isOpaque := func(x, y int) bool { return false }

	// Adjacent positions
	assert.True(t, HasLineOfSight(5, 5, 6, 5, isOpaque))
	assert.True(t, HasLineOfSight(5, 5, 5, 6, isOpaque))
	assert.True(t, HasLineOfSight(5, 5, 6, 6, isOpaque))
}

func TestVisionMap_ComputeFOV_Corners(t *testing.T) {
	vm := NewVisionMap(20, 20, 5)

	// Treat out-of-bounds as opaque
	isOpaque := func(x, y int) bool { return !vm.InBounds(x, y) }

	// Test from corners
	vm.ComputeFOV(0, 0, isOpaque)
	assert.True(t, vm.IsVisible(0, 0))
	assert.True(t, vm.IsVisible(1, 1))

	vm.Reset()
	vm.ComputeFOV(19, 19, isOpaque)
	assert.True(t, vm.IsVisible(19, 19))
	assert.True(t, vm.IsVisible(18, 18))
}

func TestVisionMap_IsVisible_OutOfBounds(t *testing.T) {
	vm := NewVisionMap(10, 10, 5)

	assert.False(t, vm.IsVisible(-1, 0))
	assert.False(t, vm.IsVisible(0, -1))
	assert.False(t, vm.IsVisible(10, 0))
	assert.False(t, vm.IsVisible(0, 10))
}

func TestVisionMap_IsExplored_OutOfBounds(t *testing.T) {
	vm := NewVisionMap(10, 10, 5)

	assert.False(t, vm.IsExplored(-1, 0))
	assert.False(t, vm.IsExplored(0, -1))
	assert.False(t, vm.IsExplored(10, 0))
	assert.False(t, vm.IsExplored(0, 10))
}

func TestVisibilityState_String(t *testing.T) {
	tests := []struct {
		state    VisibilityState
		expected string
	}{
		{VisibilityUnseen, "unseen"},
		{VisibilitySeen, "seen"},
		{VisibilityVisible, "visible"},
		{VisibilityState(999), "unknown"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, tt.state.String())
	}
}

func TestVisionMap_GetVisibilityState(t *testing.T) {
	vm := NewVisionMap(10, 10, 5)

	// Initially all tiles are unseen
	assert.Equal(t, VisibilityUnseen, vm.GetVisibilityState(5, 5))

	// Set a tile visible - should be visible
	vm.SetVisible(5, 5)
	assert.Equal(t, VisibilityVisible, vm.GetVisibilityState(5, 5))

	// Clear visibility - should be seen (fog of war)
	vm.ClearVisible()
	assert.Equal(t, VisibilitySeen, vm.GetVisibilityState(5, 5))

	// Unexplored tile should still be unseen
	assert.Equal(t, VisibilityUnseen, vm.GetVisibilityState(3, 3))

	// Out of bounds should return unseen
	assert.Equal(t, VisibilityUnseen, vm.GetVisibilityState(-1, 0))
	assert.Equal(t, VisibilityUnseen, vm.GetVisibilityState(0, -1))
	assert.Equal(t, VisibilityUnseen, vm.GetVisibilityState(10, 0))
	assert.Equal(t, VisibilityUnseen, vm.GetVisibilityState(0, 10))
}

func TestVisionMap_GetVisibilityState_AllStates(t *testing.T) {
	vm := NewVisionMap(10, 10, 5)

	// Set multiple tiles visible
	vm.SetVisible(1, 1)
	vm.SetVisible(2, 2)
	vm.SetVisible(3, 3)

	// All should be visible
	assert.Equal(t, VisibilityVisible, vm.GetVisibilityState(1, 1))
	assert.Equal(t, VisibilityVisible, vm.GetVisibilityState(2, 2))
	assert.Equal(t, VisibilityVisible, vm.GetVisibilityState(3, 3))

	// Clear visibility
	vm.ClearVisible()

	// All should now be seen (fog of war)
	assert.Equal(t, VisibilitySeen, vm.GetVisibilityState(1, 1))
	assert.Equal(t, VisibilitySeen, vm.GetVisibilityState(2, 2))
	assert.Equal(t, VisibilitySeen, vm.GetVisibilityState(3, 3))

	// Set one tile visible again
	vm.SetVisible(2, 2)
	assert.Equal(t, VisibilitySeen, vm.GetVisibilityState(1, 1))
	assert.Equal(t, VisibilityVisible, vm.GetVisibilityState(2, 2))
	assert.Equal(t, VisibilitySeen, vm.GetVisibilityState(3, 3))

	// Never explored tiles should be unseen
	assert.Equal(t, VisibilityUnseen, vm.GetVisibilityState(9, 9))
}
