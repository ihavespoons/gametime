// Package core provides core game systems without graphics dependencies.
package core

// VisibilityState represents the visibility state of a tile.
type VisibilityState int

const (
	// VisibilityUnseen means the tile has never been seen by the player.
	VisibilityUnseen VisibilityState = iota
	// VisibilitySeen means the tile was previously visible but is now in fog of war.
	VisibilitySeen
	// VisibilityVisible means the tile is currently visible to the player.
	VisibilityVisible
)

// String returns a string representation of the visibility state.
func (v VisibilityState) String() string {
	switch v {
	case VisibilityUnseen:
		return "unseen"
	case VisibilitySeen:
		return "seen"
	case VisibilityVisible:
		return "visible"
	default:
		return "unknown"
	}
}

// VisionMap tracks tile visibility and exploration state.
type VisionMap struct {
	Width, Height int
	Visible       [][]bool // Currently visible tiles
	Explored      [][]bool // Previously seen tiles (for fog of war)
	VisionRadius  int      // Maximum vision distance
}

// NewVisionMap creates a new vision map with the given dimensions.
func NewVisionMap(width, height, visionRadius int) *VisionMap {
	visible := make([][]bool, height)
	explored := make([][]bool, height)
	for y := 0; y < height; y++ {
		visible[y] = make([]bool, width)
		explored[y] = make([]bool, width)
	}
	return &VisionMap{
		Width:        width,
		Height:       height,
		Visible:      visible,
		Explored:     explored,
		VisionRadius: visionRadius,
	}
}

// ClearVisible resets the visible map while preserving explored state.
func (vm *VisionMap) ClearVisible() {
	for y := 0; y < vm.Height; y++ {
		for x := 0; x < vm.Width; x++ {
			vm.Visible[y][x] = false
		}
	}
}

// SetVisible marks a tile as visible and explored.
func (vm *VisionMap) SetVisible(x, y int) {
	if vm.InBounds(x, y) {
		vm.Visible[y][x] = true
		vm.Explored[y][x] = true
	}
}

// IsVisible returns true if the tile is currently visible.
func (vm *VisionMap) IsVisible(x, y int) bool {
	if !vm.InBounds(x, y) {
		return false
	}
	return vm.Visible[y][x]
}

// IsExplored returns true if the tile has been seen before.
func (vm *VisionMap) IsExplored(x, y int) bool {
	if !vm.InBounds(x, y) {
		return false
	}
	return vm.Explored[y][x]
}

// GetVisibilityState returns the visibility state of a tile.
func (vm *VisionMap) GetVisibilityState(x, y int) VisibilityState {
	if !vm.InBounds(x, y) {
		return VisibilityUnseen
	}
	if vm.Visible[y][x] {
		return VisibilityVisible
	}
	if vm.Explored[y][x] {
		return VisibilitySeen
	}
	return VisibilityUnseen
}

// InBounds returns true if the coordinates are within the map.
func (vm *VisionMap) InBounds(x, y int) bool {
	return x >= 0 && x < vm.Width && y >= 0 && y < vm.Height
}

// Reset clears both visible and explored states.
func (vm *VisionMap) Reset() {
	for y := 0; y < vm.Height; y++ {
		for x := 0; x < vm.Width; x++ {
			vm.Visible[y][x] = false
			vm.Explored[y][x] = false
		}
	}
}

// TransparencyChecker is a function that returns true if a tile blocks sight.
type TransparencyChecker func(x, y int) bool

// ComputeFOV calculates the field of view from a position using recursive shadowcasting.
// isOpaque should return true if a tile blocks line of sight.
func (vm *VisionMap) ComputeFOV(originX, originY int, isOpaque TransparencyChecker) {
	vm.ClearVisible()

	// The origin is always visible
	vm.SetVisible(originX, originY)

	// Cast light in all 8 octants
	for i := 0; i < 8; i++ {
		vm.castLight(originX, originY, 1, 1.0, 0.0, i, isOpaque)
	}
}

// octantMultipliers for transforming coordinates to other octants
var octantMultipliers = [8][4]int{
	{1, 0, 0, 1},   // 0
	{0, 1, 1, 0},   // 1
	{0, -1, 1, 0},  // 2
	{-1, 0, 0, 1},  // 3
	{-1, 0, 0, -1}, // 4
	{0, -1, -1, 0}, // 5
	{0, 1, -1, 0},  // 6
	{1, 0, 0, -1},  // 7
}

// castLight performs recursive shadowcasting for a single octant.
func (vm *VisionMap) castLight(
	ox, oy int,
	row int,
	startSlope, endSlope float64,
	octant int,
	isOpaque TransparencyChecker,
) {
	if startSlope < endSlope {
		return
	}

	mult := octantMultipliers[octant]
	nextStartSlope := startSlope
	radius := vm.VisionRadius

	for j := row; j <= radius; j++ {
		blocked := false
		dy := -j

		for dx := -j; dx <= 0; dx++ {
			lSlope := (float64(dx) - 0.5) / (float64(dy) + 0.5)
			rSlope := (float64(dx) + 0.5) / (float64(dy) - 0.5)

			if startSlope < rSlope {
				continue
			}
			if endSlope > lSlope {
				break
			}

			ax := ox + dx*mult[0] + dy*mult[1]
			ay := oy + dx*mult[2] + dy*mult[3]

			if dx*dx+dy*dy <= radius*radius {
				vm.SetVisible(ax, ay)
			}

			if blocked {
				if isOpaque(ax, ay) {
					nextStartSlope = rSlope
				} else {
					blocked = false
					startSlope = nextStartSlope
				}
			} else {
				if isOpaque(ax, ay) && j < radius {
					blocked = true
					vm.castLight(ox, oy, j+1, startSlope, lSlope, octant, isOpaque)
					nextStartSlope = rSlope
				}
			}
		}
		if blocked {
			break
		}
	}
}

// HasLineOfSight checks if there's a clear line of sight between two points.
// Uses Bresenham's line algorithm with opacity checking.
func HasLineOfSight(x1, y1, x2, y2 int, isOpaque TransparencyChecker) bool {
	dx := x2 - x1
	if dx < 0 {
		dx = -dx
	}
	dy := y2 - y1
	if dy < 0 {
		dy = -dy
	}
	sx := 1
	sy := 1
	if x1 > x2 {
		sx = -1
	}
	if y1 > y2 {
		sy = -1
	}

	err := dx - dy
	x, y := x1, y1

	for {
		// Skip checking the starting and ending positions
		if (x != x1 || y != y1) && (x != x2 || y != y2) {
			if isOpaque(x, y) {
				return false
			}
		}

		if x == x2 && y == y2 {
			return true
		}

		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
	}
}
